package p233

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p232"
	"math"
	"unsafe"
)

func Fn263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aq, b, ar, as, E, r, d, at, F, au, av, e, aw, ax, ay, az int32
	var aA, aB, aC, aD int32
	var f, G, H, s, aE, aF, t, u, aG, I, aH, aI, aJ, aK, aL, J int64
	var aM, K, aN, aO, o, L, N, O, P, aP, v, g, Q, R, S, aQ int64
	var w, T, U, V, aR, x, aS, aT, aU, aV, aW, aX, aY, aZ, a0, p int64
	var W, X, Y, Z, a1, y, aa, ab, ac, a2, z, ad, ae, af, a3, A int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, q, ag, ah, ai, aj, bd, B int64
	var ak, al, am, be, C, an, ao, ap, bf, D, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, br int64
	var h, i, bs, bt, bu, bv, bw, j, c, bx, k, l, by, n float64
	aq = m.G0
	b = aq - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ar-(b+592)) < 131073 {
		goto k
	}
	Fn8678(m, b+592)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(G) != 0 {
		s = G
		goto u
	}
	H = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	s = H
u:
	aE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aF
	h = *(*float64)(unsafe.Add(a, uint32(l6)))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	E = 4
	Fn9120(m, b+544, E)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = r + base.I32_trunc_sat_f64_u(bs)
	aG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aG)
	at = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681606711616733184
	bt = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bt
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = h
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[1])))
	if F != 0 {
		goto v
	}
	au = Fn10115(m, 193992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(au)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	aH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	Fn9394(m, b+496, b+264, 2180040, b+248)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
w:
	e = r + l1
	bu = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bu
	aK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aL
	J = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	Fn10157(m, b+496, b+232, 99976, 2825088)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bv
	K = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aN
	bw = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bw
	aO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	Fn10157(m, b+496, b+216, 111736, 2825160)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	j = *(*float64)(unsafe.Add(a, uint32(b)+496))
	L = *(*int64)(unsafe.Add(a, uint32(b)+504))
	N = L + -1
	if 3 < uint64(N) {
		goto b
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto x
	}
	O = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(O) {
		goto y
	}
	P = O
z:
	v = P
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	c = *(*float64)(unsafe.Add(a, uint32(b)+576))
	g = *(*int64)(unsafe.Add(a, uint32(b)+584))
	Q = g + -1
	if 3 < uint64(Q) {
		goto c
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto A
	}
	R = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(R) {
		goto B
	}
	S = R
C:
	w = S
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	T = u + -1
	if 3 < uint64(T) {
		goto d
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto D
	}
	U = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(U) {
		goto E
	}
	V = U
F:
	x = V
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	aS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	Fn9895(m, b+496, b+200, b+184, b+168, 5, b+424)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	bx = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bx
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	Fn10157(m, b+496, b+152, 127936, 2825232)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	k = *(*float64)(unsafe.Add(a, uint32(b)+496))
	W = *(*int64)(unsafe.Add(a, uint32(b)+504))
	X = W + -1
	if 3 < uint64(X) {
		goto e
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto G
	}
	Y = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(Y) {
		goto H
	}
	Z = Y
I:
	y = Z
o:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = y
	aa = g + -1
	if 3 < uint64(aa) {
		goto f
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto J
	}
	ab = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ab) {
		goto K
	}
	ac = ab
L:
	z = ac
p:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	ad = s + -1
	if 3 < uint64(ad) {
		goto g
	}
	switch base.I32_wrap_i64(ad) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto M
	}
	ae = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ae) {
		goto N
	}
	af = ae
O:
	A = af
q:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	Fn9895(m, b+496, b+136, b+120, b+104, 5, b+352)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ba
	by = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = by
	bb = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	Fn10157(m, b+496, b+88, 127912, 2825304)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	n = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+504))
	ah = ag + -1
	if 3 < uint64(ah) {
		goto h
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto P
	}
	ai = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ai) {
		goto Q
	}
	aj = ai
R:
	B = aj
r:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	ak = g + -1
	if 3 < uint64(ak) {
		goto i
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto S
	}
	al = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(al) {
		goto T
	}
	am = al
U:
	C = am
s:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	an = t + -1
	if 3 < uint64(an) {
		goto j
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto V
	}
	ao = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ao) {
		goto W
	}
	ap = ao
X:
	D = ap
t:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = D
	bg = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	Fn9895(m, b+496, b+72, b+56, b+40, 5, b+280)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == 0 {
		goto Y
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	Fn10004(m, l0, b+24, b+8)
	a = m.M
Z:
	m.G0 = b + 2640
	return
a:
	return
v:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(F)
	goto w
b:
	v = L<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
x:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
aa:
	aP = Fn9997(m, j)
	a = m.M
	v = aP
	goto l
y:
	P = 9221120237041090560
	goto z
c:
	w = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
A:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
ab:
	aQ = Fn9997(m, c)
	a = m.M
	w = aQ
	goto m
B:
	S = 9221120237041090560
	goto C
d:
	x = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
D:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
ac:
	aR = Fn9997(m, i)
	a = m.M
	x = aR
	goto n
E:
	V = 9221120237041090560
	goto F
e:
	y = W<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
G:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ad:
	a1 = Fn9997(m, k)
	a = m.M
	y = a1
	goto o
H:
	Z = 9221120237041090560
	goto I
f:
	z = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
J:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ae:
	a2 = Fn9997(m, c)
	a = m.M
	z = a2
	goto p
K:
	ac = 9221120237041090560
	goto L
g:
	A = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
M:
	if base.F64_ge(l, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
af:
	a3 = Fn9997(m, l)
	a = m.M
	A = a3
	goto q
N:
	af = 9221120237041090560
	goto O
h:
	B = ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto r
P:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
ag:
	bd = Fn9997(m, n)
	a = m.M
	B = bd
	goto r
Q:
	aj = 9221120237041090560
	goto R
i:
	C = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
S:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ah:
	be = Fn9997(m, c)
	a = m.M
	C = be
	goto s
T:
	am = 9221120237041090560
	goto U
j:
	D = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto t
V:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto j
	}
ai:
	bf = Fn9997(m, h)
	a = m.M
	D = bf
	goto t
W:
	ap = 9221120237041090560
	goto X
Y:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	goto Z
}
func Fn771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aB, b, aC, aD, n, o, aE, aF, aG, E, S, w, T, z, aH, aI int32
	var aJ, aK, aL, aM, A, aN, U, aO, aP, aQ, aR, aS, aT, V, F, W int32
	var B, G, aU, X, H, p, q, I, aV, aW, aX, Y, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, C, a7, a8, a9, ba, v, bb, d, Z, aa, bc int32
	var J, bd, ab, ac, ad, r, ae, K, be, bf, bg, af, bh, bi, bj, bk int32
	var bl, bm, bn, ag, bo int32
	var c, ah, bp, bq, br, ai, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, i, f, s, aj, ak, bF, bG, bH, bI, bJ, bK, al, bL int64
	var bM, am, bN, D, an, ao, bO, bP, bQ, bR, ap, bS, bT, L, bU, bV int64
	var x, aq, bW, bX, bY, t, bZ, N, ar, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, cc, cd, O, ce, cf, cg, ch, P, ci, cj, ck int64
	var cl, g, j, cm, cn, co, cp, cq, cr int64
	var cs, as, at, au, ct, cu, e, k, av, aw, cv, u, ax, ay, y, cw float64
	var az, cx, cy, aA, cz, Q, R, l, h float64
	_, _ = aJ, aQ
	aB = m.G0
	b = aB - 2720
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aC-(b+640)) < 131073 {
		goto m
	}
	Fn8678(m, b+640)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
m:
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
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	o = n + l1
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	cs = *(*float64)(unsafe.Add(a, uint32(o)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ah
	bp = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = br
	Fn9878(m, b+624, b+448, b+432)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(ai+-1) {
		goto v
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+624))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto n
	}
o:
	au = *(*float64)(unsafe.Add(a, uint32(o)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = au
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = base.I64_extend_i32_u(E)
	S = 0
	if E != 7 {
		A = S
		goto h
	}
	w = base.I32_trunc_sat_f64_u(au)
	T = n + w
	z = int32(*(*uint16)(unsafe.Add(a, uint32(T)+6)))
	if z == 0 {
		A = w
		goto h
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bB
	aH = Fn9094(m, b+368)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		A = w
		goto h
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*int32)(unsafe.Add(a, _consts[3]))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aK+aL+z*24)+22)))
	if aM == 0 {
		goto w
	}
	A = w
h:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bD
	Fn8826(m, b+2704, b+352)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	U = base.I32_trunc_sat_f64_u(ct)
	aO = *(*int32)(unsafe.Add(a, uint32(n+U)))
	V = S
	F = A
	W = U
	B = 65536
	G = aO
x:
	aU = *(*int32)(unsafe.Add(a, _consts[4]))
	if G == 0 {
		goto y
	}
	X = n + F
	H = n + W
	bE = *(*int64)(unsafe.Add(a, uint32(b)+600))
	cu = *(*float64)(unsafe.Add(a, uint32(b)+592))
	p = V + n + 9
	q = 0
	I = n
	e = math.Float64frombits(uint64(0x7ff0000000000000))
	i = bE
	k = cu
	f = 1
z:
	if B != 65536 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(aV) <= uint32(q) {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(aW) <= uint32(q) {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(H)+4))
	s = *(*int64)(unsafe.Add(a, uint32(I+aX)))
	if s == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(s) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = s
j:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bG
C:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(X)+6)))
	if B == a0 {
		goto d
	}
	if E != 7 {
		goto D
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a1 == aU {
		goto d
	}
D:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bK
	Fn9434(m, b+480, b+336, b+320)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(al+-1) {
		goto E
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto d
	}
	l = e
	g = i
	h = k
	j = f
b:
	ag = q + 1
	if G != ag {
		p = p + 12
		q = ag
		I = I + 8
		e = l
		i = g
		k = h
		f = j
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = h
y:
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bo == 0 {
		goto F
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cp
	Fn10004(m, l0, b+16, b)
	a = m.M
k:
	m.G0 = b + 2720
	return
a:
	return
n:
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aG == 0 {
		goto G
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bx
	Fn10004(m, l0, b+400, b+384)
	a = m.M
	goto k
v:
	if ai == 0 {
		goto o
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bt
	aF = Fn10003(m, b+416)
	a = m.M
	if aF == 0 {
		goto o
	}
	goto n
G:
	by = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	goto k
w:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*int32)(unsafe.Add(a, _consts[3]))
	aT = *(*int32)(unsafe.Add(a, uint32(aR+aS+z*24)+8))
	V = aT + 8
	F = w
	W = 0
	B = z
	G = aP
	goto x
i:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ak
	goto j
A:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p+-1))))
	if aY&4 == 0 {
		l = e
		g = i
		h = k
		j = f
		goto b
	}
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aj == 5 {
		l = e
		g = i
		h = k
		j = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aj
	aZ = *(*int32)(unsafe.Add(a, uint32(p+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(aZ)
	goto C
B:
	if s&4398046511104 != 0 {
		Y = b + 2704
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto j
d:
	cv = *(*float64)(unsafe.Add(a, uint32(o)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cv
	am = int64(*(*uint8)(unsafe.Add(a, uint32(o)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	bN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bN
	D = *(*int64)(unsafe.Add(a, uint32(b)+584))
	u = *(*float64)(unsafe.Add(a, uint32(b)+576))
	Fn10157(m, b+528, b+288, 96544, 6256680)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	bO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bR
	Fn9870(m, b+560, b+272, b+256, b+240)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(ap+-1) {
		goto H
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto p
	}
	l = e
	g = i
	h = k
	j = f
	goto b
E:
	if al == 0 {
		l = e
		g = i
		h = k
		j = f
		goto b
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bM
	a3 = Fn10003(m, b+304)
	a = m.M
	if a3 == 0 {
		l = e
		g = i
		h = k
		j = f
		goto b
	}
	goto d
p:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(l1)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o)+48)))
	y = *(*float64)(unsafe.Add(a, uint32(o)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = y
	L = base.I64_extend_i32_u(C)
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = L
	if C != 7 {
		goto I
	}
	if F != base.I32_trunc_sat_f64_u(y) {
		goto c
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(X)+6)))
	if B != a7 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p+-5)))
	if a8 != base.I32_trunc_sat_f64_u(u) {
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.I32_wrap_i64(D) != a9 {
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(p+-1))))
	if ba&1 != 0 {
		goto c
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bV
	v = b + 512
	bb = m.G0
	d = bb - 48
	m.G0 = d
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = *(*float64)(unsafe.Add(a, uint32(b+96)))
	aa = Z + base.I32_trunc_sat_f64_u(cw)
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	J = Z + bc
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+6)))
	if bd != 0 {
		goto J
	}
	ab = J + q*20
	az = *(*float64)(unsafe.Add(a, uint32(ab)+8))
	x = int64(*(*uint8)(unsafe.Add(a, uint32(ab)+17)))
	if x != 58 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = x
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = x
	aq = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aq
	*(*int64)(unsafe.Add(a, uint32(d))) = aq
	Fn10127(m, d+32, d)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(v))) = bX
q:
	m.G0 = d + 48
L:
	ce = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	Fn770(m, b+2704, b+80, b+64)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	P = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = e
	if P != 1 {
		goto r
	}
	if f != 1 {
		goto r
	}
	if base.F64_lt(R, e) != 0 {
		goto s
	}
	l = e
	g = i
	h = k
	j = 1
	goto b
H:
	if ap == 0 {
		l = e
		g = i
		h = k
		j = f
		goto b
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bT
	a6 = Fn10003(m, b+224)
	a = m.M
	if a6 == 0 {
		l = e
		g = i
		h = k
		j = f
		goto b
	}
	goto p
l:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = Q
	goto L
e:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	cz = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	O = cd
	Q = cz
	goto l
f:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cc
	Fn9878(m, b+2704, b+128, b+112)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto e
c:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = y
	goto f
I:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = y
	if C != 72 {
		goto M
	}
	if D != 1 {
		goto f
	}
	if base.F64_gt(u, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto t
	}
	r = base.I32_trunc_sat_f64_u(u)
N:
	if 2147483646 < uint32(r) {
		goto u
	}
	if base.F64_ne(u, base.F64_convert_i32_u(r)) != 0 {
		goto u
	}
	ae = base.I32_trunc_sat_f64_u(y)
	K = n + ae
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(be) <= uint32(r) {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(bf) <= uint32(r) {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+4))
	t = *(*int64)(unsafe.Add(a, uint32(n+bg+r<<3)))
	if t == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(t) {
		goto O
	}
	O = 1
	Q = base.F64_reinterpret_i64(t)
	goto l
J:
	ac = q << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(J+q+ac&-64))))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bY
	cx = *(*float64)(unsafe.Add(a, uint32(J+ac+q&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(v))) = cx
	goto q
K:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(v))) = az
	goto q
M:
	if C&127 != 67 {
		goto f
	}
	if D != 1 {
		goto f
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b8
	Fn9060(m, b+2704, b+208, b+192)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto e
t:
	if base.F64_gt(u, float64(0)) != 0 {
		goto P
	}
	ad = 0
Q:
	r = ad
	goto N
P:
	ad = -1
	goto Q
u:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b4
	Fn9878(m, b+2704, b+176, b+160)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto e
g:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(ae)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b0
	Fn9424(m, b+2704, b+144, r)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto e
O:
	if t&4398046511104 == 0 {
		goto R
	}
	af = b + 2704
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	cy = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	N = bZ
	aA = cy
S:
	if base.I32_wrap_i64(N) != 0 {
		O = N
		Q = aA
		goto l
	}
	goto g
R:
	N = int64(uint64(t)>>43) & 255
	aA = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto S
s:
	l = R
	g = D
	h = u
	j = P
	goto b
r:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cl
	bm = Fn10149(m, b+48, b+32)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != -1 {
		l = e
		g = i
		h = k
		j = f
		goto b
	}
	goto s
F:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	goto k
}
func Fn1335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aq, b, ar, as, t, d, at, D, au, E, av, aw, e, ax, ay, az int32
	var aA, aB, aC, aD, aE int32
	var g, F, o, aF, aG, G, aH, p, H, aI, aJ, aK, aL, aM, I, aN int64
	var J, aO, aP, q, K, L, N, O, aQ, u, h, P, Q, R, aR, v int64
	var S, T, U, aS, w, aT, aU, aV, aW, aX, aY, aZ, a0, a1, r, V int64
	var W, X, Y, a2, x, Z, aa, ab, a3, y, ac, ad, ae, af, a4, z int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, s, ag, ah, ai, aj, be, A int64
	var ak, al, am, bf, B, an, ao, ap, bg, C, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs int64
	var bt, i, bu, bv, f, bw, bx, by, j, c, bz, k, l, bA, n float64
	aq = m.G0
	b = aq - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ar-(b+592)) < 131073 {
		goto k
	}
	Fn8678(m, b+592)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(F) != 0 {
		o = F
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	o = 7
u:
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aG
	bt = *(*float64)(unsafe.Add(a, uint32(l6)))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	Fn9120(m, b+544, 4)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = t + base.I32_trunc_sat_f64_u(bu)
	aH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aH)
	at = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(o)
	D = base.I32_wrap_i64(G)
	if D != 0 {
		goto v
	}
	p = 7
w:
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682183405465501696
	bv = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bv
	if D != 0 {
		goto x
	}
	f = float64(0)
