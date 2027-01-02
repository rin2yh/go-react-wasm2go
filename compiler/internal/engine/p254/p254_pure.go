package p254

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p253"
	"unsafe"
)

func Fn403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Z, b, aa, ab, p, d, ac, A, ad, B, ae, af, f, ag, ah, ai int32
	var aj, ak, al int32
	var g, am, an, C, k, ao, D, ap, aq, ar, as, at, E, au, q, r int64
	var av, s, aw, l, F, G, H, ax, t, n, I, J, K, ay, u, L int64
	var N, O, az, v, aA, aB, aC, aD, aE, aF, aG, aH, aI, w, aJ, o int64
	var P, Q, R, aK, x, S, T, U, aL, y, V, W, X, Y, aM, z int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, e, a1, a2, a3, h, c, a4, i, j float64
	Z = m.G0
	b = Z - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aa-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	aZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+400, 3)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = p + base.I32_trunc_sat_f64_u(a0)
	ac = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ac)
	A = base.I32_wrap_i64(C)
	if A != 0 {
		goto o
	}
	k = 7
p:
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(k)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ao)
	if A != 0 {
		goto q
	}
	e = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681799675907407872
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a1
	ad = 3
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ad)
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[1])))
	if B != 0 {
		goto s
	}
	ae = Fn10115(m, 183424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ae)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9394(m, b+352, b+192, 2169744, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
t:
	f = p + l1
	a2 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	E = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn10157(m, b+352, b+160, 102784, 2784120)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	av = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	a3 = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 368, 2784192)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	F = s + -1
	if 3 < uint64(F) {
		goto b
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto u
	}
	G = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(G) {
		goto v
	}
	H = G
w:
	t = H
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	n = *(*int64)(unsafe.Add(a, uint32(b)+440))
	I = n + -1
	if 3 < uint64(I) {
		goto c
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto x
	}
	J = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(J) {
		goto y
	}
	K = J
z:
	u = K
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674354320
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	L = k + -1
	if 3 < uint64(L) {
		goto d
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto A
	}
	N = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(N) {
		goto B
	}
	O = N
C:
	v = O
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	a4 = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a4
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn10157(m, b+352, b+80, 127912, 2784264)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
	P = w + -1
	if 3 < uint64(P) {
		goto e
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto D
	}
	Q = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(Q) {
		goto E
	}
	R = Q
F:
	x = R
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	S = n + -1
	if 3 < uint64(S) {
		goto f
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto G
	}
	T = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(T) {
		goto H
	}
	U = T
I:
	y = U
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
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
		goto J
	}
	X = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(X) {
		goto K
	}
	Y = X
L:
	z = Y
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto M
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn10004(m, l0, b+16, b)
	a = m.M
N:
	m.G0 = b + 2496
	return
a:
	return
o:
	k = C
	goto p
