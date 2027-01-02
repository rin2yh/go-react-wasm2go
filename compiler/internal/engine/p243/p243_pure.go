package p243

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p242"
	"unsafe"
)

func Fn352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ad, b, ae, af, y, p, c, ag, z, ah, ai, e, aj, ak, al, am int32
	var an, ao, ap, aq int32
	var j, ar, as, at, au, av, aw, ax, A, ay, az, aA, aB, aC, B, aD int64
	var C, D, aE, E, F, k, G, H, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, q, aO, l, I, J, K, aP, r, n, L, N, O, aQ, s, P int64
	var Q, R, S, aR, t, aS, aT, aU, aV, aW, aX, aY, aZ, a0, u, a1 int64
	var o, T, U, V, a2, v, W, X, Y, a3, w, Z, aa, ab, ac, a4 int64
	var x, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, f, d, g, bo, h, i float64
	ad = m.G0
	b = ad - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ae-(b+608)) < 131073 {
		goto h
	}
	Fn8678(m, b+608)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	ar = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bh = *(*float64)(unsafe.Add(a, uint32(l4)))
	y = 4
	Fn9120(m, b+544, y)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+544))
	c = p + base.I32_trunc_sat_f64_u(bi)
	bj = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bj
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bh
	ag = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ag)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681477519000469504
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(av)
	aw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aw)
	bk = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bk
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ax)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[1])))
	if z != 0 {
		goto o
	}
	ah = Fn10115(m, 179120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(ah)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	ay = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	Fn9394(m, b+496, b+304, 2165136, b+288)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
p:
	e = p + l1
	bl = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bl
	aB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	B = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	aD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	Fn10157(m, b+560, b+272, 98096, 2764824)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = D
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aE
	bm = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	Fn10157(m, b+496, b+256, 131160, 2764896)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = F
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	H = 4683746636122292224
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	aF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	Fn9924(m, b+496, b+240, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aL
	bn = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bn
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	Fn10157(m, b+496, b+144, 127160, 2764968)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aO
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	f = *(*float64)(unsafe.Add(a, uint32(b)+560))
	I = q + -1
	if 3 < uint64(I) {
		goto b
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	J = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(J) {
		goto r
	}
	K = J
s:
	r = K
i:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	d = *(*float64)(unsafe.Add(a, uint32(b)+592))
	n = *(*int64)(unsafe.Add(a, uint32(b)+600))
	L = n + -1
	if 3 < uint64(L) {
		goto c
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	N = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(N) {
		goto u
	}
	O = N
v:
	s = O
j:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = -536561674227528
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Q = P + -1
	if 3 < uint64(Q) {
		goto d
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	R = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(R) {
		goto x
	}
	S = R
y:
	t = S
k:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = t
	aS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	Fn9895(m, b+496, b+128, b+112, b+96, 5, b+392)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aY
	bo = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bo
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	Fn10157(m, b+496, b+80, 131176, 2765040)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a1
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	h = *(*float64)(unsafe.Add(a, uint32(b)+560))
	T = u + -1
	if 3 < uint64(T) {
		goto e
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	U = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(U) {
		goto A
	}
	V = U
B:
	v = V
l:
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	W = n + -1
	if 3 < uint64(W) {
		goto f
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	X = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(X) {
		goto D
	}
	Y = X
E:
	w = Y
m:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = -536561674223512
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	i = *(*float64)(unsafe.Add(a, uint32(l6)))
	Z = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aa = Z + -1
	if 3 < uint64(aa) {
		goto g
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	ab = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ab) {
		goto G
	}
	ac = ab
H:
	x = ac
n:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	Fn9895(m, b+496, b+64, b+48, b+32, 5, b+320)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq == 0 {
		goto I
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2656
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
	goto p
b:
	r = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto i
q:
	if base.F64_ge(f, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	aP = Fn9997(m, f)
	a = m.M
	r = aP
	goto i
r:
	K = 9221120237041090560
	goto s
c:
	s = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
t:
	if base.F64_ge(d, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aQ = Fn9997(m, d)
	a = m.M
	s = aQ
	goto j
u:
	O = 9221120237041090560
	goto v
d:
	t = P<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
w:
	if base.F64_ge(g, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	aR = Fn9997(m, g)
	a = m.M
	t = aR
	goto k
x:
	S = 9221120237041090560
	goto y
e:
	v = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	a2 = Fn9997(m, h)
	a = m.M
	v = a2
	goto l
A:
	V = 9221120237041090560
	goto B
f:
	w = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto m
C:
	if base.F64_ge(d, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	a3 = Fn9997(m, d)
	a = m.M
	w = a3
	goto m
D:
	Y = 9221120237041090560
	goto E
g:
	x = Z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	a4 = Fn9997(m, i)
	a = m.M
	x = a4
	goto n
G:
	ac = 9221120237041090560
	goto H
I:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto J
}
func Fn563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ad, b, ae, af, y, p, c, ag, z, ah, ai, e, aj, ak, al, am int32
	var an, ao, ap, aq int32
	var j, ar, as, at, au, av, aw, ax, A, ay, az, aA, aB, aC, B, aD int64
	var C, D, aE, E, F, k, G, H, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, q, aO, l, I, J, K, aP, r, n, L, N, O, aQ, s, P int64
	var Q, R, S, aR, t, aS, aT, aU, aV, aW, aX, aY, aZ, a0, u, a1 int64
	var o, T, U, V, a2, v, W, X, Y, a3, w, Z, aa, ab, ac, a4 int64
	var x, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, f, d, g, bo, h, i float64
	ad = m.G0
	b = ad - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ae-(b+608)) < 131073 {
		goto h
	}
	Fn8678(m, b+608)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	ar = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bh = *(*float64)(unsafe.Add(a, uint32(l4)))
	y = 4
	Fn9120(m, b+544, y)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+544))
	c = p + base.I32_trunc_sat_f64_u(bi)
	bj = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bj
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bh
	ag = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ag)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681464874616750080
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(av)
	aw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aw)
	bk = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bk
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ax)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	if z != 0 {
		goto o
	}
	ah = Fn10115(m, 178872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(ah)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	ay = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	Fn9394(m, b+496, b+304, 2164848, b+288)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
p:
	e = p + l1
	bl = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bl
	aB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	B = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	aD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	Fn10157(m, b+560, b+272, 97912, 2763744)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = D
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aE
	bm = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	Fn10157(m, b+496, b+256, 131160, 2763816)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = F
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	H = 4683746636122292224
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	aF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	Fn9924(m, b+496, b+240, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aL
	bn = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bn
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	Fn10157(m, b+496, b+144, 127160, 2763888)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aO
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	f = *(*float64)(unsafe.Add(a, uint32(b)+560))
	I = q + -1
	if 3 < uint64(I) {
		goto b
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	J = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(J) {
		goto r
	}
	K = J
s:
	r = K
i:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	d = *(*float64)(unsafe.Add(a, uint32(b)+592))
	n = *(*int64)(unsafe.Add(a, uint32(b)+600))
	L = n + -1
	if 3 < uint64(L) {
		goto c
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	N = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(N) {
		goto u
	}
	O = N
v:
	s = O
j:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = -536561674227528
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Q = P + -1
	if 3 < uint64(Q) {
		goto d
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	R = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(R) {
		goto x
	}
	S = R
y:
	t = S
k:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = t
	aS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	Fn9895(m, b+496, b+128, b+112, b+96, 5, b+392)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aY
	bo = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bo
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	Fn10157(m, b+496, b+80, 131176, 2763960)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a1
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	h = *(*float64)(unsafe.Add(a, uint32(b)+560))
	T = u + -1
	if 3 < uint64(T) {
		goto e
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	U = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(U) {
		goto A
	}
	V = U
B:
	v = V
l:
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	W = n + -1
	if 3 < uint64(W) {
		goto f
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	X = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(X) {
		goto D
	}
	Y = X
E:
	w = Y
m:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = -536561674223512
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	i = *(*float64)(unsafe.Add(a, uint32(l6)))
	Z = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aa = Z + -1
	if 3 < uint64(aa) {
		goto g
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	ab = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ab) {
		goto G
	}
	ac = ab
H:
	x = ac
n:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	Fn9895(m, b+496, b+64, b+48, b+32, 5, b+320)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq == 0 {
		goto I
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2656
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
	goto p
b:
	r = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto i
q:
	if base.F64_ge(f, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	aP = Fn9997(m, f)
	a = m.M
	r = aP
	goto i
r:
	K = 9221120237041090560
	goto s
c:
	s = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
t:
	if base.F64_ge(d, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aQ = Fn9997(m, d)
	a = m.M
	s = aQ
	goto j
u:
	O = 9221120237041090560
	goto v
d:
	t = P<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
w:
	if base.F64_ge(g, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	aR = Fn9997(m, g)
	a = m.M
	t = aR
	goto k
x:
	S = 9221120237041090560
	goto y
e:
	v = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	a2 = Fn9997(m, h)
	a = m.M
	v = a2
	goto l
A:
	V = 9221120237041090560
	goto B
f:
	w = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto m
C:
	if base.F64_ge(d, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	a3 = Fn9997(m, d)
	a = m.M
	w = a3
	goto m
D:
	Y = 9221120237041090560
	goto E
g:
	x = Z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	a4 = Fn9997(m, i)
	a = m.M
	x = a4
	goto n
G:
	ac = 9221120237041090560
	goto H
I:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto J
}
func Fn754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ah, b, ai, aj, s, c, e, ak, f, k, al, t, u, v, am, an int32
	var ao, ap, aq, ar, as, at, au, w, g, av, h, l, aw, x, y, z int32
	var ax, ay, A, az, aA, aB, aC, aD, aE, B, i, aF, j, n, aG, C int32
	var D, E, aH, aI, F, aJ, aK, aL int32
	var d, aM, aN, aO, aP, aQ, aR, o, p, G, H, aS, aT, I, aU, aV int64
	var J, K, aW, aX, aY, aZ, q, a0, a1, a2, L, N, a3, a4, O, a5 int64
	var a6, a7, a8, a9, ba, bb, bc, P, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, r, bo, bp, bq, Q, R, br, bs, S, bt, bu, bv, bw int64
	var bx, by, bz, bA, T, bB, U, V, bC, bD, bE, bF, bG, bH, W int64
	var bI, bJ, X, Y, Z, aa, ab, ac, bK, bL, bM, ad, ae, af, ag, bN float64
	var bO, bP float64
	ah = m.G0
	b = ah - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ai-(b+672)) < 131073 {
		goto e
	}
	Fn8678(m, b+672)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aN
	s = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = *(*float64)(unsafe.Add(a, uint32(l2)))
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aO == 7 {
		goto o
	}
	e = s
p:
	if e == 0 {
		f = s
		goto q
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ak
q:
	if f == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[4])))
	if int32(uint32(k)>>16) != f {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	t = c + al
	u = k & 65535
	v = u << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aP
	bJ = *(*float64)(unsafe.Add(a, uint32(t+v+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bJ
r:
	o = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	G = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aS
	Fn9870(m, b+656, b+432, b+416, b+400)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(I+-1) {
		goto s
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+656))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto g
	}
d:
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	Fn10157(m, b+560, b+336, 153848, 3580368)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = q
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a0
	if 1 < uint64(q+-1) {
		goto t
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto h
	}
b:
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bn
	Fn10157(m, b+560, b+160, 135424, 3580584)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	bo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bo
	if 1 < uint64(r+-1) {
		goto u
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+640))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto i
	}
c:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2720
	return
a:
	return
o:
	e = base.I32_trunc_sat_f64_u(bI)
	goto p
f:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aR
	Fn9162(m, b+560, b+448, 264544, 3580224)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto r
v:
	Fn10017(m, 42, 96824)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap == 0 {
		goto v
	}
	J = 2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = J
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = K
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	Fn9166(m, b+640, b+368, 128088, b+352, 3580296, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
s:
	if I == 0 {
		goto d
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aV
	ao = Fn10003(m, b+384)
	a = m.M
	if ao == 0 {
		goto d
	}
	goto g
h:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	N = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	Fn9906(m, b+512, b+304, b+288)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(O+-1) {
		goto w
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto j
	}
	goto b
t:
	if q == 0 {
		goto b
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	as = Fn10003(m, b+320)
	a = m.M
	if as == 0 {
		goto b
	}
	goto h
j:
	w = 0
	bK = *(*float64)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 7 {
		goto x
	}
	g = w
y:
	if g == 0 {
		h = w
		goto z
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = av
z:
	if h == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[5])))
	if int32(uint32(l)>>16) != h {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	x = c + aw
	y = l & 65535
	z = y << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a8
	bL = *(*float64)(unsafe.Add(a, uint32(x+z+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bL
A:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bc
	ay = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	A = c + ay
	bM = *(*float64)(unsafe.Add(a, uint32(A)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bM
	P = int64(*(*uint8)(unsafe.Add(a, uint32(A)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	bd = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bd
	Fn10157(m, b+576, b+240, 301408, 3580512)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bg
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	Fn9876(m, b+560, b+224, b+208, b+192, b+176)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
w:
	if O == 0 {
		goto b
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	au = Fn10003(m, b+272)
	a = m.M
	if au == 0 {
		goto b
	}
	goto j
x:
	g = base.I32_trunc_sat_f64_u(bK)
	goto y
k:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	Fn9162(m, b+560, b+256, 245448, 3580440)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto A
i:
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	R = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn9906(m, b+480, b+128, b+112)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(S+-1) {
		goto B
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+480))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto l
	}
	goto c
u:
	if r == 0 {
		goto c
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	aC = Fn10003(m, b+144)
	a = m.M
	if aC == 0 {
		goto c
	}
	goto i
l:
	B = 0
	bN = *(*float64)(unsafe.Add(a, uint32(l2)))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bv == 7 {
		goto C
	}
	i = B
D:
	if i == 0 {
		j = B
		goto E
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aF
E:
	if j == 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[6])))
	if int32(uint32(n)>>16) != j {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	C = c + aG
	D = n & 65535
	E = D << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bw
	bO = *(*float64)(unsafe.Add(a, uint32(C+E+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bO
n:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bA
	aI = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	F = c + aI
	bP = *(*float64)(unsafe.Add(a, uint32(F)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bP
	T = int64(*(*uint8)(unsafe.Add(a, uint32(F)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	bB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	Fn10157(m, b+560, b+64, 301376, 3580728)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = V
	bC = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	Fn9876(m, b+560, b+48, b+32, b+16, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
B:
	if S == 0 {
		goto c
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	aE = Fn10003(m, b+96)
	a = m.M
	if aE == 0 {
		goto c
	}
	goto l
C:
	i = base.I32_trunc_sat_f64_u(bN)
	goto D
m:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	Fn9162(m, b+560, b+80, 245448, 3580656)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn1310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var am, b, an, ao, ap, aq, f, j, ar, d, w, as, at, au, av, aw int32
	var k, x, y, q, ax, ay, az, z, aA, A, r, aB, aC, aD, aE, aF int32
	var B, c, g, aG, l, s, aH, C, D, E, F, aI, G, n, aJ, o int32
	var t, aK, H, I, J, aL, aM, aN, K, h, aO, p, u, aP, L, N int32
	var O, P, aQ, aR, aS, aT, aU int32
	var e, Q, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, R, a5, a6, S int64
	var T, U, V, a7, v, a8, a9, ba, bb, bc, bd, be, bf, W, X, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, Y, Z, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, aa, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, ab, ac, bR, bS, bT, ad, bU, bV, bW int64
	var bX int64
	var ae, af, bY, ag, ah, i, bZ, ai, aj, ak, al, b0, b1, b2, b3, b4 float64
	var b5 float64
	am = m.G0
	b = am - 2592
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(an-(b+528)) < 131073 {
		goto g
	}
	Fn8678(m, b+528)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(Q+-1) {
		goto r
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 590128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aY
	Fn8752(m, b+512, b+392)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a0
	f = b + 464
	j = b + 376
	ar = m.G0
	d = ar - 48
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if w == 6 {
		goto s
	}
	if w != 33 {
		goto t
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a2
	Fn8721(m, d+32, d+16)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = a4
	Fn8779(m, f, d)
	a = m.M
j:
	m.G0 = d + 48
	R = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(R+-1) {
		goto u
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto k
	}
l:
	Fn10017(m, 42, 243880)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if Q == 0 {
		goto i
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aW
	ap = Fn10003(m, b+408)
	a = m.M
	if ap == 0 {
		goto i
	}
	goto h
s:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*float64)(unsafe.Add(a, uint32(j)))
	at = *(*int32)(unsafe.Add(a, uint32(as+base.I32_trunc_sat_f64_u(bY))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[7]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(au)>>4) & 1)
	goto j
t:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto j
k:
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	T = S + -1
	if 3 < uint64(T) {
		goto e
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto v
	}
	U = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(U) {
		goto w
	}
	V = U
x:
	v = V
m:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bd
	Fn9895(m, b+496, b+344, b+328, b+312, 1, b+456)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	k = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if k < 6 {
		goto b
	}
	if k&2147483519 == 67 {
		goto b
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+496))
	x = 0
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bZ) != x) == x {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ai = *(*float64)(unsafe.Add(a, uint32(l3)))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+496))
	X = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if X != 1 {
		goto y
	}
	if W != 1 {
		goto c
	}
	if base.F64_ne(aj, ai) != 0 {
		goto c
	}
b:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aF == 0 {
		goto z
	}
	B = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if bG == 7 {
		goto A
	}
	g = B
B:
	if g == 0 {
		l = B
		goto C
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	l = aG
C:
	if l == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[8])))
	if int32(uint32(s)>>16) != l {
		goto n
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	C = c + aH
	D = s & 65535
	E = 3
	F = D << (uint(E) % 32)
	b1 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(C+F+s&65528)+8)) = b1
	*(*uint8)(unsafe.Add(a, uint32(C+D+F&524224))) = uint8(aa)
	if uint32(base.I32_wrap_i64(aa)) < uint32(E) {
		goto o
	}
	Fn10056(m, g)
	a = m.M
o:
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bM
	G = 0
	b2 = *(*float64)(unsafe.Add(a, uint32(l0)))
	bN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bN == 7 {
		goto D
	}
	n = G
E:
	if n == 0 {
		o = G
		goto F
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aJ
F:
	if o == 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[9])))
	if int32(uint32(t)>>16) != o {
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	H = c + aK
	I = t & 65535
	J = I << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bO
	b3 = *(*float64)(unsafe.Add(a, uint32(H+J+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = b3
G:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	Fn10157(m, b+2576, b+40, 368, 4531848)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bS
	aN = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if aN == 0 {
		goto H
	}
	K = 0
	b4 = *(*float64)(unsafe.Add(a, uint32(l0)))
	bT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bT == 7 {
		goto I
	}
	h = K
J:
	if h == 0 {
		p = K
		goto K
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	p = aO
K:
	if p == 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[10])))
	if int32(uint32(u)>>16) != p {
		goto q
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	aP = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	L = c + aP
	N = u & 65535
	O = 3
	P = N << (uint(O) % 32)
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(L+P+u&65528)+8)) = b5
	*(*uint8)(unsafe.Add(a, uint32(L+N+P&524224))) = uint8(ad)
	if uint32(base.I32_wrap_i64(ad)) < uint32(O) {
		goto f
	}
	Fn10056(m, h)
	a = m.M
f:
	m.G0 = b + 2592
	return
u:
	if R == 0 {
		goto l
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a6
	av = Fn10003(m, b+360)
	a = m.M
	if av == 0 {
		goto l
	}
	goto k
e:
	v = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto m
v:
	if base.F64_ge(i, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
L:
	a7 = Fn9997(m, i)
	a = m.M
	v = a7
	goto m
w:
	V = 9221120237041090560
	goto x
c:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	Fn10157(m, b+480, b+232, 376, 4531632)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	z = k + -6
	if 27 < uint32(z) {
		goto d
	}
	if int32(1)<<(uint(z)%32)&134217731 == 0 {
		goto d
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = br
	Fn8763(m, b+440, b+216)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+440))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	al = *(*float64)(unsafe.Add(a, uint32(b)+480))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+448))
	if Z != 1 {
		goto M
	}
	if Y != 1 {
		goto b
	}
	if base.F64_eq(ak, al) != 0 {
		goto d
	}
	goto b
y:
	y = base.I32_wrap_i64(W)
	q = base.I32_wrap_i64(X)
	if q&-129 != 67 {
		goto N
	}
	if y&-129 == 67 {
		goto O
	}
N:
	if q != y {
		goto c
	}
	if q != 4 {
		goto P
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bj
	ax = Fn10146(m, b+296, b+280)
	a = m.M
	if ax != 0 {
		goto c
	}
	goto b
O:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bn
	ay = Fn10130(m, b+264, b+248)
	a = m.M
	if ay != 0 {
		goto b
	}
	goto c
P:
	if base.I32_trunc_sat_f64_u(aj) != base.I32_trunc_sat_f64_u(ai) {
		goto c
	}
	goto b
d:
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bB
	Fn8763(m, b+424, b+136)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	Fn9299(m, b+2576, b+120, b+104)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
M:
	A = base.I32_wrap_i64(Y)
	r = base.I32_wrap_i64(Z)
	if r&-129 != 67 {
		goto Q
	}
	if A&-129 == 67 {
		goto R
	}
Q:
	if r != A {
		goto b
	}
	if r != 4 {
		goto S
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bv
	aB = Fn10146(m, b+200, b+184)
	a = m.M
	if aB == 0 {
		goto d
	}
	goto b
R:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	aC = Fn10130(m, b+168, b+152)
	a = m.M
	if aC == 0 {
		goto b
	}
	goto d
S:
	if base.I32_trunc_sat_f64_u(ak) == base.I32_trunc_sat_f64_u(al) {
		goto d
	}
	goto b
H:
	Fn10017(m, 42, 96824)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 43, 262008)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	g = base.I32_trunc_sat_f64_u(b0)
	goto B
n:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	Fn9166(m, b+2576, b+88, 97064, b+72, 4531704, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto o
D:
	n = base.I32_trunc_sat_f64_u(b2)
	goto E
p:
	bP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	Fn9162(m, b+2576, b+56, 80, 4531776)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto G
I:
	h = base.I32_trunc_sat_f64_u(b4)
	goto J
q:
	bU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	Fn9166(m, b+2576, b+24, 368, b+8, 4531920, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1614(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var am, b, an, ao, x, c, d, ap, e, q, aq, y, z, A, ar, as int32
	var B, at, C, f, au, g, r, av, D, E, F, aw, ax, ay, az, G int32
	var aA, H, h, aB, i, s, aC, I, J, K, aD, aE, L, j, aF, k int32
	var t, aG, N, O, P, aH, aI, aJ, aK, Q, aL, R, l, aM, n, u int32
	var aN, S, T, U, aO, aP, aQ, aR, aS int32
	var o, aT, aU, aV, aW, v, aX, aY, aZ, p, a0, a1, a2, a3, V, a4 int64
	var W, a5, a6, X, Y, Z, a7, a8, aa, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, ab, ac, bj, bk, bl, bm, bn, bo, ad, bp, ae, bq, br int64
	var af, ag, ah, bs, bt, ai, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var aj, ak, bE, bF, al int64
	var bG, bH, bI, w, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS float64
	_ = at
	am = m.G0
	b = am - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(an-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aT == 7 {
		goto n
	}
	d = x
o:
	if d == 0 {
		e = x
		goto p
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = ap
p:
	if e == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[11])))
	if int32(uint32(q)>>16) != e {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	y = c + aq
	z = q & 65535
	A = z << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aU
	bH = *(*float64)(unsafe.Add(a, uint32(y+A+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bH
q:
	v = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	if v == 0 {
		goto e
	}
	if v != 7 {
		goto r
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bI) == 0 {
		goto e
	}
r:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aZ
	Fn10157(m, b+448, b+352, 97528, 3245856)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+448))
	p = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if p != 1 {
		goto s
	}
	if base.F64_eq(w, float64(47)) != 0 {
		goto f
	}
	if base.F64_eq(w, float64(48)) != 0 {
		goto g
	}
b:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	m.G0 = b + 2560
	return
a:
	return
n:
	d = base.I32_trunc_sat_f64_u(bG)
	goto o
d:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	Fn9162(m, b+448, b+368, 245536, 3245784)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto q
t:
	Fn10017(m, 42, 96824)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96968)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	L = 0
	bO = *(*float64)(unsafe.Add(a, uint32(l1)))
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bl == 7 {
		goto v
	}
	j = L
w:
	if j == 0 {
		k = L
		goto x
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aF
x:
	if k == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[12])))
	if int32(uint32(t)>>16) != k {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	N = c + aG
	O = t & 65535
	P = O << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bm
	bP = *(*float64)(unsafe.Add(a, uint32(N+P+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bP
y:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	bp = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bp
	if base.I32_wrap_i64(ad) == 0 {
		goto t
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	bq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = br
	af = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	Fn9303(m, b+480, b+320, b+304, 1558171334)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if base.I32_wrap_i64(ag) != 4 {
		goto z
	}
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	bs = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bt
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	Fn9070(m, b+464, 1, b+272, b+256)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
A:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bz
	Fn9166(m, b+448, b+240, 125312, b+224, 3246216, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	R = 0
	bR = *(*float64)(unsafe.Add(a, uint32(l1)))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bA == 7 {
		goto B
	}
	l = R
C:
	if l == 0 {
		n = R
		goto D
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aM
D:
	if n == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[13])))
	if int32(uint32(u)>>16) != n {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	S = c + aN
	T = u & 65535
	U = T << 3
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bB
	bS = *(*float64)(unsafe.Add(a, uint32(S+U+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bS
j:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bF
	Fn9881(m, b+448, b+192, b+176)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
k:
	if base.I32_wrap_i64(p) != 1 {
		goto b
	}
	if B != 48 {
		goto b
	}
	goto g
f:
	C = 0
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a0 == 7 {
		goto E
	}
	f = C
F:
	if f == 0 {
		g = C
		goto G
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = au
G:
	if g == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[14])))
	if int32(uint32(r)>>16) != g {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	D = c + av
	E = r & 65535
	F = E << 3
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	bK = *(*float64)(unsafe.Add(a, uint32(D+F+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bK
H:
	V = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = V
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a4
	if base.I32_wrap_i64(V) == 0 {
		goto u
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = W
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	X = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	Fn9303(m, b+480, b+144, b+128, 1558171334)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if base.I32_wrap_i64(Y) != 4 {
		goto I
	}
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	Fn9070(m, b+464, 1, b+96, b+80)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
J:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	Fn9166(m, b+448, b+64, 125312, b+48, 3246000, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	H = 0
	bM = *(*float64)(unsafe.Add(a, uint32(l1)))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bf == 7 {
		goto K
	}
	h = H
L:
	if h == 0 {
		i = H
		goto M
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aB
M:
	if i == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[15])))
	if int32(uint32(s)>>16) != i {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	I = c + aC
	J = s & 65535
	K = J << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bg
	bN = *(*float64)(unsafe.Add(a, uint32(I+K+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bN
N:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	Fn9881(m, b+448, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
s:
	B = base.I32_trunc_sat_f64_u(w)
	at = base.B2i32(base.I32_wrap_i64(p) != 1)
	if base.I32_wrap_i64(p) != 1 {
		goto k
	}
	if B != 47 {
		goto k
	}
	goto f
E:
	f = base.I32_trunc_sat_f64_u(bJ)
	goto F
l:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	Fn9162(m, b+448, b+160, 245536, 3245928)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto H
I:
	if Y == 1 {
		G = b + 480
		goto O
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	Fn9067(m, b+448, b+112)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = b + 448
O:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	bL = *(*float64)(unsafe.Add(a, uint32(G)))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_add(bL, float64(-1))
	goto J
K:
	h = base.I32_trunc_sat_f64_u(bM)
	goto L
m:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	Fn9162(m, b+448, b+32, 265728, 3246072)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto N
v:
	j = base.I32_trunc_sat_f64_u(bO)
	goto w
h:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	Fn9162(m, b+448, b+336, 245536, 3246144)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto y
z:
	if ag == 1 {
		Q = b + 480
		goto P
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	Fn9067(m, b+448, b+288)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Q = b + 448
P:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	bQ = *(*float64)(unsafe.Add(a, uint32(Q)))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_add(bQ, float64(-1))
	goto A
B:
	l = base.I32_trunc_sat_f64_u(bR)
	goto C
i:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	Fn9162(m, b+448, b+208, 265744, 3246288)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn2065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ag, b, ah, ai, A, q, c, aj, B, ak, al, e, am, an, ao, ap int32
	var aq, ar, as, at int32
	var j, C, k, D, E, r, au, av, aw, ax, ay, az, F, aA, aB, aC int64
	var G, aD, l, H, I, aE, s, aF, n, J, K, L, aG, t, N, O int64
	var P, aH, u, Q, R, S, aI, v, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, w, aS, o, T, U, V, aT, x, W, X, Y, aU, y, Z, aa int64
	var ab, aV, z, aW, aX, aY, aZ, a0, a1, a2, a3, a4, ac, ad, p, ae int64
	var af, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var f, bh, bi, bj, bk, d, bl, g, bm, h, i, bn float64
	ag = m.G0
	b = ag - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ah-(b+592)) < 131073 {
		goto h
	}
	Fn8678(m, b+592)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(C) != 0 {
		k = C
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	k = 7
o:
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(D) != 0 {
		r = D
		goto p
	}
	E = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	r = E
p:
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ax
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = 4
	Fn9120(m, b+544, A)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+544))
	c = q + base.I32_trunc_sat_f64_u(bh)
	bi = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bi
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = f
	aj = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682320844418973696
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(k)
	ay = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ay)
	bj = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bj
	az = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(az)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	if B != 0 {
		goto q
	}
	ak = Fn10115(m, 194424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(ak)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	aA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	Fn9394(m, b+496, b+304, 2180400, b+288)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
r:
	e = q + l1
	bk = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bk
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	aD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	l = *(*int64)(unsafe.Add(a, uint32(b)+552))
	d = *(*float64)(unsafe.Add(a, uint32(b)+544))
	Fn10157(m, b+560, b+272, 110368, 2826816)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = I
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aE
	bl = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	Fn10157(m, b+496, b+256, 177168, 2826888)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	aF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	g = *(*float64)(unsafe.Add(a, uint32(b)+560))
	J = s + -1
	if 3 < uint64(J) {
		goto b
	}
	switch base.I32_wrap_i64(J) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto s
	}
	K = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(K) {
		goto t
	}
	L = K
u:
	t = L
i:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	N = l + -1
	if 3 < uint64(N) {
		goto c
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto v
	}
	O = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(O) {
		goto w
	}
	P = O
x:
	u = P
j:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674177520
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	Q = k + -1
	if 3 < uint64(Q) {
		goto d
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto y
	}
	R = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(R) {
		goto z
	}
	S = R
A:
	v = S
k:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = v
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	Fn9895(m, b+496, b+240, b+224, b+208, 5, b+424)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aP
	bm = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bm
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	Fn10157(m, b+496, b+192, 6328, 2826960)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aS
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = o
	h = *(*float64)(unsafe.Add(a, uint32(b)+560))
	T = w + -1
	if 3 < uint64(T) {
		goto e
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto B
	}
	U = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(U) {
		goto C
	}
	V = U
D:
	x = V
l:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	W = l + -1
	if 3 < uint64(W) {
		goto f
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto E
	}
	X = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(X) {
		goto F
	}
	Y = X
G:
	y = Y
m:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674348360
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	Z = r + -1
	if 3 < uint64(Z) {
		goto g
	}
	switch base.I32_wrap_i64(Z) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto H
	}
	aa = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aa) {
		goto I
	}
	ab = aa
J:
	z = ab
n:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	aW = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	Fn9895(m, b+496, b+176, b+160, b+144, 5, b+352)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a2
	bn = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bn
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	Fn10157(m, b+496, b+128, 368, 2827032)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ad
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	af = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	a9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	Fn9924(m, b+496, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at == 0 {
		goto K
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn10004(m, l0, b+16, b)
	a = m.M
L:
	m.G0 = b + 2640
	return
a:
	return
q:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(B)
	goto r
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
s:
	if base.F64_ge(g, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
M:
	aG = Fn9997(m, g)
	a = m.M
	t = aG
	goto i
t:
	L = 9221120237041090560
	goto u
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
v:
	if base.F64_ge(d, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
N:
	aH = Fn9997(m, d)
	a = m.M
	u = aH
	goto j
w:
	P = 9221120237041090560
	goto x
d:
	v = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
y:
	if base.F64_ge(f, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
O:
	aI = Fn9997(m, f)
	a = m.M
	v = aI
	goto k
z:
	S = 9221120237041090560
	goto A
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
B:
	if base.F64_ge(h, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
P:
	aT = Fn9997(m, h)
	a = m.M
	x = aT
	goto l
C:
	V = 9221120237041090560
	goto D
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto m
E:
	if base.F64_ge(d, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto f
	}
Q:
	aU = Fn9997(m, d)
	a = m.M
	y = aU
	goto m
F:
	Y = 9221120237041090560
	goto G
g:
	z = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
H:
	if base.F64_ge(i, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
R:
	aV = Fn9997(m, i)
	a = m.M
	z = aV
	goto n
I:
	ab = 9221120237041090560
	goto J
K:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto L
}
func Fn2345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, b, R, S, e, o, f, T, U, p, V, W, X, Y, Z, q int32
	var h, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, r, s, g, i int32
	var al, d, t, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, u, aA, aB, aC, aD, aE int32
	var c, v, w, j, aF, aG, aH, x, aI, aJ, y, z, aK, aL, aM, aN int64
	var A, B, C, aO, k, aP, aQ, aR, aS, aT, D, aU, aV, aW, aX, aY int64
	var aZ, a0, E, a1, a2, a3, a4, a5, F, a6, a7, a8, a9, ba, bb, bc int64
	var bd, G, H, be, bf, bg, bh, l, bi, n, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, I, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH int64
	var bI, bJ, J, K, L, bK, bL, N, bM, bN, bO, bP, O, P, bQ, bR float64
	Q = m.G0
	b = Q - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(R-(b+880)) < 131073 {
		goto c
	}
	Fn8678(m, b+880)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	c = 0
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	o = Fn10114(m, l1, 1)
	a = m.M
	f = e + o
	bI = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = bI
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto l
	}
	Fn10056(m, o)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(e+T)))
	p = e + U
	w = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[17]))))
	bJ = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = j
	aF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aH
	Fn9870(m, b+736, b+584, b+568, b+552)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(x+-1) {
		goto m
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+736))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto d
	}
e:
	A = 37
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = A
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	L = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = L
	h = e + q
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = A
	bK = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = B
	C = int64(*(*uint8)(unsafe.Add(a, uint32(h)+48)))
	bL = *(*float64)(unsafe.Add(a, uint32(h)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bL
	aO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = C
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = C
	aR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	Fn9933(m, b+800, b+488, b+472, b+456, b+440, b+424)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if ab != 33 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, _consts[19]))
	if ac != 0 {
		N = float64(87832)
		goto o
	}
	ad = Fn9365(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	N = base.F64_convert_i32_u(ad)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = N
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	aU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = D
	aW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	Fn9164(m, b+672, b+392, b+376)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
p:
	bM = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(bM, float64(0)) != 0 {
		goto q
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	Fn10157(m, b+864, b+264, 135208, 5562600)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if aj != 2 {
		goto f
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(bN) != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(e+ak)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(r)
	s = e + r
	E = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[20]))))
	bO = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	g = b + 640
	i = b + 136
	al = m.G0
	d = al - 48
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if t == 6 {
		goto r
	}
	if t != 33 {
		goto s
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a3
	Fn8721(m, d+32, d+16)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = a5
	Fn8779(m, g, d)
	a = m.M
g:
	m.G0 = d + 48
	F = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(F+-1) {
		goto t
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+640))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243456)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	Fn10017(m, 42, 97192)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2928
	return
d:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto u
	}
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = y
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = z
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y
	Fn9166(m, b+816, b+520, 268408, b+504, 5562528, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto b
m:
	if x == 0 {
		goto e
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aJ
	W = Fn10003(m, b+536)
	a = m.M
	if W == 0 {
		goto e
	}
	goto d
u:
	Fn10017(m, 42, 96824)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aY
	ag = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn9034(m, b+672, b+408, 32, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto p
q:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	u = e + az
	bR = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bR
	I = int64(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	bx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bx
	Fn10157(m, b+832, b+360, 721928, 5562888)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bz
	Fn10157(m, b+784, b+344, 244040, 5562960)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bH
	Fn9876(m, l0, b+328, b+312, b+296, b+280)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
f:
	l = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = l
	bi = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bi
	if l == 0 {
		goto j
	}
	if l != 7 {
		goto v
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(bQ) == 0 {
		goto j
	}
v:
	au = *(*int32)(unsafe.Add(a, _consts[23]))
	av = Fn10113(m, au+6163, o)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(av)
	if base.I32_wrap_i64(l) != 32 {
		goto w
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n
	bj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	Fn8768(m, b+832, b+184, b+168, b+152)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
k:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = *(*float64)(unsafe.Add(a, uint32(i)))
	an = *(*int32)(unsafe.Add(a, uint32(am+base.I32_trunc_sat_f64_u(bP))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[7]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(ao)>>4) & 1)
	goto g
s:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto g
h:
	Fn9120(m, b+784, 2)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	Fn10157(m, b+768, b+104, 376, 5562672)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	Fn9306(m, b+672, b+88, b+72)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = -2251799813685248
	G = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	be = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	Fn9895(m, b+624, b+56, b+40, b+24, 0, b+616)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	Fn10015(m, b+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if F == 0 {
		goto i
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	ap = Fn10003(m, b+120)
	a = m.M
	if ap == 0 {
		goto i
	}
	goto h
w:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bo
	Fn10157(m, b+752, b+248, 54560, 6300240)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bu
	Fn9870(m, b+832, b+232, b+216, b+200)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn2409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ad, b, ae, af, ag, z, p, c, ah, ai, A, aj, ak, e, al, am int32
	var an, ao, ap, aq, ar, as int32
	var j, at, au, av, aw, q, ax, ay, B, az, aA, aB, C, aC, k, D int64
	var E, aD, r, aE, l, F, G, H, aF, s, I, J, K, aG, t, L int64
	var N, O, aH, u, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, v, aR, n int64
	var P, Q, R, aS, w, S, T, U, aT, x, V, W, X, Y, aU, y int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, Z, aa, o, ab, ac, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var f, bg, bh, bi, bj, d, bk, g, bl, h, i, bm float64
	ad = m.G0
	b = ad - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ae-(b+592)) < 131073 {
		goto h
	}
	Fn8678(m, b+592)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	ag = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ag != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
o:
	at = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aw
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	z = 5
	Fn9120(m, b+544, z)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+544))
	c = p + base.I32_trunc_sat_f64_u(bg)
	bh = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bh
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = f
	ah = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681460476570238976
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(q)
	ax = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ax)
	bi = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bi
	ay = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ay)
	ai = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ai)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	if A != 0 {
		goto p
	}
	aj = Fn10115(m, 178792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aj)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	az = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	Fn9394(m, b+496, b+304, 2164776, b+288)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
q:
	e = p + l1
	bj = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bj
	C = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	aC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	k = *(*int64)(unsafe.Add(a, uint32(b)+552))
	d = *(*float64)(unsafe.Add(a, uint32(b)+544))
	Fn10157(m, b+560, b+272, 97848, 2763384)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aD
	bk = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	Fn10157(m, b+496, b+256, 135176, 2763456)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aE
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	g = *(*float64)(unsafe.Add(a, uint32(b)+560))
	F = r + -1
	if 3 < uint64(F) {
		goto b
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	G = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(G) {
		goto s
	}
	H = G
t:
	s = H
i:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	I = k + -1
	if 3 < uint64(I) {
		goto c
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	J = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(J) {
		goto v
	}
	K = J
w:
	t = K
j:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674219512
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	L = q + -1
	if 3 < uint64(L) {
		goto d
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	N = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(N) {
		goto y
	}
	O = N
z:
	u = O
k:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	Fn9895(m, b+496, b+240, b+224, b+208, 5, b+424)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aO
	bl = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bl
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	Fn10157(m, b+496, b+192, 127048, 2763528)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aR
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+560))
	P = v + -1
	if 3 < uint64(P) {
		goto e
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	Q = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(Q) {
		goto B
	}
	R = Q
C:
	w = R
l:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	S = k + -1
	if 3 < uint64(S) {
		goto f
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	T = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(T) {
		goto E
	}
	U = T
F:
	x = U
m:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	W = V + -1
	if 3 < uint64(W) {
		goto g
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto G
	}
	X = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(X) {
		goto H
	}
	Y = X
I:
	y = Y
n:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	aV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	Fn9895(m, b+496, b+176, b+160, b+144, 5, b+352)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a1
	bm = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bm
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	Fn10157(m, b+496, b+128, 135208, 2763600)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aa
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	ac = 4683885724343205888
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	a8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	Fn9924(m, b+496, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto J
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	Fn10004(m, l0, b+16, b)
	a = m.M
K:
	m.G0 = b + 2640
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto q
b:
	s = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
r:
	if base.F64_ge(g, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	aF = Fn9997(m, g)
	a = m.M
	s = aF
	goto i
s:
	H = 9221120237041090560
	goto t
c:
	t = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
u:
	if base.F64_ge(d, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	aG = Fn9997(m, d)
	a = m.M
	t = aG
	goto j
v:
	K = 9221120237041090560
	goto w
d:
	u = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
x:
	if base.F64_ge(f, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	aH = Fn9997(m, f)
	a = m.M
	u = aH
	goto k
y:
	O = 9221120237041090560
	goto z
e:
	w = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
A:
	if base.F64_ge(h, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	aS = Fn9997(m, h)
	a = m.M
	w = aS
	goto l
B:
	R = 9221120237041090560
	goto C
f:
	x = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto m
D:
	if base.F64_ge(d, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	aT = Fn9997(m, d)
	a = m.M
	x = aT
	goto m
E:
	U = 9221120237041090560
	goto F
g:
	y = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
G:
	if base.F64_ge(i, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
Q:
	aU = Fn9997(m, i)
	a = m.M
	y = aU
	goto n
H:
	Y = 9221120237041090560
	goto I
J:
	be = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto K
}
func Fn2704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, U, V, d, W, p, c, q, e, X, h, Y, Z, aa, ab int32
	var ac, f, r, ad, ae, af, ag, ah, ai, aj, ak, g, al, s, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var t, aA, aB, u, aC, aD, v, aE, aF, w, aG, aH, aI, x, y, i int64
	var z, A, B, j, C, D, E, k, F, G, H, l, I, J, K, n int64
	var L, N, o, O, P, aJ, aK, aL, aM, aN, aO, Q int64
	var aP, aQ, R, aR, aS, aT, aU, aV, S float64
	T = m.G0
	b = T - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(U-(b+560)) < 131073 {
		goto b
	}
	Fn8678(m, b+560)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
	d = Fn10114(m, 0, 23)
	a = m.M
	Fn9120(m, b+544, 2)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	Fn10157(m, b+512, b+288, 96544, 2262624)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+512))
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + p
	u = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aP
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	q = 0
	e = *(*int32)(unsafe.Add(a, _consts[23]))
	X = Fn10113(m, e+3153, d)
	a = m.M
	h = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(X)
	Fn10056(m, d)
	a = m.M
	Y = Fn10113(m, e+3154, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(Y)
	Fn10056(m, d)
	a = m.M
	Z = Fn10113(m, e+3156, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = base.F64_convert_i32_u(Z)
	Fn10056(m, d)
	a = m.M
	aa = Fn10113(m, e+3157, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = base.F64_convert_i32_u(aa)
	Fn10056(m, d)
	a = m.M
	ab = Fn10113(m, e+3158, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+280)) = base.F64_convert_i32_u(ab)
	Fn10056(m, d)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	Fn10157(m, b+512, b+272, 2904, 2262696)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	v = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aQ
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	f = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4680783727163342848
	Fn10056(m, d)
	a = m.M
	r = 0
	ad = Fn10113(m, e+3159, r)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = base.F64_convert_i32_u(ad)
	Fn10056(m, d)
	a = m.M
	ae = Fn10113(m, e+3160, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = base.F64_convert_i32_u(ae)
	Fn10056(m, d)
	a = m.M
	af = Fn10113(m, e+3161, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = base.F64_convert_i32_u(af)
	Fn10056(m, d)
	a = m.M
	ag = Fn10113(m, e+3162, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = base.F64_convert_i32_u(ag)
	Fn10056(m, d)
	a = m.M
	ah = Fn10113(m, e+3163, r)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = base.F64_convert_i32_u(ah)
	Fn10056(m, d)
	a = m.M
	ai = Fn10113(m, e+3164, r)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(ai)
	Fn10056(m, d)
	a = m.M
	aj = Fn10113(m, e+3165, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(aj)
	Fn10056(m, d)
	a = m.M
	ak = Fn10113(m, e+3166, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = base.F64_convert_i32_u(ak)
	Fn10056(m, d)
	a = m.M
	Fn9120(m, b+512, f)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aF
	R = *(*float64)(unsafe.Add(a, uint32(b)+544))
	g = p + base.I32_trunc_sat_f64_u(R)
	al = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(g)+18)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4691409544973123584
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4691318835263832064
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4691409682412077056
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4691409819851030528
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = 4691409957289984000
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = 4686004208372023296
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(f)
	s = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[25])))
	if s != 0 {
		goto e
	}
	am = Fn10115(m, 446256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(am)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	Fn9394(m, b+512, b+256, 2262768, b+240)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	x = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(c)+344)) = R
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	y = 4691411331679518720
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	Fn9329(m, b+512, b+224, b+208)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+512))
	A = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+328)) = aR
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	B = 4691411743996379136
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = B
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	Fn9329(m, b+512, b+192, b+176)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+512))
	D = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+312)) = aS
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	E = 4691412018874286080
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = E
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	Fn9329(m, b+512, b+160, b+144)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+512))
	G = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = aT
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	H = 4691413118385913856
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = H
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	I = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	Fn9329(m, b+512, b+128, b+112)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+512))
	J = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = aU
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	K = 4691414355336495104
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	L = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	Fn9329(m, b+512, b+96, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+512))
	N = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(c)+264)) = aV
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	at = *(*int32)(unsafe.Add(a, _consts[23]))
	au = Fn10113(m, at+3167, d)
	a = m.M
	av = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(av)
	S = base.F64_convert_i32_u(au)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = S
	Fn10056(m, d)
	a = m.M
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	O = 4689117063229210624
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = O
	P = 4691427137159168000
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	Fn9183(m, b+512, b+64, b+48, b+32, -109034991)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax != 0 {
		goto m
	}
	Fn10017(m, 42, 96824)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(s)
	goto f
m:
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	Fn9166(m, b+512, b+16, 96504, b, 3905520, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 2608
	return
}
func Fn3528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ad, b, ae, af, y, p, c, ag, z, ah, ai, e, aj, ak, al, am int32
	var an, ao, ap, aq int32
	var j, ar, as, at, au, av, aw, ax, A, ay, az, aA, aB, aC, B, aD int64
	var C, D, aE, E, F, k, G, H, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, q, aO, l, I, J, K, aP, r, n, L, N, O, aQ, s, P int64
	var Q, R, S, aR, t, aS, aT, aU, aV, aW, aX, aY, aZ, a0, u, a1 int64
	var o, T, U, V, a2, v, W, X, Y, a3, w, Z, aa, ab, ac, a4 int64
	var x, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, f, d, g, bo, h, i float64
	ad = m.G0
	b = ad - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ae-(b+608)) < 131073 {
		goto h
	}
	Fn8678(m, b+608)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	ar = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bh = *(*float64)(unsafe.Add(a, uint32(l4)))
	y = 4
	Fn9120(m, b+544, y)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+544))
	c = p + base.I32_trunc_sat_f64_u(bi)
	bj = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bj
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bh
	ag = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ag)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681479168267911168
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(av)
	aw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aw)
	bk = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bk
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ax)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26])))
	if z != 0 {
		goto o
	}
	ah = Fn10115(m, 185808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(ah)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	ay = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	Fn9394(m, b+496, b+304, 2172192, b+288)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
p:
	e = p + l1
	bl = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bl
	aB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	B = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	aD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	Fn10157(m, b+560, b+272, 98120, 2793696)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = D
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aE
	bm = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	Fn10157(m, b+496, b+256, 131160, 2793768)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = F
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	H = 4683746636122292224
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	aF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	Fn9924(m, b+496, b+240, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aL
	bn = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bn
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	Fn10157(m, b+496, b+144, 127160, 2793840)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aO
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	f = *(*float64)(unsafe.Add(a, uint32(b)+560))
	I = q + -1
	if 3 < uint64(I) {
		goto b
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	J = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(J) {
		goto r
	}
	K = J
s:
	r = K
i:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	d = *(*float64)(unsafe.Add(a, uint32(b)+592))
	n = *(*int64)(unsafe.Add(a, uint32(b)+600))
	L = n + -1
	if 3 < uint64(L) {
		goto c
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	N = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(N) {
		goto u
	}
	O = N
v:
	s = O
j:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = -536561674227528
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Q = P + -1
	if 3 < uint64(Q) {
		goto d
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	R = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(R) {
		goto x
	}
	S = R
y:
	t = S
k:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = t
	aS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	Fn9895(m, b+496, b+128, b+112, b+96, 5, b+392)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aY
	bo = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bo
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	Fn10157(m, b+496, b+80, 131176, 2793912)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a1
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	h = *(*float64)(unsafe.Add(a, uint32(b)+560))
	T = u + -1
	if 3 < uint64(T) {
		goto e
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	U = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(U) {
		goto A
	}
	V = U
B:
	v = V
l:
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	W = n + -1
	if 3 < uint64(W) {
		goto f
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	X = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(X) {
		goto D
	}
	Y = X
E:
	w = Y
m:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = -536561674223512
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	i = *(*float64)(unsafe.Add(a, uint32(l6)))
	Z = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aa = Z + -1
	if 3 < uint64(aa) {
		goto g
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	ab = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ab) {
		goto G
	}
	ac = ab
H:
	x = ac
n:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	Fn9895(m, b+496, b+64, b+48, b+32, 5, b+320)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq == 0 {
		goto I
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2656
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
	goto p
b:
	r = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto i
q:
	if base.F64_ge(f, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	aP = Fn9997(m, f)
	a = m.M
	r = aP
	goto i
r:
	K = 9221120237041090560
	goto s
c:
	s = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
t:
	if base.F64_ge(d, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aQ = Fn9997(m, d)
	a = m.M
	s = aQ
	goto j
u:
	O = 9221120237041090560
	goto v
d:
	t = P<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
w:
	if base.F64_ge(g, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	aR = Fn9997(m, g)
	a = m.M
	t = aR
	goto k
x:
	S = 9221120237041090560
	goto y
e:
	v = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	a2 = Fn9997(m, h)
	a = m.M
	v = a2
	goto l
A:
	V = 9221120237041090560
	goto B
f:
	w = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto m
C:
	if base.F64_ge(d, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	a3 = Fn9997(m, d)
	a = m.M
	w = a3
	goto m
D:
	Y = 9221120237041090560
	goto E
g:
	x = Z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	a4 = Fn9997(m, i)
	a = m.M
	x = a4
	goto n
G:
	ac = 9221120237041090560
	goto H
I:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto J
}
func Fn4443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var U, b, V, W, d, f, e, X, k, Y, l, n, Z, o, p, aa int32
	var ab, g, ac, q, ad, ae, af, r, s, ag, t, u, ah, ai, h, aj int32
	var v, ak, al, am, an, w, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var c, x, ay, az, aA, aB, aC, aD, aE, aF, aG, y, aH, aI, aJ, z int64
	var aK, aL, aM, aN, aO, aP, A, aQ, aR, aS, B, C, aT, aU, aV, aW int64
	var D, aX, aY, aZ, a0, a1, E, a2, a3, a4, F, G, a5, a6, a7, H int64
	var a8, a9, ba, I, J, bb, bc, bd, be, K, i, bf, bg, bh, L, bi int64
	var bj, N, O, P, Q, R, S, bk, bl, bm, bn, j, bo, bp, bq, br int64
	var bs, bt, T int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG float64
	U = m.G0
	b = U - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(V-(b+832)) < 131073 {
		goto b
	}
	Fn8678(m, b+832)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l1, 2)
	a = m.M
	e = d + f
	bu = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bu
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	k = d + X
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ay
	bv = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bv
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aA
	Fn9120(m, b+768, 2)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aD
	Fn9873(m, b+752, b+544, b+528, b+512)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = d + l
	y = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	bw = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(l)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = y
	aH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aJ
	Fn9878(m, b+784, b+496, b+480)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	p = d + o
	bx = *(*float64)(unsafe.Add(a, uint32(p)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bx
	z = int64(*(*uint8)(unsafe.Add(a, uint32(p)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	aK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aM
	Fn9878(m, b+736, b+464, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aO
	Fn10157(m, b+672, b+432, 581520, 4499016)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	Fn9120(m, b+720, 2)
	a = m.M
	bz = *(*float64)(unsafe.Add(a, uint32(b)+720))
	g = d + base.I32_trunc_sat_f64_u(bz)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aP)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = by
	ac = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ac)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if q != 0 {
		goto d
	}
	ad = Fn10115(m, 583048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(ad)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	Fn9394(m, b+672, b+416, 2340168, b+400)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = B
	C = 4693242430856626176
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = C
	aT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	aV = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aW
	Fn9304(m, b+672, b+384, b+368, b+352)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = d + r
	D = int64(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	bA = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(r)
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	aX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	Fn9878(m, b+672, b+336, b+320)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a1
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(t)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	u = d + t
	bB = *(*float64)(unsafe.Add(a, uint32(u)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bB
	E = int64(*(*uint8)(unsafe.Add(a, uint32(u)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	Fn9878(m, b+672, b+304, b+288)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	Fn10157(m, b+672, b+272, 263216, 4499088)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+672))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	Fn9120(m, b+672, 2)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a7
	bD = *(*float64)(unsafe.Add(a, uint32(b)+720))
	h = d + base.I32_trunc_sat_f64_u(bD)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = bC
	aj = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aj)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if v != 0 {
		goto f
	}
	ak = Fn10115(m, 583072)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(ak)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	Fn9394(m, b+672, b+256, 2340240, b+240)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
g:
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = I
	J = 4688265628912451584
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = J
	bb = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	bd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = be
	Fn9304(m, b+672, b+224, b+208, b+192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	w = d + an
	K = int64(*(*uint8)(unsafe.Add(a, uint32(w)+48)))
	bE = *(*float64)(unsafe.Add(a, uint32(w)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bE
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	bf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bh
	Fn9870(m, b+704, b+176, b+160, b+144)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bF
	L = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(L)
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto h
	}
	Fn10056(m, f)
	a = m.M
h:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	Fn9551(m, b+688, b+128)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[23]))
	as = Fn10113(m, ar+5040, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(as)
	bG = *(*float64)(unsafe.Add(a, uint32(b)+688))
	at = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bG))+12))
	if at == aq {
		goto i
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = O
	P = 4684979738412843008
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn9303(m, b+672, b+112, b+96, 1046541801)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	bk = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	Fn9870(m, b+800, b+80, b+64, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
j:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto k
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
l:
	m.G0 = b + 2880
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(q)
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(v)
	goto g
i:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j
	bo = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn9190(m, b+800, b+32, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto j
k:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto l
}
func Fn4594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ag, b, ah, ai, aj, w, ak, al, x, am, d, y, f, an, g, o int32
	var ao, z, A, B, ap, aq, C, h, ar, i, p, as, D, E, F, at int32
	var au, c, G, j, av, k, q, aw, H, I, J, ax, ay, K, l, az int32
	var n, r, aA, L, N, O, aB, aC, P, aD, aE, aF, aG, aH, aI, aJ int32
	var e, aK, aL, Q, aM, aN, aO, aP, aQ, aR, aS, aT, s, t, R, S int64
	var aU, aV, aW, aX, aY, aZ, T, U, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var u, v, V, W, a8, a9, ba, bb, bc, bd, X, Y, be, bf, Z, bg int64
	var bh, aa, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int64
	var ab int64
	var ac, ad, bM, bN, bO, bP, bQ, bR, bS, bT, bU, ae, af float64
	ag = m.G0
	b = ag - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ah-(b+656)) < 131073 {
		goto c
	}
	Fn8678(m, b+656)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aL
	Fn10157(m, b+640, b+480, 146256, 3850584)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(Q+-1) {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+640))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		d = w
		goto d
	}
	c = w
b:
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a3
	G = 0
	bQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a4 == 7 {
		goto m
	}
	j = G
n:
	if j == 0 {
		k = G
		goto o
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = av
o:
	if k == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[29])))
	if int32(uint32(q)>>16) != k {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	H = c + aw
	I = q & 65535
	J = I << 3
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a5
	bR = *(*float64)(unsafe.Add(a, uint32(H+J+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bR
p:
	u = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	V = 4683245533697933312
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	Fn9870(m, b+544, b+320, b+304, b+288)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	K = 0
	bS = *(*float64)(unsafe.Add(a, uint32(l3)))
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ba == 7 {
		goto q
	}
	l = K
r:
	if l == 0 {
		n = K
		goto s
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = az
s:
	if n == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[30])))
	if int32(uint32(r)>>16) != n {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	L = c + aA
	N = r & 65535
	O = N << 3
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bb
	bT = *(*float64)(unsafe.Add(a, uint32(L+O+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bT
t:
	X = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	Fn9881(m, b+544, b+256, b+240)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(l1)
	P = c + l1
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(P)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Z
	bU = *(*float64)(unsafe.Add(a, uint32(P)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bU
	if Z != 6 {
		goto u
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bh
	Fn8778(m, b+496, b+144)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(aa+-1) {
		goto v
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+496))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto g
	}
h:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bJ
	Fn9870(m, b+592, b+32, b+16, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aJ == 0 {
		goto w
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
x:
	m.G0 = b + 2704
	return
a:
	return
d:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aP
	y = 0
	bM = *(*float64)(unsafe.Add(a, uint32(l3)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aQ == 7 {
		goto y
	}
	f = y
z:
	if f == 0 {
		g = y
		goto A
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = an
A:
	if g == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[31])))
	if int32(uint32(o)>>16) != g {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	z = d + ao
	A = o & 65535
	B = A << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aR
	bN = *(*float64)(unsafe.Add(a, uint32(z+B+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bN
B:
	s = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	R = 4684265330732695552
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = R
	Fn9870(m, b+544, b+432, b+416, b+400)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	C = 0
	bO = *(*float64)(unsafe.Add(a, uint32(l3)))
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aW == 7 {
		goto C
	}
	h = C
D:
	if h == 0 {
		i = C
		goto E
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = ar
E:
	if i == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[32])))
	if int32(uint32(p)>>16) != i {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	D = d + as
	E = p & 65535
	F = E << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aX
	bP = *(*float64)(unsafe.Add(a, uint32(D+F+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bP
F:
	T = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a1
	Fn9881(m, b+544, b+368, b+352)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	c = d
	goto b
l:
	if Q == 0 {
		ak = *(*int32)(unsafe.Add(a, _consts[0]))
		c = ak
		goto b
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aN
	al = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	am = Fn10003(m, b+464)
	a = m.M
	if am == al {
		c = x
		goto b
	}
	d = x
	goto d
y:
	f = base.I32_trunc_sat_f64_u(bM)
	goto z
j:
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aT
	Fn9162(m, b+544, b+448, 444072, 3850656)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto B
C:
	h = base.I32_trunc_sat_f64_u(bO)
	goto D
k:
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aZ
	Fn9162(m, b+544, b+384, 444040, 3850728)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto F
m:
	j = base.I32_trunc_sat_f64_u(bQ)
	goto n
e:
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a7
	Fn9162(m, b+544, b+336, 444072, 3850800)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto p
q:
	l = base.I32_trunc_sat_f64_u(bS)
	goto r
f:
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bd
	Fn9162(m, b+544, b+272, 444040, 3850872)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto t
u:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bv
	Fn10157(m, b+560, b+224, 96720, 6220680)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bD
	Fn9876(m, b+608, b+208, b+192, b+176, b+160)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto i
g:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	Fn10157(m, b+576, b+112, 96720, 3851592)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	Fn9876(m, b+592, b+96, b+80, b+64, b+48)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto i
v:
	if aa == 0 {
		goto h
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	aD = Fn10003(m, b+128)
	a = m.M
	if aD == 0 {
		goto h
	}
	goto g
w:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto x
}
func Fn4710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, b, ah, ai, aj, c, r, n, ak, al, am, s, an, t, g, ao int32
	var h, o, ap, u, v, w, aq, ar, as, x, y, at, z, i, au, j int32
	var p, av, A, B, C, aw, ax, ay, az, aA, aB, aC, aD, D, k, aE int32
	var l, q, aF, E, F, G, aG, aH, aI int32
	var d, H, e, I, J, aJ, K, aK, aL, aM, aN, aO, aP, aQ, L, N int64
	var aR, aS, aT, aU, O, aV, aW, P, Q, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, R, S, a7, a8, T, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, U, V, W, X, f, Y, Z, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, aa, ab, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, ac, ad, bD, bE, bF, ae, af, bG, bH float64
	ag = m.G0
	b = ag - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ah-(b+672)) < 131073 {
		goto d
	}
	Fn8678(m, b+672)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	aj = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = *(*float64)(unsafe.Add(a, uint32(l3)))
	r = base.I32_trunc_sat_f64_u(bA)
	n = c + r
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if ak == aj {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if al != 0 {
		goto m
	}
l:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = H
c:
	J = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aJ
	if base.I32_wrap_i64(J) != 0 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(r)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	aK = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aK
	Fn9424(m, b+624, b+384, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
n:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aM
	t = 0
	bB = *(*float64)(unsafe.Add(a, uint32(l1)))
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN == 7 {
		goto o
	}
	g = t
p:
	if g == 0 {
		h = t
		goto q
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ao
q:
	if h == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[33])))
	if int32(uint32(o)>>16) != h {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	u = c + ap
	v = o & 65535
	w = v << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	bC = *(*float64)(unsafe.Add(a, uint32(u+w+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bC
r:
	L = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aR
	Fn9901(m, b+560, b+352, b+336, b+320)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(O+-1) {
		goto s
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto f
	}
b:
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	m.G0 = b + 2720
	return
a:
	return
m:
	am = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = *(*int64)(unsafe.Add(a, uint32(c+am)))
	if e == 0 {
		I = 0
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
		*(*int64)(unsafe.Add(a, uint32(b)+560)) = I
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		s = b + 560
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
o:
	g = base.I32_trunc_sat_f64_u(bB)
	goto p
e:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aQ
	Fn9162(m, b+560, b+368, 440760, 5776296)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto r
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+664))
	y = base.B2i32(2 < uint32(x&-5)) & base.B2i32(x&-129 != 67)
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(y)
	if y == 0 {
		goto b
	}
	P = 4682414852663148544
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	aX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	Fn8774(m, b+560, b+288, b+272)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_eq(bD, float64(0)) != 0 {
		goto b
	}
	z = 0
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aZ == 7 {
		goto t
	}
	i = z
u:
	if i == 0 {
		j = z
		goto v
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = au
v:
	if j == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[34])))
	if int32(uint32(p)>>16) != j {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + av
	B = p & 65535
	C = B << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a0
	bF = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bF
w:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a6
	Fn10157(m, b+560, b+240, 111736, 5776440)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = S
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	Fn9886(m, b+512, b+224, b+208)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(T+-1) {
		goto x
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+512))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto h
	}
i:
	D = 0
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bm == 7 {
		goto y
	}
	k = D
z:
	if k == 0 {
		l = D
		goto A
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aE
A:
	if l == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[35])))
	if int32(uint32(q)>>16) != l {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	E = c + aF
	F = q & 65535
	G = F << 3
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bn
	bH = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bH
k:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	Fn10157(m, b+560, b+48, 111736, 5776656)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ab
	bu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	Fn9901(m, b+560, b+32, b+16, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
s:
	if O == 0 {
		goto b
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	as = Fn10003(m, b+304)
	a = m.M
	if as == 0 {
		goto b
	}
	goto f
t:
	i = base.I32_trunc_sat_f64_u(bE)
	goto u
g:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	Fn9162(m, b+560, b+256, 726568, 5776368)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto w
h:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	Fn10157(m, b+608, b+176, 111736, 5776512)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if bd&4294967167 != 67 {
		goto B
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bf
C:
	U = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4695421937780785152
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4695422006500261888
	Fn10143(m, b+576, 3, b+464)
	a = m.M
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	Y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	Z = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	bi = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	Fn9118(m, b+448, b+144, b+128, b+112, b+96)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	Fn10015(m, b+80)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if T == 0 {
		goto i
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	az = Fn10003(m, b+192)
	a = m.M
	if az == 0 {
		goto i
	}
	goto h
B:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	Fn9072(m, b+560, b+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto C
y:
	k = base.I32_trunc_sat_f64_u(bG)
	goto z
j:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	Fn9162(m, b+560, b+64, 726568, 5776584)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn5218(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, b, Y, Z, aa, c, n, ab, ac, ad, ae, af, t, o, p, u int32
	var d, v, ag, ah, w, ai, q, aj, ak, al, x, am, an, ao, i, ap int32
	var aq, ar, as, j, r, at, y, z, A, au, av, B, aw, k, ax, C int32
	var ay, az, aA, aB int32
	var e, D, aC, aD, aE, E, F, aF, aG, aH, aI, h, G, H, I, aJ int64
	var aK, aL, aM, J, K, aN, aO, aP, aQ, aR, f, aS, aT, aU, aV, g int64
	var L, N, aW, aX, aY, aZ, a0, O, P, a1, Q, a2, l, R, a3, a4 int64
	var s, S, a5, a6, a7, a8, a9, ba, bb, bc, bd, T, be, U, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, V, W, bw, bx, by, bz, bA, bB float64
	X = m.G0
	b = X - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(Y-(b+720)) < 131073 {
		goto h
	}
	Fn8678(m, b+720)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
h:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	aa = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	n = c + l1
	D = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	bs = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	aC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aC
	Fn10157(m, b+688, b+432, 376, 3499224)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aE
	Fn8763(m, b+576, b+416)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = E
	F = 4688376129831043072
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	aF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	Fn9218(m, b+672, b+400, b+384, b+368)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	G = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = G
	H = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	I = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = I
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	Fn9933(m, l0, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = J
	bt = *(*float64)(unsafe.Add(a, uint32(l0)))
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if K == 72 {
		goto l
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	Fn9115(m, b+704, b+272)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	Fn10116(m, b+256)
	a = m.M
l:
	t = base.I32_trunc_sat_f64_u(bt)
	o = c + t
	bu = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aR == 7 {
		goto m
	}
	p = 0
n:
	u = c + p
	d = aa
i:
	if K != 72 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if v <= d {
		goto b
	}
	if uint32(v) <= uint32(d) {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(ag) <= uint32(d) {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+ah+d<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
d:
	P = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a1
	if base.I32_wrap_i64(P) != 0 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(t)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a2
	Fn9424(m, b+656, b+192, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
q:
	i = d + 1
e:
	l = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = l
	R = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = l
	if l == 0 {
		goto j
	}
	if l != 7 {
		goto r
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(bx) == 0 {
		goto j
	}
r:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a4
	Fn10157(m, b+496, b+176, 97528, 3499296)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	S = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	by = *(*float64)(unsafe.Add(a, uint32(b)+656))
	aq = Fn10129(m, b+160, 97960, 17)
	a = m.M
	if aq != 0 {
		goto s
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	ar = Fn10129(m, b+144, 105472, 19)
	a = m.M
	if ar == 0 {
		d = i
		goto i
	}
s:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a8
	if p != 0 {
		goto t
	}
	j = 0
u:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+3499368+j<<2&28)))
	if int32(uint32(r)>>16) != j {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)+12))
	y = c + at
	z = r & 65535
	A = z << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a9
	bz = *(*float64)(unsafe.Add(a, uint32(y+A+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bz
v:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bd
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	B = c + av
	bA = *(*float64)(unsafe.Add(a, uint32(B)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bA
	T = int64(*(*uint8)(unsafe.Add(a, uint32(B)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	be = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	Fn10157(m, b+608, b+112, 303232, 3499440)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn9120(m, b+592, 2)
	a = m.M
	bB = *(*float64)(unsafe.Add(a, uint32(b)+592))
	k = c + base.I32_trunc_sat_f64_u(bB)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = by
	ax = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ax)
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if C != 0 {
		goto w
	}
	ay = Fn10115(m, 306096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(ay)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	bf = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	Fn9394(m, b+496, b+96, 2223744, b+80)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
x:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	Fn9933(m, b+496, b+64, b+48, b+32, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		d = i
		goto i
	}
a:
	return
m:
	p = base.I32_trunc_sat_f64_u(bu)
	goto n
y:
	Fn10017(m, 42, 96968)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = O
	goto d
b:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if aY != 0 {
		goto z
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.I32_trunc_sat_f64_u(bw) == 0 {
		goto A
	}
z:
	Fn10117(m)
	a = m.M
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	Fn9116(m, b+496, b+208)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
A:
	m.G0 = b + 2768
	return
o:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	Fn9207(m, b+496, b+240)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aV
	bv = *(*float64)(unsafe.Add(a, uint32(b)+704))
	q = c + base.I32_trunc_sat_f64_u(bv)
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aj) < 3 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(ak) <= 2 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+al)+16))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
g:
	N = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(N+-1) {
		goto C
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+464))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) != 1 {
		i = d
		goto e
	}
	goto b
p:
	if f&4398046511104 != 0 {
		w = b + 496
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
f:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = L
	goto g
B:
	if g&4398046511104 != 0 {
		x = b + 464
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
C:
	if N == 0 {
		i = d
		goto e
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	am = Fn10003(m, b+224)
	a = m.M
	if am == 0 {
		i = d
		goto e
	}
	goto b
j:
	goto y
t:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	j = as
	goto u
k:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	Fn9162(m, b+496, b+128, 245448, 3499368)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(C)
	goto x
}
func Fn5269(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, b, ak, al, t, d, c, u, f, am, g, l, an, v, w, x int32
	var ao, ap, aq, y, h, ar, i, n, as, z, A, B, at, C, au, D int32
	var E, av, aw, ax, ay, az, aA, aB, aC, F, j, aD, k, o, aE, G int32
	var H, I, aF, J, aG, aH, aI, aJ, aK int32
	var e, K, aL, aM, aN, L, N, aO, aP, aQ, aR, aS, aT, O, aU, aV int64
	var aW, aX, p, P, Q, aY, aZ, a0, a1, R, S, T, a2, a3, a4, U int64
	var V, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, W, bh, q int64
	var bi, bj, X, Y, Z, bk, bl, bm, bn, aa, bo, bp, bq, br, ab, bs int64
	var ac, bt, ad, ae, bu, bv, bw, bx, by, bz int64
	var bA, af, bB, ag, r, bC, bD, bE, bF, bG, s, ah, bH, ai, bI, bJ float64
	var bK float64
	aj = m.G0
	b = aj - 2704
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ak-(b+640)) < 131073 {
		goto c
	}
	Fn8678(m, b+640)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	t = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = base.I64_extend_i32_u(u) & 255
	af = *(*float64)(unsafe.Add(a, uint32(c)+40))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = af
	if K == 7 {
		goto h
	}
	f = t
i:
	if f == 0 {
		g = t
		goto j
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = am
j:
	if g == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[37])))
	if int32(uint32(l)>>16) != g {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	v = d + an
	w = l & 65535
	x = w << 3
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aL
	bB = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = bB
k:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = L
	aO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	Fn9881(m, b+576, b+416, b+400)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if u&255 == 0 {
		goto l
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	Fn9166(m, b+560, b+384, 132536, b+368, 3227136, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = O
	ag = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ag
	y = 0
	if O == 7 {
		goto m
	}
	h = y
n:
	if h == 0 {
		i = y
		goto o
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = ar
o:
	r = base.F64_convert_i32_u(l1)
	if i == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[38])))
	if int32(uint32(n)>>16) != i {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	z = d + as
	A = n & 65535
	B = A << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	C = z + B + n&65528 + 8
	p = aU
p:
	bC = *(*float64)(unsafe.Add(a, uint32(C)))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = p
	P = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	aY = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Q
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	Fn9870(m, b+2688, b+336, b+320, b+304)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	S = 37
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = S
	bD = *(*float64)(unsafe.Add(a, uint32(c)+40))
	bE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(D)
	E = d + D
	T = int64(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	bF = *(*float64)(unsafe.Add(a, uint32(E)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a2
	Fn10157(m, b+544, b+288, 376, 3227280)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a4
	Fn8763(m, b+480, b+272)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = U
	V = 4688573217290321920
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a8
	Fn9218(m, b+528, b+256, b+240, b+224)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	Fn9881(m, b+512, b+208, b+192)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if R == 0 {
		goto q
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bg
	Fn9166(m, b+2688, b+176, 124488, b+160, 3227352, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bG
	W = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	bh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bh
	Fn10157(m, b+2688, b+144, 245624, 3227424)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	q = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = s
	if 1 < uint64(q+-1) {
		goto r
	}
	ah = float64(0)
	if base.F64_gt(s, ah)|base.F64_lt(s, ah) == 1 {
		goto f
	}
b:
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aa
	ai = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ai
	F = 0
	if aa == 7 {
		goto s
	}
	j = F
t:
	if j == 0 {
		k = F
		goto u
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = aD
u:
	if k == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[39])))
	if int32(uint32(o)>>16) != k {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	G = d + aE
	H = o & 65535
	I = H << 3
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	J = G + I + o&65528 + 8
	ab = bo
v:
	bI = *(*float64)(unsafe.Add(a, uint32(J)))
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	bJ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bI
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bK = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	bt = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	Fn10157(m, b+2688, b+64, 245624, 3227640)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ae
	bu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		m.G0 = b + 2704
		return
	}
a:
	return
h:
	f = base.I32_trunc_sat_f64_u(af)
	goto i
d:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aN
	Fn9162(m, b+2688, b+432, 278488, 3227064)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto k
w:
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
l:
	Fn10017(m, 42, 96824)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	h = base.I32_trunc_sat_f64_u(ag)
	goto n
e:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aW
	Fn9162(m, b+2688, b+352, 268080, 3227208)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	C = b + 2688
	p = aX
	goto p
f:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = r
	X = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = X
	bH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bH
	if X == 0 {
		goto w
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Y
	Z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	bk = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	Fn9166(m, b+2688, b+112, 128088, b+96, 3227496, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bn
	goto b
r:
	if q == 0 {
		goto b
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	aB = Fn10003(m, b+128)
	a = m.M
	if aB == 0 {
		goto b
	}
	goto f
s:
	j = base.I32_trunc_sat_f64_u(ai)
	goto t
g:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	Fn9162(m, b+2688, b+80, 245464, 3227568)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	J = b + 2688
	ab = br
	goto v
}
func Fn6185(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, G, H, I, J, K, L, N, O, P, Q, R, u int32
	var j, v, w, d, S, x, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, e, aj, ak, al int32
	var c, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, k, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, y, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, f, l, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, g, h, bn, bo, z, A, bp, bq, n, o, p, q int64
	var br, bs, bt, bu, bv, bw int64
	var B, bx, by, bz, r, s, t, i, bA, C float64
	D = m.G0
	b = D - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(E-(b+736)) < 131073 {
		goto b
	}
	Fn8678(m, b+736)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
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
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = an
	Fn10157(m, l0, b+544, 139696, 5192448)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ap
	H = Fn10129(m, b+528, 598792, 12)
	a = m.M
	if H == 0 {
		goto h
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ar
	Fn10157(m, b+704, b+512, 624552, 5192520)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = at
	Fn10157(m, b+688, b+496, 111656, 5192592)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = av
	Fn10157(m, b+672, b+480, 183536, 5192664)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ax
	Fn10157(m, b+656, b+464, 111736, 5192736)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aB
	Fn9900(m, b+576, b+448, b+432)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if k == 0 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if k != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(B) == 0 {
		goto c
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = B
	e = b + 640
d:
	bn = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bo
j:
	z = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if z == 0 {
		goto e
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+720))
	A = z
	C = bA
k:
	if A != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(C) == 0 {
		goto e
	}
l:
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	Fn10157(m, b+576, b+64, 682296, 5193816)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	Fn10157(m, b+576, b+48, 682376, 5193888)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	br = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	Fn9870(m, b+576, b+32, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
m:
	m.G0 = b + 2784
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto m
h:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	Fn10157(m, b+704, b+320, 139696, 5193096)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aU
	W = Fn10129(m, b+304, 602312, 11)
	a = m.M
	if W == 0 {
		goto n
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	Fn10157(m, b+688, b+288, 624552, 5193168)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aY
	Fn10157(m, b+672, b+272, 3152, 5193240)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a0
	Fn10157(m, b+656, b+256, 183536, 5193312)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	Fn10157(m, b+640, b+240, 111736, 5193384)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	Fn9900(m, b+576, b+224, b+208)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if f == 0 {
		goto o
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if f != 7 {
		l = f
		s = r
		goto f
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		l = f
		s = r
		goto f
	}
o:
	l = 7
	s = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = s
	e = b + 624
	goto d
c:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aD
	Fn10157(m, b+624, b+416, 111656, 5192808)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aF
	Fn10157(m, b+576, b+400, 183536, 5192880)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aI
	Fn10157(m, b+608, b+384, 111656, 5192952)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	Fn10157(m, b+576, b+368, 593160, 5193024)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	u = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Fn10106(m, u, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+v))) = u
	w = 3
	Fn9120(m, b+592, w)
	a = m.M
	bz = *(*float64)(unsafe.Add(a, uint32(b)+592))
	d = j + base.I32_trunc_sat_f64_u(bz)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aG)
	S = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bx
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = by
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(v)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	if x != 0 {
		goto p
	}
	T = Fn10115(m, 682400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(T)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	aM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aO
	Fn9394(m, b+576, b+352, 2439744, b+336)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
q:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aQ
	e = b + 640
	goto d
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(x)
	goto q
n:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	Fn10157(m, b+688, b+192, 139696, 5193456)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	ad = Fn10129(m, b+176, 599088, 12)
	a = m.M
	if ad == 0 {
		goto j
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bc
	Fn10157(m, b+672, b+160, 624552, 5193528)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = be
	Fn10157(m, b+656, b+144, 111656, 5193600)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bg
	Fn10157(m, b+640, b+128, 183536, 5193672)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	Fn10157(m, b+624, b+112, 111736, 5193744)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	Fn9900(m, b+576, b+96, b+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if g == 0 {
		goto r
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if g != 7 {
		h = g
		i = t
		goto g
	}
	if base.I32_trunc_sat_f64_u(t) != 0 {
		h = g
		i = t
		goto g
	}
r:
	h = 7
	i = float64(0)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = i
	A = h
	C = i
	goto k
}
func Fn6991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ak, b, al, am, an, ao, x, d, e, ap, f, r, aq, y, z, A int32
	var ar, B, g, as, h, s, at, C, D, E, au, av, F, i, aw, j int32
	var t, ax, G, H, I, ay, az, J, k, aA, l, u, aB, K, L, N int32
	var aC, aD, O, n, aE, o, v, aF, P, Q, R, aG, aH, aI, aJ, S int32
	var p, aK, q, w, aL, T, U, V, aM, aN, aO, aP int32
	var c, aQ, aR, aS, aT, W, X, aU, aV, aW, aX, Y, Z, aY, aZ, a0 int64
	var a1, aa, ab, a2, a3, a4, a5, ac, ad, a6, a7, a8, a9, ae, af, ag int64
	var ah, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, ai, bq, br, bs, bt, bu, bv, bw, bx, by, bz, aj, bA, bB, bC int64
	var bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR float64
	ak = m.G0
	b = ak - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(al-(b+592)) < 131073 {
		goto b
	}
	Fn8678(m, b+592)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	an = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if an != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
k:
	ao = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ao != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l6))) = 4607182418800017408
l:
	x = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 7 {
		goto m
	}
	e = x
n:
	if e == 0 {
		f = x
		goto o
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = ap
o:
	if f == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[41])))
	if int32(uint32(r)>>16) != f {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	y = d + aq
	z = r & 65535
	A = z << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aR
	bG = *(*float64)(unsafe.Add(a, uint32(y+A+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bG
p:
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = W
	B = 0
	bH = *(*float64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU == 7 {
		goto q
	}
	g = B
r:
	if g == 0 {
		h = B
		goto s
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = as
s:
	if h == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[42])))
	if int32(uint32(s)>>16) != h {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	C = d + at
	D = s & 65535
	E = D << 3
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	bI = *(*float64)(unsafe.Add(a, uint32(C+E+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bI
t:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	Fn10157(m, b+512, b+320, 125312, 3049584)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	F = 0
	bJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aY == 7 {
		goto u
	}
	i = F
v:
	if i == 0 {
		j = F
		goto w
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = aw
w:
	if j == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[43])))
	if int32(uint32(t)>>16) != j {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	G = d + ax
	H = t & 65535
	I = H << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aZ
	bK = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bK
x:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	Fn10157(m, b+480, b+288, 125880, 3049728)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	J = 0
	bL = *(*float64)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a2 == 7 {
		goto y
	}
	k = J
z:
	if k == 0 {
		l = J
		goto A
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = aA
A:
	if l == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[44])))
	if int32(uint32(u)>>16) != l {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	K = d + aB
	L = u & 65535
	N = L << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a3
	bM = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bM
B:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	Fn10157(m, b+448, b+256, 125896, 3049872)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	O = 0
	bN = *(*float64)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 7 {
		goto C
	}
	n = O
D:
	if n == 0 {
		o = O
		goto E
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = aE
E:
	if o == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[45])))
	if int32(uint32(v)>>16) != o {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	P = d + aF
	Q = v & 65535
	R = Q << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a7
	bO = *(*float64)(unsafe.Add(a, uint32(P+R+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bO
F:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = af
	ag = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ah
	ba = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	Fn6990(m, b+576, l1, b+224, b+208, b+192, b+176, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if ai == 0 {
		goto h
	}
	if ai != 7 {
		goto G
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(bP) == 0 {
		goto h
	}
G:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	Fn10157(m, b+416, b+64, 125408, 3050016)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	Fn10157(m, b+400, b+48, 125312, 3050088)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	S = 0
	bQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bw == 7 {
		goto H
	}
	p = S
I:
	if p == 0 {
		q = S
		goto J
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(d+p)+6)))
	q = aK
J:
	if q == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+q<<2&28)+uint32(_consts[46])))
	if int32(uint32(w)>>16) != q {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	T = d + aL
	U = w & 65535
	V = U << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bx
	bR = *(*float64)(unsafe.Add(a, uint32(T+V+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bR
j:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	bA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bA
	if base.I32_wrap_i64(aj) == 0 {
		goto K
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn9166(m, b+544, b+16, 125312, b, 3050232, 1)
	a = m.M
	aN = m.ExcPending
	if aN == 0 {
		m.G0 = b + 2640
		return
	}
a:
	return
m:
	e = base.I32_trunc_sat_f64_u(bF)
	goto n
c:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	Fn9162(m, b+384, b+352, 45304, 3049440)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto p
q:
	g = base.I32_trunc_sat_f64_u(bH)
	goto r
d:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	Fn9162(m, b+384, b+336, 245536, 3049512)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto t
u:
	i = base.I32_trunc_sat_f64_u(bJ)
	goto v
e:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a1
	Fn9162(m, b+384, b+304, 245536, 3049656)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto x
y:
	k = base.I32_trunc_sat_f64_u(bL)
	goto z
f:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	Fn9162(m, b+384, b+272, 245536, 3049800)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto B
C:
	n = base.I32_trunc_sat_f64_u(bN)
	goto D
g:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	Fn9162(m, b+384, b+240, 264120, 3049944)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto F
K:
	Fn10017(m, 42, 96824)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96968)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	p = base.I32_trunc_sat_f64_u(bQ)
	goto I
i:
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	Fn9162(m, b+384, b+32, 245536, 3050160)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn6997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, am, u, c, e, an, f, p, ao, v, w, x, ap int32
	var aq, ar, as, at, au, y, g, av, h, q, aw, z, A, B, ax, ay int32
	var az, aA, aB, C, i, aC, j, r, aD, D, E, F, aE, aF, G, k int32
	var aG, l, s, aH, H, I, J, aI, aJ, K, n, aK, o, t, aL, L int32
	var N, O, aM, aN, aO, aP int32
	var d, aQ, aR, aS, aT, aU, aV, P, Q, aW, aX, R, aY, aZ, S, T int64
	var a0, a1, a2, a3, a4, a5, a6, a7, U, V, W, X, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, Y, Z, bo, bp int64
	var bq, br, bs, bt, aa, ab, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, ac, bG, bH, bI, bJ, ad, bK, bL, bM, bN, bO int64
	var bP, bQ, ae, af, bR, bS, bT, bU, bV, bW, bX, bY, ag, ah, ai float64
	aj = m.G0
	b = aj - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ak-(b+624)) < 131073 {
		goto c
	}
	Fn8678(m, b+624)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	d = 0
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
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aR
	Fn9907(m, b+512, b+448)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto k
	}
	e = u
l:
	if e == 0 {
		f = u
		goto m
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = an
m:
	if f == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[47])))
	if int32(uint32(p)>>16) != f {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + ao
	w = p & 65535
	x = w << 3
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aT
	bQ = *(*float64)(unsafe.Add(a, uint32(v+x+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bQ
n:
	P = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aX
	Fn9881(m, b+496, b+416, b+400)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(R+-1) {
		goto o
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+496))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto e
	}
f:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a3
	y = 0
	bR = *(*float64)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 7 {
		goto p
	}
	g = y
q:
	if g == 0 {
		h = y
		goto r
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = av
r:
	if h == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[48])))
	if int32(uint32(q)>>16) != h {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	z = c + aw
	A = q & 65535
	B = A << 3
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a5
	bS = *(*float64)(unsafe.Add(a, uint32(z+B+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bS
s:
	U = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	W = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = W
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a8
	Fn9906(m, b+544, b+320, b+304)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	be = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	Fn9870(m, b+528, b+288, b+272, b+256)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if aA == 0 {
		goto t
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	Fn9166(m, b+512, b+240, 132312, b+224, 3396912, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	C = 0
	bT = *(*float64)(unsafe.Add(a, uint32(l1)))
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bk == 7 {
		goto u
	}
	i = C
v:
	if i == 0 {
		j = C
		goto w
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aC
w:
	if j == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[49])))
	if int32(uint32(r)>>16) != j {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + aD
	E = r & 65535
	F = E << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bl
	bU = *(*float64)(unsafe.Add(a, uint32(D+F+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bU
x:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bp
	Fn9881(m, b+512, b+192, b+176)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
y:
	G = 0
	bV = *(*float64)(unsafe.Add(a, uint32(l1)))
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bq == 7 {
		goto z
	}
	k = G
A:
	if k == 0 {
		l = G
		goto B
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aG
B:
	if l == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[50])))
	if int32(uint32(s)>>16) != l {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	H = c + aH
	I = s & 65535
	J = I << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = br
	bW = *(*float64)(unsafe.Add(a, uint32(H+J+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bW
C:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bz
	Fn9876(m, b+512, b+144, b+128, b+112, b+96)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	K = 0
	bX = *(*float64)(unsafe.Add(a, uint32(l1)))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bA == 7 {
		goto D
	}
	n = K
E:
	if n == 0 {
		o = K
		goto F
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aK
F:
	if o == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[51])))
	if int32(uint32(t)>>16) != o {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	L = c + aL
	N = t & 65535
	O = N << 3
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bB
	bY = *(*float64)(unsafe.Add(a, uint32(L+O+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bY
G:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bF
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(ac+-1) {
		goto H
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l3)))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto b
	}
I:
	ai = float64(98856)
J:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ai
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		m.G0 = b + 2672
		return
	}
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(bP)
	goto l
d:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aV
	Fn9162(m, b+512, b+432, 268040, 3396696)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto n
t:
	Fn10017(m, 42, 96824)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto K
	}
	S = 7
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = S
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = T
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	Fn9166(m, b+592, b+368, 132312, b+352, 3396768, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto y
o:
	if R == 0 {
		goto f
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aZ
	ar = Fn10003(m, b+384)
	a = m.M
	if ar == 0 {
		goto f
	}
	goto e
K:
	Fn10017(m, 42, 96824)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g = base.I32_trunc_sat_f64_u(bR)
	goto q
g:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a7
	Fn9162(m, b+512, b+336, 269720, 3396840)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto s
u:
	i = base.I32_trunc_sat_f64_u(bT)
	goto v
h:
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	Fn9162(m, b+512, b+208, 268064, 3396984)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto x
z:
	k = base.I32_trunc_sat_f64_u(bV)
	goto A
i:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bt
	Fn9162(m, b+512, b+160, 294528, 3397056)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto C
D:
	n = base.I32_trunc_sat_f64_u(bX)
	goto E
j:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	Fn9162(m, b+512, b+80, 245008, 3397128)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto G
b:
	ai = float64(99384)
	goto J
H:
	if ac == 0 {
		goto b
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	aN = Fn10003(m, b+64)
	a = m.M
	if aN != 0 {
		goto I
	}
	goto b
	goto b
}
func Fn7208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var am, b, an, ao, x, c, d, ap, e, q, aq, y, z, A, ar, as int32
	var B, at, C, f, au, g, r, av, D, E, F, aw, ax, ay, az, G int32
	var aA, H, h, aB, i, s, aC, I, J, K, aD, aE, L, j, aF, k int32
	var t, aG, N, O, P, aH, aI, aJ, aK, Q, aL, R, l, aM, n, u int32
	var aN, S, T, U, aO, aP, aQ, aR, aS int32
	var o, aT, aU, aV, aW, v, aX, aY, aZ, p, a0, a1, a2, a3, V, a4 int64
	var W, a5, a6, X, Y, Z, a7, a8, aa, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, ab, ac, bj, bk, bl, bm, bn, bo, ad, bp, ae, bq, br int64
	var af, ag, ah, bs, bt, ai, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var aj, ak, bE, bF, al int64
	var bG, bH, bI, w, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS float64
	_ = at
	am = m.G0
	b = am - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(an-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aT == 7 {
		goto n
	}
	d = x
o:
	if d == 0 {
		e = x
		goto p
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = ap
p:
	if e == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[52])))
	if int32(uint32(q)>>16) != e {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	y = c + aq
	z = q & 65535
	A = z << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aU
	bH = *(*float64)(unsafe.Add(a, uint32(y+A+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bH
q:
	v = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	if v == 0 {
		goto e
	}
	if v != 7 {
		goto r
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bI) == 0 {
		goto e
	}
r:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aZ
	Fn10157(m, b+448, b+352, 97528, 3612912)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+448))
	p = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if p != 1 {
		goto s
	}
	if base.F64_eq(w, float64(47)) != 0 {
		goto f
	}
	if base.F64_eq(w, float64(48)) != 0 {
		goto g
	}
b:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	m.G0 = b + 2560
	return
a:
	return
n:
	d = base.I32_trunc_sat_f64_u(bG)
	goto o
d:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	Fn9162(m, b+448, b+368, 245536, 3612840)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto q
t:
	Fn10017(m, 42, 96824)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96968)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	L = 0
	bO = *(*float64)(unsafe.Add(a, uint32(l1)))
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bl == 7 {
		goto v
	}
	j = L
w:
	if j == 0 {
		k = L
		goto x
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aF
x:
	if k == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[53])))
	if int32(uint32(t)>>16) != k {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	N = c + aG
	O = t & 65535
	P = O << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bm
	bP = *(*float64)(unsafe.Add(a, uint32(N+P+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bP
y:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	bp = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bp
	if base.I32_wrap_i64(ad) == 0 {
		goto t
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	bq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = br
	af = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	Fn9303(m, b+480, b+320, b+304, 1558171334)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if base.I32_wrap_i64(ag) != 4 {
		goto z
	}
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	bs = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bt
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	Fn9070(m, b+464, 1, b+272, b+256)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
A:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bz
	Fn9166(m, b+448, b+240, 125312, b+224, 3613272, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	R = 0
	bR = *(*float64)(unsafe.Add(a, uint32(l1)))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bA == 7 {
		goto B
	}
	l = R
C:
	if l == 0 {
		n = R
		goto D
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aM
D:
	if n == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[54])))
	if int32(uint32(u)>>16) != n {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	S = c + aN
	T = u & 65535
	U = T << 3
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bB
	bS = *(*float64)(unsafe.Add(a, uint32(S+U+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bS
j:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bF
	Fn9881(m, b+448, b+192, b+176)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
k:
	if base.I32_wrap_i64(p) != 1 {
		goto b
	}
	if B != 48 {
		goto b
	}
	goto g
f:
	C = 0
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a0 == 7 {
		goto E
	}
	f = C
F:
	if f == 0 {
		g = C
		goto G
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = au
G:
	if g == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[55])))
	if int32(uint32(r)>>16) != g {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	D = c + av
	E = r & 65535
	F = E << 3
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	bK = *(*float64)(unsafe.Add(a, uint32(D+F+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bK
H:
	V = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = V
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a4
	if base.I32_wrap_i64(V) == 0 {
		goto u
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = W
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	X = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	Fn9303(m, b+480, b+144, b+128, 1558171334)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if base.I32_wrap_i64(Y) != 4 {
		goto I
	}
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	Fn9070(m, b+464, 1, b+96, b+80)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
J:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	Fn9166(m, b+448, b+64, 125312, b+48, 3613056, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	H = 0
	bM = *(*float64)(unsafe.Add(a, uint32(l1)))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bf == 7 {
		goto K
	}
	h = H
L:
	if h == 0 {
		i = H
		goto M
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aB
M:
	if i == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[56])))
	if int32(uint32(s)>>16) != i {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	I = c + aC
	J = s & 65535
	K = J << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bg
	bN = *(*float64)(unsafe.Add(a, uint32(I+K+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bN
N:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	Fn9881(m, b+448, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
s:
	B = base.I32_trunc_sat_f64_u(w)
	at = base.B2i32(base.I32_wrap_i64(p) != 1)
	if base.I32_wrap_i64(p) != 1 {
		goto k
	}
	if B != 47 {
		goto k
	}
	goto f
E:
	f = base.I32_trunc_sat_f64_u(bJ)
	goto F
l:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	Fn9162(m, b+448, b+160, 245536, 3612984)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto H
I:
	if Y == 1 {
		G = b + 480
		goto O
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	Fn9067(m, b+448, b+112)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = b + 448
O:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	bL = *(*float64)(unsafe.Add(a, uint32(G)))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_add(bL, float64(-1))
	goto J
K:
	h = base.I32_trunc_sat_f64_u(bM)
	goto L
m:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	Fn9162(m, b+448, b+32, 265728, 3613128)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto N
v:
	j = base.I32_trunc_sat_f64_u(bO)
	goto w
h:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	Fn9162(m, b+448, b+336, 245536, 3613200)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto y
z:
	if ag == 1 {
		Q = b + 480
		goto P
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	Fn9067(m, b+448, b+288)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Q = b + 448
P:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	bQ = *(*float64)(unsafe.Add(a, uint32(Q)))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_add(bQ, float64(-1))
	goto A
B:
	l = base.I32_trunc_sat_f64_u(bR)
	goto C
i:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	Fn9162(m, b+448, b+208, 265744, 3613344)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn7218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var V, a, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as int32
	var c, h, i, j, at, au, av, aw, f, ax, k, ay, az, aA, aB, l int64
	var aC, aD, aE, aF, n, aG, aH, o, p, q, r, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, s, t, d int64
	var u, a0, a1, v, w, x, a2, a3, a4, a5, y, a6, a7, z, A, B int64
	var C, a8, a9, ba, bb, D, E, bc, bd, be, bf, bg, bh, bi, bj, F int64
	var G, bk, bl, bm, bn, H, bo, bp, bq, br, I, J int64
	var bs, K, L, N, O, g, P, Q, R, S, T, U, e float64
	V = m.G0
	a = V - 2848
	m.G0 = a
	if 33030144 <= uint32(a+784) {
		goto e
	}
	W = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(W-(a+784)) < 131073 {
		goto e
	}
	Fn8678(m, a+784)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	h = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = i
	j = 7
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	Fn8869(m, a+768, a+528, a+512, a+496)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = at
	au = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = au
	av = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aw
	Fn10157(m, a+720, a+480, 428544, 4098840)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = f
	ax = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ax
	if f == 0 {
		goto b
	}
	k = f
l:
	if k != 7 {
		goto m
	}
	bs = *(*float64)(unsafe.Add(b, uint32(a)+736))
	if base.I32_trunc_sat_f64_u(bs) == 0 {
		goto b
	}
m:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aB
	Fn7219(m, a+2832, a+464, a+448)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	if 1 < uint64(l+-1) {
		goto n
	}
	K = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto f
	}
b:
	a0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a1
	Fn10157(m, a+576, a+224, 428544, 4099992)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = v
o:
	x = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	if 1 < uint64(x+-1) {
		goto p
	}
	g = float64(0)
	P = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	if base.F64_gt(P, g)|base.F64_lt(P, g) == 1 {
		goto g
	}
	e = g
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = e
	m.G0 = a + 2848
	return
a:
	return
f:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aF
	Fn8778(m, a+608, a+416)
	b = m.M
	n = *(*int64)(unsafe.Add(b, uint32(a)+616))
	if 1 < uint64(n+-1) {
		goto q
	}
	N = *(*float64)(unsafe.Add(b, uint32(a)+608))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto h
	}
i:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aT
	Fn10157(m, a+704, a+288, 214592, 4099920)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aX
	Fn8871(m, a+2832, a+272, a+256)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aZ
r:
	s = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = s
	Fn10157(m, a+2832, a+240, 428544, 4099776)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = d
	u = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = u
	if d != 0 {
		k = d
		goto l
	}
	goto b
n:
	if l == 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aD
	ab = Fn10003(m, a+432)
	b = m.M
	if ab == 0 {
		goto b
	}
	goto f
h:
	o = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = p
	q = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = r
	Fn9303(m, a+688, a+384, a+368, -130334799)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aJ
	Fn10157(m, a+672, a+352, 214592, 4099848)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aP
	Fn9870(m, a+2832, a+336, a+320, a+304)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aR
	goto r
q:
	if n == 0 {
		goto i
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aH
	ac = Fn10003(m, a+400)
	b = m.M
	if ac == 0 {
		goto i
	}
	goto h
s:
	e = float64(1)
	goto d
g:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a5
	Fn8778(m, a+560, a+192)
	b = m.M
	y = *(*int64)(unsafe.Add(b, uint32(a)+568))
	if 1 < uint64(y+-1) {
		goto t
	}
	R = *(*float64)(unsafe.Add(b, uint32(a)+560))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto j
	}
k:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bj
	Fn10157(m, a+576, a+64, 214592, 4100208)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = G
	bk = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = F
	Fn8803(m, a+576, a+48, a+32)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bn
u:
	H = *(*int64)(unsafe.Add(b, uint32(a)+728))
	if 1 < uint64(H+-1) {
		goto v
	}
	T = *(*float64)(unsafe.Add(b, uint32(a)+720))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) != 1 {
		goto c
	}
w:
	goto s
p:
	Q = float64(0)
	if x == 0 {
		e = Q
		goto d
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a3
	ak = Fn10003(m, a+208)
	b = m.M
	if ak == 0 {
		e = Q
		goto d
	}
	goto g
j:
	z = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = A
	B = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	Fn9303(m, a+576, a+160, a+144, -1535856657)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bb
	Fn10157(m, a+576, a+128, 214592, 4100136)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = E
	bc = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = D
	Fn9870(m, a+576, a+112, a+96, a+80)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bh
	goto u
t:
	if y == 0 {
		goto k
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a7
	al = Fn10003(m, a+176)
	b = m.M
	if al == 0 {
		goto k
	}
	goto j
c:
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a))) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = br
	Fn10157(m, a+576, a, 428544, 4100064)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = I
	goto o
v:
	if H == 0 {
		goto c
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bp
	ar = Fn10003(m, a+16)
	b = m.M
	if ar != 0 {
		goto w
	}
	goto c
	goto c
}
func Fn7347(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ao, b, ap, aq, w, e, d, f, ar, g, o, as, x, y, z, at int32
	var au, av, A, h, aw, i, p, ax, B, C, D, ay, az, aA, E, j int32
	var aB, k, q, aC, F, G, H, aD, I, l, aE, n, r, aF, J, K int32
	var L, aG, aH, aI, aJ, aK, N, aL, aM, aN, aO, aP int32
	var c, O, aQ, aR, aS, P, Q, R, aT, aU, S, aV, aW, aX, T, U int64
	var V, W, aY, aZ, X, a0, a1, s, a2, a3, a4, a5, t, Y, Z, a6 int64
	var a7, a8, aa, ab, ac, ad, a9, ba, bb, bc, ae, bd, be, bf, bg, bh int64
	var bi, bj, af, bk, ag, bl, ah, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx, by int64
	var ai, bz, aj, ak, al, bA, am, an, u, bB, bC, v, bD, bE, bF, bG float64
	var bH, bI, bJ float64
	ao = m.G0
	b = ao - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ap-(b+688)) < 131073 {
		goto c
	}
	Fn8678(m, b+688)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	w = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	ai = *(*float64)(unsafe.Add(a, uint32(d)+56))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ai
	if O == 7 {
		goto k
	}
	f = w
l:
	if f == 0 {
		g = w
		goto m
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = ar
m:
	if g == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[57])))
	if int32(uint32(o)>>16) != g {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	x = e + as
	y = o & 65535
	z = y << 3
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aQ
	bz = *(*float64)(unsafe.Add(a, uint32(x+z+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bz
n:
	P = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	Fn10157(m, b+640, b+400, 267640, 3291792)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(R+-1) {
		goto o
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+640))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto e
	}
b:
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
	u = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = u
	E = 0
	if s == 7 {
		goto p
	}
	j = E
q:
	if j == 0 {
		k = E
		goto r
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(e+j)+6)))
	k = aB
r:
	if k == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[58])))
	if int32(uint32(q)>>16) != k {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e+j)+12))
	F = e + aC
	G = q & 65535
	H = G << 3
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a2
	bB = *(*float64)(unsafe.Add(a, uint32(F+H+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bB
	v = u
	t = s
s:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = v
	I = 0
	if t == 7 {
		goto t
	}
	l = I
u:
	if l == 0 {
		n = I
		goto v
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(e+l)+6)))
	n = aE
v:
	if n == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+n<<2&28)+uint32(_consts[59])))
	if int32(uint32(r)>>16) != n {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+l)+12))
	J = e + aF
	K = r & 65535
	L = K << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a6
	bD = *(*float64)(unsafe.Add(a, uint32(J+L+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bD
h:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ab
	bE = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bE
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ac
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bF = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	Fn9876(m, b+544, b+112, b+96, b+80, b+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bG
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ae
	bd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	bj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		m.G0 = b + 2736
		return
	}
a:
	return
k:
	f = base.I32_trunc_sat_f64_u(ai)
	goto l
d:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aS
	Fn9162(m, b+480, b+416, 268136, 3291720)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto n
i:
	bH = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bH
	af = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bk
	Fn10155(m, b+608, b+288, 245448, 3291936, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	N = e + aK
	bI = *(*float64)(unsafe.Add(a, uint32(N)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bI
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(N)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	bl = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bl
	Fn10157(m, b+560, b+272, 241592, 3292008)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bJ
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	bm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	Fn10155(m, b+512, b+256, 245536, 3292080, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	Fn10157(m, b+496, b+240, 262944, 3292152)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bw
	Fn9876(m, b+432, b+224, b+208, b+192, b+176)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = by
	Fn10015(m, b+160)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = S
	al = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = al
	A = 0
	if S == 7 {
		goto w
	}
	h = A
x:
	if h == 0 {
		i = A
		goto y
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = aw
y:
	if i == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[60])))
	if int32(uint32(p)>>16) != i {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	B = e + ax
	C = p & 65535
	D = C << 3
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aV
	bA = *(*float64)(unsafe.Add(a, uint32(B+D+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bA
z:
	T = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = U
	V = 4637370610052235264
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = V
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	aY = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	Fn9870(m, b+464, b+352, b+336, b+320)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(X+-1) {
		goto A
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+464))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) != 1 {
		goto b
	}
	goto i
o:
	if R == 0 {
		goto b
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aU
	av = Fn10003(m, b+384)
	a = m.M
	if av == 0 {
		goto b
	}
	goto e
w:
	h = base.I32_trunc_sat_f64_u(al)
	goto x
j:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aX
	Fn9162(m, b+480, b+368, 267832, 3291864)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto z
A:
	if X == 0 {
		goto b
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a1
	aA = Fn10003(m, b+304)
	a = m.M
	if aA != 0 {
		goto i
	}
	goto b
p:
	j = base.I32_trunc_sat_f64_u(u)
	goto q
f:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	Fn9162(m, b+480, b+144, 290440, 3292224)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	bC = *(*float64)(unsafe.Add(a, uint32(d)+56))
	v = bC
	t = a5
	goto s
t:
	l = base.I32_trunc_sat_f64_u(v)
	goto u
g:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	Fn9162(m, b+480, b+128, 290480, 3292296)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn8323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aq, b, ar, as, at, au, v, c, i, av, j, o, aw, w, x, y int32
	var ax, ay, z, k, az, l, p, aA, A, B, C, aB, aC, aD, aE, D int32
	var aF, aG, aH, aI, aJ, aK int32
	var d, E, aL, aM, F, aN, aO, aP, aQ, aR, aS, G, H, I, J, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, K, L, N, O, a3, a4, a5 int64
	var a6, q, P, Q, a7, a8, R, a9, ba, bb, S, T, bc, bd, be, bf int64
	var U, V, n, bg, bh, W, X, Y, Z, aa, bi, r, ab, ac, ad, bj int64
	var s, ae, af, ag, bk, t, ah, ai, aj, bl, u, bm, bn, bo, bp, bq int64
	var br int64
	var ak, al, am, an, bs, bt, bu, bv, bw, e, f, g, h, ao, ap float64
	aq = m.G0
	b = aq - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ar-(b+608)) < 131073 {
		goto i
	}
	Fn8678(m, b+608)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(E+-1) {
		goto p
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l4)))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) != 1 {
		goto c
	}
b:
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(q) == 0 {
		goto q
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = P
	Q = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Q
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Fn9166(m, b+592, b+168, 148536, b+152, 3623568, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	D = aE + l1
	bw = *(*float64)(unsafe.Add(a, uint32(D)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bw
	R = int64(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	Fn10157(m, b+560, b+136, 376, 3623640)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bb
	Fn8763(m, b+464, b+120)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	T = 4688567032537415680
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	bc = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	Fn9218(m, b+544, b+104, b+88, b+72)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	e = *(*float64)(unsafe.Add(a, uint32(l6)))
	f = *(*float64)(unsafe.Add(a, uint32(l5)))
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	h = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(n+-1) {
		goto r
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l5)))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		goto d
	}
s:
	W = 4661227813351718912
t:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = X
	Y = q + -1
	if 3 < uint64(Y) {
		goto e
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto u
	}
	Z = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(Z) {
		goto v
	}
	aa = Z
w:
	r = aa
j:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	ab = V + -1
	if 3 < uint64(ab) {
		goto f
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto x
	}
	ac = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ac) {
		goto y
	}
	ad = ac
z:
	s = ad
k:
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	ae = n + -1
	if 3 < uint64(ae) {
		goto g
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto A
	}
	af = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(af) {
		goto B
	}
	ag = af
C:
	t = ag
l:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	ah = U + -1
	if 3 < uint64(ah) {
		goto h
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto D
	}
	ai = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ai) {
		goto E
	}
	aj = ai
F:
	u = aj
m:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	bm = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	Fn9895(m, l0, b+40, b+24, b+8, 5, b+392)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
G:
	m.G0 = b + 2656
	return
a:
	return
c:
	F = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(F+-1) {
		goto H
	}
	am = *(*float64)(unsafe.Add(a, uint32(l6)))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) != 1 {
		goto b
	}
I:
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aP == 7 {
		goto J
	}
	i = v
K:
	if i == 0 {
		j = v
		goto L
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = av
L:
	if j == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[61])))
	if int32(uint32(o)>>16) != j {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	w = c + aw
	x = o & 65535
	y = x << 3
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aQ
	bt = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bt
M:
	G = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = H
	I = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = I
	J = 2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aY
	Fn9933(m, b+528, b+328, b+312, b+296, b+280, b+264)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	bu = *(*float64)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 7 {
		goto N
	}
	k = z
O:
	if k == 0 {
		l = z
		goto P
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = az
P:
	if l == 0 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[62])))
	if int32(uint32(p)>>16) != l {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	A = c + aA
	B = p & 65535
	C = B << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a0
	bv = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bv
Q:
	K = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	O = 4681932167058554880
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = O
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	Fn9876(m, l0, b+232, b+216, b+200, b+184)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto G
p:
	if E == 0 {
		goto c
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aM
	at = Fn10003(m, b+376)
	a = m.M
	if at != 0 {
		goto b
	}
	goto c
H:
	if F == 0 {
		goto b
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aO
	au = Fn10003(m, b+360)
	a = m.M
	if au == 0 {
		goto b
	}
	goto I
J:
	i = base.I32_trunc_sat_f64_u(bs)
	goto K
n:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	Fn9162(m, b+528, b+344, 309816, 3623424)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto M
N:
	k = base.I32_trunc_sat_f64_u(bu)
	goto O
o:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	Fn9162(m, b+528, b+248, 245008, 3623496)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto Q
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
d:
	W = 4661225614328463360
	goto t
r:
	if n == 0 {
		goto d
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	aI = Fn10003(m, b+56)
	a = m.M
	if aI != 0 {
		goto s
	}
	goto d
e:
	r = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto j
u:
	if base.F64_ge(h, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
R:
	bi = Fn9997(m, h)
	a = m.M
	r = bi
	goto j
v:
	aa = 9221120237041090560
	goto w
f:
	s = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
x:
	if base.F64_ge(g, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto f
	}
S:
	bj = Fn9997(m, g)
	a = m.M
	s = bj
	goto k
y:
	ad = 9221120237041090560
	goto z
g:
	t = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto l
A:
	if base.F64_ge(f, float64(0)) == 0 {
		goto T
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto g
	}
T:
	bk = Fn9997(m, f)
	a = m.M
	t = bk
	goto l
B:
	ag = 9221120237041090560
	goto C
h:
	u = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto m
D:
	if base.F64_ge(e, float64(0)) == 0 {
		goto U
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto h
	}
U:
	bl = Fn9997(m, e)
	a = m.M
	u = bl
	goto m
E:
	aj = 9221120237041090560
	goto F
}
func Fn8445(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, U, V, r, d, f, W, g, l, X, s, t, u, Y, v int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var w, h, ap, i, n, aq, x, y, z, ar, as, at, au, av, aw, ax int32
	var c, ay, az, aA, aB, A, aC, B, C, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, j, aN, aO, aP, aQ, D, aR, aS, E, aT, aU, F, G int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, k, bg, bh, bi, bj, H, e, bk, bl, I, bm int64
	var o, bn, bo, bp, bq, br, bs, bt, bu, J, K, bv, bw, L, bx, by int64
	var N, O, bz, bA int64
	var bB, bC, bD, bE, P, Q, bF, p, bG, q, bH, bI, R, S float64
	T = m.G0
	b = T - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(U-(b+752)) < 131073 {
		goto e
	}
	Fn8678(m, b+752)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ay == 7 {
		goto l
	}
	f = r
m:
	if f == 0 {
		g = r
		goto n
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = W
n:
	if g == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[63])))
	if int32(uint32(l)>>16) != g {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	s = d + X
	t = l & 65535
	u = t << 3
	az = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = az
	bC = *(*float64)(unsafe.Add(a, uint32(s+u+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bC
o:
	A = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = A
	aC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aC
	v = base.I32_wrap_i64(A)
	if v == 81 {
		goto p
	}
	if v != 72 {
		goto q
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+720))
	Z = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bD))+12))
	if Z == 0 {
		goto r
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = B
	Fn10157(m, b+672, b+336, 296120, 6119592)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	Fn10157(m, b+656, b+320, 183536, 6119664)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	Fn9870(m, b+608, b+304, b+288, b+272)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
s:
	bE = *(*float64)(unsafe.Add(a, uint32(b)+608))
	D = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bE
	e = D
g:
	if e == 0 {
		goto t
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if e != 7 {
		o = e
		q = p
		goto h
	}
	if base.I32_trunc_sat_f64_u(p) != 0 {
		o = e
		q = p
		goto h
	}
t:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	Fn10157(m, b+608, b+112, 183536, 6120024)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = I
	bm = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bm
	bG = *(*float64)(unsafe.Add(a, uint32(b)+688))
	o = I
	q = bG
h:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = q
	w = 0
	bH = *(*float64)(unsafe.Add(a, uint32(l1)))
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bn == 7 {
		goto u
	}
	h = w
v:
	if h == 0 {
		i = w
		goto w
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = ap
w:
	if i == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[64])))
	if int32(uint32(n)>>16) != i {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	x = d + aq
	y = n & 65535
	z = y << 3
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bo
	bI = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bI
x:
	br = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	Fn10157(m, b+608, b+80, 111736, 6120168)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = K
	bv = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn9886(m, l0, b+64, b+48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(L+-1) {
		goto y
	}
	R = *(*float64)(unsafe.Add(a, uint32(l0)))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto b
	}
c:
	m.G0 = b + 2800
	return
a:
	return
l:
	f = base.I32_trunc_sat_f64_u(bB)
	goto m
f:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aB
	Fn9162(m, b+608, b+528, 895464, 6119520)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto o
j:
	bF = *(*float64)(unsafe.Add(a, uint32(b)+608))
	H = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bF
	e = H
	goto g
d:
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bf
	Fn10157(m, b+688, b+400, 183536, 6119952)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	bg = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	Fn9626(m, b+608, b+384, b+368, b+352)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto j
q:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	Fn10157(m, b+640, b+192, 296120, 6323928)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	Fn10157(m, b+624, b+176, 183536, 6324000)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	Fn9870(m, b+704, b+160, b+144, b+128)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+712))
	e = bd
	goto g
p:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aS
	Fn8778(m, b+576, b+512)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(E+-1) {
		goto z
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+576))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto k
	}
	goto d
r:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aM
	Fn10157(m, b+688, b+256, 183536, 6119736)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	aN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aQ
	Fn8725(m, b+608, b+240, b+224, b+208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto s
k:
	F = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = F
	Fn10157(m, b+672, b+480, 296120, 6119808)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aW
	Fn10157(m, b+656, b+464, 183536, 6119880)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	Fn9870(m, b+608, b+448, b+432, b+416)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto j
z:
	if E == 0 {
		goto d
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aU
	af = Fn10003(m, b+496)
	a = m.M
	if af == 0 {
		goto d
	}
	goto k
u:
	h = base.I32_trunc_sat_f64_u(bH)
	goto v
i:
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	Fn9162(m, b+608, b+96, 593160, 6120096)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto x
A:
	Fn10017(m, 42, 96824)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av == 0 {
		goto A
	}
	N = 2
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = N
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = O
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn9166(m, b+720, b+16, 593160, b, 6120240, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
y:
	if L == 0 {
		goto c
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	au = Fn10003(m, b+32)
	a = m.M
	if au == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn8468(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aj, b, ak, al, v, c, d, g, am, h, r, an, w, x, y, ao int32
	var ap, z, i, aq, j, s, ar, A, B, C, as, at, au, av, aw, ax int32
	var ay, az, aA, k, aB, l, t, aC, D, E, F, aD, aE, aF, aG, aH int32
	var aI, aJ, G, n, aK, o, u, aL, H, I, J, aM, aN, aO int32
	var e, K, L, aP, aQ, aR, N, O, aS, aT, P, Q, aU, aV, aW, aX int64
	var aY, aZ, R, a0, a1, a2, a3, a4, a5, a6, a7, a8, S, a9, ba, T int64
	var bb, bc, p, bd, be, U, bf, bg, bh, V, W, bi, bj, bk, bl, bm int64
	var bn, X, Y, q, bo, bp, bq, br, bs, bt, bu, Z, bv, bw, bx, aa int64
	var ab, ac, by, bz, bA, bB, bC int64
	var f, ad, bD, bE, ae, bF, bG, bH, af, ag, ah, bI, bJ, ai, bK, bL float64
	aj = m.G0
	b = aj - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ak-(b+608)) < 131073 {
		goto c
	}
	Fn8678(m, b+608)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	K = 37
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = K
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = K
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	ad = *(*float64)(unsafe.Add(a, uint32(d)+56))
	L = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ad
	if L == 7 {
		goto j
	}
	g = v
k:
	if g == 0 {
		h = v
		goto l
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = am
l:
	if h == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[65])))
	if int32(uint32(r)>>16) != h {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + an
	x = r & 65535
	y = x << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aP
	bD = *(*float64)(unsafe.Add(a, uint32(w+y+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bD
m:
	N = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	aS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aT
	Fn9881(m, b+480, b+416, b+400)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+480))
	P = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bE
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto n
	}
	Fn10056(m, l1)
	a = m.M
n:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = f
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	ae = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ae
	z = 0
	if Q == 7 {
		goto o
	}
	i = z
p:
	if i == 0 {
		j = z
		goto q
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aq
q:
	if j == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[66])))
	if int32(uint32(s)>>16) != j {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + ar
	B = s & 65535
	C = B << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aU
	bF = *(*float64)(unsafe.Add(a, uint32(A+C+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bF
r:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aY
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aZ
	bG = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bG
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[23]))
	av = Fn10113(m, au+1848, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(av)
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a6
	Fn9876(m, l0, b+368, b+352, b+336, b+320)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a8
	Fn10157(m, b+592, b+304, 207456, 3217776)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if S == 0 {
		goto b
	}
	if S != 7 {
		goto s
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(bH) == 0 {
		goto b
	}
s:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ba
	Fn10157(m, b+576, b+288, 244688, 3217848)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(T+-1) {
		goto t
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto f
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = f
	U = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	ah = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ah
	if U == 7 {
		goto u
	}
	k = 0
v:
	if k == 0 {
		l = at
		goto w
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aB
w:
	if l == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[67])))
	if int32(uint32(t)>>16) != l {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	D = c + aC
	E = t & 65535
	F = E << 3
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bf
	bI = *(*float64)(unsafe.Add(a, uint32(D+F+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bI
x:
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	bi = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	Fn9870(m, b+496, b+208, b+192, b+176)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bn
	Fn10157(m, b+480, b+160, 97528, 3217992)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	aG = Fn10129(m, b+144, 97848, 23)
	a = m.M
	if aG != 0 {
		goto y
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = q
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	Fn9881(m, b+480, b+128, b+112)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = f
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bq
	bJ = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bJ
	aI = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if aI == 0 {
		goto z
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	Fn9166(m, b+560, b+96, 127936, b+80, 3218064, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = f
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Z
	ai = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ai
	G = 0
	if Z == 7 {
		goto A
	}
	n = G
B:
	if n == 0 {
		o = G
		goto C
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aK
C:
	if o == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[68])))
	if int32(uint32(u)>>16) != o {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	H = c + aL
	I = u & 65535
	J = I << 3
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bv
	bK = *(*float64)(unsafe.Add(a, uint32(H+J+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bK
i:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ab
	bL = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bL
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	by = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	bA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	Fn9876(m, b+480, b+48, b+32, b+16, b)
	a = m.M
	aN = m.ExcPending
	if aN == 0 {
		m.G0 = b + 2656
		return
	}
a:
	return
j:
	g = base.I32_trunc_sat_f64_u(ad)
	goto k
d:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	Fn9162(m, b+480, b+432, 277256, 3217488)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto m
o:
	i = base.I32_trunc_sat_f64_u(ae)
	goto p
e:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	Fn9162(m, b+480, b+384, 279512, 3217560)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto r
f:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	Fn9881(m, b+480, b+256, b+240)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
t:
	if T == 0 {
		goto b
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bc
	az = Fn10003(m, b+272)
	a = m.M
	if az == 0 {
		goto b
	}
	goto f
u:
	k = base.I32_trunc_sat_f64_u(ah)
	goto v
g:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	Fn9162(m, b+480, b+224, 280944, 3217920)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto x
z:
	Fn10017(m, 42, 96824)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	n = base.I32_trunc_sat_f64_u(ai)
	goto B
h:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	Fn9162(m, b+480, b+64, 244976, 3218136)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn9021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, i, j, d, k, l, n, e, f, o, p, q, A, r, c int32
	var g, h, B, s, t int32
	var u, v, C, w, x, y int64
	z = 0
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	i = b + l0
	j = b + l1
	d = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = d + 1
	if uint32(k) < 2 {
		r = z
		c = d
		goto b
	}
	l = d << 2
	n = 4
	u = base.I64_extend_i32_u(l2)
	e = l0 + l + b + n
	f = l1 + l + b + n
	o = k
	v = 0
c:
	C = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	w = v<<32 | C
	x = base.I64_div_u_s(w, u)
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(x)
	y = w - x*u
	p = -4
	q = o + -1
	if 1 < uint32(q) {
		e = e + p
		f = f + p
		o = q
		v = y
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r = base.I32_wrap_i64(y)
	c = A
b:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	if c == 0 {
		goto a
	}
	g = c + -1
	h = l0 + c<<2 + b + 4
d:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	s = -1
	t = g + s
	if t != s {
		g = t
		h = h + -4
		goto d
	}
a:
	return r
}
func Fn9432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cx, b, cy, cz, cA, c, B, X, aJ, j, Y, aK, aL, aM, aN, aO int32
	var Z, aa, r, aP, aQ, aR, aS, ab, C, s, aT, aU, aV, ac, ad, aW int32
	var aX, aY, aZ, a0, ae, D, a1, a2, cB, a3, E, af, cC, a4, ag, a5 int32
	var a6, t, a7, a8, e, d, f, F, cD, ah, u, a9, ba, bb, bc, G int32
	var bd, cE, cF, be, bf, v, ai, cG, bg, cH, bh, bi, cI, bj, H, cJ int32
	var aj, ak, I, bk, bl, cK, J, al, K, cL, bm, w, bn, bo, cM, bp int32
	var bq, cN, br, am, cO, cP, bs, an, bt, bu, x, bv, cQ, cR, ao, ap int32
	var aq, cS, bw, cT, k, cU, bx, cV, cW, cX, L, ar, cY, cZ, by, bz int32
	var bA, bB, bC, l, c0, as, at, c1, bD, n, au, bE, bF, N, O, av int32
	var c2, bG, P, aw, o, c3, c4, c5, c6, c7, y, bH, Q, ax, c8, bI int32
	var bJ, bK, bL, c9, ay, bM, bN, bO, bP, bQ, bR, bS, da, bT, bU, bV int32
	var az, db, R, bW, dc, bX, bY, dd, bZ, b0, aA, de, df, S, T, b1 int32
	var dg, dh, di, b2, aB, dj, dk, z, U, h, aC, b3, dl, dm, dn, do int32
	var dp, dq, b4, dr, aD, b5, aE, V, W, ds, b6, dt, b7, du, dv, b8 int32
	var dw, b9, ca, dx, cb, cc, dy, dz, dA, cd, dB, dC, dD, dE, dF, p int32
	var ce, cf, dG, cg, ch, ci, dH, cj, ck, dI, cl, cm, dJ, dK, dL, cn int32
	var dM, dN, aF, dO, dP, dQ, aG, dR, dS, co, dT, dU, dV int32
	var dW, dX, dY, dZ, i, cp, cq, d0, d1, d2, d3, cr, cs, d4, d5, ct int64
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, cu, aH, ei, ej int64
	var cv int64
	var g, aI, ek, A, q, el, cw float64
	_, _ = dm, dC
	cx = m.G0
	b = cx - 224
	m.G0 = b
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cy == 7 {
		goto t
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dX
	Fn9295(m, b+208, b+160)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto h
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l1))) = dZ
t:
	cA = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = base.I32_wrap_i64(i)
	if B == 5 {
		e = cA
		goto i
	}
	X = base.I32_trunc_sat_f64_u(g)
	aJ = 2147483647
	if uint32(X) < uint32(aJ) {
		goto u
	}
	j = aJ
v:
	Y = *(*int32)(unsafe.Add(a, uint32(c+X)))
	if B != 67 {
		goto w
	}
	aK = 1
	aL = Y << (uint(aK) % 32)
	if aK <= aL {
		goto x
	}
	t = 374761393
f:
	a7 = (int32(uint32(t)>>15) ^ t) * -2048144777
	a8 = (int32(uint32(a7)>>13) ^ a7) * -1028477379
	e = int32(uint32(a8)>>16) ^ a8
i:
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(aI)
	if d == 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	f = c + d
	F = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if F != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cp
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aI
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = cD * 20
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a9 = ah + u
	if B != 5 {
		goto z
	}
	if ah < 1 {
		goto a
	}
	ba = base.I32_trunc_sat_f64_u(g)
	bb = 2147483647
	if uint32(ba) < uint32(bb) {
		goto A
	}
	bc = bb
B:
	G = u
C:
	bd = c + G
	cE = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	if cE != bc {
		goto D
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bd+18))))
	if cF&255 == 5 {
		k = G
		goto c
	}
D:
	be = G + 20
	if be < a9 {
		G = be
		goto C
	}
a:
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eb
	de = Fn9137(m, b+16, b, e, 14)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto h
	}
	p = de
j:
	ce = c + d
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cw = *(*float64)(unsafe.Add(a, uint32(l3)))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(ce)+6)))
	if dG != 0 {
		goto E
	}
	cg = c + cf + p*20
	*(*uint8)(unsafe.Add(a, uint32(cg)+17)) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(cg)+8)) = cw
F:
	if uint32(base.I32_wrap_i64(aH)) < 3 {
		goto b
	}
	if d == 0 {
		goto b
	}
	dH = 0
	cj = *(*int32)(unsafe.Add(a, _consts[69]))
	if cj == dH {
		goto b
	}
	ck = int32(uint32(d) >> 4)
	if uint32(d) < uint32(cj) {
		goto G
	}
	dI = *(*int32)(unsafe.Add(a, _consts[70]))
	cl = int32(uint32(d) >> 5)
	cm = dI + cl&134217472 + cl&224
	ei = *(*int64)(unsafe.Add(a, uint32(cm)))
	ej = *(*int64)(unsafe.Add(a, uint32(cm)+16))
	if ei&(int64(1)<<(uint(base.I64_extend_i32_u(ck))%64))&(ej^-1) == 0 {
		goto H
	}
G:
	dJ = *(*int32)(unsafe.Add(a, _consts[71]))
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(dJ+int32(uint32(d)>>9)))) = uint8(dK)
H:
	dL = *(*int32)(unsafe.Add(a, _consts[72]))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(dL+ck))))
	if cn == 7 {
		goto b
	}
	if cn == 246 {
		goto b
	}
	dM = 7
	dN = *(*int32)(unsafe.Add(a, _consts[73]))
	aF = int32(uint32(d) >> 13)
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+aF))))
	switch dO + -1 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
b:
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	*(*int64)(unsafe.Add(a, uint32(l0))) = cv
	m.G0 = b + 224
	return
h:
	return
u:
	j = X
	goto v
w:
	ae = Y + j
	if Y < 4 {
		E = j
		af = 374761393
		goto K
	}
	D = j
	a1 = 374761393
L:
	a2 = D + 4
	cB = *(*int32)(unsafe.Add(a, uint32(c+4+D)))
	a3 = base.I32_rotl(cB*-1028477379+a1, int32(17)) * 668265263
	if D+8 <= ae {
		D = a2
		a1 = a3
		goto L
	}
	E = a2
	af = a3
K:
	if ae == E {
		ag = af
		goto M
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c+E)+4))
	a4 = -1
	ag = base.I32_rotl(cC&int32(int64(a4<<(uint((ae-E)<<3)%32))^int64(a4))*-1028477379+af, int32(17)) * 668265263
M:
	a5 = (int32(uint32(ag)>>15) ^ ag) * -2048144777
	a6 = (int32(uint32(a5)>>13) ^ a5) * -1028477379
	e = int32(uint32(a6)>>16) ^ a6
	goto i
x:
	aM = aL + j
	aN = 0
	aO = aN
	Z = aN
	aa = 374761393
	r = j + 2
N:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+r+2))))
	aQ = int32(int64(aP&255<<(uint(Z)%32)) | int64(aO))
	aR = Z + 8
	if aR != 32 {
		ab = aQ
		C = aR
		s = aa
		goto O
	}
	aS = 0
	ab = aS
	C = aS
	s = base.I32_rotl(aQ*-1028477379+aa, int32(17)) * 668265263
O:
	aT = int32(uint32(aP) >> 8)
	if aT == 0 {
		ac = ab
		ad = C
		goto P
	}
	aU = int32(int64(aT<<(uint(C)%32)) | int64(ab))
	aV = C + 8
	if aV == 32 {
		goto Q
	}
	ac = aU
	ad = aV
P:
	if aM <= r {
		goto R
	}
	aY = ac
	aZ = ad
	a0 = s
S:
	aO = aY
	Z = aZ
	aa = a0
	r = r + 2
	goto N
R:
	if ad == 0 {
		t = s
		goto f
	}
	t = base.I32_rotl(ac*-1028477379+s, int32(17)) * 668265263
	goto f
Q:
	aW = base.I32_rotl(aU*-1028477379+s, int32(17)) * 668265263
	aX = 0
	if r < aM {
		aY = aX
		aZ = aX
		a0 = aW
		goto S
	}
	t = aW
	goto f
e:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cp
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aI
	T = S + -1
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if b1 == 0 {
		goto T
	}
	dg = *(*int32)(unsafe.Add(a, _consts[74]))
	dh = *(*int32)(unsafe.Add(a, uint32(c+dg+b1*24)+8))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c+dh+T*12+16))))
	if di == 14 {
		p = T
		goto j
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ed
	b2 = b + 208
	aB = b + 32
	dj = 0
	dk = m.G0
	z = dk - 16
	m.G0 = z
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	el = *(*float64)(unsafe.Add(a, uint32(aB)))
	h = base.I32_trunc_sat_f64_u(el)
	aC = U + h
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+6)))
	if b3 == dj {
		goto d
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	if dl&16 == 0 {
		goto U
	}
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = dn + 1
U:
	do = 0
	dp = *(*int32)(unsafe.Add(a, _consts[74]))
	dq = *(*int32)(unsafe.Add(a, uint32(U+dp+b3*24)+8))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	ee = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(z))) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = ef
	dr = Fn9161(m, z)
	a = m.M
	if b4 == do {
		goto V
	}
	aD = dq
	b5 = b4
	aE = dr
W:
	V = U + aE
	W = U + aD
	ds = *(*int32)(unsafe.Add(a, uint32(W+8)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ds
	b6 = 12
	dt = *(*int32)(unsafe.Add(a, uint32(W+b6)))
	*(*int32)(unsafe.Add(a, uint32(V+4))) = dt
	b7 = 16
	du = int32(*(*uint8)(unsafe.Add(a, uint32(W+b7))))
	*(*uint8)(unsafe.Add(a, uint32(V+b7))) = uint8(du)
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(W+17))))
	*(*uint8)(unsafe.Add(a, uint32(V+18))) = uint8(dv)
	b8 = b5 + -1
	if b8 != 0 {
		aD = aD + b6
		b5 = b8
		aE = aE + 20
		goto W
	}
V:
	if h == 0 {
		goto d
	}
	dw = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[69]))
	if b9 == dw {
		goto d
	}
	ca = int32(uint32(h) >> 4)
	if uint32(h) < uint32(b9) {
		goto X
	}
	dx = *(*int32)(unsafe.Add(a, _consts[70]))
	cb = int32(uint32(h) >> 5)
	cc = dx + cb&134217472 + cb&224
	eg = *(*int64)(unsafe.Add(a, uint32(cc)))
	eh = *(*int64)(unsafe.Add(a, uint32(cc)+16))
	if eg&(int64(1)<<(uint(base.I64_extend_i32_u(ca))%64))&(eh^-1) == 0 {
		goto Y
	}
X:
	dy = *(*int32)(unsafe.Add(a, _consts[71]))
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(dy+int32(uint32(h)>>9)))) = uint8(dz)
Y:
	dA = *(*int32)(unsafe.Add(a, _consts[72]))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(dA+ca))))
	if cd == 7 {
		goto d
	}
	if cd == 246 {
		goto d
	}
	Fn10053(m, h, 7)
	a = m.M
d:
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(b2)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(b2))) = cu
	m.G0 = z + 16
T:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dB&16 == 0 {
		goto Z
	}
	dC = 0
	dD = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = dD + 1
Z:
	dE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dF = 14
	*(*uint8)(unsafe.Add(a, uint32(c+dE+T*20)+16)) = uint8(dF)
	p = T
	goto j
aa:
	S = ar + 1
	goto e
k:
	if aA != 0 {
		S = aA
		goto e
	}
	goto a
l:
	if base.F64_lt(q, float64(0)) != 0 {
		goto ab
	}
	bZ = 2147483647
ac:
	if base.F64_ne(q, q) != 0 {
		goto ad
	}
	b0 = bZ
ae:
	aA = b0
	goto k
y:
	if B != 5 {
		goto af
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if bx == 0 {
		goto a
	}
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[74]))
	cX = *(*int32)(unsafe.Add(a, uint32(c+cW+F*24)+8))
	L = cX + c + 17
	ar = cV
ag:
	cY = *(*int32)(unsafe.Add(a, uint32(L+-5)))
	if cY != base.I32_trunc_sat_f64_u(g) {
		goto ah
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cZ&255 == 5 {
		goto aa
	}
ah:
	by = ar + 1
	if bx != by {
		L = L + 12
		ar = by
		goto ag
	}
	goto a
c:
	if k == 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = base.F64_add(base.F64_div(base.F64_convert_i32_s(k-cU), float64(20)), float64(1))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aA = base.I32_trunc_sat_f64_s(q)
	goto k
z:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bf&8 != 0 {
		goto ai
	}
	if ah < 1 {
		goto a
	}
	v = u
aj:
	ai = c + v
	cG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cG != e {
		goto ak
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if bg == base.I32_trunc_sat_f64_u(g) {
		k = v
		goto c
	}
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(ai+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(bg)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cq
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d1
	cH = Fn10130(m, b+64, b+48)
	a = m.M
	if cH != 0 {
		k = v
		goto c
	}
ak:
	bh = v + 20
	if bh < a9 {
		v = bh
		goto aj
	}
	goto a
A:
	bc = ba
	goto B
ai:
	if bf&32 == 0 {
		goto al
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d3
	bi = b + 208
	cI = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	ek = *(*float64)(unsafe.Add(a, uint32(b+112)))
	H = bj + base.I32_trunc_sat_f64_u(ek)
	cJ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aj = bj + cJ
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+19)))
	I = ak & 31
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	bl = int32(1) << (uint(ak) % 32)
	if bl < 16 {
		J = cI
		goto m
	}
	if 15 < uint32(I) {
		goto am
	}
	A = base.F64_convert_i32_u(int32(5) << (uint(I) % 32))
an:
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto n
	}
	J = base.I32_trunc_sat_f64_s(A)
m:
	al = int32(int64(aj) + int64(int32(20)<<(uint(ak)%32)))
	if J == 0 {
		goto ao
	}
	base.MemoryFill(m, al, int32(0), J)
ao:
	if bk < 1 {
		goto ap
	}
	K = 0
aq:
	cL = *(*int32)(unsafe.Add(a, uint32(aj+K*20)))
	bm = cL
ar:
	w = bm & int32(int64(int32(2)<<(uint(I)%32))+int64(int32(-1)))
	if bl < 32769 {
		goto as
	}
	bn = 2
	bo = al + int32(uint32(w)>>(uint(bn)%32))*20 + w<<(uint(bn)%32)&12
	cM = *(*int32)(unsafe.Add(a, uint32(bo)))
	if cM != 0 {
		goto o
	}
	bp = K + 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	am = bp
at:
	if am != bk {
		K = am
		goto aq
	}
ap:
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(bi))) = cr
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = cr
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	cP = cO & 223
	*(*uint8)(unsafe.Add(a, uint32(H)+4)) = uint8(cP)
al:
	bs = c + u
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+19)))
	bt = int32(int64(bs) + int64(int32(20)<<(uint(an)%32)))
	bu = e
au:
	x = bu & int32(int64(int32(2)<<(uint(an)%32))+int64(int32(-1)))
	if int32(1)<<(uint(an)%32) < 32769 {
		goto av
	}
	bv = 2
	cQ = *(*int32)(unsafe.Add(a, uint32(bt+int32(uint32(x)>>(uint(bv)%32))*20+x<<(uint(bv)%32)&12)))
	ao = cQ
aw:
	if ao == 0 {
		goto a
	}
	ap = u + -20 + ao*20
	aq = c + ap
	cS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cS != e {
		goto ax
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bw == base.I32_trunc_sat_f64_u(g) {
		k = ap
		goto c
	}
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(aq)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(bw)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cs
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d5
	cT = Fn10130(m, b+96, b+80)
	a = m.M
	if cT != 0 {
		k = ap
		goto c
	}
ax:
	bu = x + 1
	goto au
n:
	cK = Fn10005(m, A)
	a = m.M
	J = cK
	goto m
am:
	A = base.F64_convert_i32_s(int32(10) << (uint(I) % 32))
	goto an
ay:
	br = K + 1
	*(*uint16)(unsafe.Add(a, uint32(bq))) = uint16(br)
	am = br
	goto at
o:
	bm = w + 1
	goto ar
as:
	bq = al + w>>3*20 + w<<1&14
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if cN == 0 {
		goto ay
	}
	goto o
av:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(bt+x>>3*20+x<<1&14))))
	ao = cR
	goto aw
af:
	if F == 1 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[74]))
	bA = F * 24
	bB = bz + bA
	bC = c + bB
	l = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+6)))
	if 11 < uint32(l) {
		goto az
	}
	if l == 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	as = c + c0 + 8
	at = 0
aA:
	c1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if c1 == e {
		goto aB
	}
	bD = at + 1
	if l != bD {
		as = as + 12
		at = bD
		goto aA
	}
	goto a
p:
	dc = *(*int32)(unsafe.Add(a, uint32(c+bW+bA)+8))
	bX = c + dc + R*12
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if bY == base.I32_trunc_sat_f64_u(g) {
		S = R
		goto e
	}
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(bX+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(bY)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ct
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d7
	dd = Fn10130(m, b+144, b+128)
	a = m.M
	if dd == 0 {
		goto a
	}
	S = R
	goto e
aB:
	R = at + 1
	bW = bz
	goto p
az:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	au = n + bB
	bE = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(au)+8))
	N = 32
aC:
	O = N << 1
	if N < l<<1 {
		N = O
		goto aC
	}
	av = N + -1
	if bE != 0 {
		bM = bE
		goto aD
	}
	if uint32(O) < 8193 {
		goto aE
	}
	c2 = Fn10019(m, O, 0)
	a = m.M
	y = c2
g:
	bH = 2147483647
	if uint32(y) < uint32(bH) {
		goto aF
	}
	Q = bH
aG:
	if l < 1 {
		goto aH
	}
	ax = 0
aI:
	c8 = *(*int32)(unsafe.Add(a, uint32(n+bF+8+ax*12)))
	bI = c8
aJ:
	bJ = bI & av
	bK = 1
	bL = n + Q + bJ<<(uint(bK)%32)
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	if c9 != 0 {
		bI = bJ + bK
		goto aJ
	}
	ay = ax + 1
	*(*uint16)(unsafe.Add(a, uint32(bL))) = uint16(ay)
	if ay < l {
		ax = ay
		goto aI
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = Q
	bM = Q
aD:
	bN = n + bM
	bO = e & av
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bN+bO<<1))))
	if bP == 0 {
		goto q
	}
	bQ = bP
	bR = bO
aK:
	bS = bQ & 65535
	da = *(*int32)(unsafe.Add(a, uint32(n+bF+-4+bS*12)))
	if da == e {
		goto aL
	}
	bT = 1
	bU = (bR + bT) & av
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bN+bU<<(uint(bT)%32)))))
	if bV == 0 {
		goto q
	}
	bQ = bV
	bR = bU
	goto aK
r:
	if az == 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, _consts[74]))
	R = az
	bW = db
	goto p
aE:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O)>>3))+uint32(_consts[76]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(bG<<1)+uint32(_consts[77]))))
	aw = bG * 12
	o = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[78])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[79])))
	if uint32(c3) <= uint32(o) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[78]))) = o + P
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[72]))
	c6 = 254
	*(*uint8)(unsafe.Add(a, uint32(c5+int32(uint32(o)>>4)))) = uint8(c6)
	if P == c4 {
		y = o
		goto g
	}
	base.MemoryFill(m, n+o, int32(0), P)
	y = o
	goto g
aM:
	c7 = Fn10019(m, P, 0)
	a = m.M
	y = c7
	goto g
aF:
	Q = y
	goto aG
q:
	az = 0
	goto r
aL:
	az = bS
	goto r
ab:
	bZ = -2147483648
	goto ac
ad:
	b0 = 0
	goto ae
E:
	ch = c + cf
	ci = p << 3
	*(*float64)(unsafe.Add(a, uint32(ch+ci+p&-8+8))) = cw
	*(*uint8)(unsafe.Add(a, uint32(ch+p+ci&-64))) = uint8(aH)
	goto F
s:
	dV = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*uint8)(unsafe.Add(a, uint32(dV+int32(uint32(d)>>4)))) = uint8(dM)
	goto b
J:
	if d&8191 != 0 {
		goto b
	}
	goto s
I:
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[80]))
	aG = dQ + aF*12
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	if dR&8 == dP {
		co = aF
		goto aN
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	co = dS
aN:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	dU = base.I32_rem_u_s(d-co<<13, dT)
	if dU == 0 {
		goto s
	}
	goto b
	goto b
}
func Fn9487(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, eT, c, d, W, b, X, bt, Y, Z, bu, aa, bv, bw, bx, by int32
	var G, bz, ab, ac, bA, H, bB, ad, eU, eV, eW, l, eX, bC, ae, eY int32
	var bD, n, eZ, e0, bE, bF, e1, e2, e3, bG, bH, bI, bJ, e4, e5, bK int32
	var e6, bL, af, bM, bN, bO, f, I, e, ag, bP, ah, g, bQ, ai, bR int32
	var bS, bT, aj, ak, bU, bV, al, am, bW, bX, bY, bZ, an, ao, b0, J int32
	var b1, h, b2, b3, b4, b5, b6, b7, ap, b8, aq, ar, b9, as, ca, cb int32
	var cc, at, au, cd, av, ce, aw, cf, cg, ax, ch, ci, cj, e7, e8, e9 int32
	var o, fa, ck, ay, fb, cl, p, fc, fd, cm, cn, fe, ff, fg, co, cp int32
	var cq, cr, cs, ct, fh, fi, az, K, cu, fj, aA, L, aB, cv, cw, cx int32
	var fk, fl, q, fm, cy, aC, fn, cz, r, fo, fp, cA, cB, fq, fr, fs int32
	var cC, cD, cE, cF, cG, ft, fu, cH, cI, aD, aE, cJ, cK, cL, fv, fw int32
	var s, fx, cM, aF, fy, cN, t, fz, fA, cO, cP, fB, fC, fD, cQ, cR int32
	var cS, cT, fE, fF, cU, aG, i, cV, cW, aH, aI, cX, cY, cZ, c0, c1 int32
	var c2, c3, aJ, N, O, fG, aK, fH, fI, u, fJ, c4, aL, fK, c5, v int32
	var fL, fM, c6, c7, fN, fO, fP, c8, c9, da, db, fQ, fR, dc, P, dd int32
	var de, aM, df, dg, dh, di, fS, aN, dj, dk, aO, aP, aQ, dl, aR, aS int32
	var aT, dm, dn, aU, do, dp, dq, aV, dr, aW, aX, ds, aY, dt, du, dv int32
	var aZ, a0, dw, dx, dy, a1, dz, a2, dA, dB, dC, dD, dE, a3, a4, dF int32
	var dG, a5, a6, dH, dI, a7, dJ, a8, a9, dK, ba, dL, dM, bb, dN, dO int32
	var bc, fT, dP, fU, fV, w, fW, dQ, bd, fX, dR, x, fY, fZ, dS, dT int32
	var f0, f1, f2, dU, dV, dW, dX, f3, f4, dY, Q, dZ, be, d0, bf, d1 int32
	var f5, bg, bh, d2, j, bi, d3, f6, d4, y, d5, d6, d7, d8, d9, ea int32
	var eb, f7, ec, ed, bj, ee, ef, eg, eh, ei, bk, f8, R, S, ej, T int32
	var k, ek, bl, bm, el, em, en, f9, eo, ep, eq, er, es, et, eu, ev int32
	var U, ew, bn, ex int32
	var z, ey, ez, ga, gb, A, eA, eB, gc, gd, bo, B, eC, eD, eE, bp float64
	var C, eF, eG, eH, bq, br, D, eI, eJ, eK, V, bs, E, eL, eM, ge float64
	var gf, gg float64
	var gh, eN, gi, eO, gj, eP, gk, eQ, gl, eR, gm, eS int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eV, e1, e2, e4, e8, fe, ff, fh, fk, fq, fr, ft, fv, fB, fC, fE
	_, _, _, _, _, _, _, _, _, _, _ = fH, fN, fO, fQ, fS, fU, f0, f1, f3, f5, f8
	F = 0
	eT = m.G0
	c = eT - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, _consts[81])) = F
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	W = d + 75588
	b = *(*int32)(unsafe.Add(a, _consts[82]))
	X = F
	bt = F
	Y = F
t:
	Z = X + 1
	bu = int32(*(*int8)(unsafe.Add(a, uint32(W+X))))
	aa = int32(int64(bu&127<<(uint(Y)%32)) | int64(bt))
	if bu < 0 {
		X = Z
		bt = aa
		Y = Y + 7
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = Z
	if aa < 1 {
		f = b
		goto u
	}
	bv = 0
	bw = Z
	bx = b
	by = bv
	G = bv
v:
	bz = 0
	ab = bw
	ac = bz
	bA = bz
w:
	H = ab + 1
	bB = int32(*(*int8)(unsafe.Add(a, uint32(W+ab))))
	ad = int32(int64(bB&127<<(uint(ac)%32)) | int64(bA))
	if bB < 0 {
		ab = H
		ac = ac + 7
		bA = ad
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = H
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(W+H))))
	if l0 != eU {
		bL = H
		af = bx
		goto x
	}
	eV = 0
	eW = m.G0
	l = eW - 16
	m.G0 = l
	eX = *(*int32)(unsafe.Add(a, _consts[82]))
	bC = (eX + 1) << 3
	ae = *(*int32)(unsafe.Add(a, _consts[83]))
	if bC <= ae {
		goto y
	}
	if ae != 0 {
		goto z
	}
	z = float64(4096)
A:
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto b
	}
	bD = base.I32_trunc_sat_f64_s(z)
B:
	n = bD
C:
	if n < bC {
		n = n << 1
		goto C
	}
	Fn8829(m, l, n)
	a = m.M
	gh = *(*int64)(unsafe.Add(a, uint32(l)+8))
	ey = *(*float64)(unsafe.Add(a, uint32(l)))
	ez = *(*float64)(unsafe.Add(a, _consts[84]))
	if base.F64_eq(ez, float64(0)) != 0 {
		goto c
	}
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[82]))
	bE = e0 << 3
	if bE == eZ {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, bF+base.I32_trunc_sat_f64_u(ey), bF+base.I32_trunc_sat_f64_u(ez), bE)
c:
	*(*int64)(unsafe.Add(a, _consts[85])) = gh
	e1 = 0
	*(*float64)(unsafe.Add(a, _consts[84])) = ey
	*(*int32)(unsafe.Add(a, _consts[83])) = n
y:
	eN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eN
	*(*int64)(unsafe.Add(a, uint32(c))) = eN
	m.G0 = l + 16
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[82]))
	ga = *(*float64)(unsafe.Add(a, _consts[84]))
	bG = e3<<3 + base.I32_trunc_sat_f64_u(ga)
	bH = 2147483647
	if uint32(bG) < uint32(bH) {
		goto D
	}
	bI = bH