y:
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = f
	au = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(au)
	E = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if E != 0 {
		goto z
	}
	av = Fn10115(m, 190200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(av)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	aI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	Fn9394(m, b+496, b+264, 2176872, b+248)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
A:
	e = t + l1
	bw = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bw
	aL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aM
	I = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	Fn10157(m, b+496, b+232, 108368, 2811048)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bx
	J = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = J
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	by = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = by
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	Fn10157(m, b+496, b+216, 127936, 2811120)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	j = *(*float64)(unsafe.Add(a, uint32(b)+496))
	K = *(*int64)(unsafe.Add(a, uint32(b)+504))
	L = K + -1
	if 3 < uint64(L) {
		goto b
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto B
	}
	N = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(N) {
		goto C
	}
	O = N
D:
	u = O
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+576))
	h = *(*int64)(unsafe.Add(a, uint32(b)+584))
	P = h + -1
	if 3 < uint64(P) {
		goto c
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto E
	}
	Q = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Q) {
		goto F
	}
	R = Q
G:
	v = R
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	S = o + -1
	if 3 < uint64(S) {
		goto d
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto H
	}
	T = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(T) {
		goto I
	}
	U = T
J:
	w = U
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	Fn9895(m, b+496, b+200, b+184, b+168, 5, b+424)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aZ
	bz = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bz
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	Fn10157(m, b+496, b+152, 170264, 2811192)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	k = *(*float64)(unsafe.Add(a, uint32(b)+496))
	V = *(*int64)(unsafe.Add(a, uint32(b)+504))
	W = V + -1
	if 3 < uint64(W) {
		goto e
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto K
	}
	X = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(X) {
		goto L
	}
	Y = X
M:
	x = Y
o:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	Z = h + -1
	if 3 < uint64(Z) {
		goto f
	}
	switch base.I32_wrap_i64(Z) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto N
	}
	aa = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aa) {
		goto O
	}
	ab = aa
P:
	y = ab
p:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674184424
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ad = ac + -1
	if 3 < uint64(ad) {
		goto g
	}
	switch base.I32_wrap_i64(ad) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto Q
	}
	ae = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ae) {
		goto R
	}
	af = ae
S:
	z = af
q:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	Fn9895(m, b+496, b+136, b+120, b+104, 5, b+352)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bb
	bA = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bA
	bc = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	Fn10157(m, b+496, b+88, 127912, 2811264)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	n = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+504))
	ah = ag + -1
	if 3 < uint64(ah) {
		goto h
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto T
	}
	ai = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ai) {
		goto U
	}
	aj = ai
V:
	A = aj
r:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	ak = h + -1
	if 3 < uint64(ak) {
		goto i
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto W
	}
	al = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(al) {
		goto X
	}
	am = al
Y:
	B = am
s:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	an = p + -1
	if 3 < uint64(an) {
		goto j
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto Z
	}
	ao = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ao) {
		goto aa
	}
	ap = ao
ab:
	C = ap
t:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	bh = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	Fn9895(m, b+496, b+72, b+56, b+40, 5, b+280)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aE == 0 {
		goto ac
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ad:
	m.G0 = b + 2640
	return
a:
	return
v:
	p = G
	goto w
x:
	f = bt
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(E)
	goto A
b:
	u = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
B:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
ae:
	aQ = Fn9997(m, j)
	a = m.M
	u = aQ
	goto l
C:
	O = 9221120237041090560
	goto D
c:
	v = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
E:
	if base.F64_ge(c, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
af:
	aR = Fn9997(m, c)
	a = m.M
	v = aR
	goto m
F:
	R = 9221120237041090560
	goto G
d:
	w = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
H:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
ag:
	aS = Fn9997(m, i)
	a = m.M
	w = aS
	goto n
I:
	U = 9221120237041090560
	goto J
e:
	x = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
K:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ah:
	a2 = Fn9997(m, k)
	a = m.M
	x = a2
	goto o
L:
	Y = 9221120237041090560
	goto M
f:
	y = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
N:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ai:
	a3 = Fn9997(m, c)
	a = m.M
	y = a3
	goto p
O:
	ab = 9221120237041090560
	goto P
g:
	z = ac<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
Q:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
aj:
	a4 = Fn9997(m, l)
	a = m.M
	z = a4
	goto q
R:
	af = 9221120237041090560
	goto S
h:
	A = ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto r
T:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
ak:
	be = Fn9997(m, n)
	a = m.M
	A = be
	goto r
U:
	aj = 9221120237041090560
	goto V
i:
	B = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
W:
	if base.F64_ge(c, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
al:
	bf = Fn9997(m, c)
	a = m.M
	B = bf
	goto s
X:
	am = 9221120237041090560
	goto Y
j:
	C = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto t
Z:
	if base.F64_ge(f, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
am:
	bg = Fn9997(m, f)
	a = m.M
	C = bg
	goto t
aa:
	ap = 9221120237041090560
	goto ab
ac:
	br = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	goto ad
}
func Fn2167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aq, b, ar, as, t, d, at, D, au, E, av, aw, e, ax, ay, az int32
	var aA, aB, aC, aD, aE int32
	var g, F, o, aF, aG, G, aH, p, H, aI, aJ, aK, aL, aM, I, aN int64
	var J, aO, aP, q, K, L, N, O, aQ, u, h, P, Q, R, aR, v int64
	var S, T, U, aS, w, aT, aU, aV, aW, aX, aY, aZ, a0, a1, r, V int64
	var W, X, Y, a2, x, Z, aa, ab, a3, y, ac, ad, ae, af, a4, z int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, s, ag, ah, ai, aj, be, A int64
	var ak, al, am, bf, B, an, ao, ap, bg, C, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs int64
	var bt, i, bu, bv, f, bw, bx, by, j, c, bz, k, l, bA, n float64
	aq = m.G0
	b = aq - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ar-(b+592)) < 131073 {
		goto k
	}
	Fn8678(m, b+592)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(F) != 0 {
		o = F
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	o = 7
u:
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aG
	bt = *(*float64)(unsafe.Add(a, uint32(l6)))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	Fn9120(m, b+544, 4)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = t + base.I32_trunc_sat_f64_u(bu)
	aH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aH)
	at = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(o)
	D = base.I32_wrap_i64(G)
	if D != 0 {
		goto v
	}
	p = 7
w:
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682170761081782272
	bv = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bv
	if D != 0 {
		goto x
	}
	f = float64(0)
y:
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = f
	au = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(au)
	E = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	if E != 0 {
		goto z
	}
	av = Fn10115(m, 189872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(av)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	aI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	Fn9394(m, b+496, b+264, 2176656, b+248)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
A:
	e = t + l1
	bw = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bw
	aL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aM
	I = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	Fn10157(m, b+496, b+232, 108184, 2809680)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bx
	J = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = J
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	by = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = by
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	Fn10157(m, b+496, b+216, 127936, 2809752)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	j = *(*float64)(unsafe.Add(a, uint32(b)+496))
	K = *(*int64)(unsafe.Add(a, uint32(b)+504))
	L = K + -1
	if 3 < uint64(L) {
		goto b
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto B
	}
	N = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(N) {
		goto C
	}
	O = N
D:
	u = O
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+576))
	h = *(*int64)(unsafe.Add(a, uint32(b)+584))
	P = h + -1
	if 3 < uint64(P) {
		goto c
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto E
	}
	Q = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Q) {
		goto F
	}
	R = Q
G:
	v = R
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	S = o + -1
	if 3 < uint64(S) {
		goto d
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto H
	}
	T = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(T) {
		goto I
	}
	U = T
J:
	w = U
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	Fn9895(m, b+496, b+200, b+184, b+168, 5, b+424)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aZ
	bz = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bz
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	Fn10157(m, b+496, b+152, 170264, 2809824)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	k = *(*float64)(unsafe.Add(a, uint32(b)+496))
	V = *(*int64)(unsafe.Add(a, uint32(b)+504))
	W = V + -1
	if 3 < uint64(W) {
		goto e
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto K
	}
	X = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(X) {
		goto L
	}
	Y = X
M:
	x = Y
o:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	Z = h + -1
	if 3 < uint64(Z) {
		goto f
	}
	switch base.I32_wrap_i64(Z) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto N
	}
	aa = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aa) {
		goto O
	}
	ab = aa
P:
	y = ab
p:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674184424
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ad = ac + -1
	if 3 < uint64(ad) {
		goto g
	}
	switch base.I32_wrap_i64(ad) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto Q
	}
	ae = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ae) {
		goto R
	}
	af = ae
S:
	z = af
q:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	Fn9895(m, b+496, b+136, b+120, b+104, 5, b+352)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bb
	bA = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bA
	bc = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	Fn10157(m, b+496, b+88, 127912, 2809896)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	n = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+504))
	ah = ag + -1
	if 3 < uint64(ah) {
		goto h
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto T
	}
	ai = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ai) {
		goto U
	}
	aj = ai
V:
	A = aj
r:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	ak = h + -1
	if 3 < uint64(ak) {
		goto i
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto W
	}
	al = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(al) {
		goto X
	}
	am = al
Y:
	B = am
s:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	an = p + -1
	if 3 < uint64(an) {
		goto j
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto Z
	}
	ao = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ao) {
		goto aa
	}
	ap = ao
ab:
	C = ap
t:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	bh = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	Fn9895(m, b+496, b+72, b+56, b+40, 5, b+280)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aE == 0 {
		goto ac
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ad:
	m.G0 = b + 2640
	return
a:
	return
v:
	p = G
	goto w
x:
	f = bt
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(E)
	goto A
b:
	u = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
B:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
ae:
	aQ = Fn9997(m, j)
	a = m.M
	u = aQ
	goto l
C:
	O = 9221120237041090560
	goto D
c:
	v = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
E:
	if base.F64_ge(c, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
af:
	aR = Fn9997(m, c)
	a = m.M
	v = aR
	goto m
F:
	R = 9221120237041090560
	goto G
d:
	w = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
H:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
ag:
	aS = Fn9997(m, i)
	a = m.M
	w = aS
	goto n
I:
	U = 9221120237041090560
	goto J
e:
	x = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
K:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ah:
	a2 = Fn9997(m, k)
	a = m.M
	x = a2
	goto o
L:
	Y = 9221120237041090560
	goto M
f:
	y = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
N:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ai:
	a3 = Fn9997(m, c)
	a = m.M
	y = a3
	goto p
O:
	ab = 9221120237041090560
	goto P
g:
	z = ac<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
Q:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
aj:
	a4 = Fn9997(m, l)
	a = m.M
	z = a4
	goto q
R:
	af = 9221120237041090560
	goto S
h:
	A = ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto r
T:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
ak:
	be = Fn9997(m, n)
	a = m.M
	A = be
	goto r
U:
	aj = 9221120237041090560
	goto V
i:
	B = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
W:
	if base.F64_ge(c, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
al:
	bf = Fn9997(m, c)
	a = m.M
	B = bf
	goto s
X:
	am = 9221120237041090560
	goto Y
j:
	C = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto t
Z:
	if base.F64_ge(f, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
am:
	bg = Fn9997(m, f)
	a = m.M
	C = bg
	goto t
aa:
	ap = 9221120237041090560
	goto ab
ac:
	br = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	goto ad
}
func Fn2510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aE, b, aF, aG, I, c, d, aH, e, t, aI, J, K, L, aJ, aK int32
	var aL, N, f, aM, g, u, aN, O, P, Q, aO, aP, aQ, R, h, aR int32
	var i, v, aS, S, T, U, aT, aU, V, j, aV, k, w, aW, W, X int32
	var Y, aX, aY, Z, l, aZ, n, x, a0, aa, ab, ac, a1, a2, a3, a4 int32
	var ad, o, a5, p, y, a6, ae, af, ag, a7, a8, ah, q, a9, r, z int32
	var ba, ai, aj, ak, bb, bc int32
	var s, bd, be, bf, bg, bh, bi, al, am, an, ao, bj, bk, ap, bl, bm int64
	var bn, bo, bp, bq, br, aq, ar, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, A, B, bC, bD, bE, bF, bG, bH, bI, bJ, C, D, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, E, F, bS, bT, bU, bV, as, bW, bX, bY, bZ int64
	var b0, b1, G, H, at, au, av, aw, b2, b3, b4, b5, b6, b7, ax, ay int64
	var b8, b9, az int64
	var ca, cb, aA, aB, cc, cd, ce, cf, cg, ch, ci, cj, aC, aD, ck, cl float64
	var cm, cn float64
	aE = m.G0
	b = aE - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aF-(b+640)) < 131073 {
		goto c
	}
	Fn8678(m, b+640)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
c:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = s
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = be
	I = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = *(*float64)(unsafe.Add(a, uint32(l1)))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bf == 7 {
		goto o
	}
	d = I
p:
	if d == 0 {
		e = I
		goto q
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = aH
q:
	if e == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[7])))
	if int32(uint32(t)>>16) != e {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	J = c + aI
	K = t & 65535
	L = K << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bg
	cb = *(*float64)(unsafe.Add(a, uint32(J+L+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cb
r:
	al = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = am
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = an
	ao = 4636666922610458624
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = al
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bj
	Fn9870(m, b+544, b+464, b+448, b+432)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(ap+-1) {
		goto s
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto e
	}
f:
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(as+-1) {
		goto t
	}
	aC = *(*float64)(unsafe.Add(a, uint32(l3)))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto g
	}
b:
	ah = 0
	cm = *(*float64)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b4 == 7 {
		goto u
	}
	q = ah
v:
	if q == 0 {
		r = ah
		goto w
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = a9
w:
	if r == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[8])))
	if int32(uint32(z)>>16) != r {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ai = c + ba
	aj = z & 65535
	ak = aj << 3
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b5
	cn = *(*float64)(unsafe.Add(a, uint32(ai+ak+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cn
i:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b9
	Fn9881(m, b+560, b+16, b)
	a = m.M
	bc = m.ExcPending
	if bc == 0 {
		az = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
		*(*int64)(unsafe.Add(a, uint32(l0))) = az
		m.G0 = b + 2688
		return
	}
a:
	return
o:
	d = base.I32_trunc_sat_f64_u(ca)
	goto p
d:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bi
	Fn9162(m, b+560, b+480, 267904, 3457464)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto r
e:
	N = 0
	cc = *(*float64)(unsafe.Add(a, uint32(l1)))
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bn == 7 {
		goto x
	}
	f = N
y:
	if f == 0 {
		g = N
		goto z
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aM
z:
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if g == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[9])))
	if int32(uint32(u)>>16) != g {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	O = c + aN
	P = u & 65535
	Q = P << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bp
	cd = *(*float64)(unsafe.Add(a, uint32(O+Q+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cd
A:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aq
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bt
	Fn9881(m, b+576, b+384, b+368)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if bo == 0 {
		goto B
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bx
	Fn9166(m, b+560, b+352, 46288, b+336, 3457608, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	R = 0
	ce = *(*float64)(unsafe.Add(a, uint32(l1)))
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if by == 7 {
		goto C
	}
	h = R
D:
	if h == 0 {
		i = R
		goto E
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aR
E:
	if i == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[10])))
	if int32(uint32(v)>>16) != i {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	S = c + aS
	T = v & 65535
	U = T << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bz
	cf = *(*float64)(unsafe.Add(a, uint32(S+U+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cf
F:
	A = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bF
	Fn9870(m, b+560, b+304, b+288, b+272)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	V = 0
	cg = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bG == 7 {
		goto G
	}
	j = V
H:
	if j == 0 {
		k = V
		goto I
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aV
I:
	if k == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[11])))
	if int32(uint32(w)>>16) != k {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	W = c + aW
	X = w & 65535
	Y = X << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bH
	ch = *(*float64)(unsafe.Add(a, uint32(W+Y+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ch
J:
	C = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bN
	Fn9870(m, b+560, b+240, b+224, b+208)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Z = 0
	ci = *(*float64)(unsafe.Add(a, uint32(l1)))
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bO == 7 {
		goto K
	}
	l = Z
L:
	if l == 0 {
		n = Z
		goto M
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aZ
M:
	if n == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[12])))
	if int32(uint32(x)>>16) != n {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aa = c + a0
	ab = x & 65535
	ac = ab << 3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bP
	cj = *(*float64)(unsafe.Add(a, uint32(aa+ac+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cj
N:
	E = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bV
	Fn9870(m, b+560, b+176, b+160, b+144)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
s:
	if ap == 0 {
		goto f
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bm
	aL = Fn10003(m, b+416)
	a = m.M
	if aL == 0 {
		goto f
	}
	goto e
x:
	f = base.I32_trunc_sat_f64_u(cc)
	goto y
j:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = br
	Fn9162(m, b+560, b+400, 295800, 3457536)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto A
B:
	Fn10017(m, 42, 96824)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	h = base.I32_trunc_sat_f64_u(ce)
	goto D
k:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bB
	Fn9162(m, b+560, b+320, 295672, 3457680)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto F
G:
	j = base.I32_trunc_sat_f64_u(cg)
	goto H
l:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bJ
	Fn9162(m, b+560, b+256, 295824, 3457752)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto J
K:
	l = base.I32_trunc_sat_f64_u(ci)
	goto L
m:
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bR
	Fn9162(m, b+560, b+192, 295856, 3457824)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto N
g:
	ad = 0
	ck = *(*float64)(unsafe.Add(a, uint32(l1)))
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bY == 7 {
		goto O
	}
	o = ad
P:
	if o == 0 {
		p = ad
		goto Q
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a5
Q:
	if p == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[13])))
	if int32(uint32(y)>>16) != p {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ae = c + a6
	af = y & 65535
	ag = af << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bZ
	cl = *(*float64)(unsafe.Add(a, uint32(ae+ag+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cl
R:
	G = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = at
	au = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = au
	av = 4636666922610458624
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = av
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	Fn9876(m, b+560, b+96, b+80, b+64, b+48)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
t:
	if as == 0 {
		goto b
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bX
	a4 = Fn10003(m, b+128)
	a = m.M
	if a4 == 0 {
		goto b
	}
	goto g
O:
	o = base.I32_trunc_sat_f64_u(ck)
	goto P
n:
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b1
	Fn9162(m, b+560, b+112, 227976, 3457896)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto R
u:
	q = base.I32_trunc_sat_f64_u(cm)
	goto v
h:
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b7
	Fn9162(m, b+560, b+32, 268064, 3457968)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn2623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, e, f, d, E, F, G, o, p, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, q, k, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var r, l, aq, ar, as, at int32
	var c, s, au, av, n, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, t, aQ, aR, aS, aT, aU, g int64
	var aV, h, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, u, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, v, bx, by, bz, bA, bB, i, bC int64
	var j, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, bU, w, bV, bW, bX, bY, bZ int64
	var b0, x, y, b1, z, b2, b3, b4, A, b5, b6, b7 float64
	B = m.G0
	b = B - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(C-(b+896)) < 131073 {
		goto d
	}
	Fn8678(m, b+896)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	c = 0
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l1, 1)
	a = m.M
	d = e + f
	b0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = b0
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto h
	}
	Fn10056(m, f)
	a = m.M
h:
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = av
	Fn10157(m, b+880, b+672, 743256, 5637264)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = n
	aw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aw
	if 1 < uint64(n+-1) {
		goto i
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+880))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) != 1 {
		goto b
	}
e:
	az = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aA
	G = Fn10129(m, b+640, 683128, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(o)
	p = e + o
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aB
	b1 = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = b1
	if G == 0 {
		goto j
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aD
	Fn10157(m, b+832, b+624, 123896, 5637336)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aF
	Fn10157(m, b+816, b+608, 721928, 5637408)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aH
	Fn10157(m, b+800, b+592, 455464, 5637480)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aP
	Fn9876(m, b+848, b+576, b+560, b+544, b+528)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if L != 33 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, _consts[14]))
	if N != 0 {
		z = float64(87832)
		goto l
	}
	O = Fn9365(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	z = base.F64_convert_i32_u(O)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = z
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = t
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = t
	aS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aS
	Fn9164(m, b+752, b+496, b+480)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
m:
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_eq(b2, float64(0)) != 0 {
		goto n
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g
	aV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aV
	if g == 0 {
		goto f
	}
	if g != 7 {
		goto o
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_trunc_sat_f64_u(b3) == 0 {
		goto f
	}
o:
	T = *(*int32)(unsafe.Add(a, _consts[15]))
	U = Fn10113(m, T+6385, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(U)
	if base.I32_wrap_i64(g) != 32 {
		goto p
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	aW = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	Fn8768(m, b+752, b+352, b+336, b+320)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a1
q:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
c:
	m.G0 = b + 2944
	return
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 4694115236930650112
	goto e
i:
	if n == 0 {
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ay
	F = Fn10003(m, b+656)
	a = m.M
	if F != 0 {
		goto e
	}
	goto b
g:
	Fn10017(m, 42, 97192)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 97192)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bk
	Fn10157(m, b+832, b+304, 177440, 5638704)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bm
	Fn10157(m, b+816, b+288, 721928, 5638776)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bo
	Fn10157(m, b+800, b+272, 455464, 5638848)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bw
	Fn9876(m, b+784, b+256, b+240, b+224, b+208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if ae != 33 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, _consts[14]))
	if af != 0 {
		A = float64(87832)
		goto s
	}
	ag = Fn9365(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	A = base.F64_convert_i32_u(ag)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = A
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = v
	bx = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	bz = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	Fn9164(m, b+752, b+176, b+160)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
t:
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_eq(b5, float64(0)) != 0 {
		goto u
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = i
	bC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bC
	if i == 0 {
		goto g
	}
	if i != 7 {
		goto v
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_trunc_sat_f64_u(b6) == 0 {
		goto g
	}
v:
	al = *(*int32)(unsafe.Add(a, _consts[15]))
	am = Fn10113(m, al+6386, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(am)
	if base.I32_wrap_i64(i) != 32 {
		goto w
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = j
	bD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn8768(m, b+752, b+32, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bI
x:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bU
	goto c
k:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aU
	R = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn9034(m, b+752, b+512, 32, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(q)
	k = e + q
	u = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	b4 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = u
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	bg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bi
	Fn2624(m, l0, Y, b+464, b+448, b+432)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
p:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a3
	Fn10157(m, b+768, b+416, 54560, 6310536)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a9
	Fn9870(m, b+752, b+400, b+384, b+368)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bb
	goto q
r:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bB
	aj = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn9034(m, b+752, b+192, 32, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(r)
	l = e + r
	w = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	b7 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = w
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	bX = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bZ
	Fn2624(m, l0, aq, b+144, b+128, b+112)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
w:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	Fn10157(m, b+768, b+96, 54560, 6310608)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	Fn9870(m, b+752, b+80, b+64, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bS
	goto x
}
func Fn2656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, d, r, e, j, aq, s, ar, as, at, au, c, av int32
	var t, aw, u, v, ax, ay, w, az, x, y, aA, aB, z, f, aC, aD int32
	var aE, aF, A, g, B, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX int32
	var h, C, aY, aZ, a0, D, E, a1, a2, a3, a4, F, a5, k, a6, a7 int64
	var a8, a9, G, l, ba, i, H, n, bb, I, J, o, bc, K, L, p int64
	var bd, N, be, bf, O, P, Q, bg, bh, bi, R, S, bj, T, U, V int64
	var W, bk, bl, X, Y, Z, bm, bn, bo, aa, ab, ac, bp, bq, br, ad int64
	var ae, af, bs, bt, bu, ag, ah, ai, bv, bw, bx, by, bz, bA, bB, aj int64
	var bC, bD, q, bE, bF, bG, bH, bI, bJ, bK, ak, al, am float64
	an = m.G0
	b = an - 2992
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ao-(b+944)) < 131073 {
		goto b
	}
	Fn8678(m, b+944)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h
	d = Fn10114(m, l1, 6)
	a = m.M
	r = 2
	Fn9120(m, b+912, r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+912))
	j = e + base.I32_trunc_sat_f64_u(bC)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aq)
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	if s != 0 {
		goto d
	}
	ar = Fn10115(m, 430112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(ar)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	aY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	Fn9394(m, b+928, b+560, 2253192, b+544)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
e:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = D
	E = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = E
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a4
	Fn9304(m, b+928, b+528, b+512, b+496)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = F
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a5
	if base.I32_wrap_i64(F) == 0 {
		goto f
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = k
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	Fn9166(m, b+816, b+480, 6328, b+464, 3687504, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a9
	c = e + d
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	t = e + av
	G = int64(*(*uint8)(unsafe.Add(a, uint32(t)+576)))
	bD = *(*float64)(unsafe.Add(a, uint32(t)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = G
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	ba = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ba
	Fn9881(m, b+816, b+448, b+432)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+816))
	i = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = q
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(u)
	v = e + u
	H = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1792)))
	bE = *(*float64)(unsafe.Add(a, uint32(v)+1784))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = H
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	bb = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bb
	Fn9881(m, b+816, b+416, b+400)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+816))
	I = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bF
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	w = e + ay
	J = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1808)))
	bG = *(*float64)(unsafe.Add(a, uint32(w)+1800))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = J
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	bc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bc
	Fn9881(m, b+816, b+384, b+368)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+816))
	K = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = bH
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(x)
	y = e + x
	L = int64(*(*uint8)(unsafe.Add(a, uint32(y)+1776)))
	bI = *(*float64)(unsafe.Add(a, uint32(y)+1768))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = L
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	bd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bd
	Fn9881(m, b+816, b+352, b+336)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+816))
	N = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = bJ
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = i
	if i == 0 {
		goto c
	}
	if i != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(q) == 0 {
		goto c
	}
k:
	be = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bf
	Fn10157(m, b+928, b+320, 217416, 3687576)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+928))
	O = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bK
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	z = 0
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	aC = Fn10113(m, f+2621, z)
	a = m.M
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = P
	ak = base.F64_convert_i32_u(aC)
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ak
	aD = Fn10113(m, f+2622, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = P
	al = base.F64_convert_i32_u(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = al
	aE = Fn10113(m, f+2623, z)
	a = m.M
	aF = Fn10113(m, f+2624, d)
	a = m.M
	A = 4
	Fn9120(m, b+880, A)
	a = m.M
	am = *(*float64)(unsafe.Add(a, uint32(b)+880))
	g = e + base.I32_trunc_sat_f64_u(am)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 101058054
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = al
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = ak
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(aE)
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = base.F64_convert_i32_u(aF)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	if B != 0 {
		goto m
	}
	aG = Fn10115(m, 430352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(aG)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	bg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bi
	Fn9394(m, b+816, b+304, 2253264, b+288)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
n:
	R = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = am
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	aI = Fn10113(m, f+2625, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(aI)
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	bj = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bj
	Fn10157(m, b+816, b+272, 376, 3691392)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = U
	V = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	bk = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	Fn9136(m, b+816, b+256, b+240, b+224, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn10113(m, f+2626, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(aL)
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = X
	Y = 4691137828162109440
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Y
	Z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	bm = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	Fn9430(m, b+816, b+208, b+192, b+176)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn10113(m, f+2627, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aN)
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aa
	ab = 4691139065112690688
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ab
	ac = 6
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	bp = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	Fn9430(m, b+816, b+160, b+144, b+128)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn10113(m, f+2628, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(aP)
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ad
	ae = 4691139889746411520
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ae
	af = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	bs = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	Fn9430(m, b+816, b+112, b+96, b+80)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn10113(m, f+2629, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(aR)
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ag
	ah = 4691140714380132352
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ah
	ai = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	bv = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bx
	Fn9430(m, b+816, b+64, b+48, b+32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT == 0 {
		goto p
	}
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	Fn9166(m, b+816, b+16, 6328, b, 3693984, 1)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		aj = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
		*(*int64)(unsafe.Add(a, uint32(l0))) = aj
		m.G0 = b + 2992
		return
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(s)
	goto e
p:
	Fn10017(m, 42, 96824)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(B)
	goto n
}
func Fn3021(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var as, b, at, au, w, c, e, av, f, r, aw, x, y, z, ax, ay int32
	var az, A, g, aA, h, s, aB, B, C, D, aC, aD, aE, aF, aG, E int32
	var i, aH, j, t, aI, F, G, H, aJ, aK, aL, aM, aN, I, k, aO int32
	var l, u, aP, J, K, L, aQ, N, n, aR, o, v, aS, O, P, Q int32
	var aT, aU, aV, aW, R, aX, aY, aZ, a0 int32
	var d, a1, a2, a3, a4, S, T, a5, a6, U, a7, a8, a9, ba, bb, bc int64
	var V, W, bd, be, bf, bg, X, bh, bi, Y, bj, bk, bl, bm, bn, bo int64
	var Z, aa, p, q, bp, bq, br, bs, ab, ac, bt, bu, ad, bv, bw, bx int64
	var by, bz, bA, ae, af, bB, bC, bD, bE, ag, ah, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, ai, bN, bO, bP, bQ, aj, bR, bS, bT, ak, al, bU, bV int64
	var bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, am, an, b4, b5, b6, b7, ao, ap, b8, b9, ca, cb, aq, ar float64
	var cc float64
	as = m.G0
	b = as - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(at-(b+800)) < 131073 {
		goto c
	}
	Fn8678(m, b+800)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
c:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a1 == 7 {
		goto n
	}
	e = w
o:
	if e == 0 {
		f = w
		goto p
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = av
p:
	if f == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[19])))
	if int32(uint32(r)>>16) != f {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	x = c + aw
	y = r & 65535
	z = y << 3
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a2
	b3 = *(*float64)(unsafe.Add(a, uint32(x+z+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = b3
q:
	S = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a6
	Fn9881(m, b+656, b+512, b+496)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(U+-1) {
		goto r
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+656))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto e
	}
f:
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ab
	ac = 4638777984935788544
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ac
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	Fn9906(m, b+592, b+272, b+256)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(ad+-1) {
		goto s
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto g
	}
b:
	R = c + l1
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	cc = *(*float64)(unsafe.Add(a, uint32(R)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	bR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	Fn10157(m, b+736, b+96, 376, 3571440)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	Fn8763(m, b+560, b+80)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ak
	al = 4688548890595557376
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	bU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bX
	Fn9218(m, b+720, b+64, b+48, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1
	Fn9881(m, l0, b+16, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
h:
	m.G0 = b + 2848
	return
a:
	return
n:
	e = base.I32_trunc_sat_f64_u(b2)
	goto o
d:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a4
	Fn9162(m, b+672, b+528, 308968, 3571008)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto q
e:
	A = 0
	b4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a9 == 7 {
		goto t
	}
	g = A
u:
	if g == 0 {
		h = A
		goto v
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aA
v:
	if h == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[20])))
	if int32(uint32(s)>>16) != h {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	B = c + aB
	C = s & 65535
	D = C << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ba
	b5 = *(*float64)(unsafe.Add(a, uint32(B+D+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = b5
w:
	V = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	Fn9881(m, b+768, b+448, b+432)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	Fn9907(m, b+672, b+416)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if aF == 0 {
		goto x
	}
	X = 2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = X
	bh = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bi
	Y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	Fn9166(m, b+752, b+400, 146256, b+384, 3571152, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bk
	E = 0
	b6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bl == 7 {
		goto y
	}
	i = E
z:
	if i == 0 {
		j = E
		goto A
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aH
A:
	if j == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[21])))
	if int32(uint32(t)>>16) != j {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	F = c + aI
	G = t & 65535
	H = G << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bm
	b7 = *(*float64)(unsafe.Add(a, uint32(F+H+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = b7
B:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aa
	p = 2
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aa
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	br = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	Fn9933(m, l0, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto h
r:
	if U == 0 {
		goto f
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	az = Fn10003(m, b+480)
	a = m.M
	if az == 0 {
		goto f
	}
	goto e
t:
	g = base.I32_trunc_sat_f64_u(b4)
	goto u
i:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bc
	Fn9162(m, b+672, b+464, 244960, 3571080)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto w
x:
	Fn10017(m, 42, 96824)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	i = base.I32_trunc_sat_f64_u(b6)
	goto z
j:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bo
	Fn9162(m, b+672, b+368, 291136, 3571224)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto B
g:
	I = 0
	b8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bx == 7 {
		goto C
	}
	k = I
D:
	if k == 0 {
		l = I
		goto E
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aO
E:
	if l == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[22])))
	if int32(uint32(u)>>16) != l {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	J = c + aP
	K = u & 65535
	L = K << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = by
	b9 = *(*float64)(unsafe.Add(a, uint32(J+L+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = b9
F:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ae
	N = 0
	ca = *(*float64)(unsafe.Add(a, uint32(l2)))
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bB == 7 {
		goto G
	}
	n = N
H:
	if n == 0 {
		o = N
		goto I
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aR
I:
	if o == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[23])))
	if int32(uint32(v)>>16) != o {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	O = c + aS
	P = v & 65535
	Q = P << 3
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bC
	cb = *(*float64)(unsafe.Add(a, uint32(O+Q+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cb
J:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	Fn9881(m, b+688, b+192, b+176)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bJ
	Fn9870(m, b+704, b+160, b+144, b+128)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(ai+-1) {
		goto K
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) != 1 {
		goto b
	}
m:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	goto h
s:
	if ad == 0 {
		goto b
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bw
	aN = Fn10003(m, b+240)
	a = m.M
	if aN == 0 {
		goto b
	}
	goto g
C:
	k = base.I32_trunc_sat_f64_u(b8)
	goto D
k:
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bA
	Fn9162(m, b+672, b+224, 307800, 3571296)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto F
G:
	n = base.I32_trunc_sat_f64_u(ca)
	goto H
l:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bE
	Fn9162(m, b+672, b+208, 244960, 3571368)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto J
K:
	if ai == 0 {
		goto b
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	aW = Fn10003(m, b+112)
	a = m.M
	if aW == 0 {
		goto b
	}
	goto m
	goto m
}
func Fn3176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, d, k, e, f, F, l, G, H, I, J, K, L int32
	var N, O, c, n, o, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa int32
	var g, ab, ac, p, ad, ae, af, q, r, ag, ah, ai, aj, ak, al, am int64
	var an, s, h, ao, t, ap, aq, i, ar, as, at, j, au, av, aw, u int64
	var ax, ay, v, az, aA, w, aB, aC, x, aD, aE, y, aF, aG, z, aH int64
	var aI, A, B int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU float64
	C = m.G0
	b = C - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(D-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	d = Fn10114(m, l1, 9)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ac
	k = 2
	Fn9120(m, b+384, k)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+384))
	f = e + base.I32_trunc_sat_f64_u(aJ)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(F)
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	if l != 0 {
		goto d
	}
	G = Fn10115(m, 317280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(G)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	Fn9394(m, b+320, b+272, 2228208, b+256)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	Fn9304(m, b+320, b+240, b+224, b+208)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	L = Fn10113(m, K+2530, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(L)
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N == J {
		goto f
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	Fn9166(m, b+400, b+192, 6328, b+176, 3666840, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	c = e + d
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(n)
	o = e + n
	s = int64(*(*uint8)(unsafe.Add(a, uint32(o)+576)))
	aK = *(*float64)(unsafe.Add(a, uint32(o)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aK
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	ao = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	Fn9881(m, b+352, b+160, b+144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if t == 0 {
		goto c
	}
	if t != 7 {
		goto g
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(aL) == 0 {
		goto c
	}
g:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	Fn10157(m, b+320, b+128, 179232, 3666912)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ar
	aM = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = aM
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	as = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	Fn10157(m, b+320, b+112, 216848, 3666984)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	au = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = au
	aN = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aN
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	Fn10157(m, b+320, b+96, 181656, 3667056)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+320))
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aO
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	Fn10157(m, b+320, b+80, 182800, 3667128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+320))
	v = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = aP
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	Fn10157(m, b+320, b+64, 183536, 3667200)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+320))
	w = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = aQ
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	Fn10157(m, b+320, b+48, 107328, 3667272)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+320))
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = aR
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	Fn10157(m, b+320, b+32, 107440, 3667344)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+320))
	y = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aS
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	Fn10157(m, b+320, b+16, 188632, 3667416)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+320))
	z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aT
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn10157(m, b+320, b, 129600, 3667488)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+320))
	A = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = aU
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2464
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aB, b, aC, aD, C, c, d, aE, e, t, aF, D, E, F, aG, G int32
	var aH, H, f, aI, g, u, aJ, I, J, K, aK, aL, L, h, aM, i int32
	var v, aN, N, O, P, aO, Q, aP, aQ, aR, aS, aT, R, j, aU, k int32
	var w, aV, S, T, U, aW, aX, V, l, aY, n, x, aZ, W, X, Y int32
	var a0, a1, Z, o, a2, p, y, a3, aa, ab, ac, a4, a5, a6, ad, q int32
	var a7, r, z, a8, ae, af, ag, a9, ba, bb int32
	var s, bc, bd, be, bf, bg, bh, bi, A, ah, ai, bj, bk, bl, bm, bn int64
	var bo, bp, aj, ak, bq, br, bs, bt, bu, bv, bw, bx, by, B, al, am int64
	var bz, bA, bB, bC, bD, bE, bF, an, bG, bH, bI, bJ, ao, ap, aq, ar int64
	var bK, bL, bM, bN, bO, bP, as, at, bQ, bR, bS, bT, bU, bV, bW, bX int64
	var bY, bZ, au, av, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, aw, ax int64
	var ca, cb, cc, cd, ce, cf, ay int64
	var cg, ch, ci, cj, ck, cl, cm, az, aA, cn, co, cp, cq, cr, cs, ct float64
	var cu float64
	aB = m.G0
	b = aB - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aC-(b+624)) < 131073 {
		goto b
	}
	Fn8678(m, b+624)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = s
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bd
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = *(*float64)(unsafe.Add(a, uint32(l2)))
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if be == 7 {
		goto l
	}
	d = C
m:
	if d == 0 {
		e = C
		goto n
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = aE
n:
	if e == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[25])))
	if int32(uint32(t)>>16) != e {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	D = c + aF
	E = t & 65535
	F = E << 3
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	G = D + F + t&65528 + 8
	A = bf
o:
	ch = *(*float64)(unsafe.Add(a, uint32(G)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	ah = 4683282367337463808
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = A
	bj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bk
	Fn9870(m, b+544, b+448, b+432, b+416)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	H = 0
	ci = *(*float64)(unsafe.Add(a, uint32(l2)))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bm == 7 {
		goto p
	}
	f = H
q:
	if f == 0 {
		g = H
		goto r
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aI
r:
	if g == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[26])))
	if int32(uint32(u)>>16) != g {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	I = c + aJ
	J = u & 65535
	K = J << 3
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bn
	cj = *(*float64)(unsafe.Add(a, uint32(I+K+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cj
s:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = br
	Fn9881(m, b+544, b+384, b+368)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bt
	L = 0
	ck = *(*float64)(unsafe.Add(a, uint32(l2)))
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bu == 7 {
		goto t
	}
	h = L
u:
	if h == 0 {
		i = L
		goto v
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aM
v:
	if i == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[27])))
	if int32(uint32(v)>>16) != i {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	N = c + aN
	O = v & 65535
	P = O << 3
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	Q = N + P + v&65528 + 8
	B = bv
w:
	cl = *(*float64)(unsafe.Add(a, uint32(Q)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	al = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = al
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = B
	bz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bA
	Fn9870(m, b+544, b+336, b+320, b+304)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bD
	Fn10157(m, b+608, b+288, 127048, 3966432)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if aR != 72 {
		goto x
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aS = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cm))))
	aA = base.F64_convert_i32_u(aS)
y:
	if base.F64_eq(aA, float64(0)) != 0 {
		goto f
	}
g:
	V = 0
	cp = *(*float64)(unsafe.Add(a, uint32(l2)))
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bM == 7 {
		goto z
	}
	l = V
A:
	if l == 0 {
		n = V
		goto B
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aY
B:
	if n == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[28])))
	if int32(uint32(x)>>16) != n {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	W = c + aZ
	X = x & 65535
	Y = X << 3
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bN
	cq = *(*float64)(unsafe.Add(a, uint32(W+Y+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cq
C:
	as = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bR
	Fn9881(m, b+544, b+240, b+224)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Z = 0
	cr = *(*float64)(unsafe.Add(a, uint32(l2)))
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bS == 7 {
		goto D
	}
	o = Z
E:
	if o == 0 {
		p = Z
		goto F
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a2
F:
	if p == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[29])))
	if int32(uint32(y)>>16) != p {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aa = c + a3
	ab = y & 65535
	ac = ab << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bT
	cs = *(*float64)(unsafe.Add(a, uint32(aa+ac+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cs
G:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bZ
	Fn10157(m, b+560, b+192, 127048, 3966720)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	au = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = au
	av = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = av
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b2
	Fn9876(m, b+544, b+176, b+160, b+144, b+128)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ad = 0
	ct = *(*float64)(unsafe.Add(a, uint32(l2)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b6 == 7 {
		goto H
	}
	q = ad
I:
	if q == 0 {
		r = ad
		goto J
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = a7
J:
	if r == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[30])))
	if int32(uint32(z)>>16) != r {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ae = c + a8
	af = z & 65535
	ag = af << 3
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b7
	cu = *(*float64)(unsafe.Add(a, uint32(ae+ag+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cu
K:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	Fn9870(m, b+544, b+96, b+80, b+64)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
L:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bb == 0 {
		goto M
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cf
N:
	m.G0 = b + 2672
	return
a:
	return
l:
	d = base.I32_trunc_sat_f64_u(cg)
	goto m
c:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	Fn9162(m, b+544, b+464, 444072, 3966216)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+552))
	G = b + 544
	A = bi
	goto o
p:
	f = base.I32_trunc_sat_f64_u(ci)
	goto q
d:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	Fn9162(m, b+544, b+400, 444040, 3966288)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto s
t:
	h = base.I32_trunc_sat_f64_u(ck)
	goto u
e:
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bx
	Fn9162(m, b+544, b+352, 444056, 3966360)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+552))
	Q = b + 544
	B = by
	goto w
f:
	R = 0
	cn = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bG == 7 {
		goto O
	}
	j = R
P:
	if j == 0 {
		k = R
		goto Q
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aU
Q:
	if k == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[31])))
	if int32(uint32(w)>>16) != k {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	S = c + aV
	T = w & 65535
	U = T << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bH
	co = *(*float64)(unsafe.Add(a, uint32(S+U+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = co
R:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ap
	aq = 4638496509959077888
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aq
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bK
	Fn9870(m, b+544, b+32, b+16, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto L
S:
	if base.I32_wrap_i64(an) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(az) != 0 {
		goto g
	}
	goto f
x:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bF
	Fn9872(m, b+544, b+272)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+544))
	an = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if an != 1 {
		goto S
	}
	aA = az
	goto y
O:
	j = base.I32_trunc_sat_f64_u(cn)
	goto P
k:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	Fn9162(m, b+544, b+48, 444056, 3966504)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto R
z:
	l = base.I32_trunc_sat_f64_u(cp)
	goto A
h:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bP
	Fn9162(m, b+544, b+256, 444216, 3966576)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto C
D:
	o = base.I32_trunc_sat_f64_u(cr)
	goto E
i:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bV
	Fn9162(m, b+544, b+208, 444672, 3966648)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto G
H:
	q = base.I32_trunc_sat_f64_u(ct)
	goto I
j:
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	Fn9162(m, b+544, b+112, 444336, 3966792)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto K
M:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto N
}
func Fn3976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var V, a, W, X, g, Y, Z, aa, h, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, i, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC int32
	var c, f, aD, aE, aF, aG, j, k, aH, aI, aJ, aK, d, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, l, aT, aU, aV, aW, aX, aY, n, o, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, p, q, a7, a8, a9, ba, e, bb, bc, bd int64
	var be, bf, bg, r, s, t, u, v, w, bh, bi, x, bj, bk, y, bl int64
	var bm, bn, bo, z, bp, bq, A, B, C, D, E, F, br, bs, G, H int64
	var I, J, bt, bu, bv, bw, bx, by, K, bz, bA, L, bB, bC, bD, bE int64
	var N, O, P, Q, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, R, S, bO, T, U float64
	V = m.G0
	a = V - 3040
	m.G0 = a
	if 33030144 <= uint32(a+992) {
		goto d
	}
	W = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(W-(a+992)) < 131073 {
		goto d
	}
	Fn8678(m, a+992)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if f == c {
		goto e
	}
	bN = *(*float64)(unsafe.Add(b, uint32(l3)))
	g = base.I32_trunc_sat_f64_u(bN)
	if f != 7 {
		goto l
	}
	if g == 0 {
		goto e
	}
l:
	Y = 0
	Z = *(*int32)(unsafe.Add(b, _consts[15]))
	aa = Fn10113(m, Z+3826, Y)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_convert_i32_u(aa)
	h = base.I32_wrap_i64(f)
	if h == 81 {
		goto m
	}
	if h != 72 {
		goto n
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(b, _consts[0]))
	ad = *(*int32)(unsafe.Add(b, uint32(ac+g)+12))
	if ad == ab {
		goto o
	}
	aD = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aG
	Fn10157(m, a+912, a+528, 97256, 4233264)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = k
	aH = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	aI = *(*int64)(unsafe.Add(b, uint32(l3)))
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aH
	Fn9870(m, a+944, a+512, a+496, a+480)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
p:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aQ
f:
	i = *(*int32)(unsafe.Add(b, uint32(a)+968))
	if i == 81 {
		goto q
	}
	if i != 72 {
		goto r
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(b, _consts[0]))
	bO = *(*float64)(unsafe.Add(b, uint32(a)+960))
	aq = *(*int32)(unsafe.Add(b, uint32(ap+base.I32_trunc_sat_f64_u(bO))+12))
	if aq == ao {
		goto s
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = r
	Fn10157(m, a+896, a+224, 97264, 4233408)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	t = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = v
	bh = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bi
	Fn9870(m, a+928, a+208, a+192, a+176)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
t:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bm
g:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bE
	Fn9918(m, a+720, a+64)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = O
	P = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = N
	Fn9888(m, a+720, a+48, a+32)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bG
	aC = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if aC == 0 {
		goto u
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bK
	Fn10004(m, l0, a+16, a)
	b = m.M
v:
	m.G0 = a + 3040
	return
a:
	return
h:
	bf = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bg
	goto f
b:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = e
	bb = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = e
	Fn9106(m, a+944, a+576, a+560, a+544)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto h
e:
	Fn10017(m, 42, 97192)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a3 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = a6
	Fn10157(m, a+880, a+416, 97256, 6240624)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = q
	a7 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	a8 = *(*int64)(unsafe.Add(b, uint32(l3)))
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a7
	Fn9870(m, a+960, a+400, a+384, a+368)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto f
m:
	aR = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aS
	Fn8778(m, a+832, a+672)
	b = m.M
	l = *(*int64)(unsafe.Add(b, uint32(a)+840))
	if 1 < uint64(l+-1) {
		goto w
	}
	R = *(*float64)(unsafe.Add(b, uint32(a)+832))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto i
	}
	goto b
o:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = d
	aL = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = d
	Fn8733(m, a+944, a+464, a+448, a+432)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto p
i:
	aV = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aY
	Fn10157(m, a+912, a+640, 97256, 4233336)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = o
	aZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	a0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aZ
	Fn9870(m, a+944, a+624, a+608, a+592)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto h
w:
	if l == 0 {
		goto b
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aU
	ah = Fn10003(m, a+656)
	b = m.M
	if ah == 0 {
		goto b
	}
	goto i
j:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bC
	goto g
c:
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = K
	bz = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bA
	L = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = K
	Fn9179(m, a+928, a+256, a+240)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto j
r:
	G = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = G
	Fn10157(m, a+864, a+128, 97264, 6240696)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	I = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	bt = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bw
	Fn9870(m, a+720, a+112, a+96, a+80)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = by
	goto g
q:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bo
	Fn8778(m, a+768, a+352)
	b = m.M
	z = *(*int64)(unsafe.Add(b, uint32(a)+776))
	if 1 < uint64(z+-1) {
		goto x
	}
	T = *(*float64)(unsafe.Add(b, uint32(a)+768))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto k
	}
	goto c
s:
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = x
	bj = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bk
	y = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = x
	Fn9192(m, a+928, a+160, a+144)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto t
k:
	A = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = A
	Fn10157(m, a+896, a+320, 97264, 4233480)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	C = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = E
	br = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bs
	Fn9870(m, a+928, a+304, a+288, a+272)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto j
x:
	if z == 0 {
		goto c
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bq
	au = Fn10003(m, a+336)
	b = m.M
	if au == 0 {
		goto c
	}
	goto k
u:
	bL = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bM
	goto v
}
func Fn4270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aq, b, ar, as, E, r, d, at, F, au, av, e, aw, ax, ay, az int32
	var aA, aB, aC, aD int32
	var f, G, H, s, aE, aF, t, u, aG, I, aH, aI, aJ, aK, aL, J int64
	var aM, K, aN, aO, o, L, N, O, P, aP, v, g, Q, R, S, aQ int64
	var w, T, U, V, aR, x, aS, aT, aU, aV, aW, aX, aY, aZ, a0, p int64
	var W, X, Y, Z, a1, y, aa, ab, ac, a2, z, ad, ae, af, a3, A int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, q, ag, ah, ai, aj, bd, B int64
	var ak, al, am, be, C, an, ao, ap, bf, D, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, br int64
	var h, i, bs, bt, bu, bv, bw, j, c, bx, k, l, by, n float64
	aq = m.G0
	b = aq - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ar-(b+592)) < 131073 {
		goto k
	}
	Fn8678(m, b+592)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(G) != 0 {
		s = G
		goto u
	}
	H = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	s = H
u:
	aE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aF
	h = *(*float64)(unsafe.Add(a, uint32(l6)))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	E = 4
	Fn9120(m, b+544, E)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = r + base.I32_trunc_sat_f64_u(bs)
	aG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aG)
	at = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681591318453944320
	bt = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bt
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = h
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	if F != 0 {
		goto v
	}
	au = Fn10115(m, 181224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(au)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	aH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	Fn9394(m, b+496, b+264, 2167296, b+248)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
w:
	e = r + l1
	bu = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bu
	aK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aL
	J = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	Fn10157(m, b+496, b+232, 99752, 2774832)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bv
	K = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aN
	bw = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bw
	aO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	Fn10157(m, b+496, b+216, 111736, 2774904)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	j = *(*float64)(unsafe.Add(a, uint32(b)+496))
	L = *(*int64)(unsafe.Add(a, uint32(b)+504))
	N = L + -1
	if 3 < uint64(N) {
		goto b
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto x
	}
	O = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(O) {
		goto y
	}
	P = O
z:
	v = P
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	c = *(*float64)(unsafe.Add(a, uint32(b)+576))
	g = *(*int64)(unsafe.Add(a, uint32(b)+584))
	Q = g + -1
	if 3 < uint64(Q) {
		goto c
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto A
	}
	R = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(R) {
		goto B
	}
	S = R
C:
	w = S
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	T = u + -1
	if 3 < uint64(T) {
		goto d
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto D
	}
	U = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(U) {
		goto E
	}
	V = U
F:
	x = V
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	aS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	Fn9895(m, b+496, b+200, b+184, b+168, 5, b+424)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	bx = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bx
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	Fn10157(m, b+496, b+152, 127936, 2774976)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	k = *(*float64)(unsafe.Add(a, uint32(b)+496))
	W = *(*int64)(unsafe.Add(a, uint32(b)+504))
	X = W + -1
	if 3 < uint64(X) {
		goto e
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto G
	}
	Y = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(Y) {
		goto H
	}
	Z = Y
I:
	y = Z
o:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = y
	aa = g + -1
	if 3 < uint64(aa) {
		goto f
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto J
	}
	ab = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ab) {
		goto K
	}
	ac = ab
L:
	z = ac
p:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	ad = s + -1
	if 3 < uint64(ad) {
		goto g
	}
	switch base.I32_wrap_i64(ad) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto M
	}
	ae = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ae) {
		goto N
	}
	af = ae
O:
	A = af
q:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	Fn9895(m, b+496, b+136, b+120, b+104, 5, b+352)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ba
	by = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = by
	bb = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	Fn10157(m, b+496, b+88, 131176, 2775048)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	n = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+504))
	ah = ag + -1
	if 3 < uint64(ah) {
		goto h
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto P
	}
	ai = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ai) {
		goto Q
	}
	aj = ai
R:
	B = aj
r:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	ak = g + -1
	if 3 < uint64(ak) {
		goto i
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto S
	}
	al = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(al) {
		goto T
	}
	am = al
U:
	C = am
s:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674223512
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	an = t + -1
	if 3 < uint64(an) {
		goto j
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto V
	}
	ao = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ao) {
		goto W
	}
	ap = ao
X:
	D = ap
t:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = D
	bg = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	Fn9895(m, b+496, b+72, b+56, b+40, 5, b+280)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == 0 {
		goto Y
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	Fn10004(m, l0, b+24, b+8)
	a = m.M
Z:
	m.G0 = b + 2640
	return
a:
	return
v:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(F)
	goto w
b:
	v = L<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
x:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
aa:
	aP = Fn9997(m, j)
	a = m.M
	v = aP
	goto l
y:
	P = 9221120237041090560
	goto z
c:
	w = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
A:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
ab:
	aQ = Fn9997(m, c)
	a = m.M
	w = aQ
	goto m
B:
	S = 9221120237041090560
	goto C
d:
	x = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
D:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
ac:
	aR = Fn9997(m, i)
	a = m.M
	x = aR
	goto n
E:
	V = 9221120237041090560
	goto F
e:
	y = W<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
G:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ad:
	a1 = Fn9997(m, k)
	a = m.M
	y = a1
	goto o
H:
	Z = 9221120237041090560
	goto I
f:
	z = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
J:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ae:
	a2 = Fn9997(m, c)
	a = m.M
	z = a2
	goto p
K:
	ac = 9221120237041090560
	goto L
g:
	A = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
M:
	if base.F64_ge(l, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
af:
	a3 = Fn9997(m, l)
	a = m.M
	A = a3
	goto q
N:
	af = 9221120237041090560
	goto O
h:
	B = ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto r
P:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
ag:
	bd = Fn9997(m, n)
	a = m.M
	B = bd
	goto r
Q:
	aj = 9221120237041090560
	goto R
i:
	C = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
S:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ah:
	be = Fn9997(m, c)
	a = m.M
	C = be
	goto s
T:
	am = 9221120237041090560
	goto U
j:
	D = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto t
V:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto j
	}
ai:
	bf = Fn9997(m, h)
	a = m.M
	D = bf
	goto t
W:
	ap = 9221120237041090560
	goto X
Y:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	goto Z
}
func Fn4336(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var B, a, C, D, d, j, k, E, n, F, o, p, G, q, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, r, V, s, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var c, t, u, ah, ai, aj, l, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, e, au, av, aw, ax, ay, az, aA, aB, v, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, f, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, g, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, h, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, w, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, i, bR, bS, bT int64
	var bU, bV, bW, bX, bY int64
	var bZ, b0, b1, x, y, b2, z, A float64
	B = m.G0
	a = B - 3024
	m.G0 = a
	if 33030144 <= uint32(a+976) {
		goto e
	}
	C = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(C-(a+976)) < 131073 {
		goto e
	}
	Fn8678(m, a+976)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	j = Fn10114(m, l1, 1)
	b = m.M
	k = d + j
	bZ = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(k)+8)) = bZ
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*uint8)(unsafe.Add(b, uint32(k)+16)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto m
	}
	Fn10056(m, j)
	b = m.M
m:
	E = *(*int32)(unsafe.Add(b, uint32(k)))
	n = d + E
	b0 = *(*float64)(unsafe.Add(b, uint32(n)+168))
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = b0
	u = int64(*(*uint8)(unsafe.Add(b, uint32(n)+176)))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = u
	ah = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	ai = *(*int64)(unsafe.Add(b, uint32(l2)))
	aj = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ah
	Fn9878(m, a+944, a+704, a+688)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if l == 0 {
		goto f
	}
	b1 = *(*float64)(unsafe.Add(b, uint32(a)+944))
	o = base.I32_trunc_sat_f64_u(b1)
	if l != 7 {
		goto n
	}
	if o == 0 {
		goto f
	}
n:
	p = *(*int32)(unsafe.Add(b, _consts[15]))
	G = Fn10113(m, p+4259, j)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = base.F64_convert_i32_u(G)
	q = base.I32_wrap_i64(l)
	if q == 81 {
		goto o
	}
	if q != 72 {
		goto p
	}
	H = *(*int32)(unsafe.Add(b, uint32(d+o)+12))
	if H == 0 {
		goto q
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = al
	Fn10157(m, a+880, a+528, 97256, 4367544)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(l0))) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = at
	Fn9870(m, a+896, a+512, a+496, a+480)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
r:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = az
g:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = a5
	Fn10157(m, l0, a+352, 348448, 6246672)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a9
	Fn9881(m, a+768, a+336, a+320)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = g
	ba = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ba
	if g == 0 {
		goto h
	}
	b2 = *(*float64)(unsafe.Add(b, uint32(a)+896))
	r = base.I32_trunc_sat_f64_u(b2)
	if g != 7 {
		goto s
	}
	if r == 0 {
		goto h
	}
s:
	V = Fn10113(m, p+4260, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_convert_i32_u(V)
	s = base.I32_wrap_i64(g)
	if s == 81 {
		goto t
	}
	if s != 72 {
		goto u
	}
	W = *(*int32)(unsafe.Add(b, uint32(d+r)+12))
	if W == 0 {
		goto v
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bc
	Fn10157(m, a+848, a+160, 129848, 4367688)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bi
	Fn9870(m, a+768, a+144, a+128, a+112)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bk
w:
	br = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bs
i:
	m.G0 = a + 3024
	return
a:
	return
j:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = a3
	goto g
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = f
	aY = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = f
	Fn9106(m, a+896, a+576, a+560, a+544)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto j
f:
	Fn10017(m, 42, 97192)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aR
	Fn10157(m, a+864, a+416, 97256, 6246600)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aX
	Fn9870(m, a+912, a+400, a+384, a+368)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
o:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aB
	Fn8778(m, a+800, a+672)
	b = m.M
	v = *(*int64)(unsafe.Add(b, uint32(a)+808))
	if 1 < uint64(v+-1) {
		goto x
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+800))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto k
	}
	goto b
q:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = e
	au = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = e
	Fn8733(m, a+896, a+464, a+448, a+432)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto r
k:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aF
	Fn10157(m, a+880, a+640, 97256, 4367616)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aN
	Fn9870(m, a+896, a+624, a+608, a+592)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto j
x:
	if v == 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aD
	L = Fn10003(m, a+656)
	b = m.M
	if L == 0 {
		goto b
	}
	goto k
l:
	bX = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bY
	goto i
c:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = i
	bR = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = i
	Fn9052(m, a+768, a+208, a+192, a+176)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bW
	goto l
h:
	Fn10017(m, 42, 97192)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bI
	Fn10157(m, a+832, a+48, 129848, 6246744)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a))) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bO
	Fn9870(m, a+768, a+32, a+16, a)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bQ
	goto i
t:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bu
	Fn8778(m, a+736, a+304)
	b = m.M
	w = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if 1 < uint64(w+-1) {
		goto y
	}
	z = *(*float64)(unsafe.Add(b, uint32(a)+736))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto d
	}
	goto c
v:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = h
	bl = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	Fn8724(m, a+768, a+96, a+80, a+64)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bq
	goto w
d:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = by
	Fn10157(m, a+848, a+272, 129848, 4367760)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bE
	Fn9870(m, a+768, a+256, a+240, a+224)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bG
	goto l
y:
	if w == 0 {
		goto c
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bw
	aa = Fn10003(m, a+288)
	b = m.M
	if aa == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn4634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var ai, b, aj, ak, al, A, q, c, am, B, an, ao, d, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay int32
	var f, az, aA, aB, aC, aD, r, aE, aF, C, aG, aH, aI, aJ, aK, D int64
	var aL, E, F, aM, s, aN, k, G, H, I, aO, t, l, J, K, L int64
	var aP, u, N, O, P, aQ, v, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var w, a0, n, Q, R, S, a1, x, T, U, V, a2, y, W, X, Y int64
	var Z, a3, z, a4, a5, a6, a7, a8, a9, ba, bb, bc, aa, ab, o, ac int64
	var ad, bd, be, bf, bg, bh, bi, bj, bk, bl, ae, af, p, ag, ah, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, g, bz, bA, bB, bC, bD, h, e, bE, i, j, bF, bG float64
	ai = m.G0
	b = ai - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aj-(b+752)) < 131073 {
		goto h
	}
	Fn8678(m, b+752)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	al = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if al != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
o:
	az = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aC
	by = *(*float64)(unsafe.Add(a, uint32(l7)))
	aD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = 5
	Fn9120(m, b+688, A)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*float64)(unsafe.Add(a, uint32(b)+688))
	c = q + base.I32_trunc_sat_f64_u(bz)
	bA = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bA
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = g
	am = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681778235430666240
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(r)
	aE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aE)
	bB = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bB
	aF = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aD)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(A)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = by
	B = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[33])))
	if B != 0 {
		goto p
	}
	an = Fn10115(m, 187656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(an)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	aG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aI
	Fn9394(m, b+640, b+416, 2174064, b+400)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
q:
	d = q + l1
	bC = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bC
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aK
	D = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = D
	aL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aL
	Fn10157(m, b+704, b+384, 102472, 2801328)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = F
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aM
	bD = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	Fn10157(m, b+640, b+368, 111656, 2801400)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	aN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aN
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = k
	h = *(*float64)(unsafe.Add(a, uint32(b)+704))
	G = s + -1
	if 3 < uint64(G) {
		goto b
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	H = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(H) {
		goto s
	}
	I = H
t:
	t = I
i:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	e = *(*float64)(unsafe.Add(a, uint32(b)+736))
	l = *(*int64)(unsafe.Add(a, uint32(b)+744))
	J = l + -1
	if 3 < uint64(J) {
		goto c
	}
	switch base.I32_wrap_i64(J) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	K = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(K) {
		goto v
	}
	L = K
w:
	u = L
j:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = -536561674243032
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = u
	N = r + -1
	if 3 < uint64(N) {
		goto d
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	O = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(O) {
		goto y
	}
	P = O
z:
	v = P
k:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = v
	aR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	Fn9895(m, b+640, b+352, b+336, b+320, 5, b+568)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aX
	bE = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bE
	aY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	Fn10157(m, b+640, b+304, 111688, 2801472)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+704))
	Q = w + -1
	if 3 < uint64(Q) {
		goto e
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	R = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(R) {
		goto B
	}
	S = R
C:
	x = S
l:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = x
	T = l + -1
	if 3 < uint64(T) {
		goto f
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	U = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(U) {
		goto E
	}
	V = U
F:
	y = V
m:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = -536561674243000
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	X = W + -1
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
	z = Z
n:
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	Fn9895(m, b+640, b+288, b+272, b+256, 5, b+496)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ba
	bF = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bF
	bb = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	Fn10157(m, b+640, b+240, 130528, 2801544)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ab
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ac
	ad = 4683706229069971456
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	bd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	bf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	bh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bi
	Fn9924(m, b+640, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bj
	bG = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bG
	bk = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	Fn10157(m, b+640, b+128, 128088, 2801616)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = af
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ag
	ah = 4683538553546735616
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	bm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	bo = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	bq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	Fn9924(m, b+640, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay == 0 {
		goto J
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	Fn10004(m, l0, b+16, b)
	a = m.M
K:
	m.G0 = b + 2800
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(B)
	goto q
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
r:
	if base.F64_ge(h, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	aO = Fn9997(m, h)
	a = m.M
	t = aO
	goto i
s:
	I = 9221120237041090560
	goto t
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto j
u:
	if base.F64_ge(e, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	aP = Fn9997(m, e)
	a = m.M
	u = aP
	goto j
v:
	L = 9221120237041090560
	goto w
d:
	v = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
x:
	if base.F64_ge(g, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	aQ = Fn9997(m, g)
	a = m.M
	v = aQ
	goto k
y:
	P = 9221120237041090560
	goto z
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
A:
	if base.F64_ge(i, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	a1 = Fn9997(m, i)
	a = m.M
	x = a1
	goto l
B:
	S = 9221120237041090560
	goto C
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto m
D:
	if base.F64_ge(e, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	a2 = Fn9997(m, e)
	a = m.M
	y = a2
	goto m
E:
	V = 9221120237041090560
	goto F
g:
	z = W<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
G:
	if base.F64_ge(j, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
Q:
	a3 = Fn9997(m, j)
	a = m.M
	z = a3
	goto n
H:
	Z = 9221120237041090560
	goto I
J:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	goto K
}
func Fn5384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var ae, a, af, ag, g, h, j, ah, ai, aj, k, ak, al, l, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, n, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG int32
	var c, o, aH, aI, d, p, q, aJ, aK, aL, aM, i, r, s, t, u int64
	var aN, aO, aP, aQ, e, aR, aS, aT, aU, aV, aW, aX, aY, v, aZ, a0 int64
	var w, x, y, z, a1, a2, a3, a4, A, B, C, D, a5, a6, a7, a8 int64
	var f, a9, ba, bb, bc, bd, be, E, F, G, H, I, J, bf, bg, K int64
	var bh, bi, L, bj, bk, bl, bm, N, bn, bo, O, P, Q, R, S, T int64
	var bp, bq, U, V, W, X, br, bs, bt, bu, bv, bw, Y, bx, by, Z int64
	var bz, bA int64
	var bB, bC, aa, ab, bD, ac, ad float64
	ae = m.G0
	a = ae - 3088
	m.G0 = a
	if 33030144 <= uint32(a+1040) {
		goto e
	}
	af = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(af-(a+1040)) < 131073 {
		goto e
	}
	Fn8678(m, a+1040)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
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
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	h = Fn10114(m, l1, 1)
	b = m.M
	j = g + h
	bB = *(*float64)(unsafe.Add(b, uint32(l3)))
	*(*float64)(unsafe.Add(b, uint32(j)+8)) = bB
	o = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto l
	}
	Fn10056(m, h)
	b = m.M
l:
	aH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aI
	Fn9918(m, a+1024, a+672)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = d
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = d
	q = 4691778018807382016
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = d
	Fn9329(m, a+1008, a+656, a+640)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aM
	Fn9888(m, a+992, a+624, a+608)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if i == 0 {
		goto f
	}
	bC = *(*float64)(unsafe.Add(b, uint32(a)+992))
	k = base.I32_trunc_sat_f64_u(bC)
	if i != 7 {
		goto m
	}
	if k == 0 {
		goto f
	}
m:
	ak = *(*int32)(unsafe.Add(b, _consts[15]))
	al = Fn10113(m, ak+3834, h)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_convert_i32_u(al)
	l = base.I32_wrap_i64(i)
	if l == 81 {
		goto n
	}
	if l != 72 {
		goto o
	}
	am = *(*int32)(unsafe.Add(b, uint32(g+k)+12))
	if am == 0 {
		goto p
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = r
	Fn10157(m, a+928, a+448, 97256, 4229304)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = t
	aN = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aQ
	Fn9870(m, l0, a+432, a+416, a+400)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
q:
	aV = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aW
g:
	n = *(*int32)(unsafe.Add(b, uint32(a)+968))
	if n == 81 {
		goto r
	}
	if n != 72 {
		goto s
	}
	bD = *(*float64)(unsafe.Add(b, uint32(a)+960))
	ax = *(*int32)(unsafe.Add(b, uint32(g+base.I32_trunc_sat_f64_u(bD))+12))
	if ax == 0 {
		goto t
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = E
	Fn10157(m, a+912, a+144, 97264, 4229448)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = I
	bf = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bg
	Fn9870(m, a+944, a+128, a+112, a+96)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
u:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bk
h:
	m.G0 = a + 3088
	return
a:
	return
i:
	bd = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = be
	goto g
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = f
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = f
	Fn9106(m, l0, a+496, a+480, a+464)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto i
f:
	Fn10017(m, 42, 97192)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	A = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = A
	Fn10157(m, a+896, a+336, 97256, 6239400)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = C
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = a8
	Fn9870(m, a+960, a+320, a+304, a+288)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
n:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aY
	Fn8778(m, a+816, a+592)
	b = m.M
	v = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if 1 < uint64(v+-1) {
		goto v
	}
	aa = *(*float64)(unsafe.Add(b, uint32(a)+816))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto j
	}
	goto b
p:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = e
	aR = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	Fn8733(m, l0, a+384, a+368, a+352)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto q
j:
	w = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = w
	Fn10157(m, a+928, a+560, 97256, 4229376)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = y
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a4
	Fn9870(m, l0, a+544, a+528, a+512)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto i
v:
	if v == 0 {
		goto b
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a0
	aq = Fn10003(m, a+576)
	b = m.M
	if aq == 0 {
		goto b
	}
	goto j
k:
	bz = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bA
	goto h
c:
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = Y
	bx = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = by
	Z = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Y
	Fn9179(m, a+944, a+176, a+160)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto k
s:
	U = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = U
	Fn10157(m, a+880, a+48, 97264, 6239472)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	W = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = X
	*(*int64)(unsafe.Add(b, uint32(a))) = W
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = X
	br = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bu
	Fn9870(m, a+704, a+32, a+16, a)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bw
	goto h
r:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bm
	Fn8778(m, a+752, a+272)
	b = m.M
	N = *(*int64)(unsafe.Add(b, uint32(a)+760))
	if 1 < uint64(N+-1) {
		goto w
	}
	ac = *(*float64)(unsafe.Add(b, uint32(a)+752))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto d
	}
	goto c
t:
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = K
	bh = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bi
	L = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = K
	Fn9192(m, a+944, a+80, a+64)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto u
d:
	O = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = O
	Fn10157(m, a+912, a+240, 97264, 4229520)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Q = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = S
	bp = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bq
	Fn9870(m, a+944, a+224, a+208, a+192)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto k
w:
	if N == 0 {
		goto c
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bo
	aB = Fn10003(m, a+256)
	b = m.M
	if aB == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn5385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var ae, a, af, ag, g, h, j, ah, ai, aj, k, ak, al, l, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, n, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG int32
	var c, o, aH, aI, d, p, q, aJ, aK, aL, aM, i, r, s, t, u int64
	var aN, aO, aP, aQ, e, aR, aS, aT, aU, aV, aW, aX, aY, v, aZ, a0 int64
	var w, x, y, z, a1, a2, a3, a4, A, B, C, D, a5, a6, a7, a8 int64
	var f, a9, ba, bb, bc, bd, be, E, F, G, H, I, J, bf, bg, K int64
	var bh, bi, L, bj, bk, bl, bm, N, bn, bo, O, P, Q, R, S, T int64
	var bp, bq, U, V, W, X, br, bs, bt, bu, bv, bw, Y, bx, by, Z int64
	var bz, bA int64
	var bB, bC, aa, ab, bD, ac, ad float64
	ae = m.G0
	a = ae - 3088
	m.G0 = a
	if 33030144 <= uint32(a+1040) {
		goto e
	}
	af = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(af-(a+1040)) < 131073 {
		goto e
	}
	Fn8678(m, a+1040)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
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
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	h = Fn10114(m, l1, 1)
	b = m.M
	j = g + h
	bB = *(*float64)(unsafe.Add(b, uint32(l3)))
	*(*float64)(unsafe.Add(b, uint32(j)+8)) = bB
	o = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto l
	}
	Fn10056(m, h)
	b = m.M
l:
	aH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aI
	Fn9918(m, a+1024, a+672)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = d
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = d
	q = 4691778018807382016
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = d
	Fn9329(m, a+1008, a+656, a+640)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aM
	Fn9888(m, a+992, a+624, a+608)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if i == 0 {
		goto f
	}
	bC = *(*float64)(unsafe.Add(b, uint32(a)+992))
	k = base.I32_trunc_sat_f64_u(bC)
	if i != 7 {
		goto m
	}
	if k == 0 {
		goto f
	}
m:
	ak = *(*int32)(unsafe.Add(b, _consts[15]))
	al = Fn10113(m, ak+3830, h)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_convert_i32_u(al)
	l = base.I32_wrap_i64(i)
	if l == 81 {
		goto n
	}
	if l != 72 {
		goto o
	}
	am = *(*int32)(unsafe.Add(b, uint32(g+k)+12))
	if am == 0 {
		goto p
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = r
	Fn10157(m, a+928, a+448, 97256, 4229808)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = t
	aN = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aQ
	Fn9870(m, l0, a+432, a+416, a+400)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
q:
	aV = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aW
g:
	n = *(*int32)(unsafe.Add(b, uint32(a)+968))
	if n == 81 {
		goto r
	}
	if n != 72 {
		goto s
	}
	bD = *(*float64)(unsafe.Add(b, uint32(a)+960))
	ax = *(*int32)(unsafe.Add(b, uint32(g+base.I32_trunc_sat_f64_u(bD))+12))
	if ax == 0 {
		goto t
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = E
	Fn10157(m, a+912, a+144, 97264, 4229952)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = I
	bf = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bg
	Fn9870(m, a+944, a+128, a+112, a+96)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
u:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bk
h:
	m.G0 = a + 3088
	return
a:
	return
i:
	bd = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = be
	goto g
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = f
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = f
	Fn9106(m, l0, a+496, a+480, a+464)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto i
f:
	Fn10017(m, 42, 97192)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	A = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = A
	Fn10157(m, a+896, a+336, 97256, 6239544)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = C
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = a8
	Fn9870(m, a+960, a+320, a+304, a+288)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
n:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aY
	Fn8778(m, a+816, a+592)
	b = m.M
	v = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if 1 < uint64(v+-1) {
		goto v
	}
	aa = *(*float64)(unsafe.Add(b, uint32(a)+816))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto j
	}
	goto b
p:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = e
	aR = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	Fn8733(m, l0, a+384, a+368, a+352)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto q
j:
	w = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = w
	Fn10157(m, a+928, a+560, 97256, 4229880)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = y
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a4
	Fn9870(m, l0, a+544, a+528, a+512)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto i
v:
	if v == 0 {
		goto b
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a0
	aq = Fn10003(m, a+576)
	b = m.M
	if aq == 0 {
		goto b
	}
	goto j
k:
	bz = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bA
	goto h
c:
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = Y
	bx = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = by
	Z = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Y
	Fn9179(m, a+944, a+176, a+160)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto k
s:
	U = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = U
	Fn10157(m, a+880, a+48, 97264, 6239616)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	W = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = X
	*(*int64)(unsafe.Add(b, uint32(a))) = W
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = X
	br = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bu
	Fn9870(m, a+704, a+32, a+16, a)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bw
	goto h
r:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bm
	Fn8778(m, a+752, a+272)
	b = m.M
	N = *(*int64)(unsafe.Add(b, uint32(a)+760))
	if 1 < uint64(N+-1) {
		goto w
	}
	ac = *(*float64)(unsafe.Add(b, uint32(a)+752))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto d
	}
	goto c
t:
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = K
	bh = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bi
	L = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = K
	Fn9192(m, a+944, a+80, a+64)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto u
d:
	O = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = O
	Fn10157(m, a+912, a+240, 97264, 4230024)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Q = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = S
	bp = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bq
	Fn9870(m, a+944, a+224, a+208, a+192)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto k
w:
	if N == 0 {
		goto c
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bo
	aB = Fn10003(m, a+256)
	b = m.M
	if aB == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn5746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 float64) {
	a := m.M
	var X, b, Y, Z, aa, r, s, q, n, ab, ac, ad, ae, k, t, af int32
	var o, ag, ah, ai, aj, d, l, ak, u, g, al, am, v, an, ao, ap int32
	var w, i, aq, x, ar, as, at, y, e, au, z, av, aw, ax, ay, az int32
	var aA, aB, A, h, aC, aD, B, aE, aF, aG, aH, C, j, aI, D, aJ int32
	var aK, aL, E, f, aM, F, aN, aO int32
	var c, G, H, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, I, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, J, a7, a8, a9, ba, bb, bc, bd, K, be int64
	var bf, bg, bh, bi, L, N, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var O, bt, bu, bv, bw, bx, p, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, P, bI, bJ, bK, bL, bM, bN, bO, Q, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, R, bX, S, bY, bZ, T, b0, b1, b2, b3, b4, U, b5 float64
	var V, b6, b7, b8, W, b9, ca float64
	X = m.G0
	b = X - 2864
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(Y-(b+768)) < 131073 {
		goto b
	}
	Fn8678(m, b+768)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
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
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	aa = 2
	r = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[35]))))
	q = r * 12
	n = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[36])))
	ab = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[37])))
	if uint32(ab) <= uint32(n) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[36]))) = n + s
	ac = *(*int32)(unsafe.Add(a, _consts[38]))
	ad = 72
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(n)>>4)))) = uint8(ad)
	k = n
d:
	t = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	o = af + k
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = H
	Fn3499(m, b+2848, l1, b+496)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	Fn10157(m, b+752, b+480, 128032, 4739712)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aT
	Fn10157(m, b+2848, b+464, 621792, 4642224)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aX
	Fn2992(m, b+2832, l1, b+448, b+432)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	l = d + l1
	bW = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[40]))))
	u = 5
	Fn9120(m, b+608, u)
	a = m.M
	R = *(*float64)(unsafe.Add(a, uint32(b)+608))
	g = d + base.I32_trunc_sat_f64_u(R)
	al = 49922
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(al)
	am = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = bV
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = bW
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	if v != 0 {
		goto e
	}
	an = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(an)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a1
	Fn9394(m, b+2816, b+416, 2378112, b+400)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+608))
	S = bX
f:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bY = *(*float64)(unsafe.Add(a, uint32(l4)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a5
	Fn10157(m, b+2848, b+384, 128032, 4739784)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	w = 4
	Fn9120(m, b+736, w)
	a = m.M
	T = *(*float64)(unsafe.Add(a, uint32(b)+736))
	i = d + base.I32_trunc_sat_f64_u(T)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(a3)
	aq = 451
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(aq)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(a6)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = l6
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693597229515014144
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = bY
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = bZ
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if x != 0 {
		goto g
	}
	ar = Fn10115(m, 633264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(ar)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a9
	Fn9394(m, b+2848, b+368, 2384952, b+352)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
h:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+744))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	Fn10157(m, b+2848, b+336, 128032, 4739856)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	y = 5
	Fn9120(m, b+720, y)
	a = m.M
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	e = d + base.I32_trunc_sat_f64_u(b1)
	au = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bd)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = S
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bU
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = T
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = b0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if z != 0 {
		goto i
	}
	av = Fn10115(m, 633312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(av)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	be = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bg
	Fn9394(m, b+2848, b+320, 2385024, b+304)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
j:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bi
	Fn10112(m, k, 0, b+288)
	a = m.M
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	Fn3499(m, b+2848, l1, b+272)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bl
	Fn10157(m, b+704, b+256, 128032, 4739928)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	Fn10157(m, b+2848, b+240, 621792, 4642224)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = br
	Fn2992(m, b+2832, l1, b+224, b+208)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	b4 = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[40]))))
	A = 5
	Fn9120(m, b+608, A)
	a = m.M
	U = *(*float64)(unsafe.Add(a, uint32(b)+608))
	h = d + base.I32_trunc_sat_f64_u(U)
	aC = 49922
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(aC)
	aD = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = b3
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = b4
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	if B != 0 {
		goto k
	}
	aE = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(aE)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	bt = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	Fn9394(m, b+2816, b+192, 2378112, b+176)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	V = b5
l:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(l)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	b6 = *(*float64)(unsafe.Add(a, uint32(l)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b6
	Fn9120(m, b+672, 2)
	a = m.M
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	by = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	Fn9876(m, b+2848, b+160, b+144, b+128, b+112)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	Fn10157(m, b+2848, b+96, 128032, 4740000)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	C = 4
	Fn9120(m, b+656, C)
	a = m.M
	W = *(*float64)(unsafe.Add(a, uint32(b)+656))
	j = d + base.I32_trunc_sat_f64_u(W)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(bE)
	aI = 451
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(aI)
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(bH)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = l6
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4693596817198153728
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = b7
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = b8
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if D != 0 {
		goto m
	}
	aJ = Fn10115(m, 633368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(aJ)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	bI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	Fn9394(m, b+2848, b+80, 2385096, b+64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
n:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	Fn10157(m, b+2848, b+48, 128032, 4740072)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	E = 5
	Fn9120(m, b+640, E)
	a = m.M
	ca = *(*float64)(unsafe.Add(a, uint32(b)+640))
	f = d + base.I32_trunc_sat_f64_u(ca)
	aM = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bL)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bO)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = V
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = b2
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = W
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = b9
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if F != 0 {
		goto o
	}
	aN = Fn10115(m, 633416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aN)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	bP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bR
	Fn9394(m, b+2848, b+32, 2385168, b+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
p:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	Fn10112(m, k, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	m.G0 = b + 2864
	return
a:
	return
c:
	ae = Fn10019(m, s, 72)
	a = m.M
	k = ae
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(v)
	S = R
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(x)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(z)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(B)
	V = U
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(D)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(F)
	goto p
}
func Fn6934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aq, b, ar, as, t, d, at, D, au, E, av, aw, e, ax, ay, az int32
	var aA, aB, aC, aD, aE int32
	var g, F, o, aF, aG, G, aH, p, H, aI, aJ, aK, aL, aM, I, aN int64
	var J, aO, aP, q, K, L, N, O, aQ, u, h, P, Q, R, aR, v int64
	var S, T, U, aS, w, aT, aU, aV, aW, aX, aY, aZ, a0, a1, r, V int64
	var W, X, Y, a2, x, Z, aa, ab, a3, y, ac, ad, ae, af, a4, z int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, s, ag, ah, ai, aj, be, A int64
	var ak, al, am, bf, B, an, ao, ap, bg, C, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs int64
	var bt, i, bu, bv, f, bw, bx, by, j, c, bz, k, l, bA, n float64
	aq = m.G0
	b = aq - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ar-(b+592)) < 131073 {
		goto k
	}
	Fn8678(m, b+592)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(F) != 0 {
		o = F
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	o = 7
u:
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aG
	bt = *(*float64)(unsafe.Add(a, uint32(l6)))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	Fn9120(m, b+544, 4)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = t + base.I32_trunc_sat_f64_u(bu)
	aH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aH)
	at = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(o)
	D = base.I32_wrap_i64(G)
	if D != 0 {
		goto v
	}
	p = 7
w:
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682179007418990592
	bv = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bv
	if D != 0 {
		goto x
	}
	f = float64(0)
y:
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = f
	au = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(au)
	E = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[46])))
	if E != 0 {
		goto z
	}
	av = Fn10115(m, 190104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(av)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	aI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	Fn9394(m, b+496, b+264, 2176800, b+248)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
A:
	e = t + l1
	bw = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bw
	aL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aM
	I = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	Fn10157(m, b+496, b+232, 108304, 2810616)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bx
	J = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = J
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	by = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = by
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	Fn10157(m, b+496, b+216, 127936, 2810688)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	j = *(*float64)(unsafe.Add(a, uint32(b)+496))
	K = *(*int64)(unsafe.Add(a, uint32(b)+504))
	L = K + -1
	if 3 < uint64(L) {
		goto b
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto B
	}
	N = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(N) {
		goto C
	}
	O = N
D:
	u = O
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+576))
	h = *(*int64)(unsafe.Add(a, uint32(b)+584))
	P = h + -1
	if 3 < uint64(P) {
		goto c
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto E
	}
	Q = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Q) {
		goto F
	}
	R = Q
G:
	v = R
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	S = o + -1
	if 3 < uint64(S) {
		goto d
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto H
	}
	T = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(T) {
		goto I
	}
	U = T
J:
	w = U
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	Fn9895(m, b+496, b+200, b+184, b+168, 5, b+424)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aZ
	bz = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bz
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	Fn10157(m, b+496, b+152, 170264, 2810760)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	k = *(*float64)(unsafe.Add(a, uint32(b)+496))
	V = *(*int64)(unsafe.Add(a, uint32(b)+504))
	W = V + -1
	if 3 < uint64(W) {
		goto e
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto K
	}
	X = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(X) {
		goto L
	}
	Y = X
M:
	x = Y
o:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	Z = h + -1
	if 3 < uint64(Z) {
		goto f
	}
	switch base.I32_wrap_i64(Z) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto N
	}
	aa = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aa) {
		goto O
	}
	ab = aa