q:
	e = aZ
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto t
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
u:
	if base.F64_ge(h, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
O:
	ax = Fn9997(m, h)
	a = m.M
	t = ax
	goto i
v:
	H = 9221120237041090560
	goto w
c:
	u = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
x:
	if base.F64_ge(c, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
P:
	ay = Fn9997(m, c)
	a = m.M
	u = ay
	goto j
y:
	K = 9221120237041090560
	goto z
d:
	v = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
A:
	if base.F64_ge(e, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
Q:
	az = Fn9997(m, e)
	a = m.M
	v = az
	goto k
B:
	O = 9221120237041090560
	goto C
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
D:
	if base.F64_ge(i, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
R:
	aK = Fn9997(m, i)
	a = m.M
	x = aK
	goto l
E:
	R = 9221120237041090560
	goto F
f:
	y = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
G:
	if base.F64_ge(c, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
S:
	aL = Fn9997(m, c)
	a = m.M
	y = aL
	goto m
H:
	U = 9221120237041090560
	goto I
g:
	z = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
J:
	if base.F64_ge(j, float64(0)) == 0 {
		goto T
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
T:
	aM = Fn9997(m, j)
	a = m.M
	z = aM
	goto n
K:
	Y = 9221120237041090560
	goto L
M:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto N
}
func Fn549(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, n, k, d, g, T, p, U, V, q, h, W, r int32
	var X, Y, s, i, Z, t, aa, ab, u, j, ac, v, ad, ae, w, e int32
	var x, af, ag, l, y, c, z, o, A, ah, ai, aj, ak int32
	var f, B, al, am, an, ao, C, ap, aq, ar, as, D, at, au, av, aw int64
	var E, ax, ay, az, aA, F, aB, aC, aD, G, aE, aF, H, I, aG, aH int64
	var aI, J int64
	var K, L, N, O, P, aJ, aK float64
	Q = m.G0
	b = Q - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(R-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	n = 2
	k = Fn10114(m, l1, n)
	a = m.M
	Fn9120(m, b+368, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = d + base.I32_trunc_sat_f64_u(K)
	T = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(T)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694893416285208576
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694893278846255104
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(n)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	if p != 0 {
		goto c
	}
	U = Fn10115(m, 773728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(U)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	Fn9394(m, b+272, b+176, 2512032, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	q = 2
	Fn9120(m, b+352, q)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+352))
	h = d + base.I32_trunc_sat_f64_u(L)
	W = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(W)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4694893416285208576
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694893759882592256
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	if r != 0 {
		goto e
	}
	X = Fn10115(m, 773776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(X)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	Fn9394(m, b+272, b+144, 2512104, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	as = *(*int64)(unsafe.Add(a, uint32(b)+360))
	s = 2
	Fn9120(m, b+336, s)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+336))
	i = d + base.I32_trunc_sat_f64_u(N)
	Z = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(Z)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694893416285208576
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694894172199452672
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if t != 0 {
		goto g
	}
	aa = Fn10115(m, 773824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(aa)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	at = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	Fn9394(m, b+272, b+112, 2512176, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	u = 2
	Fn9120(m, b+320, u)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+320))
	j = d + base.I32_trunc_sat_f64_u(O)
	ac = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694893416285208576
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694894172199452672
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if v != 0 {
		goto i
	}
	ad = Fn10115(m, 773856)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ad)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	Fn9394(m, b+272, b+80, 2512248, b+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
j:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	w = 4
	Fn9120(m, b+304, w)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(P)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = K
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = N
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = O
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if x != 0 {
		goto k
	}
	af = Fn10115(m, 773888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(af)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	Fn9394(m, b+272, b+48, 2512320, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
l:
	l = d + k
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = P
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto m
	}
	Fn10056(m, k)
	a = m.M
m:
	y = 28
	Fn9120(m, b+272, y)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aF
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aJ)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694895409150033920
	H = 4694895271711080448
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694895546588987392
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410372432084029
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	z = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4694895684027940864
	o = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4694864210507595776
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4694895890186371072
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4694896027625324544
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4694896233783754752
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4694896371222708224
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4694896508661661696
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4694896646100615168
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4694896783539568640
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4694897058417475584
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = -4340410370284633149
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4694897333295382528
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4694897539453812736
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if A != 0 {
		goto n
	}
	ah = Fn10115(m, 774216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(ah)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	aG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	Fn9394(m, b+272, b+16, 2512392, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
o:
	aK = *(*float64)(unsafe.Add(a, uint32(b)+368))
	J = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = aK
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto p
	}
	Fn10056(m, k)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = Fn10113(m, aj+6515, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ak)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(p)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(r)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(t)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(v)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto o
}
func Fn560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, B, o, d, ad, C, ae, af, e, ag, ah, ai, aj int32
	var ak, al int32
	var f, D, E, p, am, an, q, ao, F, ap, aq, ar, as, at, G, au int64
	var r, s, av, t, aw, k, H, I, J, ax, u, l, K, L, N, ay int64
	var v, O, P, Q, az, w, aA, aB, aC, aD, aE, aF, aG, aH, aI, x int64
	var aJ, n, R, S, T, aK, y, U, V, W, aL, z, X, Y, Z, aM int64
	var A, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var g, aZ, a0, a1, a2, h, c, a3, i, j float64
	aa = m.G0
	b = aa - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ab-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(D) != 0 {
		p = D
		goto o
	}
	E = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	p = E
o:
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = 3
	Fn9120(m, b+400, B)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aZ)
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682107539163185152
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	if C != 0 {
		goto p
	}
	ae = Fn10115(m, 196064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ae)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9394(m, b+352, b+192, 2182128, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
q:
	e = o + l1
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn10157(m, b+352, b+160, 107264, 2833440)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	av = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	Fn10157(m, b+352, b+144, 111736, 2833512)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	H = t + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	I = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(I) {
		goto s
	}
	J = I
t:
	u = J
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	K = l + -1
	if 3 < uint64(K) {
		goto c
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	L = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(L) {
		goto v
	}
	N = L
w:
	v = N
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	O = q + -1
	if 3 < uint64(O) {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	P = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(P) {
		goto y
	}
	Q = P
z:
	w = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a3
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn10157(m, b+352, b+80, 127168, 2833584)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
	R = x + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	S = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(S) {
		goto B
	}
	T = S
C:
	y = T
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	U = l + -1
	if 3 < uint64(U) {
		goto f
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	V = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(V) {
		goto E
	}
	W = V
F:
	z = W
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674227520
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = p + -1
	if 3 < uint64(X) {
		goto g
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto G
	}
	Y = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(Y) {
		goto H
	}
	Z = Y
I:
	A = Z
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto J
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn10004(m, l0, b+16, b)
	a = m.M
K:
	m.G0 = b + 2496
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(C)
	goto q
b:
	u = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
r:
	if base.F64_ge(h, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	ax = Fn9997(m, h)
	a = m.M
	u = ax
	goto i
s:
	J = 9221120237041090560
	goto t
c:
	v = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
u:
	if base.F64_ge(c, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	ay = Fn9997(m, c)
	a = m.M
	v = ay
	goto j
v:
	N = 9221120237041090560
	goto w
d:
	w = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
x:
	if base.F64_ge(g, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	az = Fn9997(m, g)
	a = m.M
	w = az
	goto k
y:
	Q = 9221120237041090560
	goto z
e:
	y = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
A:
	if base.F64_ge(i, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	aK = Fn9997(m, i)
	a = m.M
	y = aK
	goto l
B:
	T = 9221120237041090560
	goto C
f:
	z = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
D:
	if base.F64_ge(c, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	aL = Fn9997(m, c)
	a = m.M
	z = aL
	goto m
E:
	W = 9221120237041090560
	goto F
g:
	A = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
G:
	if base.F64_ge(j, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
Q:
	aM = Fn9997(m, j)
	a = m.M
	A = aM
	goto n
H:
	Z = 9221120237041090560
	goto I
J:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto K
}
func Fn1198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var L, a, N, O, P, Q, R, g, q, h, r, k, f, s, S, T int32
	var t, U, V, W, X, Y, Z, u, v, aa, ab, w, ac, ad, ae, af int32
	var ag, ah int32
	var c, ai, aj, ak, al, d, am, l, x, an, ao, n, y, ap, aq, z int64
	var ar, as, at, au, av, aw, i, ax, ay, az, aA, aB, aC, A, aD, aE int64
	var B, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, C, aQ, j, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, D, E, o, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, F, e, G, H, ba, bb, bc, bd int64
	var be, bf, bg, I, bh, p, J, K, bi float64
	L = m.G0
	a = L - 2896
	m.G0 = a
	if 33030144 <= uint32(a+848) {
		goto c
	}
	N = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(N-(a+848)) < 131073 {
		goto c
	}
	Fn8678(m, a+848)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	ai = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aj
	Fn9551(m, a+832, a+432)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = al
	Fn9551(m, a+704, a+416)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	be = *(*float64)(unsafe.Add(b, uint32(a)+704))
	q = base.I32_trunc_sat_f64_u(be)
	h = g + q
	r = *(*int32)(unsafe.Add(b, uint32(h)))
	if r < 1 {
		goto d
	}
	bf = *(*float64)(unsafe.Add(b, uint32(a)+832))
	k = g
	f = R
	s = r
i:
	if uint32(s) <= uint32(f) {
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if uint32(S) <= uint32(f) {
		goto b
	}
	T = *(*int32)(unsafe.Add(b, uint32(h)+4))
	d = *(*int64)(unsafe.Add(b, uint32(k+T)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto j
	}
	p = base.F64_reinterpret_i64(d)
	n = 1
e:
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = n
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = p
	V = *(*int32)(unsafe.Add(b, uint32(g+base.I32_trunc_sat_f64_u(bf))+12))
	if V == 0 {
		goto k
	}
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = y
	ap = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aq
	z = 4686342033319657472
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = y
	Fn9303(m, a+784, a+384, a+368, -24988550)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aw
	Fn9870(m, a+800, a+352, a+336, a+320)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
l:
	A = *(*int64)(unsafe.Add(b, uint32(a)+808))
	if 1 < uint64(A+-1) {
		goto m
	}
	J = *(*float64)(unsafe.Add(b, uint32(a)+800))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto f
	}
g:
	aF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aG
	Fn10155(m, a+704, a+240, 487344, 4347672, 1)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if aJ&4294967167 != 67 {
		goto n
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aL
o:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aP
	w = g + l1
	bi = *(*float64)(unsafe.Add(b, uint32(w)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = bi
	C = int64(*(*uint8)(unsafe.Add(b, uint32(w)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = C
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aQ
	Fn10157(m, a+736, a+208, 487128, 4347744)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	aR = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aW
	Fn9876(m, a+720, a+192, a+176, a+160, a+144)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+728))
	if aX&4294967167 != 67 {
		goto p
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aZ
h:
	D = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = E
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = 4687006138342834176
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = 4692116530949783552
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = 4692117493022457856
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = o
	Fn10143(m, a+688, 5, a+512)
	b = m.M
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	a7 = *(*int64)(unsafe.Add(b, uint32(l2)))
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a6
	Fn9870(m, a+672, a+112, a+96, a+80)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = F
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = e
	G = 7
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = e
	H = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	ba = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bb
	Fn9118(m, a+496, a+64, a+48, a+32, a+16)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a))) = bd
	Fn10015(m, a)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	B = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(b, uint32(l0))) = B
	m.G0 = a + 2896
	return
b:
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = base.F64_convert_i32_u(q)
	x = 72
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = x
	an = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = an
	Fn9424(m, a+704, a+400, f)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+712))
	bh = *(*float64)(unsafe.Add(b, uint32(a)+704))
	p = bh
	n = ao
	goto e
j:
	if d&4398046511104 == 0 {
		goto q
	}
	t = a + 704
	*(*int64)(unsafe.Add(b, uint32(t)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	am = *(*int64)(unsafe.Add(b, uint32(a)+712))
	bg = *(*float64)(unsafe.Add(b, uint32(a)+704))
	I = bg
	l = am
r:
	if base.I32_wrap_i64(l) != 0 {
		p = I
		n = l
		goto e
	}
	goto b
q:
	I = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	l = int64(uint64(d)>>43) & 255
	goto r
k:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = i
	ax = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = i
	Fn8730(m, a+704, a+304, a+288, a+272)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aC
	goto l
f:
	u = f + 1
	v = *(*int32)(unsafe.Add(b, uint32(h)))
	if u < v {
		k = k + 8
		f = u
		s = v
		goto i
	}
	goto d
m:
	if A == 0 {
		goto g
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aE
	Z = Fn10003(m, a+256)
	b = m.M
	if Z == 0 {
		goto g
	}
	goto f
n:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aN
	Fn9072(m, a+704, a+224)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto o
p:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a1
	Fn9072(m, a+592, a+128)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1291(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, O, P, q, d, f, Q, g, n, R, r, s, t, S, T int32
	var U, u, h, V, i, o, W, v, w, x, X, j, y, Y, Z, aa int32
	var z, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, p, an int32
	var c, ao, ap, aq, ar, A, B, as, at, C, au, av, aw, ax, ay, az int64
	var aA, aB, e, D, aC, aD, aE, aF, aG, aH, aI, aJ, k, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, E, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, a3, a4, a5, a6, a7, a8, a9, l, ba, bb, bc, bd, be, bf, F int64
	var bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, G, H, bq, br, bs, I, J, K, L float64
	N = m.G0
	b = N - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(O-(b+624)) < 131073 {
		goto d
	}
	Fn8678(m, b+624)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	c = 0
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
	q = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao == 7 {
		goto m
	}
	f = q
n:
	if f == 0 {
		g = q
		goto o
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = Q
o:
	if g == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[11])))
	if int32(uint32(n)>>16) != g {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	r = d + R
	s = n & 65535
	t = s << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ap
	bp = *(*float64)(unsafe.Add(a, uint32(r+t+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bp
p:
	A = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	Fn9881(m, b+496, b+416, b+400)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(C+-1) {
		goto q
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+496))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) != 1 {
		goto b
	}
	j = l2
f:
	e = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	D = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	if e == 0 {
		goto g
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+608))
	y = base.I32_trunc_sat_f64_u(bs)
	if e != 7 {
		goto r
	}
	if y == 0 {
		goto g
	}
r:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = Fn10113(m, Z+3633, Y)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(aa)
	z = base.I32_wrap_i64(e)
	if z == 81 {
		goto s
	}
	if z != 72 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+y)+12))
	if ab == 0 {
		goto u
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	Fn10157(m, b+544, b+208, 296120, 4150680)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	Fn9870(m, b+560, b+192, b+176, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
v:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aP
h:
	F = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(F+-1) {
		goto w
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+576))
	L = float64(0)
	p = base.F64_gt(K, L) | base.F64_lt(K, L)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_s(p)
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if an == 0 {
		goto x
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	Fn10004(m, l0, b+16, b)
	a = m.M
y:
	m.G0 = b + 2672
	return
a:
	return
m:
	f = base.I32_trunc_sat_f64_u(bo)
	goto n
e:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	Fn9162(m, b+512, b+432, 106808, 4149672)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto p
b:
	u = 0
	bq = *(*float64)(unsafe.Add(a, uint32(l2)))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aw == 7 {
		goto z
	}
	h = u
A:
	if h == 0 {
		i = u
		goto B
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = V
B:
	if i == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[12])))
	if int32(uint32(o)>>16) != i {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	v = d + W
	w = o & 65535
	x = w << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ax
	br = *(*float64)(unsafe.Add(a, uint32(v+x+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = br
C:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aB
	j = b + 576
	goto f
q:
	if C == 0 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = av
	U = Fn10003(m, b+384)
	a = m.M
	if U != 0 {
		j = l2
		goto f
	}
	goto b
z:
	h = base.I32_trunc_sat_f64_u(bq)
	goto A
j:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	Fn9162(m, b+512, b+368, 428544, 4149744)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto C
k:
	be = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bf
	goto h
c:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
	ba = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	Fn9626(m, b+560, b+256, b+240, b+224)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto k
g:
	Fn10017(m, 42, 97192)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	Fn10157(m, b+528, b+96, 296120, 6234720)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	Fn9870(m, b+576, b+80, b+64, b+48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto h
s:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	Fn8778(m, b+464, b+352)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(E+-1) {
		goto D
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+464))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto l
	}
	goto c
u:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	aK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	Fn8725(m, b+560, b+144, b+128, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto v
l:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	Fn10157(m, b+544, b+320, 296120, 4150752)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	Fn9870(m, b+560, b+304, b+288, b+272)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto k
D:
	if E == 0 {
		goto c
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	af = Fn10003(m, b+336)
	a = m.M
	if af == 0 {
		goto c
	}
	goto l
w:
	if base.B2i32(F == 0) != 0 {
		p = 0
		goto i
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	am = Fn10003(m, b+32)
	a = m.M
	p = am
	goto i
x:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto y
}
func Fn1505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, B, o, d, ad, C, ae, af, e, ag, ah, ai, aj int32
	var ak, al int32
	var f, D, E, p, am, an, q, ao, F, ap, aq, ar, as, at, G, au int64
	var r, s, av, t, aw, k, H, I, J, ax, u, l, K, L, N, ay int64
	var v, O, P, Q, az, w, aA, aB, aC, aD, aE, aF, aG, aH, aI, x int64
	var aJ, n, R, S, T, aK, y, U, V, W, aL, z, X, Y, Z, aM int64
	var A, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var g, aZ, a0, a1, a2, h, c, a3, i, j float64
	aa = m.G0
	b = aa - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ab-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(D) != 0 {
		p = D
		goto o
	}
	E = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	p = E
o:
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = 3
	Fn9120(m, b+400, B)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aZ)
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682280162488745984
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	if C != 0 {
		goto p
	}
	ae = Fn10115(m, 193264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ae)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9394(m, b+352, b+192, 2179392, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
q:
	e = o + l1
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn10157(m, b+352, b+160, 109776, 2822640)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	av = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	Fn10157(m, b+352, b+144, 130592, 2822712)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	H = t + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	I = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(I) {
		goto s
	}
	J = I
t:
	u = J
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	K = l + -1
	if 3 < uint64(K) {
		goto c
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	L = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(L) {
		goto v
	}
	N = L
w:
	v = N
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674224096
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	O = q + -1
	if 3 < uint64(O) {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	P = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(P) {
		goto y
	}
	Q = P
z:
	w = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a3
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn10157(m, b+352, b+80, 127912, 2822784)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
	R = x + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	S = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(S) {
		goto B
	}
	T = S
C:
	y = T
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	U = l + -1
	if 3 < uint64(U) {
		goto f
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	V = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(V) {
		goto E
	}
	W = V
F:
	z = W
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = p + -1
	if 3 < uint64(X) {
		goto g
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto G
	}
	Y = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(Y) {
		goto H
	}
	Z = Y
I:
	A = Z
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto J
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn10004(m, l0, b+16, b)
	a = m.M
K:
	m.G0 = b + 2496
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(C)
	goto q
b:
	u = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
r:
	if base.F64_ge(h, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	ax = Fn9997(m, h)
	a = m.M
	u = ax
	goto i
s:
	J = 9221120237041090560
	goto t
c:
	v = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
u:
	if base.F64_ge(c, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	ay = Fn9997(m, c)
	a = m.M
	v = ay
	goto j
v:
	N = 9221120237041090560
	goto w
d:
	w = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
x:
	if base.F64_ge(g, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	az = Fn9997(m, g)
	a = m.M
	w = az
	goto k
y:
	Q = 9221120237041090560
	goto z
e:
	y = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
A:
	if base.F64_ge(i, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	aK = Fn9997(m, i)
	a = m.M
	y = aK
	goto l
B:
	T = 9221120237041090560
	goto C
f:
	z = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
D:
	if base.F64_ge(c, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	aL = Fn9997(m, c)
	a = m.M
	z = aL
	goto m
E:
	W = 9221120237041090560
	goto F
g:
	A = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
G:
	if base.F64_ge(j, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
Q:
	aM = Fn9997(m, j)
	a = m.M
	A = aM
	goto n
H:
	Z = 9221120237041090560
	goto I
J:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto K
}
func Fn1545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, B, o, d, ad, C, ae, af, e, ag, ah, ai, aj int32
	var ak, al int32
	var f, D, E, p, am, an, q, ao, F, ap, aq, ar, as, at, G, au int64
	var r, s, av, t, aw, k, H, I, J, ax, u, l, K, L, N, ay int64
	var v, O, P, Q, az, w, aA, aB, aC, aD, aE, aF, aG, aH, aI, x int64
	var aJ, n, R, S, T, aK, y, U, V, W, aL, z, X, Y, Z, aM int64
	var A, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var g, aZ, a0, a1, a2, h, c, a3, i, j float64
	aa = m.G0
	b = aa - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ab-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(D) != 0 {
		p = D
		goto o
	}
	E = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	p = E
o:
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = 3
	Fn9120(m, b+400, B)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aZ)
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681550086767902720
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	if C != 0 {
		goto p
	}
	ae = Fn10115(m, 179984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ae)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9394(m, b+352, b+192, 2166072, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
q:
	e = o + l1
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn10157(m, b+352, b+160, 99152, 2768712)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	av = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	Fn10157(m, b+352, b+144, 111736, 2768784)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	H = t + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	I = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(I) {
		goto s
	}
	J = I
t:
	u = J
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	K = l + -1
	if 3 < uint64(K) {
		goto c
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	L = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(L) {
		goto v
	}
	N = L
w:
	v = N
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	O = q + -1
	if 3 < uint64(O) {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	P = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(P) {
		goto y
	}
	Q = P
z:
	w = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a3
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn10157(m, b+352, b+80, 127936, 2768856)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
	R = x + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	S = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(S) {
		goto B
	}
	T = S
C:
	y = T
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	U = l + -1
	if 3 < uint64(U) {
		goto f
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	V = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(V) {
		goto E
	}
	W = V
F:
	z = W
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = p + -1
	if 3 < uint64(X) {
		goto g
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto G
	}
	Y = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(Y) {
		goto H
	}
	Z = Y
I:
	A = Z
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto J
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn10004(m, l0, b+16, b)
	a = m.M
K:
	m.G0 = b + 2496
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(C)
	goto q
b:
	u = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
r:
	if base.F64_ge(h, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	ax = Fn9997(m, h)
	a = m.M
	u = ax
	goto i
s:
	J = 9221120237041090560
	goto t
c:
	v = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
u:
	if base.F64_ge(c, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	ay = Fn9997(m, c)
	a = m.M
	v = ay
	goto j
v:
	N = 9221120237041090560
	goto w
d:
	w = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
x:
	if base.F64_ge(g, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	az = Fn9997(m, g)
	a = m.M
	w = az
	goto k
y:
	Q = 9221120237041090560
	goto z
e:
	y = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
A:
	if base.F64_ge(i, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	aK = Fn9997(m, i)
	a = m.M
	y = aK
	goto l
B:
	T = 9221120237041090560
	goto C
f:
	z = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
D:
	if base.F64_ge(c, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	aL = Fn9997(m, c)
	a = m.M
	z = aL
	goto m
E:
	W = 9221120237041090560
	goto F
g:
	A = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
G:
	if base.F64_ge(j, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
Q:
	aM = Fn9997(m, j)
	a = m.M
	A = aM
	goto n
H:
	Z = 9221120237041090560
	goto I
J:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto K
}
func Fn1599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, B, o, d, ad, C, ae, af, e, ag, ah, ai, aj int32
	var ak, al int32
	var f, D, E, p, am, an, q, ao, F, ap, aq, ar, as, at, G, au int64
	var r, s, av, t, aw, k, H, I, J, ax, u, l, K, L, N, ay int64
	var v, O, P, Q, az, w, aA, aB, aC, aD, aE, aF, aG, aH, aI, x int64
	var aJ, n, R, S, T, aK, y, U, V, W, aL, z, X, Y, Z, aM int64
	var A, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var g, aZ, a0, a1, a2, h, c, a3, i, j float64
	aa = m.G0
	b = aa - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ab-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(D) != 0 {
		p = D
		goto o
	}
	E = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	p = E
o:
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = 3
	Fn9120(m, b+400, B)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aZ)
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682304901500370944
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	if C != 0 {
		goto p
	}
	ae = Fn10115(m, 194792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ae)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9394(m, b+352, b+192, 2180688, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
q:
	e = o + l1
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn10157(m, b+352, b+160, 110136, 2828256)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	av = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	Fn10157(m, b+352, b+144, 171752, 2828328)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	H = t + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	I = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(I) {
		goto s
	}
	J = I
t:
	u = J
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	K = l + -1
	if 3 < uint64(K) {
		goto c
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	L = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(L) {
		goto v
	}
	N = L
w:
	v = N
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674182936
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	O = q + -1
	if 3 < uint64(O) {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	P = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(P) {
		goto y
	}
	Q = P
z:
	w = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a3
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn10157(m, b+352, b+80, 127936, 2828400)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
	R = x + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	S = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(S) {
		goto B
	}
	T = S
C:
	y = T
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	U = l + -1
	if 3 < uint64(U) {
		goto f
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	V = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(V) {
		goto E
	}
	W = V
F:
	z = W
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = p + -1
	if 3 < uint64(X) {
		goto g
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto G
	}
	Y = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(Y) {
		goto H
	}
	Z = Y
I:
	A = Z
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto J
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn10004(m, l0, b+16, b)
	a = m.M
K:
	m.G0 = b + 2496
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(C)
	goto q
b:
	u = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
r:
	if base.F64_ge(h, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	ax = Fn9997(m, h)
	a = m.M
	u = ax
	goto i
s:
	J = 9221120237041090560
	goto t
c:
	v = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
u:
	if base.F64_ge(c, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	ay = Fn9997(m, c)
	a = m.M
	v = ay
	goto j
v:
	N = 9221120237041090560
	goto w
d:
	w = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
x:
	if base.F64_ge(g, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	az = Fn9997(m, g)
	a = m.M
	w = az
	goto k
y:
	Q = 9221120237041090560
	goto z
e:
	y = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
A:
	if base.F64_ge(i, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	aK = Fn9997(m, i)
	a = m.M
	y = aK
	goto l
B:
	T = 9221120237041090560
	goto C
f:
	z = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
D:
	if base.F64_ge(c, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	aL = Fn9997(m, c)
	a = m.M
	z = aL
	goto m
E:
	W = 9221120237041090560
	goto F
g:
	A = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
G:
	if base.F64_ge(j, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
Q:
	aM = Fn9997(m, j)
	a = m.M
	A = aM
	goto n
H:
	Z = 9221120237041090560
	goto I
J:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto K
}
func Fn1849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, B, o, d, ad, C, ae, af, e, ag, ah, ai, aj int32
	var ak, al int32
	var f, D, E, p, am, an, q, ao, F, ap, aq, ar, as, at, G, au int64
	var r, s, av, t, aw, k, H, I, J, ax, u, l, K, L, N, ay int64
	var v, O, P, Q, az, w, aA, aB, aC, aD, aE, aF, aG, aH, aI, x int64
	var aJ, n, R, S, T, aK, y, U, V, W, aL, z, X, Y, Z, aM int64
	var A, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var g, aZ, a0, a1, a2, h, c, a3, i, j float64
	aa = m.G0
	b = aa - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ab-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(D) != 0 {
		p = D
		goto o
	}
	E = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	p = E
o:
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = 3
	Fn9120(m, b+400, B)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aZ)
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682298304430604288
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	if C != 0 {
		goto p
	}
	ae = Fn10115(m, 194880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ae)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9394(m, b+352, b+192, 2180760, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
q:
	e = o + l1
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn10157(m, b+352, b+160, 110040, 2828616)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	av = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	Fn10157(m, b+352, b+144, 171392, 2828688)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	H = t + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	I = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(I) {
		goto s
	}
	J = I
t:
	u = J
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	K = l + -1
	if 3 < uint64(K) {
		goto c
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	L = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(L) {
		goto v
	}
	N = L
w:
	v = N
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674183296
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	O = q + -1
	if 3 < uint64(O) {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	P = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(P) {
		goto y
	}
	Q = P
z:
	w = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a3
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn10157(m, b+352, b+80, 127936, 2828760)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
	R = x + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	S = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(S) {
		goto B
	}
	T = S
C:
	y = T
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	U = l + -1
	if 3 < uint64(U) {
		goto f
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	V = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(V) {
		goto E
	}
	W = V
F:
	z = W
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = p + -1
	if 3 < uint64(X) {
		goto g
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto G
	}
	Y = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(Y) {
		goto H
	}
	Z = Y
I:
	A = Z
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto J
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn10004(m, l0, b+16, b)
	a = m.M
K:
	m.G0 = b + 2496
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(C)
	goto q
b:
	u = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
r:
	if base.F64_ge(h, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	ax = Fn9997(m, h)
	a = m.M
	u = ax
	goto i
s:
	J = 9221120237041090560
	goto t
c:
	v = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
u:
	if base.F64_ge(c, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	ay = Fn9997(m, c)
	a = m.M
	v = ay
	goto j
v:
	N = 9221120237041090560
	goto w
d:
	w = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
x:
	if base.F64_ge(g, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	az = Fn9997(m, g)
	a = m.M
	w = az
	goto k
y:
	Q = 9221120237041090560
	goto z
e:
	y = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
A:
	if base.F64_ge(i, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	aK = Fn9997(m, i)
	a = m.M
	y = aK
	goto l
B:
	T = 9221120237041090560
	goto C
f:
	z = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
D:
	if base.F64_ge(c, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	aL = Fn9997(m, c)
	a = m.M
	z = aL
	goto m
E:
	W = 9221120237041090560
	goto F
g:
	A = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
G:
	if base.F64_ge(j, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
Q:
	aM = Fn9997(m, j)
	a = m.M
	A = aM
	goto n
H:
	Z = 9221120237041090560
	goto I
J:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto K
}
func Fn1851(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, Z, v, c, e, aa, f, n, ab, w, x, y, ac int32
	var ad, ae, af, z, g, ag, h, o, ah, A, B, C, ai, aj, ak, al int32
	var am, an, ao, ap, D, i, aq, j, p, ar, E, F, G, as, at, H int32
	var k, au, l, q, av, I, J, K, aw, ax, ay int32
	var d, az, aA, aB, aC, aD, aE, aF, aG, L, N, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, r, s, O, P, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, Q, R, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, S, T, bd, be, bf, bg, bh, bi, t, u, U, V, bj, bk, bl int64
	var bm int64
	var bn, bo, bp, bq, br, bs, bt, bu float64
	W = m.G0
	b = W - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(X-(b+608)) < 131073 {
		goto b
	}
	Fn8678(m, b+608)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aA
	Fn9907(m, b+592, b+400)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aC
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aD == 7 {
		goto h
	}
	e = v
i:
	if e == 0 {
		f = v
		goto j
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aa
j:
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[17])))
	if int32(uint32(n)>>16) != f {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	w = c + ab
	x = n & 65535
	y = x << 3
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	bo = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bo
k:
	L = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aI
	Fn9881(m, b+560, b+368, b+352)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if ae == 0 {
		goto l
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aM
	Fn9166(m, b+544, b+336, 111736, b+320, 3125328, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l1)))
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN == 7 {
		goto m
	}
	g = z
n:
	if g == 0 {
		h = z
		goto o
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ag
o:
	if h == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[18])))
	if int32(uint32(o)>>16) != h {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	A = c + ah
	B = o & 65535
	C = B << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aO
	bq = *(*float64)(unsafe.Add(a, uint32(A+C+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bq
p:
	r = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	Fn10157(m, b+448, b+288, 261760, 3125472)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	Fn10157(m, b+528, b+272, 111736, 3125544)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aU
	Fn10157(m, b+512, b+256, 368, 3125616)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	Fn10157(m, b+496, b+240, 111736, 3125688)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aY
	Fn10157(m, b+480, b+224, 128032, 3125760)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	Fn10157(m, b+464, b+208, 128016, 3125832)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	R = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	Fn9933(m, b+448, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	D = 0
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a9 == 7 {
		goto q
	}
	i = D
r:
	if i == 0 {
		j = D
		goto s
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aq
s:
	if j == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[19])))
	if int32(uint32(p)>>16) != j {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	E = c + ar
	F = p & 65535
	G = F << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	bs = *(*float64)(unsafe.Add(a, uint32(E+G+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bs
t:
	S = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	Fn9881(m, b+448, b+96, b+80)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	H = 0
	bt = *(*float64)(unsafe.Add(a, uint32(l1)))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bf == 7 {
		goto u
	}
	k = H
v:
	if k == 0 {
		l = H
		goto w
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = au
w:
	if l == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[20])))
	if int32(uint32(q)>>16) != l {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	I = c + av
	J = q & 65535
	K = J << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bg
	bu = *(*float64)(unsafe.Add(a, uint32(I+K+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bu
g:
	t = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = u
	U = 4681618256488824832
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		m.G0 = b + 2656
		return
	}
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(bn)
	goto i
c:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aG
	Fn9162(m, b+448, b+384, 277592, 3125256)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto k
l:
	Fn10017(m, 42, 96824)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g = base.I32_trunc_sat_f64_u(bp)
	goto n
d:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aQ
	Fn9162(m, b+448, b+304, 268120, 3125400)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto p
q:
	i = base.I32_trunc_sat_f64_u(br)
	goto r
e:
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	Fn9162(m, b+448, b+112, 268064, 3125904)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto t
u:
	k = base.I32_trunc_sat_f64_u(bt)
	goto v
f:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	Fn9162(m, b+448, b+64, 245008, 3125976)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn2495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, B, o, d, ad, C, ae, af, e, ag, ah, ai, aj int32
	var ak, al int32
	var f, D, E, p, am, an, q, ao, F, ap, aq, ar, as, at, G, au int64
	var r, s, av, t, aw, k, H, I, J, ax, u, l, K, L, N, ay int64
	var v, O, P, Q, az, w, aA, aB, aC, aD, aE, aF, aG, aH, aI, x int64
	var aJ, n, R, S, T, aK, y, U, V, W, aL, z, X, Y, Z, aM int64
	var A, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var g, aZ, a0, a1, a2, h, c, a3, i, j float64
	aa = m.G0
	b = aa - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ab-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(D) != 0 {
		p = D
		goto o
	}
	E = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	p = E
o:
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = 3
	Fn9120(m, b+400, B)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aZ)
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682221338616659968
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	if C != 0 {
		goto p
	}
	ae = Fn10115(m, 191320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ae)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9394(m, b+352, b+192, 2177736, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
q:
	e = o + l1
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn10157(m, b+352, b+160, 108920, 2815728)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	av = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	Fn10157(m, b+352, b+144, 170264, 2815800)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	H = t + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	I = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(I) {
		goto s
	}
	J = I
t:
	u = J
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	K = l + -1
	if 3 < uint64(K) {
		goto c
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	L = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(L) {
		goto v
	}
	N = L
w:
	v = N
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674184424
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	O = q + -1
	if 3 < uint64(O) {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	P = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(P) {
		goto y
	}
	Q = P
z:
	w = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a3
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn10157(m, b+352, b+80, 127912, 2815872)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
	R = x + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	S = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(S) {
		goto B
	}
	T = S
C:
	y = T
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	U = l + -1
	if 3 < uint64(U) {
		goto f
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	V = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(V) {
		goto E
	}
	W = V
F:
	z = W
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = p + -1
	if 3 < uint64(X) {
		goto g
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto G
	}
	Y = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(Y) {
		goto H
	}
	Z = Y
I:
	A = Z
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto J
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn10004(m, l0, b+16, b)
	a = m.M
K:
	m.G0 = b + 2496
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(C)
	goto q
b:
	u = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
r:
	if base.F64_ge(h, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	ax = Fn9997(m, h)
	a = m.M
	u = ax
	goto i
s:
	J = 9221120237041090560
	goto t
c:
	v = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
u:
	if base.F64_ge(c, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	ay = Fn9997(m, c)
	a = m.M
	v = ay
	goto j
v:
	N = 9221120237041090560
	goto w
d:
	w = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
x:
	if base.F64_ge(g, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	az = Fn9997(m, g)
	a = m.M
	w = az
	goto k
y:
	Q = 9221120237041090560
	goto z
e:
	y = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
A:
	if base.F64_ge(i, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	aK = Fn9997(m, i)
	a = m.M
	y = aK
	goto l
B:
	T = 9221120237041090560
	goto C
f:
	z = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
D:
	if base.F64_ge(c, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	aL = Fn9997(m, c)
	a = m.M
	z = aL
	goto m
E:
	W = 9221120237041090560
	goto F
g:
	A = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
G:
	if base.F64_ge(j, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
Q:
	aM = Fn9997(m, j)
	a = m.M
	A = aM
	goto n
H:
	Z = 9221120237041090560
	goto I
J:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto K
}
func Fn2888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, B, o, d, ad, C, ae, af, e, ag, ah, ai, aj int32
	var ak, al int32
	var f, D, E, p, am, an, q, ao, F, ap, aq, ar, as, at, G, au int64
	var r, s, av, t, aw, k, H, I, J, ax, u, l, K, L, N, ay int64
	var v, O, P, Q, az, w, aA, aB, aC, aD, aE, aF, aG, aH, aI, x int64
	var aJ, n, R, S, T, aK, y, U, V, W, aL, z, X, Y, Z, aM int64
	var A, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var g, aZ, a0, a1, a2, h, c, a3, i, j float64
	aa = m.G0
	b = aa - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ab-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(D) != 0 {
		p = D
		goto o
	}
	E = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	p = E
o:
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = 3
	Fn9120(m, b+400, B)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aZ)
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681900830977163264
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	if C != 0 {
		goto p
	}
	ae = Fn10115(m, 184544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ae)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9394(m, b+352, b+192, 2171040, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
q:
	e = o + l1
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn10157(m, b+352, b+160, 104256, 2788800)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	av = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	Fn10157(m, b+352, b+144, 368, 2788872)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	H = t + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	I = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(I) {
		goto s
	}
	J = I
t:
	u = J
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	K = l + -1
	if 3 < uint64(K) {
		goto c
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	L = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(L) {
		goto v
	}
	N = L
w:
	v = N
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674354320
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	O = q + -1
	if 3 < uint64(O) {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	P = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(P) {
		goto y
	}
	Q = P
z:
	w = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a3
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn10157(m, b+352, b+80, 3152, 2788944)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
	R = x + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	S = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(S) {
		goto B
	}
	T = S
C:
	y = T
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	U = l + -1
	if 3 < uint64(U) {
		goto f
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	V = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(V) {
		goto E
	}
	W = V
F:
	z = W
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674351536
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = p + -1
	if 3 < uint64(X) {
		goto g
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto G
	}
	Y = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(Y) {
		goto H
	}
	Z = Y
I:
	A = Z
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto J
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn10004(m, l0, b+16, b)
	a = m.M
K:
	m.G0 = b + 2496
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(C)
	goto q
b:
	u = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
r:
	if base.F64_ge(h, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	ax = Fn9997(m, h)
	a = m.M
	u = ax
	goto i
s:
	J = 9221120237041090560
	goto t
c:
	v = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
u:
	if base.F64_ge(c, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	ay = Fn9997(m, c)
	a = m.M
	v = ay
	goto j
v:
	N = 9221120237041090560
	goto w
d:
	w = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
x:
	if base.F64_ge(g, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	az = Fn9997(m, g)
	a = m.M
	w = az
	goto k
y:
	Q = 9221120237041090560
	goto z
e:
	y = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
A:
	if base.F64_ge(i, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	aK = Fn9997(m, i)
	a = m.M
	y = aK
	goto l
B:
	T = 9221120237041090560
	goto C
f:
	z = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
D:
	if base.F64_ge(c, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	aL = Fn9997(m, c)
	a = m.M
	z = aL
	goto m
E:
	W = 9221120237041090560
	goto F
g:
	A = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
G:
	if base.F64_ge(j, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
Q:
	aM = Fn9997(m, j)
	a = m.M
	A = aM
	goto n
H:
	Z = 9221120237041090560
	goto I
J:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto K
}
func Fn3472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var Q, a, R, S, j, e, f, l, n, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, o, p, ai, aj, ak, al, am, an int32
	var c, q, ao, g, r, s, ap, aq, ar, as, t, u, at, au, av, aw int64
	var v, w, x, y, ax, ay, az, aA, aB, aC, h, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, k, aL, aM, aN, aO, aP, z, aQ, aR, A, aS, i, B int64
	var C, aT, aU, aV, aW, aX, aY, aZ, D, E, F, d, G, H, I, a0 int64
	var a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, J, K, bc, L, N, O, P, bd float64
	Q = m.G0
	a = Q - 2848
	m.G0 = a
	if 33030144 <= uint32(a+800) {
		goto e
	}
	R = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(R-(a+800)) < 131073 {
		goto e
	}
	Fn8678(m, a+800)
	b = m.M
	S = m.ExcPending
	if S != 0 {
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
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	j = Fn10114(m, l1, 1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 37
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	f = j + e
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(l)
	n = e + l
	q = int64(*(*uint8)(unsafe.Add(b, uint32(n)+16)))
	ba = *(*float64)(unsafe.Add(b, uint32(n)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = q
	ao = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ao
	Fn10157(m, a+736, a+464, 508632, 4423128)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = g
	r = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = r
	ap = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = as
	Fn9876(m, a+784, a+448, a+432, a+416, a+400)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	bb = *(*float64)(unsafe.Add(b, uint32(a)+784))
	*(*float64)(unsafe.Add(b, uint32(f)+8)) = bb
	t = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto g
	}
	Fn10056(m, j)
	b = m.M
g:
	u = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if 1 < uint64(u+-1) {
		goto h
	}
	J = *(*float64)(unsafe.Add(b, uint32(a)+784))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto f
	}
b:
	an = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if an == 0 {
		goto i
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = a7
	Fn10004(m, l0, a+16, a)
	b = m.M
j:
	m.G0 = a + 2848
	return
a:
	return
f:
	av = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aw
	Fn9551(m, a+768, a+368)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	Y = *(*int32)(unsafe.Add(b, _consts[9]))
	Z = Fn10113(m, Y+4541, j)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(Z)
	bc = *(*float64)(unsafe.Add(b, uint32(a)+768))
	aa = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(bc))+12))
	if aa == X {
		goto k
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = v
	Fn10157(m, a+704, a+352, 167048, 4423272)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = x
	ax = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aA
	Fn9870(m, a+624, a+336, a+320, a+304)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aC
l:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aK
	Fn10157(m, a+624, a+240, 214544, 4423344)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = k
	aL = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aL
	if 1 < uint64(k+-1) {
		goto m
	}
	L = *(*float64)(unsafe.Add(b, uint32(a)+768))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 1 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = 37
	o = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(o)
	p = e + o
	A = int64(*(*uint8)(unsafe.Add(b, uint32(p)+16)))
	bd = *(*float64)(unsafe.Add(b, uint32(p)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = A
	aS = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aS
	Fn10157(m, a+720, a+176, 509464, 4423488)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = i
	B = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	aT = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aU
	Fn9870(m, a+688, a+160, a+144, a+128)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+696))
	if aV&4294967167 != 67 {
		goto n
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aX
o:
	D = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = F
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = 4692605538746236928
	Fn10143(m, a+656, 3, a+544)
	b = m.M
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = d
	H = 7
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = d
	I = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a1
	Fn9118(m, a+528, a+96, a+80, a+64, a+48)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a3
	Fn10015(m, a+32)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if u == 0 {
		goto b
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = au
	V = Fn10003(m, a+384)
	b = m.M
	if V == 0 {
		goto b
	}
	goto f
k:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = h
	aD = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h
	Fn9190(m, a+624, a+288, a+272, a+256)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aI
	goto l
c:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aP
	Fn10157(m, a+752, a+208, 214584, 4423416)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+760))
	if 1 < uint64(z+-1) {
		goto p
	}
	O = *(*float64)(unsafe.Add(b, uint32(a)+752))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) != 1 {
		goto b
	}
	goto d
m:
	if k == 0 {
		goto c
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aN
	af = Fn10003(m, a+224)
	b = m.M
	if af != 0 {
		goto d
	}
	goto c
p:
	if z == 0 {
		goto b
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aR
	ah = Fn10003(m, a+192)
	b = m.M
	if ah == 0 {
		goto b
	}
	goto d
n:
	aY = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aZ
	Fn9072(m, a+624, a+112)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto o
i:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(l0))) = a9
	goto j
}
func Fn3666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Z, b, aa, ab, p, d, ac, A, ad, B, ae, af, f, ag, ah, ai int32
	var aj, ak, al int32
	var g, am, an, C, k, ao, D, ap, aq, ar, as, at, E, au, q, r int64
	var av, s, aw, l, F, G, H, ax, t, n, I, J, K, ay, u, L int64
	var N, O, az, v, aA, aB, aC, aD, aE, aF, aG, aH, aI, w, aJ, o int64
	var P, Q, R, aK, x, S, T, U, aL, y, V, W, X, Y, aM, z int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, e, a1, a2, a3, h, c, a4, i, j float64
	Z = m.G0
	b = Z - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aa-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	aZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+400, 3)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = p + base.I32_trunc_sat_f64_u(a0)
	ac = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ac)
	A = base.I32_wrap_i64(C)
	if A != 0 {
		goto o
	}
	k = 7
p:
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(k)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ao)
	if A != 0 {
		goto q
	}
	e = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681846954907402240
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a1
	ad = 3
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ad)
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	if B != 0 {
		goto s
	}
	ae = Fn10115(m, 184352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ae)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9394(m, b+352, b+192, 2170824, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
t:
	f = p + l1
	a2 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	E = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn10157(m, b+352, b+160, 103472, 2788080)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	av = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	a3 = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 123848, 2788152)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	F = s + -1
	if 3 < uint64(F) {
		goto b
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto u
	}
	G = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(G) {
		goto v
	}
	H = G
w:
	t = H
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	n = *(*int64)(unsafe.Add(a, uint32(b)+440))
	I = n + -1
	if 3 < uint64(I) {
		goto c
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto x
	}
	J = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(J) {
		goto y
	}
	K = J
z:
	u = K
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674230840
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	L = k + -1
	if 3 < uint64(L) {
		goto d
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto A
	}
	N = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(N) {
		goto B
	}
	O = N
C:
	v = O
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	a4 = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a4
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn10157(m, b+352, b+80, 127048, 2788224)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
	P = w + -1
	if 3 < uint64(P) {
		goto e
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto D
	}
	Q = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(Q) {
		goto E
	}
	R = Q
F:
	x = R
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	S = n + -1
	if 3 < uint64(S) {
		goto f
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto G
	}
	T = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(T) {
		goto H
	}
	U = T
I:
	y = U
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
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
		goto J
	}
	X = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(X) {
		goto K
	}
	Y = X
L:
	z = Y
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto M
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn10004(m, l0, b+16, b)
	a = m.M
N:
	m.G0 = b + 2496
	return
a:
	return
o:
	k = C
	goto p
q:
	e = aZ
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto t
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
u:
	if base.F64_ge(h, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
O:
	ax = Fn9997(m, h)
	a = m.M
	t = ax
	goto i
v:
	H = 9221120237041090560
	goto w
c:
	u = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
x:
	if base.F64_ge(c, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
P:
	ay = Fn9997(m, c)
	a = m.M
	u = ay
	goto j
y:
	K = 9221120237041090560
	goto z
d:
	v = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
A:
	if base.F64_ge(e, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
Q:
	az = Fn9997(m, e)
	a = m.M
	v = az
	goto k
B:
	O = 9221120237041090560
	goto C
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
D:
	if base.F64_ge(i, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
R:
	aK = Fn9997(m, i)
	a = m.M
	x = aK
	goto l
E:
	R = 9221120237041090560
	goto F
f:
	y = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
G:
	if base.F64_ge(c, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
S:
	aL = Fn9997(m, c)
	a = m.M
	y = aL
	goto m
H:
	U = 9221120237041090560
	goto I
g:
	z = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
J:
	if base.F64_ge(j, float64(0)) == 0 {
		goto T
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
T:
	aM = Fn9997(m, j)
	a = m.M
	z = aM
	goto n
K:
	Y = 9221120237041090560
	goto L
M:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto N
}
func Fn3959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Z, b, aa, ab, p, d, ac, A, ad, B, ae, af, f, ag, ah, ai int32
	var aj, ak, al int32
	var g, am, an, C, k, ao, D, ap, aq, ar, as, at, E, au, q, r int64
	var av, s, aw, l, F, G, H, ax, t, n, I, J, K, ay, u, L int64
	var N, O, az, v, aA, aB, aC, aD, aE, aF, aG, aH, aI, w, aJ, o int64
	var P, Q, R, aK, x, S, T, U, aL, y, V, W, X, Y, aM, z int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, e, a1, a2, a3, h, c, a4, i, j float64
	Z = m.G0
	b = Z - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aa-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	aZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+400, 3)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = p + base.I32_trunc_sat_f64_u(a0)
	ac = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ac)
	A = base.I32_wrap_i64(C)
	if A != 0 {
		goto o
	}
	k = 7
p:
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(k)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ao)
	if A != 0 {
		goto q
	}
	e = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682109188430626816
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a1
	ad = 3
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ad)
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	if B != 0 {
		goto s
	}
	ae = Fn10115(m, 188840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ae)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9394(m, b+352, b+192, 2175504, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
t:
	f = p + l1
	a2 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	E = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn10157(m, b+352, b+160, 107288, 2806296)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	av = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	a3 = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 97168, 2806368)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	F = s + -1
	if 3 < uint64(F) {
		goto b
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto u
	}
	G = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(G) {
		goto v
	}
	H = G
w:
	t = H
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	n = *(*int64)(unsafe.Add(a, uint32(b)+440))
	I = n + -1
	if 3 < uint64(I) {
		goto c
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto x
	}
	J = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(J) {
		goto y
	}
	K = J
z:
	u = K
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674257520
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	L = k + -1
	if 3 < uint64(L) {
		goto d
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto A
	}
	N = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(N) {
		goto B
	}
	O = N
C:
	v = O
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	a4 = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a4
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn10157(m, b+352, b+80, 127032, 2806440)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
	P = w + -1
	if 3 < uint64(P) {
		goto e
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto D
	}
	Q = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(Q) {
		goto E
	}
	R = Q
F:
	x = R
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	S = n + -1
	if 3 < uint64(S) {
		goto f
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto G
	}
	T = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(T) {
		goto H
	}
	U = T
I:
	y = U
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674227656
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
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
		goto J
	}
	X = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(X) {
		goto K
	}
	Y = X
L:
	z = Y
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto M
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn10004(m, l0, b+16, b)
	a = m.M
N:
	m.G0 = b + 2496
	return
a:
	return
o:
	k = C
	goto p
q:
	e = aZ
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto t
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
u:
	if base.F64_ge(h, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
O:
	ax = Fn9997(m, h)
	a = m.M
	t = ax
	goto i
v:
	H = 9221120237041090560
	goto w
c:
	u = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
x:
	if base.F64_ge(c, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
P:
	ay = Fn9997(m, c)
	a = m.M
	u = ay
	goto j
y:
	K = 9221120237041090560
	goto z
d:
	v = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
A:
	if base.F64_ge(e, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
Q:
	az = Fn9997(m, e)
	a = m.M
	v = az
	goto k
B:
	O = 9221120237041090560
	goto C
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
D:
	if base.F64_ge(i, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
R:
	aK = Fn9997(m, i)
	a = m.M
	x = aK
	goto l
E:
	R = 9221120237041090560
	goto F
f:
	y = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
G:
	if base.F64_ge(c, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
S:
	aL = Fn9997(m, c)
	a = m.M
	y = aL
	goto m
H:
	U = 9221120237041090560
	goto I
g:
	z = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
J:
	if base.F64_ge(j, float64(0)) == 0 {
		goto T
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
T:
	aM = Fn9997(m, j)
	a = m.M
	z = aM
	goto n
K:
	Y = 9221120237041090560
	goto L
M:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto N
}
func Fn4179(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, b, ak, al, u, c, e, f, am, g, o, an, v, w, x, ao int32
	var ap, y, h, aq, i, p, ar, z, A, B, as, at, au, av, aw, C int32
	var j, ax, k, q, ay, D, E, F, az, aA, aB, aC, G, l, aD, n int32
	var r, aE, H, I, J, aF, aG, aH, aI int32
	var d, K, aJ, aK, aL, L, N, aM, aN, O, aO, aP, aQ, aR, s, t int64
	var P, Q, aS, aT, aU, aV, aW, aX, R, S, T, aY, U, aZ, a0, a1 int64
	var a2, V, a3, a4, a5, W, X, a6, a7, a8, a9, ba, bb, bc, bd, Y int64
	var be, bf, bg, Z, aa, ab, ac, bh, bi, bj, bk int64
	var ad, bl, ae, bm, bn, af, ag, ah, bo, ai, bp float64
	aj = m.G0
	b = aj - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ak-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	ad = *(*float64)(unsafe.Add(a, uint32(e)+8))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ad
	if K == 7 {
		goto j
	}
	f = u
k:
	if f == 0 {
		g = u
		goto l
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = am
l:
	if g == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[25])))
	if int32(uint32(o)>>16) != g {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	v = c + an
	w = o & 65535
	x = w << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aJ
	bl = *(*float64)(unsafe.Add(a, uint32(v+x+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bl
m:
	L = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	aM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	Fn9881(m, b+528, b+320, b+304)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(l1)
	O = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = O
	ae = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ae
	y = 0
	if O == 7 {
		goto n
	}
	h = y
o:
	if h == 0 {
		i = y
		goto p
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aq
p:
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+536)))
	if i == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[26])))
	if int32(uint32(p)>>16) != i {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	z = c + ar
	A = p & 65535
	B = A << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aP
	bm = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bm
q:
	s = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	P = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	Fn9870(m, b+448, b+272, b+256, b+240)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if aO == 0 {
		goto r
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	Fn9166(m, b+432, b+224, 133880, b+208, 3532488, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bn = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bn
	R = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = R
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = S
	T = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	aY = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	Fn9906(m, b+384, b+192, b+176)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(U+-1) {
		goto s
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto f
	}
b:
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Y
	ai = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ai
	G = 0
	if Y == 7 {
		goto t
	}
	l = G
u:
	if l == 0 {
		n = G
		goto v
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aD
v:
	if n == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[27])))
	if int32(uint32(r)>>16) != n {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	H = c + aE
	I = r & 65535
	J = I << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = be
	bp = *(*float64)(unsafe.Add(a, uint32(H+J+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bp
h:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aa
	ab = 4682204296186429440
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	bh = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		m.G0 = b + 2592
		return
	}
a:
	return
j:
	f = base.I32_trunc_sat_f64_u(ad)
	goto k
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aL
	Fn9162(m, b+416, b+336, 244960, 3532344)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(ae)
	goto o
e:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aR
	Fn9162(m, b+416, b+288, 305600, 3532416)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto q
w:
	Fn10017(m, 42, 96824)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a2
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	ah = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ah
	C = 0
	if V == 7 {
		goto x
	}
	j = C
y:
	if j == 0 {
		k = C
		goto z
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = ax
z:
	if k == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[28])))
	if int32(uint32(q)>>16) != k {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	D = c + ay
	E = q & 65535
	F = E << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a3
	bo = *(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bo
A:
	W = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	Fn9881(m, b+416, b+128, b+112)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
	aB = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if aB == 0 {
		goto w
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	Fn9166(m, b+416, b+96, 127936, b+80, 3532632, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
s:
	if U == 0 {
		goto b
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	aw = Fn10003(m, b+160)
	a = m.M
	if aw == 0 {
		goto b
	}
	goto f
x:
	j = base.I32_trunc_sat_f64_u(ah)
	goto y
i:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	Fn9162(m, b+416, b+144, 305624, 3532560)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto A
t:
	l = base.I32_trunc_sat_f64_u(ai)
	goto u
g:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	Fn9162(m, b+416, b+64, 245008, 3532704)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4445(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, S, T, n, k, d, g, U, p, V, W, q, h, X, r int32
	var Y, Z, s, i, aa, t, ab, ac, u, j, ad, v, ae, af, w, e int32
	var x, ag, ah, l, y, c, z, o, A, ai, aj, ak, al int32
	var f, B, am, an, ao, ap, C, aq, ar, as, at, D, au, av, aw, ax int64
	var E, ay, az, aA, aB, F, aC, aD, aE, G, aF, aG, H, I, J, aH int64
	var aI, aJ, K int64
	var L, N, O, P, Q, aK, aL float64
	R = m.G0
	b = R - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(S-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	n = 2
	k = Fn10114(m, l1, n)
	a = m.M
	Fn9120(m, b+368, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = d + base.I32_trunc_sat_f64_u(L)
	U = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4695011201468334080
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4695011064029380608
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(n)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if p != 0 {
		goto c
	}
	V = Fn10115(m, 787448)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(V)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	Fn9394(m, b+272, b+176, 2516280, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+376))
	q = 2
	Fn9120(m, b+352, q)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+352))
	h = d + base.I32_trunc_sat_f64_u(N)
	X = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4695011201468334080
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4695011613785194496
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if r != 0 {
		goto e
	}
	Y = Fn10115(m, 787488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(Y)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	Fn9394(m, b+272, b+144, 2516352, b+128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	s = 2
	Fn9120(m, b+336, s)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+336))
	i = d + base.I32_trunc_sat_f64_u(O)
	aa = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695011201468334080
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695011957382578176
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if t != 0 {
		goto g
	}
	ab = Fn10115(m, 787536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(ab)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	Fn9394(m, b+272, b+112, 2516424, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+344))
	u = 2
	Fn9120(m, b+320, u)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+320))
	j = d + base.I32_trunc_sat_f64_u(P)
	ad = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(ad)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695011201468334080
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695011957382578176
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	if v != 0 {
		goto i
	}
	ae = Fn10115(m, 787568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ae)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	Fn9394(m, b+272, b+80, 2516496, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	w = 4
	Fn9120(m, b+304, w)
	a = m.M
	Q = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(Q)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = N
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = O
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = P
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if x != 0 {
		goto k
	}
	ag = Fn10115(m, 787600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ag)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	Fn9394(m, b+272, b+48, 2516568, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
l:
	l = d + k
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = Q
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto m
	}
	Fn10056(m, k)
	a = m.M
m:
	y = 28
	Fn9120(m, b+272, y)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aG
	aK = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aK)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695013194333159424
	H = 4695013056894205952
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4695013331772112896
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	I = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	z = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695013469211066368
	o = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695013744088973312
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695013950247403520
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695014087686356992
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4694800370113708032
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4694800507552661504
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4694800644991614976
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4694800782430568448
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695014293844787200
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695014568722694144
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695014843600601088
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695015049759031296
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if A != 0 {
		goto n
	}
	ai = Fn10115(m, 787904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(ai)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	aH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	Fn9394(m, b+272, b+16, 2516640, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
o:
	aL = *(*float64)(unsafe.Add(a, uint32(b)+368))
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = aL
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto p
	}
	Fn10056(m, k)
	a = m.M
p:
	ak = *(*int32)(unsafe.Add(a, _consts[9]))
	al = Fn10113(m, ak+6561, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(al)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(p)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(r)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(t)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(v)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto o
}
func Fn4767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Z, b, aa, ab, p, d, ac, A, ad, B, ae, af, f, ag, ah, ai int32
	var aj, ak, al int32
	var g, am, an, C, k, ao, D, ap, aq, ar, as, at, E, au, q, r int64
	var av, s, aw, l, F, G, H, ax, t, n, I, J, K, ay, u, L int64
	var N, O, az, v, aA, aB, aC, aD, aE, aF, aG, aH, aI, w, aJ, o int64
	var P, Q, R, aK, x, S, T, U, aL, y, V, W, X, Y, aM, z int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, e, a1, a2, a3, h, c, a4, i, j float64
	Z = m.G0
	b = Z - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aa-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	aZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+400, 3)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = p + base.I32_trunc_sat_f64_u(a0)
	ac = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ac)
	A = base.I32_wrap_i64(C)
	if A != 0 {
		goto o
	}
	k = 7
p:
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(k)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ao)
	if A != 0 {
		goto q
	}
	e = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681500058988838912
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a1
	ad = 3
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ad)
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	if B != 0 {
		goto s
	}
	ae = Fn10115(m, 179608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ae)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9394(m, b+352, b+192, 2165712, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
t:
	f = p + l1
	a2 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	E = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn10157(m, b+352, b+160, 98424, 2766768)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	av = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	a3 = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 132904, 2766840)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	F = s + -1
	if 3 < uint64(F) {
		goto b
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto u
	}
	G = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(G) {
		goto v
	}
	H = G
w:
	t = H
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	n = *(*int64)(unsafe.Add(a, uint32(b)+440))
	I = n + -1
	if 3 < uint64(I) {
		goto c
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto x
	}
	J = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(J) {
		goto y
	}
	K = J
z:
	u = K
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674221784
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	L = k + -1
	if 3 < uint64(L) {
		goto d
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto A
	}
	N = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(N) {
		goto B
	}
	O = N
C:
	v = O
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	a4 = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a4
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn10157(m, b+352, b+80, 127048, 2766912)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
	P = w + -1
	if 3 < uint64(P) {
		goto e
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto D
	}
	Q = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(Q) {
		goto E
	}
	R = Q
F:
	x = R
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	S = n + -1
	if 3 < uint64(S) {
		goto f
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto G
	}
	T = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(T) {
		goto H
	}
	U = T
I:
	y = U
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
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
		goto J
	}
	X = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(X) {
		goto K
	}
	Y = X
L:
	z = Y
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto M
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn10004(m, l0, b+16, b)
	a = m.M
N:
	m.G0 = b + 2496
	return
a:
	return
o:
	k = C
	goto p
q:
	e = aZ
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto t
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
u:
	if base.F64_ge(h, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
O:
	ax = Fn9997(m, h)
	a = m.M
	t = ax
	goto i
v:
	H = 9221120237041090560
	goto w
c:
	u = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
x:
	if base.F64_ge(c, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
P:
	ay = Fn9997(m, c)
	a = m.M
	u = ay
	goto j
y:
	K = 9221120237041090560
	goto z
d:
	v = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
A:
	if base.F64_ge(e, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
Q:
	az = Fn9997(m, e)
	a = m.M
	v = az
	goto k
B:
	O = 9221120237041090560
	goto C
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
D:
	if base.F64_ge(i, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
R:
	aK = Fn9997(m, i)
	a = m.M
	x = aK
	goto l
E:
	R = 9221120237041090560
	goto F
f:
	y = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
G:
	if base.F64_ge(c, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
S:
	aL = Fn9997(m, c)
	a = m.M
	y = aL
	goto m
H:
	U = 9221120237041090560
	goto I
g:
	z = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
J:
	if base.F64_ge(j, float64(0)) == 0 {
		goto T
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
T:
	aM = Fn9997(m, j)
	a = m.M
	z = aM
	goto n
K:
	Y = 9221120237041090560
	goto L
M:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto N
}
func Fn5167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, B, o, d, ad, C, ae, af, e, ag, ah, ai, aj int32
	var ak, al int32
	var f, D, E, p, am, an, q, ao, F, ap, aq, ar, as, at, G, au int64
	var r, s, av, t, aw, k, H, I, J, ax, u, l, K, L, N, ay int64
	var v, O, P, Q, az, w, aA, aB, aC, aD, aE, aF, aG, aH, aI, x int64
	var aJ, n, R, S, T, aK, y, U, V, W, aL, z, X, Y, Z, aM int64
	var A, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var g, aZ, a0, a1, a2, h, c, a3, i, j float64
	aa = m.G0
	b = aa - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ab-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(D) != 0 {
		p = D
		goto o
	}
	E = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	p = E
o:
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = 3
	Fn9120(m, b+400, B)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aZ)
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682198798628290560
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	if C != 0 {
		goto p
	}
	ae = Fn10115(m, 190648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ae)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9394(m, b+352, b+192, 2177232, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
q:
	e = o + l1
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn10157(m, b+352, b+160, 108592, 2813208)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	av = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	Fn10157(m, b+352, b+144, 111736, 2813280)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	H = t + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	I = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(I) {
		goto s
	}
	J = I
t:
	u = J
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	K = l + -1
	if 3 < uint64(K) {
		goto c
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	L = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(L) {
		goto v
	}
	N = L
w:
	v = N
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	O = q + -1
	if 3 < uint64(O) {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	P = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(P) {
		goto y
	}
	Q = P
z:
	w = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a3
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn10157(m, b+352, b+80, 175344, 2813352)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
	R = x + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	S = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(S) {
		goto B
	}
	T = S
C:
	y = T
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	U = l + -1
	if 3 < uint64(U) {
		goto f
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	V = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(V) {
		goto E
	}
	W = V
F:
	z = W
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674179344
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = p + -1
	if 3 < uint64(X) {
		goto g
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto G
	}
	Y = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(Y) {
		goto H
	}
	Z = Y
I:
	A = Z
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto J
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn10004(m, l0, b+16, b)
	a = m.M
K:
	m.G0 = b + 2496
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(C)
	goto q
b:
	u = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
r:
	if base.F64_ge(h, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	ax = Fn9997(m, h)
	a = m.M
	u = ax
	goto i
s:
	J = 9221120237041090560
	goto t
c:
	v = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
u:
	if base.F64_ge(c, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	ay = Fn9997(m, c)
	a = m.M
	v = ay
	goto j
v:
	N = 9221120237041090560
	goto w
d:
	w = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
x:
	if base.F64_ge(g, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	az = Fn9997(m, g)
	a = m.M
	w = az
	goto k
y:
	Q = 9221120237041090560
	goto z
e:
	y = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
A:
	if base.F64_ge(i, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	aK = Fn9997(m, i)
	a = m.M
	y = aK
	goto l
B:
	T = 9221120237041090560
	goto C
f:
	z = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
D:
	if base.F64_ge(c, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	aL = Fn9997(m, c)
	a = m.M
	z = aL
	goto m
E:
	W = 9221120237041090560
	goto F
g:
	A = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
G:
	if base.F64_ge(j, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
Q:
	aM = Fn9997(m, j)
	a = m.M
	A = aM
	goto n
H:
	Z = 9221120237041090560
	goto I
J:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto K
}
func Fn5210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, e, f, G, H, I, J, K, L, N, g, o, O int32
	var P, Q, R, S, T, U, V, p, d, W, q, X, Y, Z, aa, ab int32
	var ac, h, i, r, s, ad, ae, af, ag int32
	var c, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, t, au int64
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, u, v int64
	var w, aJ, aK, aL, aM, aN, j, k, x, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, y, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, z int64
	var bc, A, B, C, bd, l, n, be float64
	D = m.G0
	b = D - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(E-(b+752)) < 131073 {
		goto c
	}
	Fn8678(m, b+752)
	a = m.M
	F = m.ExcPending
	if F != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	bc = *(*float64)(unsafe.Add(a, uint32(f)+8))
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bc
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aj
	Fn10157(m, b+720, b+416, 214592, 5386200)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if H != 9 {
		goto g
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	Fn8799(m, b+704, b+384)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
h:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	Fn10157(m, b+688, b+368, 3152, 5386344)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	Fn9886(m, b+528, b+352, b+336)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(t+-1) {
		goto i
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+528))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto d
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2800
	return
a:
	return
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = an
	Fn10157(m, b+704, b+400, 46288, 5386272)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto h
e:
	Fn10017(m, 42, 97192)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = C
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = base.I64_extend_i32_u(g)
	if g == 0 {
		goto e
	}
	o = base.I32_trunc_sat_f64_u(C)
	if g != 7 {
		goto j
	}
	if o == 0 {
		goto e
	}
j:
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	Fn10157(m, b+656, b+304, 214592, 5386416)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if P != 9 {
		goto k
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	Fn8799(m, b+640, b+272)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
l:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	Fn10157(m, b+624, b+256, 3152, 5386560)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if aE&4294967167 != 67 {
		goto m
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aG
n:
	u = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4694296862507663360
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 0
	Fn10143(m, b+512, 3, b+464)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	bd = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	Fn10157(m, b+592, b+224, 214592, 5386632)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	Fn10157(m, b+512, b+208, 128032, 5386704)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if j == 0 {
		goto o
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if j != 7 {
		n = l
		k = j
		goto f
	}
	if base.I32_trunc_sat_f64_u(l) != 0 {
		n = l
		k = j
		goto f
	}
o:
	n = float64(0)
	k = 7
f:
	p = 4
	Fn9120(m, b+576, p)
	a = m.M
	be = *(*float64)(unsafe.Add(a, uint32(b)+576))
	d = e + base.I32_trunc_sat_f64_u(be)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aJ)
	W = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(W)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4694296450190802944
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693368118779576320
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bd
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = n
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	if q != 0 {
		goto p
	}
	X = Fn10115(m, 704296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(X)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	aO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	Fn9394(m, b+512, b+192, 2464584, b+176)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
q:
	if g != 72 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e+o)+12))
	if Z == 0 {
		goto s
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	Fn10157(m, b+560, b+96, 111680, 5386776)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	Fn9870(m, b+512, b+80, b+64, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
i:
	if t == 0 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = av
	N = Fn10003(m, b+320)
	a = m.M
	if N == 0 {
		goto b
	}
	goto d
k:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	Fn10157(m, b+640, b+288, 46288, 5386488)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto l
m:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	Fn9072(m, b+512, b+240)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto n
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto q
r:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	Fn10157(m, b+544, b+160, 111680, 6287064)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bb
	Fn9870(m, b+512, b+144, b+128, b+112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
s:
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	h = Fn10049(m, ac, 72)
	a = m.M
	i = e + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	r = 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + r
	s = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	Fn10109(m, h, s, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(h)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	Fn9301(m, b+512, b+r, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5295(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, b, Q, R, n, k, d, g, S, o, T, U, p, h, V, q int32
	var W, X, r, i, Y, s, Z, aa, t, j, ab, u, ac, ad, v, e int32
	var w, ae, af, l, x, c, y, ag, z, A, ah, ai, aj, ak int32
	var f, B, al, am, an, ao, C, ap, aq, ar, as, D, at, au, av, aw int64
	var E, ax, ay, az, aA, F, aB, aC, aD, G, aE, aF, H, aG, aH, aI int64
	var I int64
	var J, K, L, N, O, aJ, aK float64
	P = m.G0
	b = P - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(Q-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	n = 2
	k = Fn10114(m, l1, n)
	a = m.M
	Fn9120(m, b+368, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = d + base.I32_trunc_sat_f64_u(J)
	S = 17347
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4695318308809867264
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694986737334616064
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	if o != 0 {
		goto c
	}
	T = Fn10115(m, 823200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(T)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	Fn9394(m, b+272, b+176, 2526504, b+160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	p = 2
	Fn9120(m, b+352, p)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(b)+352))
	h = d + base.I32_trunc_sat_f64_u(K)
	V = 17347
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4695318308809867264
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694798308529405952
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	if q != 0 {
		goto e
	}
	W = Fn10115(m, 823232)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(W)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	Fn9394(m, b+272, b+144, 2526576, b+128)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	as = *(*int64)(unsafe.Add(a, uint32(b)+360))
	r = 2
	Fn9120(m, b+336, r)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+336))
	i = d + base.I32_trunc_sat_f64_u(L)
	Y = 17219
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(Y)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695318308809867264
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695318996004634624
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	if s != 0 {
		goto g
	}
	Z = Fn10115(m, 823280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(Z)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	at = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	Fn9394(m, b+272, b+112, 2526648, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	t = 2
	Fn9120(m, b+320, t)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+320))
	j = d + base.I32_trunc_sat_f64_u(N)
	ab = 17219
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(ab)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695318308809867264
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695318996004634624
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if u != 0 {
		goto i
	}
	ac = Fn10115(m, 823312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ac)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	Fn9394(m, b+272, b+80, 2526720, b+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
j:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	v = 4
	Fn9120(m, b+304, v)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(O)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = K
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = J
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = N
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if w != 0 {
		goto k
	}
	ae = Fn10115(m, 823344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ae)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	Fn9394(m, b+272, b+48, 2526792, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
l:
	l = d + k
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = O
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto m
	}
	Fn10056(m, k)
	a = m.M
m:
	x = 28
	Fn9120(m, b+272, x)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aF
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aJ)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695320232955215872
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695320095516262400
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	y = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695320439113646080
	ag = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(ag)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695320645272076288
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695320782711029760
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695320920149983232
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695321057588936704
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695321195027890176
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695321332466843648
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695321607344750592
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695321882222657536
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695322431978471424
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846791582307042243
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695323050453762048
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695179151869476864
	z = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 4695323187892715520
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if A != 0 {
		goto n
	}
	ah = Fn10115(m, 823784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(ah)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	aG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	Fn9394(m, b+272, b+16, 2526864, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
o:
	aK = *(*float64)(unsafe.Add(a, uint32(b)+368))
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = aK
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto p
	}
	Fn10056(m, k)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = Fn10113(m, aj+6666, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ak)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(o)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(q)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(s)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(u)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(w)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto o
}
func Fn5350(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, S, T, n, k, d, g, U, p, V, W, q, h, X, r int32
	var Y, Z, s, i, aa, t, ab, ac, u, j, ad, v, ae, af, w, e int32
	var x, ag, ah, l, y, c, z, o, A, ai, aj, ak, al int32
	var f, B, am, an, ao, ap, C, aq, ar, as, at, D, au, av, aw, ax int64
	var E, ay, az, aA, aB, F, aC, aD, aE, G, aF, aG, H, I, J, aH int64
	var aI, aJ, K int64
	var L, N, O, P, Q, aK, aL float64
	R = m.G0
	b = R - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(S-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	n = 2
	k = Fn10114(m, l1, n)
	a = m.M
	Fn9120(m, b+368, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = d + base.I32_trunc_sat_f64_u(L)
	U = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694885169948000256
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694885032509046784
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(n)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if p != 0 {
		goto c
	}
	V = Fn10115(m, 772776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(V)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	Fn9394(m, b+272, b+176, 2511600, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+376))
	q = 2
	Fn9120(m, b+352, q)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+352))
	h = d + base.I32_trunc_sat_f64_u(N)
	X = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4694885169948000256
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694832187231436800
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	if r != 0 {
		goto e
	}
	Y = Fn10115(m, 772808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(Y)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	Fn9394(m, b+272, b+144, 2511672, b+128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	s = 2
	Fn9120(m, b+336, s)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+336))
	i = d + base.I32_trunc_sat_f64_u(O)
	aa = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694885169948000256
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693496761640026112
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	if t != 0 {
		goto g
	}
	ab = Fn10115(m, 772840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(ab)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	Fn9394(m, b+272, b+112, 2511744, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+344))
	u = 2
	Fn9120(m, b+320, u)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+320))
	j = d + base.I32_trunc_sat_f64_u(P)
	ad = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(ad)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694885169948000256
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4693496761640026112
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	if v != 0 {
		goto i
	}
	ae = Fn10115(m, 772872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ae)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	Fn9394(m, b+272, b+80, 2511816, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	w = 4
	Fn9120(m, b+304, w)
	a = m.M
	Q = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(Q)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = N
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = O
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = P
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	if x != 0 {
		goto k
	}
	ag = Fn10115(m, 772904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ag)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	Fn9394(m, b+272, b+48, 2511888, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
l:
	l = d + k
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = Q
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto m
	}
	Fn10056(m, k)
	a = m.M
m:
	y = 28
	Fn9120(m, b+272, y)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aG
	aK = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aK)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694799614199463936
	H = 4676459347931299840
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	I = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	z = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4694799820357894144
	o = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4694799957796847616
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4694800095235801088
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4694800232674754560
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4694800370113708032
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4694800507552661504
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4694800644991614976
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4694800782430568448
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4694800919869521920
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4694801194747428864
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4694801469625335808
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4694801607064289280
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if A != 0 {
		goto n
	}
	ai = Fn10115(m, 772952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(ai)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	aH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	Fn9394(m, b+272, b+16, 2511960, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
o:
	aL = *(*float64)(unsafe.Add(a, uint32(b)+368))
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = aL
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto p
	}
	Fn10056(m, k)
	a = m.M
p:
	ak = *(*int32)(unsafe.Add(a, _consts[9]))
	al = Fn10113(m, ak+6510, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(al)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(p)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(r)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(t)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(v)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto o
}
func Fn5403(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, b, Q, R, n, k, d, g, S, o, T, U, p, h, V, q int32
	var W, X, r, i, Y, s, Z, aa, t, j, ab, u, ac, ad, v, e int32
	var w, ae, af, l, x, c, ag, y, ah, ai, z, aj, ak, al, am int32
	var f, A, an, ao, ap, aq, B, ar, as, at, au, C, av, aw, ax, ay int64
	var D, az, aA, aB, aC, E, aD, aE, aF, F, aG, aH, G, H, aI, aJ int64
	var aK, I int64
	var J, K, L, N, O, aL, aM float64
	P = m.G0
	b = P - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(Q-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	n = 2
	k = Fn10114(m, l1, n)
	a = m.M
	Fn9120(m, b+368, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = d + base.I32_trunc_sat_f64_u(J)
	S = 17219
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4695048172546818048
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4695047966388387840
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	if o != 0 {
		goto c
	}
	T = Fn10115(m, 791768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(T)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	an = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	Fn9394(m, b+272, b+176, 2517648, b+160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	p = 2
	Fn9120(m, b+352, p)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(b)+352))
	h = d + base.I32_trunc_sat_f64_u(K)
	V = 17219
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4695048172546818048
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4695048722302631936
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if q != 0 {
		goto e
	}
	W = Fn10115(m, 791816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(W)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	ar = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	Fn9394(m, b+272, b+144, 2517720, b+128)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	au = *(*int64)(unsafe.Add(a, uint32(b)+360))
	r = 2
	Fn9120(m, b+336, r)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+336))
	i = d + base.I32_trunc_sat_f64_u(L)
	Y = 17219
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(Y)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695048172546818048
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695049134619492352
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	if s != 0 {
		goto g
	}
	Z = Fn10115(m, 791872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(Z)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	av = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	Fn9394(m, b+272, b+112, 2517792, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+344))
	t = 2
	Fn9120(m, b+320, t)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+320))
	j = d + base.I32_trunc_sat_f64_u(N)
	ab = 17219
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(ab)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695048172546818048
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695049134619492352
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	if u != 0 {
		goto i
	}
	ac = Fn10115(m, 791904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ac)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	Fn9394(m, b+272, b+80, 2517864, b+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
j:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	v = 4
	Fn9120(m, b+304, v)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(O)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aC)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = K
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = J
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = N
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	if w != 0 {
		goto k
	}
	ae = Fn10115(m, 791936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ae)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	Fn9394(m, b+272, b+48, 2517936, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
l:
	l = d + k
	F = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = O
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto m
	}
	Fn10056(m, k)
	a = m.M
m:
	x = 28
	Fn9120(m, b+272, x)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aH
	aL = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aL)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695050509009027072
	G = 4695050302850596864
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4695050921325887488
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410372432116925
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	ag = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(ag)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695051058764840960
	y = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695051264923271168
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695051402362224640
	ah = 67
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695051539801178112
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695051814679085056
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695052089556992000
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695052364434898944
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695052639312805888
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695052914190712832
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695053395227049984
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846791580151137091
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695053944982863872
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695054219860770816
	ai = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(ai)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = G
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	if z != 0 {
		goto n
	}
	aj = Fn10115(m, 792472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(aj)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	aI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	Fn9394(m, b+272, b+16, 2518008, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
o:
	aM = *(*float64)(unsafe.Add(a, uint32(b)+368))
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = aM
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto p
	}
	Fn10056(m, k)
	a = m.M
p:
	al = *(*int32)(unsafe.Add(a, _consts[9]))
	am = Fn10113(m, al+6576, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(am)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(o)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(q)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(s)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(u)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(w)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
	goto o
}
func Fn6752(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, b, ac, ad, y, c, e, ae, f, p, af, z, A, B, ag, ah int32
	var C, g, ai, h, q, aj, D, E, F, ak, al, am, an, ao, G, i int32
	var ap, j, r, aq, H, I, J, ar, as, at, au, av, K, k, aw, l int32
	var s, ax, L, N, O, ay, az, P, n, aA, o, t, aB, Q, R, S int32
	var aC, aD, aE, aF int32
	var d, aG, aH, aI, aJ, T, U, aK, aL, aM, aN, aO, aP, V, W, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, X, Y, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, u, v, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, w, x, Z, aa, bs, bt, bu int64
	var bv int64
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF float64
	ab = m.G0
	b = ab - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ac-(b+480)) < 131073 {
		goto b
	}
	Fn8678(m, b+480)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	y = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto i
	}
	e = y
j:
	if e == 0 {
		f = y
		goto k
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ae
k:
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[57])))
	if int32(uint32(p)>>16) != f {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	z = c + af
	A = p & 65535
	B = A << 3
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aH
	bx = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bx
l:
	T = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	Fn9881(m, b+464, b+336, b+320)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = 0
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aM == 7 {
		goto m
	}
	g = C
n:
	if g == 0 {
		h = C
		goto o
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ai
o:
	if h == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[58])))
	if int32(uint32(q)>>16) != h {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	D = c + aj
	E = q & 65535
	F = E << 3
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aN
	bz = *(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bz
p:
	V = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	Fn10157(m, b+416, b+288, 3152, 3520608)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	Fn9907(m, b+384, b+272)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if an == 0 {
		goto q
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	Fn9166(m, b+448, b+256, 131160, b+240, 3520680, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aZ
	G = 0
	bA = *(*float64)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a0 == 7 {
		goto r
	}
	i = G
s:
	if i == 0 {
		j = G
		goto t
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ap
t:
	if j == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[59])))
	if int32(uint32(r)>>16) != j {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	H = c + aq
	I = r & 65535
	J = I << 3
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	bB = *(*float64)(unsafe.Add(a, uint32(H+J+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bB
u:
	X = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a5
	Fn9881(m, b+400, b+208, b+192)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if at == 0 {
		goto v
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	Fn9166(m, b+384, b+176, 127912, b+160, 3520824, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bb
	av = Fn10129(m, b+144, 153848, 8)
	a = m.M
	if av == 0 {
		goto w
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bd
	K = 0
	bC = *(*float64)(unsafe.Add(a, uint32(l1)))
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if be == 7 {
		goto x
	}
	k = K
y:
	if k == 0 {
		l = K
		goto z
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aw
z:
	if l == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[60])))
	if int32(uint32(s)>>16) != l {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	L = c + ax
	N = s & 65535
	O = N << 3
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bf
	bD = *(*float64)(unsafe.Add(a, uint32(L+O+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bD
A:
	u = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bl
	Fn9870(m, b+384, b+112, b+96, b+80)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
w:
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bn
	P = 0
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bo == 7 {
		goto B
	}
	n = P
C:
	if n == 0 {
		o = P
		goto D
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aA
D:
	if o == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[61])))
	if int32(uint32(t)>>16) != o {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Q = c + aB
	R = t & 65535
	S = R << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bp
	bF = *(*float64)(unsafe.Add(a, uint32(Q+S+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bF
h:
	w = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = x
	Z = 4682301602965487616
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		m.G0 = b + 2528
		return
	}
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(bw)
	goto j
c:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aJ
	Fn9162(m, b+384, b+352, 244960, 3520464)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto l
m:
	g = base.I32_trunc_sat_f64_u(by)
	goto n
d:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aP
	Fn9162(m, b+384, b+304, 245536, 3520536)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto p
v:
	Fn10017(m, 42, 96824)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	i = base.I32_trunc_sat_f64_u(bA)
	goto s
e:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a3
	Fn9162(m, b+384, b+224, 307064, 3520752)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto u
x:
	k = base.I32_trunc_sat_f64_u(bC)
	goto y
f:
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	Fn9162(m, b+384, b+128, 307096, 3520896)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto A
B:
	n = base.I32_trunc_sat_f64_u(bE)
	goto C
g:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	Fn9162(m, b+384, b+64, 245008, 3520968)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn6915(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, b, x, y, ag, ah, ai, z, A, aj, ak, B, n, o, e, C int32
	var al, am, D, an, E, ao, F, G, H, d, p, ap, I, aq, ar, as int32
	var at, f, au, J, av, aw, ax, ay, K, q, az, L, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, g, aK, N, aL, aM, aN, O, P, r, Q int32
	var R, aO, s, aP, aQ, aR int32
	var c, S, h, T, aS, aT, aU, aV, aW, aX, t, aY, aZ, a0, a1, a2 int64
	var U, a3, a4, a5, a6, V, i, W, a7, a8, a9, ba, u, j, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, v, X int64
	var br, bs, bt, k, Y, bu, bv, bw, bx, by, Z int64
	var bz, bA, w, aa, bB, ab, bC, bD, bE, ac, bF, bG, l, ad, ae float64
	_, _, _, _, _ = ai, ak, al, ax, aQ
	af = m.G0
	b = af - 2704
	m.G0 = b
	x = -1
	y = 0
m:
	if x == 1 {
		H = y
		goto b
	}
	if 33030144 <= uint32(b+640) {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ag-(b+640)) < 131073 {
		goto c
	}
	Fn8678(m, b+640)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	c = 0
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
	ai = 0
	z = *(*int32)(unsafe.Add(a, _consts[62]))
	A = z + 1
	*(*int32)(unsafe.Add(a, _consts[62])) = A
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	aj = *(*int32)(unsafe.Add(a, _consts[63]))
	if z < aj {
		E = A
		goto d
	}
	ak = 0
	B = *(*int32)(unsafe.Add(a, _consts[62]))
	n = *(*int32)(unsafe.Add(a, _consts[63]))
	if B <= n {
		C = n
		goto n
	}
	o = n
o:
	if o != 0 {
		goto p
	}
	e = 8
q:
	if e < B {
		o = e
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = e
	C = e
n:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[64]))
	D = Fn8674(m, am, C*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[64])) = D
	if D != 0 {
		goto r
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 2704
	return
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*float64)(unsafe.Add(a, uint32(l0))) = ae
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = aR + -1
	goto e
g:
	by = *(*int64)(unsafe.Add(a, uint32(b)+584))
	Z = by
	ae = ad
	goto f
s:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(N)
	goto g
a:
	aN = int32(m.ExcTag)
	bx = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aN == 0 {
		goto t
	}
	m.ExcPending = 1
u:
	return
b:
	if H != 0 {
		goto v
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = d + l1
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	I = d + ap
	S = int64(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[65]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = S
	bz = *(*float64)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bz
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	T = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	bA = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	aS = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	aT = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	Fn9876(m, b+624, b+200, b+184, b+168, b+152)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aX
	Fn10157(m, b+496, b+136, 710232, 5563968)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+496))
	t = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = w
	if 1 < uint64(t+-1) {
		goto w
	}
	aa = float64(0)
	if base.F64_gt(w, aa)|base.F64_lt(w, aa) == 1 {
		goto h
	}
i:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	Fn10157(m, b+608, b+56, 268376, 5564112)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ac = float64(0)
	v = 0
	X = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if X == v {
		k = v
		l = ac
		goto j
	}
	if X != 7 {
		goto x
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.I32_trunc_sat_f64_u(bF) == 0 {
		k = v
		l = ac
		goto j
	}
x:
	br = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	Fn10157(m, b+592, b+40, 710344, 5564184)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+600))
	bG = *(*float64)(unsafe.Add(a, uint32(b)+592))
	k = bt
	l = bG
j:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = l
	Fn9120(m, b+576, 2)
	a = m.M
	ad = *(*float64)(unsafe.Add(a, uint32(b)+576))
	g = d + base.I32_trunc_sat_f64_u(ad)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = l
	aK = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aK)
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	if N != 0 {
		goto s
	}
	aL = Fn10115(m, 751232)
	a = m.M
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(aL)
	bu = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Fn9394(m, b+432, b+24, 2495832, b+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
d:
	ao = *(*int32)(unsafe.Add(a, _consts[64]))
	F = ao + E*164 + -164
	G = b + 396
	if G == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	H = 0
	goto b
r:
	an = *(*int32)(unsafe.Add(a, _consts[62]))
	E = an
	goto d
p:
	e = o << 1
	goto q
y:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = ay + -1
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	q = K + l1
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	L = K + az
	V = int64(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[68]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	bC = *(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bC
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	W = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	bD = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = V
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ba
	Fn9876(m, b+576, b+376, b+360, b+344, b+328)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if u == 0 {
		goto z
	}
	if u != 7 {
		goto k
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(bE) != 0 {
		goto k
	}
z:
	Fn10017(m, 42, 97192)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	Fn10157(m, b+608, b+104, 433376, 5564040)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+608))
	Fn9120(m, b+592, 2)
	a = m.M
	ab = *(*float64)(unsafe.Add(a, uint32(b)+592))
	f = d + base.I32_trunc_sat_f64_u(ab)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(a2)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bB
	au = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(au)
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	if J != 0 {
		goto A
	}
	av = Fn10115(m, 751208)
	a = m.M
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(av)
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn9394(m, b+464, b+88, 2495760, b+72)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
B:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	Z = a6
	ae = ab
	goto f
w:
	if t == 0 {
		goto i
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	as = Fn10003(m, b+120)
	a = m.M
	if as == 0 {
		goto i
	}
	goto h
A:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(J)
	goto B
k:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[9]))
	aE = Fn10113(m, aD+6168, aC)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(aE)
	if base.I32_wrap_i64(u) != 32 {
		goto C
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	bb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	Fn8768(m, b+544, b+248, b+232, b+216)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
D:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	goto e
C:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	Fn10157(m, b+528, b+312, 54560, 6300456)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bm
	Fn9870(m, b+544, b+296, b+280, b+264)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto D
t:
	O = int32(bx)
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(O+4)))
	r = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = b + 396
	R = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if R == 0 {
		goto l
	}
	if Q == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if aO == Q {
		goto E
	}
	s = 0
F:
	if s != 0 {
		goto G
	}
	Fn66(m, r, P)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	x = s
	y = P
	goto m
l:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	s = R
	goto F
}
func Fn6981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, B, o, d, ad, C, ae, af, e, ag, ah, ai, aj int32
	var ak, al int32
	var f, D, E, p, am, an, q, ao, F, ap, aq, ar, as, at, G, au int64
	var r, s, av, t, aw, k, H, I, J, ax, u, l, K, L, N, ay int64
	var v, O, P, Q, az, w, aA, aB, aC, aD, aE, aF, aG, aH, aI, x int64
	var aJ, n, R, S, T, aK, y, U, V, W, aL, z, X, Y, Z, aM int64
	var A, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var g, aZ, a0, a1, a2, h, c, a3, i, j float64
	aa = m.G0
	b = aa - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ab-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(D) != 0 {
		p = D
		goto o
	}
	E = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	p = E
o:
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = 3
	Fn9120(m, b+400, B)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aZ)
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681786481767874560
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	if C != 0 {
		goto p
	}
	ae = Fn10115(m, 191576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ae)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9394(m, b+352, b+192, 2177952, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
q:
	e = o + l1
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn10157(m, b+352, b+160, 102592, 2816736)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	av = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	Fn10157(m, b+352, b+144, 133880, 2816808)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	H = t + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	I = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(I) {
		goto s
	}
	J = I
t:
	u = J
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	K = l + -1
	if 3 < uint64(K) {
		goto c
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	L = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(L) {
		goto v
	}
	N = L
w:
	v = N
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674220808
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	O = q + -1
	if 3 < uint64(O) {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	P = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(P) {
		goto y
	}
	Q = P
z:
	w = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a3
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn10157(m, b+352, b+80, 127936, 2816880)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
	R = x + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	S = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(S) {
		goto B
	}
	T = S
C:
	y = T
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	U = l + -1
	if 3 < uint64(U) {
		goto f
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	V = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(V) {
		goto E
	}
	W = V
F:
	z = W
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = p + -1
	if 3 < uint64(X) {
		goto g
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto G
	}
	Y = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(Y) {
		goto H
	}
	Z = Y
I:
	A = Z
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto J
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn10004(m, l0, b+16, b)
	a = m.M
K:
	m.G0 = b + 2496
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(C)
	goto q
b:
	u = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
r:
	if base.F64_ge(h, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	ax = Fn9997(m, h)
	a = m.M
	u = ax
	goto i
s:
	J = 9221120237041090560
	goto t
c:
	v = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
u:
	if base.F64_ge(c, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	ay = Fn9997(m, c)
	a = m.M
	v = ay
	goto j
v:
	N = 9221120237041090560
	goto w
d:
	w = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
x:
	if base.F64_ge(g, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	az = Fn9997(m, g)
	a = m.M
	w = az
	goto k
y:
	Q = 9221120237041090560
	goto z
e:
	y = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
A:
	if base.F64_ge(i, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	aK = Fn9997(m, i)
	a = m.M
	y = aK
	goto l
B:
	T = 9221120237041090560
	goto C
f:
	z = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
D:
	if base.F64_ge(c, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	aL = Fn9997(m, c)
	a = m.M
	z = aL
	goto m
E:
	W = 9221120237041090560
	goto F
g:
	A = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
G:
	if base.F64_ge(j, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
Q:
	aM = Fn9997(m, j)
	a = m.M
	A = aM
	goto n
H:
	Z = 9221120237041090560
	goto I
J:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto K
}
func Fn7254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, B, o, d, ad, C, ae, af, e, ag, ah, ai, aj int32
	var ak, al int32
	var f, D, E, p, am, an, q, ao, F, ap, aq, ar, as, at, G, au int64
	var r, s, av, t, aw, k, H, I, J, ax, u, l, K, L, N, ay int64
	var v, O, P, Q, az, w, aA, aB, aC, aD, aE, aF, aG, aH, aI, x int64
	var aJ, n, R, S, T, aK, y, U, V, W, aL, z, X, Y, Z, aM int64
	var A, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var g, aZ, a0, a1, a2, h, c, a3, i, j float64
	aa = m.G0
	b = aa - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ab-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(D) != 0 {
		p = D
		goto o
	}
	E = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	p = E
o:
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = 3
	Fn9120(m, b+400, B)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aZ)
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681811220779499520
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72])))
	if C != 0 {
		goto p
	}
	ae = Fn10115(m, 183496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ae)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9394(m, b+352, b+192, 2169816, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
q:
	e = o + l1
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn10157(m, b+352, b+160, 102952, 2784408)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	av = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	Fn10157(m, b+352, b+144, 111736, 2784480)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	H = t + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	I = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(I) {
		goto s
	}
	J = I
t:
	u = J
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	K = l + -1
	if 3 < uint64(K) {
		goto c
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	L = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(L) {
		goto v
	}
	N = L
w:
	v = N
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	O = q + -1
	if 3 < uint64(O) {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	P = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(P) {
		goto y
	}
	Q = P
z:
	w = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a3
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn10157(m, b+352, b+80, 127936, 2784552)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
	R = x + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	S = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(S) {
		goto B
	}
	T = S
C:
	y = T
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	U = l + -1
	if 3 < uint64(U) {
		goto f
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	V = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(V) {
		goto E
	}
	W = V
F:
	z = W
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = p + -1
	if 3 < uint64(X) {
		goto g
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto G
	}
	Y = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(Y) {
		goto H
	}
	Z = Y
I:
	A = Z
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto J
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn10004(m, l0, b+16, b)
	a = m.M
K:
	m.G0 = b + 2496
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(C)
	goto q
b:
	u = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
r:
	if base.F64_ge(h, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	ax = Fn9997(m, h)
	a = m.M
	u = ax
	goto i
s:
	J = 9221120237041090560
	goto t
c:
	v = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
u:
	if base.F64_ge(c, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	ay = Fn9997(m, c)
	a = m.M
	v = ay
	goto j
v:
	N = 9221120237041090560
	goto w
d:
	w = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
x:
	if base.F64_ge(g, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	az = Fn9997(m, g)
	a = m.M
	w = az
	goto k
y:
	Q = 9221120237041090560
	goto z
e:
	y = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
A:
	if base.F64_ge(i, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	aK = Fn9997(m, i)
	a = m.M
	y = aK
	goto l
B:
	T = 9221120237041090560
	goto C
f:
	z = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
D:
	if base.F64_ge(c, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	aL = Fn9997(m, c)
	a = m.M
	z = aL
	goto m
E:
	W = 9221120237041090560
	goto F
g:
	A = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
G:
	if base.F64_ge(j, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
Q:
	aM = Fn9997(m, j)
	a = m.M
	A = aM
	goto n
H:
	Z = 9221120237041090560
	goto I
J:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto K
}
func Fn7618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, B, o, d, ad, C, ae, af, e, ag, ah, ai, aj int32
	var ak, al int32
	var f, D, E, p, am, an, q, ao, F, ap, aq, ar, as, at, G, au int64
	var r, s, av, t, aw, k, H, I, J, ax, u, l, K, L, N, ay int64
	var v, O, P, Q, az, w, aA, aB, aC, aD, aE, aF, aG, aH, aI, x int64
	var aJ, n, R, S, T, aK, y, U, V, W, aL, z, X, Y, Z, aM int64
	var A, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var g, aZ, a0, a1, a2, h, c, a3, i, j float64
	aa = m.G0
	b = aa - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ab-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(D) != 0 {
		p = D
		goto o
	}
	E = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	p = E
o:
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = 3
	Fn9120(m, b+400, B)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aZ)
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681817817849266176
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	if C != 0 {
		goto p
	}
	ae = Fn10115(m, 184280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ae)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9394(m, b+352, b+192, 2170752, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
q:
	e = o + l1
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn10157(m, b+352, b+160, 103048, 2787792)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	av = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	Fn10157(m, b+352, b+144, 111736, 2787864)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	H = t + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	I = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(I) {
		goto s
	}
	J = I
t:
	u = J
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	K = l + -1
	if 3 < uint64(K) {
		goto c
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	L = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(L) {
		goto v
	}
	N = L
w:
	v = N
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	O = q + -1
	if 3 < uint64(O) {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	P = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(P) {
		goto y
	}
	Q = P
z:
	w = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a3
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn10157(m, b+352, b+80, 127936, 2787936)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
	R = x + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	S = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(S) {
		goto B
	}
	T = S
C:
	y = T
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	U = l + -1
	if 3 < uint64(U) {
		goto f
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	V = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(V) {
		goto E
	}
	W = V
F:
	z = W
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = p + -1
	if 3 < uint64(X) {
		goto g
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto G
	}
	Y = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(Y) {
		goto H
	}
	Z = Y
I:
	A = Z
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto J
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn10004(m, l0, b+16, b)
	a = m.M
K:
	m.G0 = b + 2496
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(C)
	goto q
b:
	u = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
r:
	if base.F64_ge(h, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	ax = Fn9997(m, h)
	a = m.M
	u = ax
	goto i
s:
	J = 9221120237041090560
	goto t
c:
	v = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
u:
	if base.F64_ge(c, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	ay = Fn9997(m, c)
	a = m.M
	v = ay
	goto j
v:
	N = 9221120237041090560
	goto w
d:
	w = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
x:
	if base.F64_ge(g, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	az = Fn9997(m, g)
	a = m.M
	w = az
	goto k
y:
	Q = 9221120237041090560
	goto z
e:
	y = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
A:
	if base.F64_ge(i, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	aK = Fn9997(m, i)
	a = m.M
	y = aK
	goto l
B:
	T = 9221120237041090560
	goto C
f:
	z = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
D:
	if base.F64_ge(c, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	aL = Fn9997(m, c)
	a = m.M
	z = aL
	goto m
E:
	W = 9221120237041090560
	goto F
g:
	A = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
G:
	if base.F64_ge(j, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
Q:
	aM = Fn9997(m, j)
	a = m.M
	A = aM
	goto n
H:
	Z = 9221120237041090560
	goto I
J:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto K
}
func Fn8599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, B, o, d, ad, C, ae, af, e, ag, ah, ai, aj int32
	var ak, al int32
	var f, D, E, p, am, an, q, ao, F, ap, aq, ar, as, at, G, au int64
	var r, s, av, t, aw, k, H, I, J, ax, u, l, K, L, N, ay int64
	var v, O, P, Q, az, w, aA, aB, aC, aD, aE, aF, aG, aH, aI, x int64
	var aJ, n, R, S, T, aK, y, U, V, W, aL, z, X, Y, Z, aM int64
	var A, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var g, aZ, a0, a1, a2, h, c, a3, i, j float64
	aa = m.G0
	b = aa - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ab-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(D) != 0 {
		p = D
		goto o
	}
	E = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	p = E
o:
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = 3
	Fn9120(m, b+400, B)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aZ)
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682204296186429440
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[74])))
	if C != 0 {
		goto p
	}
	ae = Fn10115(m, 190848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ae)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9394(m, b+352, b+192, 2177376, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
q:
	e = o + l1
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn10157(m, b+352, b+160, 108672, 2813856)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	av = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	Fn10157(m, b+352, b+144, 133880, 2813928)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	H = t + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	I = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(I) {
		goto s
	}
	J = I
t:
	u = J
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	K = l + -1
	if 3 < uint64(K) {
		goto c
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	L = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(L) {
		goto v
	}
	N = L
w:
	v = N
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674220808
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	O = q + -1
	if 3 < uint64(O) {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	P = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(P) {
		goto y
	}
	Q = P
z:
	w = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a3
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn10157(m, b+352, b+80, 127936, 2814000)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
	R = x + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	S = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(S) {
		goto B
	}
	T = S
C:
	y = T
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	U = l + -1
	if 3 < uint64(U) {
		goto f
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	V = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(V) {
		goto E
	}
	W = V
F:
	z = W
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = p + -1
	if 3 < uint64(X) {
		goto g
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto G
	}
	Y = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(Y) {
		goto H
	}
	Z = Y
I:
	A = Z
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto J
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn10004(m, l0, b+16, b)
	a = m.M
K:
	m.G0 = b + 2496
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(C)
	goto q
b:
	u = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
r:
	if base.F64_ge(h, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	ax = Fn9997(m, h)
	a = m.M
	u = ax
	goto i
s:
	J = 9221120237041090560
	goto t
c:
	v = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
u:
	if base.F64_ge(c, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	ay = Fn9997(m, c)
	a = m.M
	v = ay
	goto j
v:
	N = 9221120237041090560
	goto w
d:
	w = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
x:
	if base.F64_ge(g, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	az = Fn9997(m, g)
	a = m.M
	w = az
	goto k
y:
	Q = 9221120237041090560
	goto z
e:
	y = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
A:
	if base.F64_ge(i, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	aK = Fn9997(m, i)
	a = m.M
	y = aK
	goto l
B:
	T = 9221120237041090560
	goto C
f:
	z = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
D:
	if base.F64_ge(c, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	aL = Fn9997(m, c)
	a = m.M
	z = aL
	goto m
E:
	W = 9221120237041090560
	goto F
g:
	A = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
G:
	if base.F64_ge(j, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
Q:
	aM = Fn9997(m, j)
	a = m.M
	A = aM
	goto n
H:
	Z = 9221120237041090560
	goto I
J:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto K
}
func Fn8959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, T, aA, aB, aC, s, U, aD, V, W, X, aE, aF, aG, aH, aI int64
	var aJ, F, i, Y, aK, aL, aM, Z, aN, aO, aP, aQ, k, aa, G, ab int64
	var aR, aS, aT, aU, aV, t, ac, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6 int64
	var a7, b, a8, g, a9, h, c, ba, u, v, ad, ae, af, p, H, ag int32
	var ah, I, q, bb, bc, bd, ai, be, w, x, J, aj, ak, al, am, K int32
	var bf, bg, bh, L, r, d, an, l, bi, bj, bk, bl, ao, bm, ap, y int32
	var aq, bn, z, A, N, ar, as, at, au, O, bo, bp, bq, br, av, P int32
	var bs, bt, bu, bv int32
	var bw, n, bx, B, e, aw, C, Q, ax, by, o, R, ay, D, f, S float64
	var az, E float64
	j = 0
	a7 = m.G0
	b = a7 - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 != 0 {
		goto u
	}
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l3))) = T
u:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g = base.I32_wrap_i64(aA)
	if uint32(g+-92) <= 4294967283 {
		goto v
	}
	a9 = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = h + base.I32_trunc_sat_f64_u(bw)
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(h+(ba-u)+-4)))
	if v < a9 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < ad {
		q = ad
		goto f
	}
	if 83 <= uint32(g) {
		goto w
	}
	p = 1
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < H {
		goto x
	}
	if v < u {
		goto e
	}
	n = base.F64_floor(base.F64_div(base.F64_convert_i32_s(v-u), base.F64_convert_i32_u(p)))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto i
	}
	I = base.I32_trunc_sat_f64_s(n)
y:
	if -1 < I {
		q = I
		goto f
	}
e:
	Fn10017(m, 42, 52488)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 55384)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 55352)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 52456)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bb != 6 {
		goto A
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	bx = *(*float64)(unsafe.Add(a, uint32(l4)))
	bc = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(bx))))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_s(bc)
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	U = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	bd = Fn10148(m, b+240, b+224)
	a = m.M
	if bd != -1 {
		L = 0
		goto B
	}
	if q == 0 {
		goto z
	}
	if g != 81 {
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai != -1 {
		K = ai
		goto j
	}
	B = float64(0)
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(h+(be-w)+-4)))
	if x < 0 {
		e = B
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < J {
		goto D
	}
	if x < w {
		e = B
		goto c
	}
	aj = x - w
	if 0 <= aj {
		ak = aj
		goto k
	}
	e = B
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto l
	}
	K = base.I32_trunc_sat_f64_s(e)
j:
	if K != 0 {
		goto E
	}
	aw = float64(0)
	V = 0
F:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aw
G:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	L = 1
B:
	if uint32(q) <= uint32(L) {
		goto H
	}
	r = g & 255
	d = L
I:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	if 80 < r {
		goto J
	}
	if r == 67 {
		goto m
	}
	if base.B2i32(r == 72) == 0 {
		goto n
	}
	C = base.F64_convert_i32_s(d)
	if -1 < d {
		l = d
		goto K
	}
	if base.F64_gt(C, float64(0)) != 0 {
		goto L
	}
	an = 0
M:
	l = an
K:
	if 2147483646 < uint32(l) {
		goto o
	}
	if base.F64_ne(C, base.F64_convert_i32_u(l)) != 0 {
		goto o
	}
	Q = float64(0)
	F = 0
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(bi) <= uint32(l) {
		k = F
		o = Q
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bj) <= uint32(l) {
		k = F
		o = Q
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int64)(unsafe.Add(a, uint32(h+bk+l<<3)))
	if i == 0 {
		k = F
		o = Q
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto N
	}
	k = 1
	o = base.F64_reinterpret_i64(i)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = o
	E = C
h:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = E
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	aY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn9924(m, b+336, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	av = d + 1
	if av < d {
		goto O
	}
	P = av
P:
	if P < q {
		d = P
		goto I
	}
H:
	m.G0 = b + 432
	return
w:
	if !(85 <= uint32(g)) {
		p = 2
		goto g
	}
	if !(87 <= uint32(g)) {
		p = 4
		goto g
	}
	if g == 90 {
		goto Q
	}
	ae = 8
R:
	if g == 89 {
		goto S
	}
	af = ae
T:
	p = af
	goto g
Q:
	ae = 4
	goto R
S:
	af = 2
	goto T
x:
	if v < H*p+u {
		goto e
	}
	q = H
	goto f
i:
	if base.F64_lt(n, float64(0)) != 0 {
		goto U
	}
	ag = 2147483647
V:
	if base.F64_ne(n, n) != 0 {
		goto W
	}
	ah = ag
X:
	I = ah
	goto y
U:
	ag = -2147483648
	goto V
W:
	ah = 0
	goto X
C:
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = W
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = X
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	Fn9290(m, b+416, b+208, b+192)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto G
k:
	e = base.F64_convert_i32_u(ak)
	goto c
D:
	if x < J+w {
		e = B
		goto c
	}
	ak = J
	goto k
l:
	if base.F64_lt(e, float64(0)) != 0 {
		goto Y
	}
	al = 2147483647
Z:
	if base.F64_ne(e, e) != 0 {
		goto aa
	}
	am = al
ab:
	K = am
	goto j
Y:
	al = -2147483648
	goto Z
aa:
	am = 0
	goto ab
E:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(h+bf)+4)))
	aw = base.F64_convert_i32_u(bg)
	V = 1
	goto F
a:
	return
n:
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	az = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = az
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	Fn9290(m, b+336, b+112, b+96)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aV
	E = az
	goto h
ac:
	R = base.F64_convert_i32_s(d)
	if -1 < d {
		y = d
		goto ad
	}
	if base.F64_gt(R, float64(0)) != 0 {
		goto ae
	}
	ap = 0
af:
	y = ap
ad:
	ay = float64(0)
	aa = 0
	if base.F64_ne(R, base.F64_convert_i32_u(y)) != 0 {
		G = aa
		S = ay
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq != -1 {
		O = aq
		goto q
	}
	D = float64(0)
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(h+(bn-z)+-4)))
	if A < 0 {
		f = D
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < N {
		goto ag
	}
	if A < z {
		f = D
		goto d
	}
	ar = A - z
	if 0 <= ar {
		as = ar
		goto r
	}
	f = D
d:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto s
	}
	O = base.I32_trunc_sat_f64_s(f)
q:
	if uint32(O) <= uint32(y) {
		G = aa
		S = ay
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h+bo+y)+4)))
	G = 1
	S = base.F64_convert_i32_u(bp)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = S
	E = R
	goto h
t:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	by = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = aQ
	o = by
	goto b
o:
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = C
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	Fn9290(m, b+336, b+144, b+128)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto t
N:
	if i&4398046511104 == 0 {
		goto ah
	}
	ao = b + 336
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	goto t
m:
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	ax = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ax
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Fn9060(m, b+400, b+176, b+160)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	E = ax
	goto h
J:
	if r == 81 {
		goto ac
	}
	if base.B2i32(r == 195) == 0 {
		goto n
	}
	goto m
L:
	an = -1
	goto M
ah:
	k = int64(uint64(i)>>43) & 255
	o = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto b
ae:
	ap = -1
	goto af
r:
	f = base.F64_convert_i32_u(as)
	goto d
ag:
	if A < N+z {
		f = D
		goto d
	}
	as = N
	goto r
s:
	if base.F64_lt(f, float64(0)) != 0 {
		goto ai
	}
	at = 2147483647
aj:
	if base.F64_ne(f, f) != 0 {
		goto ak
	}
	au = at
al:
	O = au
	goto q
ai:
	at = -2147483648
	goto aj
ak:
	au = 0
	goto al
O:
	P = 2147483647
	goto P
}
func Fn9357(m *base.Module) int32 {
	b := m.M
	var ag, a, g, ah, ai, aj, c, f, h, i, j, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, k int32
	var l, n, o, ay, az, aA, p, d, q, aB, aC, aD, aE, r, s, t int64
	var e, u, aF, aG, v, w, x, y, aH, aI, z, A, B, C, aJ, aK int64
	var D, E, F, G, aL, aM, H, I, J, K, aN, aO, L, N, O, P int64
	var aP, aQ, Q, R, S, T, aR, aS, U, V, W, X, aT, aU, Y, Z int64
	var aa, ab, aV, aW, ac, ad, ae, af, aX, aY int64
	_ = ak
	ag = m.G0
	a = ag - 1024
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[75]))
	if g != 0 {
		k = g
		goto b
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(b, _consts[0]))
	aj = int32(*(*uint8)(unsafe.Add(b, _consts[76])))
	c = Fn10049(m, aj, 7)
	b = m.M
	f = ai + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = ah
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474978283520
	h = c + 16
	i = 2147483647
	if uint32(h) < uint32(i) {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = j
	ak = 0
	*(*int32)(unsafe.Add(b, _consts[75])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = base.F64_convert_i32_u(c)
	l = 4680834854454034432
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = l
	n = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = o
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ay
	az = *(*int64)(unsafe.Add(b, _consts[77]))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = az
	aA = *(*int64)(unsafe.Add(b, _consts[78]))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = l
	Fn9338(m, a+976, a+592, a+576, a+560, 10)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	p = 4680835404209848320
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = p
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = d
	q = 4680835953965662208
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = q
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aC
	aD = *(*int64)(unsafe.Add(b, _consts[79]))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aD
	aE = *(*int64)(unsafe.Add(b, _consts[80]))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aE
	Fn9341(m, a+976, a+544, a+528, a+512, a+496, 3)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = 4635329916471083008
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = s
	t = 4680836503721476096
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = t
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = e
	u = 4680837053477289984
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = e
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aG
	Fn9341(m, a+976, a+480, a+464, a+448, a+432, 3)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = 4679360959117000704
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = w
	x = 4680840352012173312
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = y
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aI
	Fn9338(m, a+976, a+416, a+400, a+384, 10)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	z = 4679359859605372928
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = A
	B = 4680838152988917760
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = C
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aK
	Fn9338(m, a+976, a+368, a+352, a+336, 10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	D = 4679368655698395136
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = E
	F = 4680839252500545536
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = G
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aM
	Fn9338(m, a+976, a+320, a+304, a+288, 10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	H = 4679366456675139584
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = I
	J = 4680840901767987200
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = K
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aO
	Fn9338(m, a+976, a+272, a+256, a+240, 10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	L = 4679440673710014464
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = N
	O = 4680842001279614976
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = P
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aQ
	Fn9338(m, a+976, a+224, a+208, a+192, 10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Q = 4679358760093745152
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = R
	S = 4680839802256359424
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = T
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aS
	Fn9338(m, a+976, a+176, a+160, a+144, 10)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	U = 4679362608384442368
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = V
	W = 4680841451523801088
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = X
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aU
	Fn9338(m, a+976, a+128, a+112, a+96, 10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Y = 4679361508872814592
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = Y
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = Z
	aa = 4680837603233103872
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aa
	ab = 6
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ab
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aW
	Fn9338(m, a+976, a+80, a+64, a+48, 10)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	ac = 4679363158140256256
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ad
	ae = 4680838702744731648
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ae
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ad
	*(*int64)(unsafe.Add(b, uint32(a))) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = af
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aY
	Fn9338(m, a+976, a+32, a+16, a, 10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(b, _consts[75]))
	k = ax
b:
	m.G0 = a + 1024
	return k
c:
	j = h
	goto d
a:
	return 0
}
func Fn9564(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, c, i, r, s, j, t, u, v, w, x, k, y, z, A int64
	var B, b, C, D, l, n, f, E, o, d, F, G, H, p, I, J int32
	var e, K, q float64
	g = 0
	B = m.G0
	b = B - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 72 {
		goto d
	}
	q = base.F64_convert_i32_s(l2)
e:
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = q
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	Fn9290(m, l0, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
f:
	m.G0 = b + 144
	return
d:
	e = base.F64_convert_i32_s(l2)
	D = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(K)
	f = l + n
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(e, base.F64_convert_i32_u(E)) == D {
		q = e
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(n)
	if -1 < l2 {
		d = l2
		goto g
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto h
	}
	o = 0
i:
	d = o
g:
	if 2147483646 < uint32(d) {
		goto c
	}
	if base.F64_ne(e, base.F64_convert_i32_u(d)) != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(F) <= uint32(d) {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(d) < uint32(G) {
		goto k
	}
j:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
a:
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
l:
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto f
h:
	o = -1
	goto i
c:
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = e
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn9290(m, b+112, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto l
k:
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = *(*int64)(unsafe.Add(a, uint32(l+H+d<<3)))
	if c == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		p = b + 96
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
b:
	return
}