E:
	bJ = d + bI
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = G + ad + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = G
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[82]))
	bK = e5 + 1
	*(*int32)(unsafe.Add(a, _consts[82])) = bK
	e6 = *(*int32)(unsafe.Add(a, _consts[81]))
	bL = e6
	af = bK
x:
	bM = 1
	bN = bL + bM
	*(*int32)(unsafe.Add(a, _consts[81])) = bN
	bO = by + bM
	if bO != aa {
		bw = bN
		bx = af
		by = bO
		G = ad + G
		goto v
	}
	f = af
u:
	gb = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ne(gb, float64(0)) != 0 {
		goto F
	}
	ex = f - b
G:
	m.G0 = c + 16
	return ex
b:
	eY = Fn10005(m, z)
	a = m.M
	bD = eY
	goto B
z:
	z = base.F64_convert_i32_s(ae)
	goto A
D:
	bI = bG
	goto E
F:
	I = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = I
	e = d + 79124
	ag = I
	bP = I
	ah = I
H:
	g = ah + 1
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(e+ah))))
	ai = int32(int64(bQ&127<<(uint(ag)%32)) | int64(bP))
	if bQ < 0 {
		ag = ag + 7
		bP = ai
		ah = g
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = g
	if ai < 1 {
		bY = g
		goto I
	}
	bR = g
	bS = 0
J:
	bT = 0
	aj = bT
	ak = bR
	bU = bT
K:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(e+ak))))
	al = int32(int64(bV&127<<(uint(aj)%32)) | int64(bU))
	am = ak + 1
	if bV < 0 {
		aj = aj + 7
		ak = am
		bU = al
		goto K
	}
	bW = al + am
	*(*int32)(unsafe.Add(a, _consts[81])) = bW
	bX = bS + 1
	if bX != ai {
		bR = bW
		bS = bX
		goto J
	}
	bY = al + am