P:
	y = ab
p:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674184424
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ad = ac + -1
	if 3 < uint64(ad) {
		goto g
	}
	switch base.I32_wrap_i64(ad) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto Q
	}
	ae = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ae) {
		goto R
	}
	af = ae
S:
	z = af
q:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	Fn9895(m, b+496, b+136, b+120, b+104, 5, b+352)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bb
	bA = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bA
	bc = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	Fn10157(m, b+496, b+88, 127912, 2810832)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	n = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+504))
	ah = ag + -1
	if 3 < uint64(ah) {
		goto h
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto T
	}
	ai = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ai) {
		goto U
	}
	aj = ai
V:
	A = aj
r:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	ak = h + -1
	if 3 < uint64(ak) {
		goto i
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto W
	}
	al = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(al) {
		goto X
	}
	am = al
Y:
	B = am
s:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	an = p + -1
	if 3 < uint64(an) {
		goto j
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto Z
	}
	ao = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ao) {
		goto aa
	}
	ap = ao
ab:
	C = ap
t:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	bh = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	Fn9895(m, b+496, b+72, b+56, b+40, 5, b+280)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aE == 0 {
		goto ac
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ad:
	m.G0 = b + 2640
	return
a:
	return
v:
	p = G
	goto w
x:
	f = bt
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(E)
	goto A
b:
	u = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
B:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
ae:
	aQ = Fn9997(m, j)
	a = m.M
	u = aQ
	goto l
C:
	O = 9221120237041090560
	goto D
c:
	v = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
E:
	if base.F64_ge(c, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
af:
	aR = Fn9997(m, c)
	a = m.M
	v = aR
	goto m
F:
	R = 9221120237041090560
	goto G
d:
	w = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
H:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
ag:
	aS = Fn9997(m, i)
	a = m.M
	w = aS
	goto n
I:
	U = 9221120237041090560
	goto J
e:
	x = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
K:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ah:
	a2 = Fn9997(m, k)
	a = m.M
	x = a2
	goto o
L:
	Y = 9221120237041090560
	goto M
f:
	y = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
N:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ai:
	a3 = Fn9997(m, c)
	a = m.M
	y = a3
	goto p
O:
	ab = 9221120237041090560
	goto P
g:
	z = ac<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
Q:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
aj:
	a4 = Fn9997(m, l)
	a = m.M
	z = a4
	goto q
R:
	af = 9221120237041090560
	goto S
h:
	A = ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto r
T:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
ak:
	be = Fn9997(m, n)
	a = m.M
	A = be
	goto r
U:
	aj = 9221120237041090560
	goto V
i:
	B = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
W:
	if base.F64_ge(c, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
al:
	bf = Fn9997(m, c)
	a = m.M
	B = bf
	goto s
X:
	am = 9221120237041090560
	goto Y
j:
	C = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto t
Z:
	if base.F64_ge(f, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
am:
	bg = Fn9997(m, f)
	a = m.M
	C = bg
	goto t
aa:
	ap = 9221120237041090560
	goto ab
ac:
	br = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	goto ad
}
func Fn7144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ab, b, ac, ad, ae, c, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH int32
	var e, k, aI, f, aJ, aK, aL, aM, l, aN, aO, aP, aQ, aR, n, aS int64
	var o, p, g, aT, aU, q, aV, aW, aX, aY, aZ, a0, a1, a2, r, a3 int64
	var s, t, h, a4, a5, u, a6, a7, v, w, a8, a9, x, y, ba, bb int64
	var z, bc, i, bd, be, bf, bg, A, bh, bi, B, C, bj, bk, D, bl int64
	var E, F, j, bm, bn, G, bo, bp, bq, br, H, bs, bt, bu, bv, I int64
	var J, K, L, N, O, P, d, Q, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, R, S, bF, bG, T, U, bH, V, W, bI, X, Y, bJ, Z, aa float64
	var bK float64
	ab = m.G0
	b = ab - 3152
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ac-(b+1088)) < 131073 {
		goto f
	}
	Fn8678(m, b+1088)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	c = ae + l1
	bE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bE
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aI
	Fn10157(m, b+1056, b+672, 102664, 2922216)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aM
	Fn9870(m, b+1008, b+656, b+640, b+624)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(l+-1) {
		goto m
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto g
	}
c:
	bG = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bG
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aS
	Fn10157(m, b+3136, b+576, 101728, 2922360)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = p
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aU
	Fn9870(m, b+976, b+560, b+544, b+528)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(q+-1) {
		goto n
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+976))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto h
	}
i:
	bH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bH
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	Fn10157(m, b+3136, b+464, 98952, 2922432)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = t
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a5
	Fn9870(m, b+944, b+448, b+432, b+416)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(u+-1) {
		goto o
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+944))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto j
	}
k:
	bI = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bI
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bc
	Fn10157(m, b+1024, b+320, 103912, 2922648)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bg
	Fn9870(m, b+880, b+304, b+288, b+272)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(A+-1) {
		goto p
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+880))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto l
	}
b:
	bJ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bJ
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bl
	Fn10157(m, b+3136, b+208, 101728, 2922792)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = F
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bn
	Fn9870(m, b+832, b+192, b+176, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(G+-1) {
		goto q
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
		goto d
	}
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH == 0 {
		goto s
	}
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bB
	Fn10004(m, l0, b+128, b+112)
	a = m.M
e:
	m.G0 = b + 3152
	return
a:
	return
g:
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aQ
	Fn10157(m, b+3136, b+592, 133880, 2922288)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aR
	*(*float64)(unsafe.Add(a, uint32(l4))) = bF
	goto c
m:
	if l == 0 {
		goto c
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aO
	ah = Fn10003(m, b+608)
	a = m.M
	if ah == 0 {
		goto c
	}
	goto g
h:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am == 0 {
		goto t
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a0
	Fn10004(m, l0, b+496, b+480)
	a = m.M
	goto e
n:
	if q == 0 {
		goto i
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aW
	al = Fn10003(m, b+512)
	a = m.M
	if al == 0 {
		goto i
	}
	goto h
t:
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	goto e
u:
	Fn10017(m, 42, 96824)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aq = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aq == 0 {
		goto v
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = v
	w = 4681537442384183296
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = w
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a8
	Fn9166(m, b+3136, b+384, 97528, b+368, 2922504, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = y
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ba
	Fn9166(m, b+3136, b+352, 146256, b+336, 2922576, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
o:
	if u == 0 {
		goto k
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a7
	ap = Fn10003(m, b+400)
	a = m.M
	if ap == 0 {
		goto k
	}
	goto j
v:
	Fn10017(m, 42, 96824)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ax = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ax == 0 {
		goto u
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = B
	C = 4681508855081861120
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = C
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	Fn9166(m, b+3136, b+240, 97528, b+224, 2922720, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
p:
	if A == 0 {
		goto b
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bi
	aw = Fn10003(m, b+256)
	a = m.M
	if aw == 0 {
		goto b
	}
	goto l
d:
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	Fn10157(m, b+3136, b+96, 97528, 2922864)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	H = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = bK
	if H&4294967167 != 67 {
		goto w
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bt
x:
	I = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = 4686488268366151680
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 4686488818121965568
	Fn10143(m, b+3136, 3, b+752)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = N
	O = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = O
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = P
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	Fn9118(m, b+736, b+64, b+48, b+32, b+16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	Fn10015(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if G == 0 {
		goto d
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
	aB = Fn10003(m, b+144)
	a = m.M
	if aB != 0 {
		goto r
	}
	goto d
w:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	Fn9072(m, b+800, b+80)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto x
s:
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
	goto e
}
func Fn7568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var Y, b, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, w, al int32
	var j, x, o, c, y, z, am, an, A, ao, p, ap, aq, ar, B, as int32
	var at, C, k, au, D, av, l, aw, E, ax, ay, az, n, aA, aB, aC int32
	var e, aD, aE, aF, aG, q, F, G, aH, aI, aJ, aK, H, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, I, J, aT, aU, aV, aW, aX, aY, r, aZ, K int64
	var a0, a1, a2, s, L, N, O, a3, a4, a5, a6, a7, d, g, a8, a9 int64
	var ba, bb, h, P, Q, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, R, S, bt, T, bu, bv, bw, bx, by, f int64
	var bz, bA, bB, bC, bD, bE, t, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, u int64
	var bP, bQ, U, V, bR, bS, i, bT, W, X, bU, bV, bW, v float64
	_ = aA
	Y = m.G0
	b = Y - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(Z-(b+784)) < 131073 {
		goto k
	}
	Fn8678(m, b+784)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
k:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	aD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aG
	Fn9900(m, b+768, b+528, b+512)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if q == 0 {
		goto n
	}
	if q != 7 {
		goto l
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.I32_trunc_sat_f64_u(bP) != 0 {
		goto l
	}
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac == 0 {
		goto o
	}
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = F
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2832
	return
a:
	return
l:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aK
	Fn10157(m, b+752, b+496, 536488, 4992720)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if H == 0 {
		goto m
	}
	if H != 7 {
		goto p
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.I32_trunc_sat_f64_u(bQ) == 0 {
		goto m
	}
p:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aM
	Fn10157(m, b+736, b+480, 536488, 4992792)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af == 0 {
		goto q
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	Fn10004(m, l0, b+464, b+448)
	a = m.M
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
m:
	if base.I32_wrap_i64(q) == 0 {
		goto r
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = J
	aT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	Fn9166(m, b+720, b+432, 536488, b+416, 4992864, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	Fn10157(m, b+720, b+400, 664664, 4992936)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = r
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aZ
	U = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if r != 1 {
		goto s
	}
	if base.F64_ne(U, float64(0)) != 0 {
		goto c
	}
t:
	V = float64(1)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = V
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a2
	Fn10157(m, b+688, b+384, 319032, 4993008)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = s
	L = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = L
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = L
	O = s & 4294967295
	if O == 72 {
		goto v
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a4
	Fn9115(m, b+704, b+368)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a6
	Fn10116(m, b+352)
	a = m.M
v:
	w = 0
	al = *(*int32)(unsafe.Add(a, _consts[15]))
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*float64)(unsafe.Add(a, uint32(b)+736))
	x = base.I32_trunc_sat_f64_u(bR)
	o = j + x
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	bS = *(*float64)(unsafe.Add(a, uint32(b)+720))
	c = w
	d = a7
	i = bS
	y = w
w:
	if O != 72 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z <= c {
		goto d
	}
	if uint32(z) <= uint32(c) {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(am) <= uint32(c) {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+an+c<<3)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
f:
	S = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = S
	bt = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bt
	if base.I32_wrap_i64(S) != 0 {
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(x)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	bu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bu
	Fn9424(m, b+672, b+192, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
z:
	n = c + 1
g:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bw
	if y&1 != 0 {
		goto A
	}
	aA = Fn10113(m, al+8273, l2)
	a = m.M
A:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = by
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	bz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	Fn7568(m, b+608, b+176, l2, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	bF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bF
	if d&4294967167 != 67 {
		goto B
	}
	if t&4294967167 != 67 {
		goto h
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	Fn10122(m, b+608, b+48, b+32)
	a = m.M
C:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+608))
	u = bO
	v = bW
D:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = v
	c = n
	d = u
	i = v
	y = 1
	goto w
q:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	goto b
r:
	Fn10017(m, 42, 96824)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = float64(10)
	goto u
s:
	if base.I32_wrap_i64(r) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(U) == 0 {
		goto t
	}
	goto c
e:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = R
	goto f
d:
	be = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if be != 0 {
		goto E
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.I32_trunc_sat_f64_u(bU) == 0 {
		goto F
	}
E:
	Fn10117(m)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	Fn9116(m, b+608, b+304)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
F:
	if d&-129 != 67 {
		goto G
	}
	C = base.I32_trunc_sat_f64_u(i)
	k = -32
H:
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	if au != C {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48]))) = 0
I:
	D = k + 4
	if D != 0 {
		k = D
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	bh = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bj
	Fn9166(m, b+736, b+256, 536488, b+240, 4993080, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	l = -32
J:
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[47])))
	if aw != C {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48]))) = 0
K:
	E = l + 4
	if E != 0 {
		l = E
		goto J
	}
L:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = i
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay == 0 {
		goto M
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bq
	Fn10004(m, l0, b+224, b+208)
	a = m.M
	goto b
x:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	Fn9207(m, b+608, b+336)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bb
	bT = *(*float64)(unsafe.Add(a, uint32(b)+704))
	p = j + base.I32_trunc_sat_f64_u(bT)
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ap) < 3 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(aq) <= 2 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+ar)+16))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
j:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(Q+-1) {
		goto O
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+576))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		n = c
		goto g
	}
	goto d
y:
	if g&4398046511104 != 0 {
		A = b + 608
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
i:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = P
	goto j
N:
	if h&4398046511104 != 0 {
		B = b + 576
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto j
O:
	if Q == 0 {
		n = c
		goto g
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bd
	as = Fn10003(m, b+320)
	a = m.M
	if as == 0 {
		n = c
		goto g
	}
	goto d
G:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	bk = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	bm = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bm
	Fn9166(m, b+736, b+288, 536488, b+272, 4993080, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto L
M:
	br = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	goto b
h:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	Fn9559(m, b+608, b+80, b+64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto C
B:
	if d != 1 {
		goto h
	}
	if t != 1 {
		goto h
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+672))
	u = 1
	v = base.F64_add(i, bV)
	goto D
}
func Fn7618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aq, b, ar, as, t, d, at, D, au, E, av, aw, e, ax, ay, az int32
	var aA, aB, aC, aD, aE int32
	var g, F, o, aF, aG, G, aH, p, H, aI, aJ, aK, aL, aM, I, aN int64
	var J, aO, aP, q, K, L, N, O, aQ, u, h, P, Q, R, aR, v int64
	var S, T, U, aS, w, aT, aU, aV, aW, aX, aY, aZ, a0, a1, r, V int64
	var W, X, Y, a2, x, Z, aa, ab, a3, y, ac, ad, ae, af, a4, z int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, s, ag, ah, ai, aj, be, A int64
	var ak, al, am, bf, B, an, ao, ap, bg, C, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs int64
	var bt, i, bu, bv, f, bw, bx, by, j, c, bz, k, l, bA, n float64
	aq = m.G0
	b = aq - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ar-(b+592)) < 131073 {
		goto k
	}
	Fn8678(m, b+592)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(F) != 0 {
		o = F
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	o = 7
u:
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aG
	bt = *(*float64)(unsafe.Add(a, uint32(l6)))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	Fn9120(m, b+544, 4)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = t + base.I32_trunc_sat_f64_u(bu)
	aH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aH)
	at = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(o)
	D = base.I32_wrap_i64(G)
	if D != 0 {
		goto v
	}
	p = 7
w:
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682213092279451648
	bv = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bv
	if D != 0 {
		goto x
	}
	f = float64(0)
y:
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = f
	au = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(au)
	E = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[49])))
	if E != 0 {
		goto z
	}
	av = Fn10115(m, 191032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(av)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	aI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	Fn9394(m, b+496, b+264, 2177520, b+248)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
A:
	e = t + l1
	bw = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bw
	aL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aM
	I = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	Fn10157(m, b+496, b+232, 108800, 2814504)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bx
	J = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = J
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	by = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = by
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	Fn10157(m, b+496, b+216, 127936, 2814576)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	j = *(*float64)(unsafe.Add(a, uint32(b)+496))
	K = *(*int64)(unsafe.Add(a, uint32(b)+504))
	L = K + -1
	if 3 < uint64(L) {
		goto b
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto B
	}
	N = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(N) {
		goto C
	}
	O = N
D:
	u = O
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+576))
	h = *(*int64)(unsafe.Add(a, uint32(b)+584))
	P = h + -1
	if 3 < uint64(P) {
		goto c
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto E
	}
	Q = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Q) {
		goto F
	}
	R = Q
G:
	v = R
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	S = o + -1
	if 3 < uint64(S) {
		goto d
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto H
	}
	T = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(T) {
		goto I
	}
	U = T
J:
	w = U
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	Fn9895(m, b+496, b+200, b+184, b+168, 5, b+424)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aZ
	bz = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bz
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	Fn10157(m, b+496, b+152, 170264, 2814648)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	k = *(*float64)(unsafe.Add(a, uint32(b)+496))
	V = *(*int64)(unsafe.Add(a, uint32(b)+504))
	W = V + -1
	if 3 < uint64(W) {
		goto e
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto K
	}
	X = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(X) {
		goto L
	}
	Y = X
M:
	x = Y
o:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	Z = h + -1
	if 3 < uint64(Z) {
		goto f
	}
	switch base.I32_wrap_i64(Z) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto N
	}
	aa = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aa) {
		goto O
	}
	ab = aa
P:
	y = ab
p:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674184424
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ad = ac + -1
	if 3 < uint64(ad) {
		goto g
	}
	switch base.I32_wrap_i64(ad) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto Q
	}
	ae = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ae) {
		goto R
	}
	af = ae
S:
	z = af
q:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	Fn9895(m, b+496, b+136, b+120, b+104, 5, b+352)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bb
	bA = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bA
	bc = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	Fn10157(m, b+496, b+88, 127912, 2814720)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	n = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+504))
	ah = ag + -1
	if 3 < uint64(ah) {
		goto h
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto T
	}
	ai = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ai) {
		goto U
	}
	aj = ai
V:
	A = aj
r:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	ak = h + -1
	if 3 < uint64(ak) {
		goto i
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto W
	}
	al = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(al) {
		goto X
	}
	am = al
Y:
	B = am
s:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	an = p + -1
	if 3 < uint64(an) {
		goto j
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto Z
	}
	ao = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ao) {
		goto aa
	}
	ap = ao