I:
	bZ = 0
	an = bZ
	ao = bY
	b0 = bZ
L:
	J = ao + 1
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(e+ao))))
	h = int32(int64(b1&127<<(uint(an)%32)) | int64(b0))
	if b1 < 0 {
		an = an + 7
		ao = J
		b0 = h
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = J
	b2 = f - b
	if 1 <= h {
		goto M
	}
	cK = 0
	cL = f
N:
	fv = 0
	fw = m.G0
	s = fw - 16
	m.G0 = s
	fx = *(*int32)(unsafe.Add(a, _consts[82]))
	cM = (fx + 1) << 3
	aF = *(*int32)(unsafe.Add(a, _consts[83]))
	if cM <= aF {
		goto O
	}
	if aF != 0 {
		goto P
	}
	C = float64(4096)
Q:
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto d
	}
	cN = base.I32_trunc_sat_f64_s(C)
R:
	t = cN
S:
	if t < cM {
		t = t << 1
		goto S
	}
	Fn8829(m, s, t)
	a = m.M
	gk = *(*int64)(unsafe.Add(a, uint32(s)+8))
	eF = *(*float64)(unsafe.Add(a, uint32(s)))
	eG = *(*float64)(unsafe.Add(a, _consts[84]))
	if base.F64_eq(eG, float64(0)) != 0 {
		goto e
	}
	fz = 0
	fA = *(*int32)(unsafe.Add(a, _consts[82]))
	cO = fA << 3
	if cO == fz {
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, cP+base.I32_trunc_sat_f64_u(eF), cP+base.I32_trunc_sat_f64_u(eG), cO)
e:
	*(*int64)(unsafe.Add(a, _consts[85])) = gk
	fB = 0
	*(*float64)(unsafe.Add(a, _consts[84])) = eF
	*(*int32)(unsafe.Add(a, _consts[83])) = t