ab:
	C = ap
t:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	bh = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	Fn9895(m, b+496, b+72, b+56, b+40, 5, b+280)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aE == 0 {
		goto ac
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ad:
	m.G0 = b + 2640
	return
a:
	return
v:
	p = G
	goto w
x:
	f = bt
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(E)
	goto A
b:
	u = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
B:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
ae:
	aQ = Fn9997(m, j)
	a = m.M
	u = aQ
	goto l
C:
	O = 9221120237041090560
	goto D
c:
	v = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
E:
	if base.F64_ge(c, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
af:
	aR = Fn9997(m, c)
	a = m.M
	v = aR
	goto m
F:
	R = 9221120237041090560
	goto G
d:
	w = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
H:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
ag:
	aS = Fn9997(m, i)
	a = m.M
	w = aS
	goto n
I:
	U = 9221120237041090560
	goto J
e:
	x = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
K:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ah:
	a2 = Fn9997(m, k)
	a = m.M
	x = a2
	goto o
L:
	Y = 9221120237041090560
	goto M
f:
	y = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
N:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ai:
	a3 = Fn9997(m, c)
	a = m.M
	y = a3
	goto p
O:
	ab = 9221120237041090560
	goto P
g:
	z = ac<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
Q:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
aj:
	a4 = Fn9997(m, l)
	a = m.M
	z = a4
	goto q
R:
	af = 9221120237041090560
	goto S
h:
	A = ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto r
T:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
ak:
	be = Fn9997(m, n)
	a = m.M
	A = be
	goto r
U:
	aj = 9221120237041090560
	goto V
i:
	B = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
W:
	if base.F64_ge(c, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
al:
	bf = Fn9997(m, c)
	a = m.M
	B = bf
	goto s
X:
	am = 9221120237041090560
	goto Y
j:
	C = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto t
Z:
	if base.F64_ge(f, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
am:
	bg = Fn9997(m, f)
	a = m.M
	C = bg
	goto t
aa:
	ap = 9221120237041090560
	goto ab
ac:
	br = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	goto ad
}
func Fn7768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aq, b, ar, as, E, r, d, at, F, au, av, e, aw, ax, ay, az int32
	var aA, aB, aC, aD int32
	var f, G, H, s, aE, aF, t, u, aG, I, aH, aI, aJ, aK, aL, J int64
	var aM, K, aN, aO, o, L, N, O, P, aP, v, g, Q, R, S, aQ int64
	var w, T, U, V, aR, x, aS, aT, aU, aV, aW, aX, aY, aZ, a0, p int64
	var W, X, Y, Z, a1, y, aa, ab, ac, a2, z, ad, ae, af, a3, A int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, q, ag, ah, ai, aj, bd, B int64
	var ak, al, am, be, C, an, ao, ap, bf, D, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, br int64
	var h, i, bs, bt, bu, bv, bw, j, c, bx, k, l, by, n float64
	aq = m.G0
	b = aq - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ar-(b+592)) < 131073 {
		goto k
	}
	Fn8678(m, b+592)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(G) != 0 {
		s = G
		goto u
	}
	H = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	s = H
u:
	aE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aF
	h = *(*float64)(unsafe.Add(a, uint32(l6)))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	E = 4
	Fn9120(m, b+544, E)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = r + base.I32_trunc_sat_f64_u(bs)
	aG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aG)
	at = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681626502826033152
	bt = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bt
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = h
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50])))
	if F != 0 {
		goto v
	}
	au = Fn10115(m, 195328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(au)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	aH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	Fn9394(m, b+496, b+264, 2181264, b+248)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
w:
	e = r + l1
	bu = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bu
	aK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aL
	J = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	Fn10157(m, b+496, b+232, 100264, 2830128)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bv
	K = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aN
	bw = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bw
	aO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	Fn10157(m, b+496, b+216, 111736, 2830200)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	j = *(*float64)(unsafe.Add(a, uint32(b)+496))
	L = *(*int64)(unsafe.Add(a, uint32(b)+504))
	N = L + -1
	if 3 < uint64(N) {
		goto b
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto x
	}
	O = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(O) {
		goto y
	}
	P = O
z:
	v = P
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	c = *(*float64)(unsafe.Add(a, uint32(b)+576))
	g = *(*int64)(unsafe.Add(a, uint32(b)+584))
	Q = g + -1
	if 3 < uint64(Q) {
		goto c
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto A
	}
	R = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(R) {
		goto B
	}
	S = R
C:
	w = S
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	T = u + -1
	if 3 < uint64(T) {
		goto d
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto D
	}
	U = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(U) {
		goto E
	}
	V = U
F:
	x = V
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	aS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	Fn9895(m, b+496, b+200, b+184, b+168, 5, b+424)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	bx = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bx
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	Fn10157(m, b+496, b+152, 127936, 2830272)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	k = *(*float64)(unsafe.Add(a, uint32(b)+496))
	W = *(*int64)(unsafe.Add(a, uint32(b)+504))
	X = W + -1
	if 3 < uint64(X) {
		goto e
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto G
	}
	Y = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(Y) {
		goto H
	}
	Z = Y
I:
	y = Z
o:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = y
	aa = g + -1
	if 3 < uint64(aa) {
		goto f
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto J
	}
	ab = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ab) {
		goto K
	}
	ac = ab