O:
	eQ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eQ
	*(*int64)(unsafe.Add(a, uint32(c))) = eQ
	m.G0 = s + 16
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[82]))
	eH = *(*float64)(unsafe.Add(a, _consts[84]))
	cQ = fD<<3 + base.I32_trunc_sat_f64_u(eH)
	cR = 2147483647
	if uint32(cQ) < uint32(cR) {
		goto T
	}
	cS = cR
U:
	cT = d + cS
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(cT))) = cK
	fE = 0
	fF = *(*int32)(unsafe.Add(a, _consts[82]))
	cU = fF + 1
	*(*int32)(unsafe.Add(a, _consts[82])) = cU
	aG = cL
	i = cU
	bq = eH
V:
	if b2 < 1 {
		goto f
	}
	cV = i - aG
	if cV < 1 {
		goto f
	}
	cW = 0
	aH = cW
	aI = cW
	cX = i
	br = bq
W:
	cY = d + base.I32_trunc_sat_f64_u(br)
	cZ = 3
	c0 = cY + (aI+b)<<(uint(cZ)%32)
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = cY + (aH+aG)<<(uint(cZ)%32)
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if c3 < c1 {
		goto X
	}
	aJ = c3
Y:
	N = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	fG = base.B2i32(N < O)
	if N < O {
		goto Z
	}
	aK = O
aa:
	if aK < aJ {
		P = cX
		V = br
		goto ab
	}
	fH = 0
	fI = m.G0
	u = fI - 16
	m.G0 = u
	fJ = *(*int32)(unsafe.Add(a, _consts[82]))
	c4 = (fJ + 1) << 3
	aL = *(*int32)(unsafe.Add(a, _consts[83]))
	if c4 <= aL {
		goto ac
	}
	if aL != 0 {
		goto ad
	}
	D = float64(4096)
ae:
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto g
	}
	c5 = base.I32_trunc_sat_f64_s(D)
af:
	v = c5
ag:
	if v < c4 {
		v = v << 1
		goto ag
	}
	Fn8829(m, u, v)
	a = m.M
	gl = *(*int64)(unsafe.Add(a, uint32(u)+8))
	eI = *(*float64)(unsafe.Add(a, uint32(u)))
	eJ = *(*float64)(unsafe.Add(a, _consts[84]))
	if base.F64_eq(eJ, float64(0)) != 0 {
		goto h
	}
	fL = 0
	fM = *(*int32)(unsafe.Add(a, _consts[82]))
	c6 = fM << 3
	if c6 == fL {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, c7+base.I32_trunc_sat_f64_u(eI), c7+base.I32_trunc_sat_f64_u(eJ), c6)