L:
	z = ac
p:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	ad = s + -1
	if 3 < uint64(ad) {
		goto g
	}
	switch base.I32_wrap_i64(ad) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto M
	}
	ae = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ae) {
		goto N
	}
	af = ae
O:
	A = af
q:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	Fn9895(m, b+496, b+136, b+120, b+104, 5, b+352)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ba
	by = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = by
	bb = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	Fn10157(m, b+496, b+88, 131176, 2830344)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	n = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+504))
	ah = ag + -1
	if 3 < uint64(ah) {
		goto h
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto P
	}
	ai = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ai) {
		goto Q
	}
	aj = ai
R:
	B = aj
r:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	ak = g + -1
	if 3 < uint64(ak) {
		goto i
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto S
	}
	al = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(al) {
		goto T
	}
	am = al
U:
	C = am
s:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674223512
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	an = t + -1
	if 3 < uint64(an) {
		goto j
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto V
	}
	ao = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ao) {
		goto W
	}
	ap = ao
X:
	D = ap
t:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = D
	bg = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	Fn9895(m, b+496, b+72, b+56, b+40, 5, b+280)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == 0 {
		goto Y
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	Fn10004(m, l0, b+24, b+8)
	a = m.M
Z:
	m.G0 = b + 2640
	return
a:
	return
v:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(F)
	goto w
b:
	v = L<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
x:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
aa:
	aP = Fn9997(m, j)
	a = m.M
	v = aP
	goto l
y:
	P = 9221120237041090560
	goto z
c:
	w = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
A:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
ab:
	aQ = Fn9997(m, c)
	a = m.M
	w = aQ
	goto m
B:
	S = 9221120237041090560
	goto C
d:
	x = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
D:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
ac:
	aR = Fn9997(m, i)
	a = m.M
	x = aR
	goto n
E:
	V = 9221120237041090560
	goto F
e:
	y = W<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
G:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ad:
	a1 = Fn9997(m, k)
	a = m.M
	y = a1
	goto o
H:
	Z = 9221120237041090560
	goto I
f:
	z = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
J:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ae:
	a2 = Fn9997(m, c)
	a = m.M
	z = a2
	goto p
K:
	ac = 9221120237041090560
	goto L
g:
	A = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
M:
	if base.F64_ge(l, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
af:
	a3 = Fn9997(m, l)
	a = m.M
	A = a3
	goto q
N:
	af = 9221120237041090560
	goto O
h:
	B = ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto r
P:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
ag:
	bd = Fn9997(m, n)
	a = m.M
	B = bd
	goto r
Q:
	aj = 9221120237041090560
	goto R
i:
	C = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
S:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ah:
	be = Fn9997(m, c)
	a = m.M
	C = be
	goto s
T:
	am = 9221120237041090560
	goto U
j:
	D = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto t
V:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto j
	}
ai:
	bf = Fn9997(m, h)
	a = m.M
	D = bf
	goto t
W:
	ap = 9221120237041090560
	goto X
Y:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	goto Z
}
func Fn8168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var at, b, au, av, q, C, c, D, h, f, aw, E, ax, i, r, ay int32
	var F, G, H, az, aA, aB, aC, j, s, aD, I, J, K, aE, aF, aG int32
	var aH, aI, L, k, aJ, l, t, aK, N, O, P, aL, aM, aN, aO, n int32
	var u, aP, Q, R, S, aQ, aR, aS, aT, aU, aV, o, p, T, U, aW int32
	var d, aX, aY, aZ, a0, V, W, X, Y, a1, a2, Z, a3, a4, a5, a6 int64
	var a7, a8, a9, v, w, aa, ab, ba, bb, ac, ad, bc, bd, ae, be, bf int64
	var af, bg, bh, bi, bj, bk, bl, bm, bn, x, y, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, z, A, ag, ah, ai, aj, bz, bA, bB, bC int64
	var bD, bE, ak, al, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var am, bR, bS, bT, bU, bV int64
	var bW, e, bX, an, ao, B, bY, ap, aq, ar, as, bZ, b0, g, b1, b2 float64
	at = m.G0
	b = at - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(au-(b+768)) < 131073 {
		goto f
	}
	Fn8678(m, b+768)
	a = m.M
	av = m.ExcPending
	if av != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	q = 0
	C = Fn10106(m, q, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(C)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	D = C + c
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	bW = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX == 7 {
		goto n
	}
	h = q
o:
	f = c + h
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	e = float64(1)
b:
	E = 0
	if h == E {
		i = E
		goto p
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	i = ax
p:
	if i == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+3307776+i<<2&28)))
	if int32(uint32(r)>>16) != i {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = c + ay
	G = r & 65535
	H = G << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aY
	bX = *(*float64)(unsafe.Add(a, uint32(F+H+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bX
q:
	V = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = W
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = X
	Y = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = V
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	Fn9870(m, b+656, b+496, b+480, b+464)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(Z+-1) {
		goto r
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) != 1 {
		goto c
	}
h:
	m.G0 = b + 2816
	return
a:
	return
n:
	h = base.I32_trunc_sat_f64_u(bW)
	goto o
g:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a0
	Fn9162(m, b+672, b+512, 264544, 3307776)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto q
c:
	B = float64(0)
	if base.F64_gt(e, B)|base.F64_lt(e, B) != 0 {
		g = B
		goto d
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a6
	if h != 0 {
		goto s
	}
	j = 0
t:
	if j == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+3307848+j<<2&28)))
	if int32(uint32(s)>>16) != j {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	I = c + aD
	J = s & 65535
	K = J << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a7
	bY = *(*float64)(unsafe.Add(a, uint32(I+K+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bY
u:
	v = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = v
	aa = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = w
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aa
	Fn9870(m, b+672, b+416, b+400, b+384)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ac
	ad = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ad
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	Fn9906(m, b+608, b+368, b+352)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(ae+-1) {
		goto v
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto j
	}
	g = e
d:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bv
	if h != 0 {
		goto w
	}
	n = 0
x:
	if n == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+3307992+n<<2&28)))
	if int32(uint32(u)>>16) != n {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = c + aP
	R = u & 65535
	S = R << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bw
	b1 = *(*float64)(unsafe.Add(a, uint32(Q+S+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = b1
y:
	z = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = z
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ag
	ah = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ah
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ai
	aj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	bB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bE
	Fn9924(m, b+688, b+208, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if aS != 7 {
		goto z
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(b2) == 0 {
		e = g
		goto b
	}
z:
	aT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aT == 0 {
		goto A
	}
	ak = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = al
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	Fn9303(m, b+704, b+112, b+96, -378767545)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bM = *(*int64)(unsafe.Add(a, uint32(l0)))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bL
	Fn9870(m, b+736, b+80, b+64, b+48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	e = g
	goto b
r:
	if Z == 0 {
		goto c
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	aB = Fn10003(m, b+448)
	a = m.M
	if aB != 0 {
		goto h
	}
	goto c
s:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	j = aC
	goto t
i:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
	Fn9162(m, b+672, b+432, 268080, 3307848)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto u
j:
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(af+-1) {
		goto B
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l3)))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto l
	}
e:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bt
	Fn9907(m, b+672, b+240)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto h
v:
	if base.B2i32(ae == 0) != 0 {
		g = e
		goto d
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bf
	aH = Fn10003(m, b+336)
	a = m.M
	if aH == 0 {
		g = e
		goto d
	}
	goto j
l:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bj
	L = 0
	bZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bk == 7 {
		goto C
	}
	k = L
D:
	if k == 0 {
		l = L
		goto E
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aJ
E:
	if l == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[51])))
	if int32(uint32(t)>>16) != l {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	N = c + aK
	O = t & 65535
	P = O << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bl
	b0 = *(*float64)(unsafe.Add(a, uint32(N+P+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = b0
F:
	x = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = br
	Fn9870(m, b+672, b+288, b+272, b+256)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto e
B:
	if af == 0 {
		goto e
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bh
	aI = Fn10003(m, b+320)
	a = m.M
	if aI == 0 {
		goto e
	}
	goto l
C:
	k = base.I32_trunc_sat_f64_u(bZ)
	goto D
m:
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bn
	Fn9162(m, b+672, b+304, 290928, 3307920)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto F
w:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	n = aO
	goto x
k:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = by
	Fn9162(m, b+672, b+224, 290960, 3307992)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto y
A:
	o = Fn10049(m, aw, 72)
	a = m.M
	p = c + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	T = 16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + T
	U = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	bP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bQ
	Fn10109(m, o, U, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(o)
	bR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l0)))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bR
	Fn9301(m, b+672, b+T, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bV
	e = g
	goto b
}
func Fn8911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var am, an, b, d, c, ao, ap, aq, q, r, ar, as, at, au, s, av int32
	var aw, ax, ay, t, u, v, az, w, aA, aB, aC, x, aD, aE, y, aF int32
	var aG, aH, l, n, z, A, B, aI, aJ, aK, aL, aM, C, aN, aO, aP int32
	var aQ, aR int32
	var e, D, f, E, o, F, aS, aT, aU, aV, G, g, H, I, aW, aX int64
	var aY, aZ, a0, J, h, K, p, L, N, O, P, Q, i, R, a1, a2 int64
	var S, a3, a4, T, U, a5, a6, V, a7, a8, a9, k, W, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, X, Y, bj, bk, bl, bm, Z, j, aa, ab int64
	var ac, ad, ae, bn, bo, af, ag, bp, bq, br, bs, ah, ai, aj, ak, bt int64
	var bu, bv, bw, bx, by int64
	var bz, bA, al float64
	am = 0
	e = 0
	an = m.G0
	b = an - 656
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = d + base.I32_trunc_sat_f64_u(bz)
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao == am {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap != 0 {
		goto l
	}
k:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = D
b:
	o = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	F = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	r = base.I32_wrap_i64(o)
	if r != 38 {
		goto m
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	Fn8906(m, l0, b+16, b, l3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	m.G0 = b + 656
	return
l:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int64)(unsafe.Add(a, uint32(d+aq)))
	if f == 0 {
		E = 0
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = E
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = E
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
		goto b
	}
	if f&4398046511104 != 0 {
		q = b + 640
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
n:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	Fn9116(m, b+640, b+64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn10017(m, 42, 54984)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(as) < 2 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(at) {
		goto p
	}
o:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = G
c:
	I = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = I
	aW = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aW
	if r != 39 {
		goto i
	}
	if I&4294967295 == 6 {
		goto i
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	Fn8821(m, l0, b+48, b+32, l3)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto g
	}
a:
	return
p:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+au)+8))
	if g == 0 {
		H = 0
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = H
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
		goto c
	}
	if g&4398046511104 != 0 {
		s = b + 640
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
i:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aw) < 4 {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 3 < uint32(ax) {
		goto r
	}
q:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = J
d:
	p = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = p
	L = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = N
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = N
	bA = *(*float64)(unsafe.Add(a, uint32(b)+608))
	u = Fn10151(m, b+416, b+400)
	a = m.M
	if u != 2 {
		w = u
		goto s
	}
	P = p & 4294967295
	if P == 2 {
		goto j
	}
	if P&4294967167 != 67 {
		goto j
	}
	v = base.I32_trunc_sat_f64_u(bA)
	if v == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+v)))
	w = base.B2i32(az == 0)
s:
	if w != 0 {
		goto h
	}
j:
	if l3 != 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aA) < 2 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(aB) {
		goto v
	}
u:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Q
e:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a2
w:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a9
	k = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	al = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if k == 1 {
		y = 1
		goto x
	}
	W = k & 4294967295
	y = base.B2i32(W != 7)&base.B2i32(W != 0) | base.B2i32(base.I32_trunc_sat_f64_u(al) != 0)
x:
	if l3 == 0 {
		goto y
	}
	if y == 0 {
		goto h
	}
y:
	if base.I32_wrap_i64(k) != 6 {
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	ba = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = be
	Fn9870(m, b+592, b+320, b+304, b+288)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto g
r:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+ay)+24))
	if h == 0 {
		K = 0
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = K
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = K
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		t = b + 640
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
h:
	if l3 == 1 {
		goto n
	}
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	l = Fn10049(m, aH, 7)
	a = m.M
	n = d + l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 281474976841728
	z = l + 16
	A = 2147483647
	if uint32(z) < uint32(A) {
		goto A
	}
	B = A
B:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(l)
	if l3 != 0 {
		goto C
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	Fn9207(m, b+592, b+176)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	Y = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	bj = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bm
	Fn9183(m, b+640, b+160, b+144, b+128, 344506837)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aK) < 3 {
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(aL) {
		goto E
	}
D:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Z
f:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ac
	ad = 4662782522793394176
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ae
	bn = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	Fn9183(m, b+640, b+112, b+96, b+80, 931225541)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
F:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	goto g
t:
	if l3 != 1 {
		goto G
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = S
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a4
	T = 4677777662373003264
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	Fn9303(m, b+560, b+352, b+336, 1918318289)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
H:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a8
	goto w
v:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+aC)+8))
	if i == 0 {
		R = 0
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = R
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = R
		goto e
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = i
		goto e
	}
	if i&4398046511104 != 0 {
		x = b + 640
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
G:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = U
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a6
	V = 4663002425118949376
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = U
	Fn9303(m, b+560, b+384, b+368, 1607383141)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto H
z:
	Fn10017(m, 42, 54912)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	B = z
	goto B
C:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = af
	ag = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ag
	bp = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bs
	Fn9183(m, b+640, b+272, b+256, b+240, 344506837)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ah = 4662782522793394176
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ai
	aj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aj
	ak = 2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	bt = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bu
	Fn9183(m, b+640, b+224, b+208, b+192, 931225541)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto F
E:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+aM)+16))
	if j == 0 {
		aa = 0
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = aa
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = aa
		goto f
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = j
		goto f
	}
	if j&4398046511104 != 0 {
		C = b + 640
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
}