h:
	*(*int64)(unsafe.Add(a, _consts[85])) = gl
	fN = 0
	*(*float64)(unsafe.Add(a, _consts[84])) = eI
	*(*int32)(unsafe.Add(a, _consts[83])) = v
ac:
	eR = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eR
	*(*int64)(unsafe.Add(a, uint32(c))) = eR
	m.G0 = u + 16
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[82]))
	eK = *(*float64)(unsafe.Add(a, _consts[84]))
	c8 = fP<<3 + base.I32_trunc_sat_f64_u(eK)
	c9 = 2147483647
	if uint32(c8) < uint32(c9) {
		goto ah
	}
	da = c9
ai:
	db = d + da
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(db))) = aJ
	fQ = 0
	fR = *(*int32)(unsafe.Add(a, _consts[82]))
	dc = fR + 1
	*(*int32)(unsafe.Add(a, _consts[82])) = dc
	P = dc
	V = eK
ab:
	dd = aI + fG
	if b2 <= dd {
		aM = P
		bs = V
		goto i
	}
	de = aH + base.B2i32(O <= N)
	if de < cV {
		aH = de
		aI = dd
		cX = P
		br = V
		goto W
	}
	aM = P
	bs = V
i:
	df = aM - i
	dg = df << 3
	if dg == 0 {
		goto aj
	}
	dh = d + base.I32_trunc_sat_f64_u(bs)
	di = 3
	base.MemoryCopy(m, dh+b<<(uint(di)%32), dh+i<<(uint(di)%32), dg)
aj:
	fS = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = J
	aN = df + b
	*(*int32)(unsafe.Add(a, _consts[82])) = aN
	if h < 1 {
		d0 = aN
		goto j
	}
	dj = 0
	dk = dj
	aO = J
	aP = dj
	aQ = aN
ak:
	dl = 0
	aR = d + 79126 + aO
	aS = dl
	aT = aO
	dm = dl
al:
	dn = 1
	aU = aT + dn
	do = int32(*(*int8)(unsafe.Add(a, uint32(e+aT))))
	dp = int32(int64(do&127<<(uint(aS)%32)) | int64(dm))
	if do < 0 {
		aR = aR + dn
		aS = aS + 7
		aT = aU
		dm = dp
		goto al
	}
	dq = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = aU
	aV = dq
	dr = dq
	aW = aR
	aX = aU
am:
	ds = 1
	aY = aX + ds
	dt = int32(*(*int8)(unsafe.Add(a, uint32(e+aX))))
	du = int32(int64(dt&127<<(uint(aV)%32)) | int64(dr))
	if dt < 0 {
		aV = aV + 7
		dr = du
		aW = aW + ds
		aX = aY
		goto am
	}
	dv = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = aY
	aZ = dv
	a0 = aW
	dw = dv
	dx = aY
an:
	dy = 1
	a1 = dx + dy
	dz = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	a2 = int32(int64(dz&127<<(uint(aZ)%32)) | int64(dw))
	if dz < 0 {
		aZ = aZ + 7
		a0 = a0 + dy
		dw = a2
		dx = a1
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = g
	dA = dp + dk
	dB = du + dA
	if a2 < 1 {
		a7 = g
		goto ao
	}
	dC = 0
	dD = g
ap:
	dE = 0
	a3 = dE
	a4 = dD
	dF = dE
aq:
	dG = int32(*(*int8)(unsafe.Add(a, uint32(e+a4))))
	a5 = int32(int64(dG&127<<(uint(a3)%32)) | int64(dF))
	a6 = a4 + 1
	if dG < 0 {
		a3 = a3 + 7
		a4 = a6
		dF = a5
		goto aq
	}
	dH = a5 + a6
	*(*int32)(unsafe.Add(a, _consts[81])) = dH
	dI = dC + 1
	if dI != a2 {
		dC = dI
		dD = dH
		goto ap
	}
	a7 = a5 + a6
ao:
	dJ = 0
	a8 = dJ
	a9 = a7
	dK = dJ
	ba = d + 79125 + a7
ar:
	dL = 1
	dM = int32(*(*int8)(unsafe.Add(a, uint32(e+a9))))
	bb = int32(int64(dM&127<<(uint(a8)%32)) | int64(dK))
	dN = a9 + dL
	if dM < 0 {
		a8 = a8 + 7
		a9 = dN
		dK = bb
		ba = ba + dL
		goto ar
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = dN
	if bb < 1 {
		Q = aQ
		goto a
	}
	dO = bb
	bc = ba
as:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if l0 == fT {
		goto at
	}
	dP = dO + -1
	if dP == 0 {
		Q = aQ
		goto a
	}
	dO = dP
	bc = bc + 1
	goto as
M:
	b3 = 0
	b4 = b3
	b5 = b3
au:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[81]))
	ap = b6
	b8 = b6
	aq = b7
	ar = d + 79126 + b7
av:
	b9 = 1
	as = aq + b9
	ca = int32(*(*int8)(unsafe.Add(a, uint32(e+aq))))
	cb = int32(int64(ca&127<<(uint(ap)%32)) | int64(b8))
	if ca < 0 {
		ap = ap + 7
		b8 = cb
		aq = as
		ar = ar + b9
		goto av
	}
	cc = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = as
	at = as
	au = cc
	cd = cc
	av = ar
aw:
	ce = 1
	aw = at + ce
	cf = int32(*(*int8)(unsafe.Add(a, uint32(e+at))))
	cg = int32(int64(cf&127<<(uint(au)%32)) | int64(cd))
	if cf < 0 {
		at = aw
		au = au + 7
		cd = cg
		av = av + ce
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = aw
	ax = av
	ch = aw
ax:
	ci = 1
	cj = ch + ci
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	if e7 < 0 {
		ax = ax + ci
		ch = cj
		goto ax
	}
	e8 = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = cj
	e9 = m.G0
	o = e9 - 16
	m.G0 = o
	fa = *(*int32)(unsafe.Add(a, _consts[82]))
	ck = (fa + 1) << 3
	ay = *(*int32)(unsafe.Add(a, _consts[83]))
	if ck <= ay {
		goto ay
	}
	if ay != 0 {
		goto az
	}
	A = float64(4096)
aA:
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto k
	}
	cl = base.I32_trunc_sat_f64_s(A)
aB:
	p = cl
aC:
	if p < ck {
		p = p << 1
		goto aC
	}
	Fn8829(m, o, p)
	a = m.M
	gi = *(*int64)(unsafe.Add(a, uint32(o)+8))
	eA = *(*float64)(unsafe.Add(a, uint32(o)))
	eB = *(*float64)(unsafe.Add(a, _consts[84]))
	if base.F64_eq(eB, float64(0)) != 0 {
		goto l
	}
	fc = 0
	fd = *(*int32)(unsafe.Add(a, _consts[82]))
	cm = fd << 3
	if cm == fc {
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, cn+base.I32_trunc_sat_f64_u(eA), cn+base.I32_trunc_sat_f64_u(eB), cm)
l:
	*(*int64)(unsafe.Add(a, _consts[85])) = gi
	fe = 0
	*(*float64)(unsafe.Add(a, _consts[84])) = eA
	*(*int32)(unsafe.Add(a, _consts[83])) = p
ay:
	eO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eO
	*(*int64)(unsafe.Add(a, uint32(c))) = eO
	m.G0 = o + 16
	ff = 0
	fg = *(*int32)(unsafe.Add(a, _consts[82]))
	gc = *(*float64)(unsafe.Add(a, _consts[84]))
	co = fg<<3 + base.I32_trunc_sat_f64_u(gc)
	cp = 2147483647
	if uint32(co) < uint32(cp) {
		goto aD
	}
	cq = cp
aE:
	cr = d + cq
	cs = cb + b5
	ct = cg + cs
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[82]))
	az = 1
	K = fi + az
	*(*int32)(unsafe.Add(a, _consts[82])) = K
	cu = b4 + az
	if cu != h {
		b4 = cu
		b5 = ct + az
		goto au
	}
	fj = 0
	gd = *(*float64)(unsafe.Add(a, _consts[84]))
	aA = f + 1
	L = d + f<<3
	aB = fj
	cv = K
	bo = gd
aF:
	cw = base.I32_trunc_sat_f64_u(bo)
	cx = *(*int32)(unsafe.Add(a, uint32(L+cw)))
	if cx <= aB {
		cI = cw
		aD = cv
		bp = bo
		goto aG
	}
	fk = 0
	fl = m.G0
	q = fl - 16
	m.G0 = q
	fm = *(*int32)(unsafe.Add(a, _consts[82]))
	cy = (fm + 1) << 3
	aC = *(*int32)(unsafe.Add(a, _consts[83]))
	if cy <= aC {
		goto aH
	}
	if aC != 0 {
		goto aI
	}
	B = float64(4096)
aJ:
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto m
	}
	cz = base.I32_trunc_sat_f64_s(B)
aK:
	r = cz
aL:
	if r < cy {
		r = r << 1
		goto aL
	}
	Fn8829(m, q, r)
	a = m.M
	gj = *(*int64)(unsafe.Add(a, uint32(q)+8))
	eC = *(*float64)(unsafe.Add(a, uint32(q)))
	eD = *(*float64)(unsafe.Add(a, _consts[84]))
	if base.F64_eq(eD, float64(0)) != 0 {
		goto n
	}
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[82]))
	cA = fp << 3
	if cA == fo {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, cB+base.I32_trunc_sat_f64_u(eC), cB+base.I32_trunc_sat_f64_u(eD), cA)
n:
	*(*int64)(unsafe.Add(a, _consts[85])) = gj
	fq = 0
	*(*float64)(unsafe.Add(a, _consts[84])) = eC
	*(*int32)(unsafe.Add(a, _consts[83])) = r
aH:
	eP = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eP
	*(*int64)(unsafe.Add(a, uint32(c))) = eP
	m.G0 = q + 16
	fr = 0
	fs = *(*int32)(unsafe.Add(a, _consts[82]))
	eE = *(*float64)(unsafe.Add(a, _consts[84]))
	cC = base.I32_trunc_sat_f64_u(eE)
	cD = fs<<3 + cC
	cE = 2147483647
	if uint32(cD) < uint32(cE) {
		goto aM
	}
	cF = cE
aN:
	cG = d + cF
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = cx + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = aB
	ft = 0
	fu = *(*int32)(unsafe.Add(a, _consts[82]))
	cH = fu + 1
	*(*int32)(unsafe.Add(a, _consts[82])) = cH
	cI = cC
	aD = cH
	bp = eE
aG:
	aE = *(*int32)(unsafe.Add(a, uint32(L+cI+4)))
	cJ = aE + 1
	if 1114110 < aE {
		goto aO
	}
	if aA < f+h {
		aA = aA + 1
		L = L + 8
		aB = cJ
		cv = aD
		bo = bp
		goto aF
	}
aO:
	if 1114110 < aE {
		aG = K
		i = aD
		bq = bp
		goto V
	}
	cK = cJ
	cL = K
	goto N
k:
	fb = Fn10005(m, A)
	a = m.M
	cl = fb
	goto aB
az:
	A = base.F64_convert_i32_s(ay)
	goto aA
aD:
	cq = co
	goto aE
m:
	fn = Fn10005(m, B)
	a = m.M
	cz = fn
	goto aK
aI:
	B = base.F64_convert_i32_s(aC)
	goto aJ
aM:
	cF = cD
	goto aN
d:
	fy = Fn10005(m, C)
	a = m.M
	cN = fy
	goto R
P:
	C = base.F64_convert_i32_s(aF)
	goto Q
T:
	cS = cQ
	goto U
f:
	aM = i
	bs = bq
	goto i
X:
	aJ = c1
	goto Y
Z:
	aK = N
	goto aa
g:
	fK = Fn10005(m, D)
	a = m.M
	c5 = fK
	goto af
ad:
	D = base.F64_convert_i32_s(aL)
	goto ae
ah:
	da = c8
	goto ai
j:
	bf = d0 - b
	d1 = bf + b
	if bf < 2 {
		goto aP
	}
	f5 = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	gf = *(*float64)(unsafe.Add(a, _consts[84]))
	bh = base.I32_trunc_sat_f64_u(gf)
	d2 = bg + bh
	j = b + 1
aQ:
	bi = j << 3
	d3 = d2 + bi
	f6 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if j <= b {
		bj = bi
		goto o
	}
	y = bi
	d5 = j + -1
aR:
	d6 = d2 + y
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+-8)))
	if d7 <= d4 {
		bj = y
		goto o
	}
	d8 = bh + y
	d9 = 2147483647
	if uint32(d8) < uint32(d9) {
		goto aS
	}
	ea = d9
aT:
	eb = bg + ea
	f7 = *(*int32)(unsafe.Add(a, uint32(d6+-4)))
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = f7
	*(*int32)(unsafe.Add(a, uint32(eb))) = d7
	ec = y + -8
	ed = d5 + -1
	if b <= ed {
		y = ec
		d5 = ed
		goto aR
	}
	bj = ec
o:
	ee = bj + bh
	ef = 2147483647
	if uint32(ee) < uint32(ef) {
		goto aU
	}
	eg = ef
aV:
	eh = bg + eg
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = f6
	*(*int32)(unsafe.Add(a, uint32(eh))) = d4
	ei = j + 1
	if ei < j {
		goto aW
	}
	bk = ei
aX:
	if bk < d1 {
		j = bk
		goto aQ
	}
aP:
	if bf < 1 {
		bn = b
		goto aY
	}
	f8 = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	gg = *(*float64)(unsafe.Add(a, _consts[84]))
	S = base.I32_trunc_sat_f64_u(gg)
	ej = R + S
	T = R + (S + b<<3)
	k = b
	ek = b
aZ:
	bl = k << 3
	bm = *(*int32)(unsafe.Add(a, uint32(T+4)))
	el = *(*int32)(unsafe.Add(a, uint32(T)))
	if k <= b {
		goto p
	}
	em = *(*int32)(unsafe.Add(a, uint32(ej+bl+-4)))
	if em+1 < el {
		goto p
	}
	if bm <= em {
		U = k
		goto q
	}
	en = bl + -8
	f9 = *(*int32)(unsafe.Add(a, uint32(ej+en)))
	eo = en + S
	ep = 2147483647
	if uint32(eo) < uint32(ep) {
		goto a0
	}
	eq = ep
a1:
	er = R + eq
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(er))) = f9
	U = k
q:
	ew = ek + 1
	if ew < d1 {
		T = T + 8
		k = U
		ek = ew
		goto aZ
	}
	bn = U
aY:
	*(*int32)(unsafe.Add(a, _consts[82])) = bn
	ex = bn - b
	goto G
a2:
	d0 = Q
	goto j
a:
	*(*int32)(unsafe.Add(a, _consts[81])) = a1
	dZ = aP + 1
	if dZ < aP {
		goto a3
	}
	be = dZ
a4:
	if be < h {
		dk = dB + 1
		aO = a1
		aP = be
		aQ = Q
		goto ak
	}
	goto a2
at:
	fU = 0
	fV = m.G0
	w = fV - 16
	m.G0 = w
	fW = *(*int32)(unsafe.Add(a, _consts[82]))
	dQ = (fW + 1) << 3
	bd = *(*int32)(unsafe.Add(a, _consts[83]))
	if dQ <= bd {
		goto a5
	}
	if bd != 0 {
		goto a6
	}
	E = float64(4096)
a7:
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto r
	}
	dR = base.I32_trunc_sat_f64_s(E)
a8:
	x = dR
a9:
	if x < dQ {
		x = x << 1
		goto a9
	}
	Fn8829(m, w, x)
	a = m.M
	gm = *(*int64)(unsafe.Add(a, uint32(w)+8))
	eL = *(*float64)(unsafe.Add(a, uint32(w)))
	eM = *(*float64)(unsafe.Add(a, _consts[84]))
	if base.F64_eq(eM, float64(0)) != 0 {
		goto s
	}
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[82]))
	dS = fZ << 3
	if dS == fY {
		goto s
	}
	dT = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dT+base.I32_trunc_sat_f64_u(eL), dT+base.I32_trunc_sat_f64_u(eM), dS)
s:
	*(*int64)(unsafe.Add(a, _consts[85])) = gm
	f0 = 0
	*(*float64)(unsafe.Add(a, _consts[84])) = eL
	*(*int32)(unsafe.Add(a, _consts[83])) = x
a5:
	eS = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eS
	*(*int64)(unsafe.Add(a, uint32(c))) = eS
	m.G0 = w + 16
	f1 = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[82]))
	ge = *(*float64)(unsafe.Add(a, _consts[84]))
	dU = f2<<3 + base.I32_trunc_sat_f64_u(ge)
	dV = 2147483647
	if uint32(dU) < uint32(dV) {
		goto ba
	}
	dW = dV
bb:
	dX = d + dW
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(dX))) = dA
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, _consts[82]))
	dY = f4 + 1
	*(*int32)(unsafe.Add(a, _consts[82])) = dY
	Q = dY
	goto a
r:
	fX = Fn10005(m, E)
	a = m.M
	dR = fX
	goto a8
a6:
	E = base.F64_convert_i32_s(bd)
	goto a7
ba:
	dW = dU
	goto bb
a3:
	be = 2147483647
	goto a4
aS:
	ea = d8
	goto aT
aU:
	eg = ee
	goto aV
aW:
	bk = 2147483647
	goto aX
p:
	es = bl + S
	et = 2147483647
	if uint32(es) < uint32(et) {
		goto bc
	}
	eu = et
bd:
	ev = R + eu
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(ev))) = el
	U = k + 1
	goto q
a0:
	eq = eo
	goto a1
bc:
	eu = es
	goto bd
}
func Fn9657(m *base.Module, l0 int32) {
	b := m.M
	var O, a, P, Q, o, p, i, R, j, S, T, U, V, W, X, Y int32
	var q, e, r, k, Z, aa, ab, s, ac, ad, t, f, u, l, ae, af int32
	var ag, v, ah, ai, aj, ak, al, am, an, ao int32
	var c, w, x, ap, aq, ar, as, y, z, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, g, aN, aO int64
	var aP, aQ, A, B, aR, C, aS, aT, aU, n, aV, h, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, D, E, bc, F int64
	var bd, be, bf, G, H, bg, bh, I, J, K, L, bi, bj, bk, bl, bm int64
	var bn int64
	var d, N, bo, bp, bq, br float64
	_ = S
	O = m.G0
	a = O - 2720
	m.G0 = a
	if 33030144 <= uint32(a+640) {
		goto h
	}
	P = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(P-(a+640)) < 131073 {
		goto h
	}
	Fn8678(m, a+640)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	o = 0
	p = Fn10106(m, o, 2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(p)
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, uint32(p+i))) = o
	w = 4697495960308154368
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = x
	ap = *(*int64)(unsafe.Add(b, _consts[86]))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ap
	aq = *(*int64)(unsafe.Add(b, _consts[87]))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = w
	Fn9644(m, a+624, a+400, a+384)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+632))
	S = base.B2i32(j&-129 != 67)
	d = float64(0)
p:
	if j == 72 {
		goto q
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = as
	Fn9872(m, a+2704, a+368)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	y = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*float64)(unsafe.Add(b, uint32(a)+2688)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = y
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = N
	z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = z
	if y != z {
		goto r
	}
	if base.F64_lt(d, N) != 0 {
		goto i
	}
j:
	m.G0 = a + 2720
	return
a:
	return
b:
	n = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = n
	aV = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aV
	if n == 0 {
		goto k
	}
	if n != 7 {
		goto s
	}
	bq = *(*float64)(unsafe.Add(b, uint32(a)+560))
	if base.I32_trunc_sat_f64_u(bq) == 0 {
		goto k
	}
s:
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = d
	if j != 72 {
		goto t
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto l
	}
	f = base.I32_trunc_sat_f64_u(d)
u:
	if 2147483646 < uint32(f) {
		goto m
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto m
	}
	br = *(*float64)(unsafe.Add(b, uint32(a)+624))
	u = base.I32_trunc_sat_f64_u(br)
	l = i + u
	ae = *(*int32)(unsafe.Add(b, uint32(l)))
	if uint32(ae) <= uint32(f) {
		goto c
	}
	af = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if uint32(af) <= uint32(f) {
		goto c
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l)+4))
	h = *(*int64)(unsafe.Add(b, uint32(i+ag+f<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = h
d:
	E = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = E
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bc
	if base.I32_wrap_i64(E) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = base.F64_convert_i32_u(u)
	F = 72
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = F
	bd = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bd
	Fn9424(m, a+512, a+112, f)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
w:
	be = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bf
e:
	G = 4697488298086498304
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = H
	bg = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = H
	Fn9879(m, a+2704, a+96, a+80)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = J
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = K
	L = 1
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = L
	bi = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = I
	Fn9874(m, a+480, a+64, a+48, a+32)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a))) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bn
	Fn9643(m, a+2704, a+16, a)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto p
x:
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = 1
	aL = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aM
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto n
	}
	e = base.I32_trunc_sat_f64_u(d)
y:
	if 2147483646 < uint32(e) {
		goto o
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto o
	}
	bp = *(*float64)(unsafe.Add(b, uint32(a)+624))
	r = base.I32_trunc_sat_f64_u(bp)
	k = i + r
	Z = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(Z) <= uint32(e) {
		goto f
	}
	aa = *(*int32)(unsafe.Add(b, uint32(k)+8))
	if uint32(aa) <= uint32(e) {
		goto f
	}
	ab = *(*int32)(unsafe.Add(b, uint32(k)+4))
	g = *(*int64)(unsafe.Add(b, uint32(i+ab+e<<3)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = g
g:
	B = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = B
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aR
	if base.I32_wrap_i64(B) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = base.F64_convert_i32_u(r)
	C = 72
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = C
	aS = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aS
	Fn9424(m, a+560, a+224, e)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
A:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aU
	goto b
q:
	bo = *(*float64)(unsafe.Add(b, uint32(a)+624))
	Y = *(*int32)(unsafe.Add(b, uint32(i+base.I32_trunc_sat_f64_u(bo))))
	if base.F64_lt(d, base.F64_convert_i32_u(Y)) != 0 {
		goto x
	}
	goto j
i:
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = d
	ax = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ay
	if j&-129 != 67 {
		goto B
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aC
	Fn9060(m, a+2704, a+288, a+272)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aE
	goto b
r:
	at = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aw
	U = Fn10149(m, a+352, a+336)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != -1 {
		goto j
	}
	goto i
B:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aI
	Fn9878(m, a+2704, a+320, a+304)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aK
	goto b
n:
	if base.F64_gt(d, float64(0)) != 0 {
		goto C
	}
	q = 0
D:
	e = q
	goto y
C:
	q = -1
	goto D
f:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = A
	goto g
o:
	aN = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aQ
	Fn9878(m, a+576, a+256, a+240)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
z:
	if g&4398046511104 != 0 {
		s = a + 2704
		*(*int64)(unsafe.Add(b, uint32(s)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
c:
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = D
	goto d
k:
	Fn10017(m, 42, 1110960)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if j&-129 != 67 {
		goto E
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = a3
	Fn9060(m, a+2704, a+176, a+160)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a5
	goto e
l:
	if base.F64_gt(d, float64(0)) != 0 {
		goto F
	}
	t = 0
G:
	f = t
	goto u
F:
	t = -1
	goto G
m:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aZ
	Fn9878(m, a+528, a+144, a+128)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
v:
	if h&4398046511104 != 0 {
		v = a + 2704
		*(*int64)(unsafe.Add(b, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
E:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a9
	Fn9878(m, a+2704, a+208, a+192)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bb
	goto e
}
