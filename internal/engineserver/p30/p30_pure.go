package p30

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p29"
	"math"
	"unsafe"
)

func Fn17(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn40(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ap, b, aq, ar, q, w, x, y, z, r, i, as, at, au, g, j int32
	var A, av, B, aw, s, C, D, ax, ay, E, az, aA, F, G, aB, t int32
	var e, aC, aD, aE, H, I, J, u, k, aF, aG, aH, h, l, K, aI int32
	var L, aJ, v, N, O, aK, aL, P, aM, aN, aO, aP int32
	var f, Q, aQ, aR, aS, R, S, T, U, V, n, W, X, aT, aU, aV int64
	var aW, aX, aY, aZ, Y, a0, a1, a2, a3, a4, o, Z, a5, a6, a7, aa int64
	var ab, a8, a9, ba, bb, ac, ad, bc, bd, be, bf, bg, bh, bi, ae, af int64
	var ag, ah, ai, p, aj, ak, bj, bk, bl, bm, bn, al, am, an, bo, bp int64
	var bq, br, bs, ao int64
	var bt, c, bu, bv, bw, d, bx float64
	ap = m.G0
	b = ap - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aq-(b+512)) < 131073 {
		goto d
	}
	Fn475(m, b+512)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if Q != 72 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	w = q + l1
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(w)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aQ
	bt = *(*float64)(unsafe.Add(a, uint32(w)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bt
	x = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	y = 72
	z = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[3]))))
	r = x * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	as = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	if uint32(as) <= uint32(i) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = i + z
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(i)>>4)))) = uint8(y)
	g = i
k:
	j = q + g
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
	A = b + 288
	c = *(*float64)(unsafe.Add(a, uint32(A)))
	R = *(*int64)(unsafe.Add(a, uint32(A)+8))
	S = R + -1
	if 3 < uint64(S) {
		goto b
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto l
	}
	T = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(T) {
		goto m
	}
	U = T
n:
	n = U
e:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	E = ay + g
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	if n == 0 {
		goto o
	}
	W = n
p:
	*(*int64)(unsafe.Add(a, uint32(E+ax)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(g)
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	Fn670(m, b+448, b+272, b+256)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	t = q
q:
	e = t + l1
	bv = *(*float64)(unsafe.Add(a, uint32(e)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bv
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+704)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	Fn1301(m, b+448, b+240, b+224, b+208)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aa = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ba = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bb
	Fn230(m, b+448, l1, b+192, b+176, b+160)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ac = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ad
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	Fn230(m, b+448, l1, b+144, b+128, b+112)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if Q != 72 {
		goto r
	}
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(e)+720)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bg
	bw = *(*float64)(unsafe.Add(a, uint32(e)+712))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bw
	H = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	I = 72
	J = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[3]))))
	u = H * 12
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if uint32(aF) <= uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = k + J
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(k)>>4)))) = uint8(I)
	h = k
t:
	l = t + h
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	bh = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	K = b + 32
	d = *(*float64)(unsafe.Add(a, uint32(K)))
	ae = *(*int64)(unsafe.Add(a, uint32(K)+8))
	af = ae + -1
	if 3 < uint64(af) {
		goto c
	}
	switch base.I32_wrap_i64(af) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	ag = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ag) {
		goto v
	}
	ah = ag
w:
	p = ah
f:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	P = aL + h
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	if p == 0 {
		goto x
	}
	aj = p
y:
	*(*int64)(unsafe.Add(a, uint32(P+aK)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(h)
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	Fn670(m, b+448, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
z:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aP == 0 {
		goto A
	}
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
B:
	m.G0 = b + 2560
	return
a:
	return
i:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aZ
	Fn2112(m, b+480, b+352, 108552, 1260648)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	G = F + l1
	bu = *(*float64)(unsafe.Add(a, uint32(G)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bu
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(G)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Y
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a2
	Fn1301(m, b+448, b+336, b+320, b+304)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	t = F
	goto q
j:
	au = Fn2005(m, z, y)
	a = m.M
	g = au
	goto k
b:
	n = R<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
l:
	if base.F64_ge(c, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
C:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	D = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
D:
	n = base.I64_extend_i32_u(D) | -2212217395085312
	goto e
m:
	U = 9221120237041090560
	goto n
g:
	av = 0
	B = Fn1983(m, av, 4)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	s = B + aw
	V = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(s))) = base.F64_lt(c, float64(0))
	if uint64(V) < 4294967296 {
		goto E
	}
	C = 2
F:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	D = B
	goto D
E:
	C = 1
	goto F
o:
	W = -2243003720663040
	goto p
r:
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bn
	Fn2112(m, b+448, b+96, 108552, 1260720)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = am
	bx = *(*float64)(unsafe.Add(a, uint32(e)+712))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bx
	an = int64(*(*uint8)(unsafe.Add(a, uint32(e)+720)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	Fn1301(m, b+448, b+80, b+64, b+48)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto z
s:
	aH = Fn2005(m, J, I)
	a = m.M
	h = aH
	goto t
c:
	p = ae<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
u:
	if base.F64_ge(d, float64(0)) == 0 {
		goto G
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
G:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	O = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
H:
	p = base.I64_extend_i32_u(O) | -2212217395085312
	goto f
v:
	ah = 9221120237041090560
	goto w
h:
	aI = 0
	L = Fn1983(m, aI, 4)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	v = L + aJ
	ai = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(v))) = base.F64_lt(d, float64(0))
	if uint64(ai) < 4294967296 {
		goto I
	}
	N = 2
J:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = N
	O = L
	goto H
I:
	N = 1
	goto J
x:
	aj = -2243003720663040
	goto y
A:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto B
}
func Fn76(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aq, b, ar, as, B, c, d, at, k, s, au, C, D, E, F, av int32
	var G, aw, H, I, ax, ay, az, J, e, aA, l, t, aB, K, L, N int32
	var O, aC, P, aD, Q, R, aE, aF, aG, n, u, S, f, aH, o, v int32
	var aI, T, U, V, W, aJ, X, aK, Y, Z, aL, aM, aN, w, aO, aP int32
	var aQ, p, aa, g, aR, q, x, aS, ab, ac, ad, ae, aT, af, aU, ag int32
	var ah, aV, aW, aX, aY, aZ int32
	var y, a0, ai, a1, a2, a3, a4, a5, a6, a7, aj, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, bk, h, bl, bm, z, bn, i, bo, bp int64
	var bq, br, bs, bt, bu, bv, ak int64
	var bw, bx, by, bz, al, bA, am, j, an, ao, ap, A, bB, r float64
	aq = m.G0
	b = aq - 2240
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ar-(b+144)) < 131073 {
		goto h
	}
	Fn475(m, b+144)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
h:
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(y) == 0 {
		goto n
	}
	B = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*float64)(unsafe.Add(a, uint32(l3)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a0 == 7 {
		goto o
	}
	d = B
p:
	if d == 0 {
		k = B
		goto q
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = at
q:
	if k == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[7])))
	if int32(uint32(s)>>16) != k {
		goto i
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	au = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	C = c + au
	D = s & 65535
	E = 3
	F = D << (uint(E) % 32)
	bx = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(C+F+s&65528)+8)) = bx
	*(*uint8)(unsafe.Add(a, uint32(C+D+F&524224))) = uint8(ai)
	if uint32(base.I32_wrap_i64(ai)) < uint32(E) {
		goto b
	}
	av = 0
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	if G == av {
		goto b
	}
	if uint32(d) < uint32(G) {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, _consts[9]))
	H = int32(uint32(d) >> 5)
	I = aw + H&134217472 + H&224
	a1 = *(*int64)(unsafe.Add(a, uint32(I)))
	a2 = *(*int64)(unsafe.Add(a, uint32(I)+16))
	if a1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(a2^-1) == 0 {
		goto b
	}
r:
	ax = *(*int32)(unsafe.Add(a, _consts[10]))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(d)>>9)))) = uint8(ay)
b:
	J = 0
	by = *(*float64)(unsafe.Add(a, uint32(l3)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a7 == 7 {
		goto s
	}
	e = J
t:
	if e == 0 {
		l = J
		goto u
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	l = aA
u:
	if l == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[11])))
	if int32(uint32(t)>>16) != l {
		goto j
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	K = c + aB
	L = t & 65535
	N = 3
	O = L << (uint(N) % 32)
	bz = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(K+O+t&65528)+8)) = bz
	*(*uint8)(unsafe.Add(a, uint32(K+L+O&524224))) = uint8(aj)
	if uint32(base.I32_wrap_i64(aj)) < uint32(N) {
		goto c
	}
	aC = 0
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	if P == aC {
		goto c
	}
	if uint32(e) < uint32(P) {
		goto v
	}
	aD = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = int32(uint32(e) >> 5)
	R = aD + Q&134217472 + Q&224
	a8 = *(*int64)(unsafe.Add(a, uint32(R)))
	a9 = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if a8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(a9^-1) == 0 {
		goto c
	}
v:
	aE = *(*int32)(unsafe.Add(a, _consts[10]))
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(e)>>9)))) = uint8(aF)
c:
	n = c + l1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n)+32)))
	al = *(*float64)(unsafe.Add(a, uint32(n)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(u) & 255
	S = 0
	bA = *(*float64)(unsafe.Add(a, uint32(l3)))
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if be == 7 {
		goto w
	}
	f = S
x:
	if f == 0 {
		o = S
		goto y
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	o = aH
y:
	if o == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[12])))
	if int32(uint32(v)>>16) != o {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	T = c + aI
	U = v & 65535
	V = 3
	W = U << (uint(V) % 32)
	*(*float64)(unsafe.Add(a, uint32(T+W+v&65528)+8)) = al
	*(*uint8)(unsafe.Add(a, uint32(T+U+W&524224))) = uint8(u)
	if uint32(u&255) < uint32(V) {
		goto d
	}
	aJ = 0
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	if X == aJ {
		goto d
	}
	if uint32(f) < uint32(X) {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = int32(uint32(f) >> 5)
	Z = aK + Y&134217472 + Y&224
	bf = *(*int64)(unsafe.Add(a, uint32(Z)))
	bg = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	if bf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(bg^-1) == 0 {
		goto d
	}
z:
	aL = *(*int32)(unsafe.Add(a, _consts[10]))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(f)>>9)))) = uint8(aM)
d:
	am = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = *(*float64)(unsafe.Add(a, uint32(l6)))
	h = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = j
	if 1 < uint64(h+-1) {
		goto A
	}
	an = float64(0)
	if base.F64_gt(j, an)|base.F64_lt(j, an) != 1 {
		goto f
	}
	i = h
	r = j
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = am
	aa = 0
	if y == 7 {
		goto B
	}
	g = aa
C:
	if g == 0 {
		q = aa
		goto D
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	q = aR
D:
	if q == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[13])))
	if int32(uint32(x)>>16) != q {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ab = c + aS
	ac = x & 65535
	ad = 3
	ae = ac << (uint(ad) % 32)
	*(*float64)(unsafe.Add(a, uint32(ab+ae+x&65528)+8)) = r
	*(*uint8)(unsafe.Add(a, uint32(ab+ac+ae&524224))) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < uint32(ad) {
		goto e
	}
	aT = 0
	af = *(*int32)(unsafe.Add(a, _consts[8]))
	if af == aT {
		goto e
	}
	if uint32(g) < uint32(af) {
		goto E
	}
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = int32(uint32(g) >> 5)
	ah = aU + ag&134217472 + ag&224
	bo = *(*int64)(unsafe.Add(a, uint32(ah)))
	bp = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	if bo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(bp^-1) == 0 {
		goto e
	}
E:
	aV = *(*int32)(unsafe.Add(a, _consts[10]))
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(g)>>9)))) = uint8(aW)
e:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto F
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
G:
	m.G0 = b + 2240
	return
a:
	return
n:
	Fn2003(m, 42, 72808)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d = base.I32_trunc_sat_f64_u(bw)
	goto p
i:
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	Fn728(m, b+2224, b+128, 72792, b+112, 1065528, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
s:
	e = base.I32_trunc_sat_f64_u(by)
	goto t
j:
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	Fn728(m, b+2224, b+96, 72848, b+80, 1065600, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
w:
	f = base.I32_trunc_sat_f64_u(bA)
	goto x
k:
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	Fn728(m, b+2224, b+64, 72864, b+48, 1065672, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto d
f:
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(n)+48)))
	bB = *(*float64)(unsafe.Add(a, uint32(n)+40))
	i = bn
	r = bB
	goto l
A:
	if h == 0 {
		goto f
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	w = b + 32
	z = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if z != 1 {
		goto H
	}
	ao = *(*float64)(unsafe.Add(a, uint32(w)))
	ap = float64(0)
	p = base.F64_gt(ao, ap) | base.F64_lt(ao, ap)
g:
	if p != 0 {
		i = h
		r = j
		goto l
	}
	goto f
H:
	A = *(*float64)(unsafe.Add(a, uint32(w)))
	if z&-129 == 67 {
		aO = 0
		aP = *(*int32)(unsafe.Add(a, _consts[0]))
		aQ = *(*int32)(unsafe.Add(a, uint32(aP+base.I32_trunc_sat_f64_u(A))))
		p = base.B2i32(aQ != aO)
		goto g
	}
	if z == 4 {
		p = base.F64_ne(A, float64(0))
		goto g
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(A) != 0)
	goto g
B:
	g = base.I32_trunc_sat_f64_u(am)
	goto C
m:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	Fn728(m, b+2224, b+16, 72872, b, 1065744, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto e
F:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto G
}
func Fn125(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aU, b, aV, aW, T, U, A, p, aX, aY, aZ, a0, c, a1, q, V int32
	var W, a2, X, a3, Y, Z, a4, a5, h, aa, ab, B, r, a6, a7, a8 int32
	var a9, i, ba, ac, s, ad, ae, bb, af, ag, C, t, bc, bd, be, bf int32
	var u, bg, bh, v, ah, ai, aj, e, bi, D, bj, ak, bk, bl, f, bm int32
	var j, E, al, F, bn, bo, bp, G, H, I, bq, br, am, an, bs, k int32
	var bt, ao, bu, ap, aq, bv, bw, bx, J, ar, by, as, bz, bA, at, bB int32
	var au, av, bC, bD, bE, aw, bF, bG, ax, bH, ay, az, bI, aA, aB, K int32
	var w, bJ, bK, bL, bM, x, bN, bO, y, aC, aD, aE, l, bP, bQ, aF int32
	var bR, bS, g, bT, n, L, aG, N, bU, bV, bW, O, P, Q, bX, bY int32
	var aH, aI, bZ, b0, b1, aJ, b2, aK, b3, b4, b5, b6 int32
	var d, aL, o, aM, aN, b7, aO, b8, b9, ca, cb, R, cc, cd, ce, cf int64
	var aP, cg, aQ, aR, ch, aS, ci, cj, ck, cl, z, cm, cn, co, cp, cq int64
	var S, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int64
	var cG int64
	var cH, cI, aT, cJ, cK, cL float64
	aU = m.G0
	b = aU - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aV-(b+448)) < 131073 {
		goto c
	}
	Fn475(m, b+448)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	T = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[3]))))
	A = T * 12
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if uint32(aX) <= uint32(p) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4]))) = p + U
	aY = *(*int32)(unsafe.Add(a, _consts[6]))
	aZ = 37
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(p)>>4)))) = uint8(aZ)
	c = p
h:
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a1+c))) = l1
	q = c + 32
	V = 0
i:
	W = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	X = a2 + q
	*(*uint8)(unsafe.Add(a, uint32(X+-16))) = uint8(W)
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(X+-24))) = aL
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = a3 + q
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(Y+-8))) = aL
	Z = V + 2
	if 2 != Z {
		q = q + 32
		V = Z
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a4+c)+4)) = 2
	a5 = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[3]))))
	B = aa * 12
	r = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	if uint32(a6) <= uint32(r) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4]))) = r + ab
	a7 = *(*int32)(unsafe.Add(a, _consts[6]))
	a8 = 72
	*(*uint8)(unsafe.Add(a, uint32(a7+int32(uint32(r)>>4)))) = uint8(a8)
	i = r
k:
	ba = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	s = ac + i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 4
	ad = i + 16
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(s))) = a5
	base.MemoryFill(m, ac+ad, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(h+i))) = 0
	ae = b + 432
	bb = 6
	af = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[3]))))
	C = af * 12
	t = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	bc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	if uint32(bc) <= uint32(t) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4]))) = t + ag
	bd = *(*int32)(unsafe.Add(a, _consts[6]))
	be = 7
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(t)>>4)))) = uint8(be)
	u = t
m:
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_convert_i32_u(u)
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	v = bh + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(bb)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bg)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	ah = u + 16
	ai = 2147483647
	if uint32(ah) < uint32(ai) {
		goto n
	}
	aj = ai
o:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aj
	cH = *(*float64)(unsafe.Add(a, uint32(b)+432))
	e = h + base.I32_trunc_sat_f64_u(cH)
	bi = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bi)
	o = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = o
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(D)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = o
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(D)
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(D)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = o
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_convert_i32_u(i)
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = o
	bj = 6
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bj)
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	if ak != 0 {
		goto p
	}
	bk = 0
	bl = m.G0
	f = bl - 32
	m.G0 = f
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[18])))
	E = Fn2073(m, j, j)
	a = m.M
	al = j << 3
	if al == bk {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*int32)(unsafe.Add(a, uint32(F+E)+4))
	base.MemoryCopy(m, F+bn, F+108432, al)
q:
	if j < 1 {
		goto r
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	G = 108432
	H = bo
	I = bp
s:
	aM = *(*int64)(unsafe.Add(a, uint32(I+G)))
	if aM&-8796093022208 != -1618481116086272 {
		am = I
		goto t
	}
	bq = Fn2082(m, base.I32_wrap_i64(aM))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(bq)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aN
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aN
	b7 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = b7
	Fn2079(m, E, H, f)
	a = m.M
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	am = br
t:
	an = H + 1
	if j != an {
		G = G + 8
		H = an
		I = am
		goto s
	}
r:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(E)
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ca
	Fn1004(m, b+304, b+256, 1065096, b+240)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
u:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cb
	R = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	k = h + c
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(R)
	cI = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = cI
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto b
	}
	bt = 0
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	if ao == bt {
		goto b
	}
	if uint32(c) < uint32(ao) {
		goto v
	}
	bu = *(*int32)(unsafe.Add(a, _consts[9]))
	ap = int32(uint32(c) >> 5)
	aq = bu + ap&134217472 + ap&224
	cc = *(*int64)(unsafe.Add(a, uint32(aq)))
	cd = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	if cc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(cd^-1) == 0 {
		goto b
	}
v:
	bv = *(*int32)(unsafe.Add(a, _consts[10]))
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(c)>>9)))) = uint8(bw)
b:
	bx = 0
	J = *(*int32)(unsafe.Add(a, _consts[19]))
	ar = Fn1983(m, bx, 6)
	a = m.M
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	as = ar + by
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(as))) = J + 412
	bz = 6
	*(*uint8)(unsafe.Add(a, uint32(k)+32)) = uint8(bz)
	aT = base.F64_convert_i32_u(ar)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aT
	bA = 0
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	if at == bA {
		goto d
	}
	if uint32(c) < uint32(at) {
		goto w
	}
	bB = *(*int32)(unsafe.Add(a, _consts[9]))
	au = int32(uint32(c) >> 5)
	av = bB + au&134217472 + au&224
	ce = *(*int64)(unsafe.Add(a, uint32(av)))
	cf = *(*int64)(unsafe.Add(a, uint32(av)+16))
	if ce&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(cf^-1) == 0 {
		goto d
	}
w:
	bC = *(*int32)(unsafe.Add(a, _consts[10]))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(c)>>9)))) = uint8(bD)
d:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	aw = h + bE
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(aw)+352)))
	cJ = *(*float64)(unsafe.Add(a, uint32(aw)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	cg = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cg
	Fn2112(m, b+400, b+224, 106616, 1249488)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = 0
	ax = Fn1983(m, bG, 6)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = ax + bH
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ay))) = J + 413
	az = b + 384
	bI = 2
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[3]))))
	K = aA * 12
	w = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	if uint32(bJ) <= uint32(w) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4]))) = w + aB
	bK = *(*int32)(unsafe.Add(a, _consts[6]))
	bL = 7
	*(*uint8)(unsafe.Add(a, uint32(bK+int32(uint32(w)>>4)))) = uint8(bL)
	x = w
y:
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_convert_i32_u(x)
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	y = bO + x
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(bI)
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(bN)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 65536
	aC = x + 16
	aD = 2147483647
	if uint32(aC) < uint32(aD) {
		goto z
	}
	aE = aD
A:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aE
	cK = *(*float64)(unsafe.Add(a, uint32(b)+384))
	l = h + base.I32_trunc_sat_f64_u(cK)
	bP = 1537
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(bP)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = base.F64_convert_i32_u(ax)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 9218868437227405312
	bQ = 2
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bQ)
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	if aF != 0 {
		goto B
	}
	bR = 0
	bS = m.G0
	g = bS - 32
	m.G0 = g
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[21])))
	L = Fn2073(m, n, n)
	a = m.M
	aG = n << 3
	if aG == bR {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*int32)(unsafe.Add(a, uint32(N+L)+4))
	base.MemoryCopy(m, N+bU, N+108496, aG)
C:
	if n < 1 {
		goto D
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	O = 108496
	P = bV
	Q = bW
E:
	aQ = *(*int64)(unsafe.Add(a, uint32(Q+O)))
	if aQ&-8796093022208 != -1618481116086272 {
		aH = Q
		goto F
	}
	bX = Fn2082(m, base.I32_wrap_i64(aQ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(bX)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aR
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aR
	ch = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = ch
	Fn2079(m, L, P, g)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = bY
F:
	aI = P + 1
	if n != aI {
		O = O + 8
		P = aI
		Q = aH
		goto E
	}
D:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(L)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aS
	ci = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ck
	Fn1004(m, b+304, b+208, 1065168, b+192)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
G:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cl
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = z
	cm = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cn
	Fn1308(m, b+368, b+176, b+160, b+144, b+128)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if S == 0 {
		goto e
	}
	if S != 7 {
		goto H
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.I32_trunc_sat_f64_u(cL) == 0 {
		goto e
	}
H:
	b1 = 0
	aJ = Fn1983(m, b1, 6)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = aJ + b2
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aK))) = J + 414
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(aJ)
	if base.I32_wrap_i64(S) != 32 {
		goto I
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cw
	Fn1048(m, b+304, b+32, b+16, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
f:
	m.G0 = b + 2496
	return
a:
	return
g:
	a0 = Fn2005(m, U, 37)
	a = m.M
	c = a0
	goto h
j:
	a9 = Fn2005(m, ab, 72)
	a = m.M
	i = a9
	goto k
l:
	bf = Fn2005(m, ag, 7)
	a = m.M
	u = bf
	goto m
n:
	aj = ah
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ak)
	goto u
x:
	bM = Fn2005(m, aB, 7)
	a = m.M
	x = bM
	goto y
z:
	aE = aC
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aF)
	goto G
e:
	Fn2003(m, 42, 73624)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cy
	Fn2112(m, b+336, b+112, 31320, 1270656)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cG
	Fn1308(m, b+304, b+96, b+80, b+64, b+48)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aF, b, aG, aH, P, g, aI, aJ, Q, aK, R, S, x, h, aL, aM int32
	var aN, aO, i, aP, aQ, j, T, U, V, aR, k, l, y, aS, aT, aU int32
	var n, z, aV, aW, aX, o, aY, A, aZ, a0, a1, p, W, a2, X, Y int32
	var B, q, a3, a4, a5, a6, r, a7, a8, s, Z, aa, ab, e, ac, ad int32
	var a9, ba, d, bb, f, C, ae, D, bc, bd, be, E, F, G, bf, bg int32
	var af, ag, bh, bi, bj int32
	var c, H, bk, t, ah, bl, bm, bn, u, bo, bp, bq, br, bs, bt, ai int64
	var bu, aj, bv, bw, I, ak, bx, by, J, bz, bA, al, bB, bC, K, bD int64
	var am, an, bE, ao, bF, bG, bH, v, ap, aq, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, w, bT, bU, bV, bW, bX int64
	var ar, bY, bZ, b0, b1, as, b2, at, au, av, aw, L, ax, ay, az, aA float64
	var N, aB, aC, aD, aE, O, b3, b4 float64
	aF = m.G0
	b = aF - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aG-(b+528)) < 131073 {
		goto g
	}
	Fn475(m, b+528)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H == c {
		goto h
	}
	if H != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto h
	}
k:
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	g = P + l1
	bY = *(*float64)(unsafe.Add(a, uint32(g)+72))
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(g)+80)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	bZ = *(*float64)(unsafe.Add(a, uint32(g)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bZ
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bk
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bY
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(g)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ah
	bl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bn
	Fn1301(m, b+464, b+320, b+304, b+288)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	bo = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = br
	Fn1301(m, b+416, b+272, b+256, b+240)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+424))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	k = P
	as = b0
	ai = bs
l:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ai
	*(*float64)(unsafe.Add(a, uint32(l4))) = as
	l = k + l1
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(l)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bu
	b2 = *(*float64)(unsafe.Add(a, uint32(l)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = b2
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(aj+-1) {
		goto m
	}
	at = *(*float64)(unsafe.Add(a, uint32(l3)))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) != 1 {
		goto c
	}
a:
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(l)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bD
	b3 = *(*float64)(unsafe.Add(a, uint32(l)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = b3
	W = b + 448
	a2 = 2
	X = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[3]))))
	B = X * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	if uint32(a3) <= uint32(q) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4]))) = q + Y
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	a5 = 7
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(q)>>4)))) = uint8(a5)
	r = q
o:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(r)
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	s = a8 + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(a2)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(a7)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	Z = r + 16
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto p
	}
	ab = aa
q:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ab
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	e = k + base.I32_trunc_sat_f64_u(b4)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(H)
	ac = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ar
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	if ad != 0 {
		goto r
	}
	a9 = 0
	ba = m.G0
	d = ba - 32
	m.G0 = d
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[23])))
	C = Fn2073(m, f, f)
	a = m.M
	ae = f << 3
	if ae == a9 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*int32)(unsafe.Add(a, uint32(D+C)+4))
	base.MemoryCopy(m, D+bc, D+107856, ae)
s:
	if f < 1 {
		goto t
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	E = 107856
	F = bd
	G = be
u:
	am = *(*int64)(unsafe.Add(a, uint32(G+E)))
	if am&-8796093022208 != -1618481116086272 {
		af = G
		goto v
	}
	bf = Fn2082(m, base.I32_wrap_i64(am))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(bf)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = an
	bE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bE
	Fn2079(m, C, F, d)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	af = bg
v:
	ag = F + 1
	if f != ag {
		E = E + 8
		F = ag
		G = af
		goto u
	}
t:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(C)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	bF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bH
	Fn1004(m, b+416, b+160, 1064592, b+144)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
w:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	ap = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aq
	bI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	bK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	bM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	Fn1941(m, b+416, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bP
x:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bS
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = w
	bT = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	bU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	Fn1308(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		m.G0 = b + 2576
		return
	}
b:
	return
h:
	Q = b + 480
	aK = 2
	R = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[3]))))
	x = R * 12
	h = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	if uint32(aL) <= uint32(h) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4]))) = h + S
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	aN = 7
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(h)>>4)))) = uint8(aN)
	i = h
z:
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_convert_i32_u(i)
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	j = aQ + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(aK)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aP)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	T = i + 16
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto A
	}
	V = U
B:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = V
	bt = *(*int64)(unsafe.Add(a, uint32(b)+488))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	k = aR
	as = b1
	ai = bt
	goto l
y:
	aO = Fn2005(m, S, 7)
	a = m.M
	i = aO
	goto z
A:
	V = T
	goto B
i:
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bR
	goto x
c:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(ak+-1) {
		goto C
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto j
	}
	goto a
m:
	if aj == 0 {
		goto c
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bw
	y = b + 224
	I = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if I != 1 {
		goto D
	}
	av = *(*float64)(unsafe.Add(a, uint32(y)))
	aw = float64(0)
	n = base.F64_gt(av, aw) | base.F64_lt(av, aw)
d:
	if n != 0 {
		goto a
	}
	goto c
D:
	L = *(*float64)(unsafe.Add(a, uint32(y)))
	if I&-129 == 67 {
		aS = 0
		aT = *(*int32)(unsafe.Add(a, _consts[0]))
		aU = *(*int32)(unsafe.Add(a, uint32(aT+base.I32_trunc_sat_f64_u(L))))
		n = base.B2i32(aU != aS)
		goto d
	}
	if I == 4 {
		n = base.F64_ne(L, float64(0))
		goto d
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(L) != 0)
	goto d
j:
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bA
	Fn2112(m, b+496, b+192, 107824, 1246104)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(al+-1) {
		goto E
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+496))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) != 1 {
		goto a
	}
	goto i
C:
	if ak == 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = by
	z = b + 208
	J = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if J != 1 {
		goto F
	}
	az = *(*float64)(unsafe.Add(a, uint32(z)))
	aA = float64(0)
	o = base.F64_gt(az, aA) | base.F64_lt(az, aA)
e:
	if o == 0 {
		goto a
	}
	goto j
F:
	N = *(*float64)(unsafe.Add(a, uint32(z)))
	if J&-129 == 67 {
		aV = 0
		aW = *(*int32)(unsafe.Add(a, _consts[0]))
		aX = *(*int32)(unsafe.Add(a, uint32(aW+base.I32_trunc_sat_f64_u(N))))
		o = base.B2i32(aX != aV)
		goto e
	}
	if J == 4 {
		o = base.F64_ne(N, float64(0))
		goto e
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(N) != 0)
	goto e
E:
	if al == 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bC
	A = b + 176
	K = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if K != 1 {
		goto G
	}
	aD = *(*float64)(unsafe.Add(a, uint32(A)))
	aE = float64(0)
	p = base.F64_gt(aD, aE) | base.F64_lt(aD, aE)
f:
	if p != 0 {
		goto i
	}
	goto a
G:
	O = *(*float64)(unsafe.Add(a, uint32(A)))
	if K&-129 == 67 {
		aZ = 0
		a0 = *(*int32)(unsafe.Add(a, _consts[0]))
		a1 = *(*int32)(unsafe.Add(a, uint32(a0+base.I32_trunc_sat_f64_u(O))))
		p = base.B2i32(a1 != aZ)
		goto f
	}
	if K == 4 {
		p = base.F64_ne(O, float64(0))
		goto f
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(O) != 0)
	goto f
n:
	a6 = Fn2005(m, Y, 7)
	a = m.M
	r = a6
	goto o
p:
	ab = Z
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ad)
	goto w
}
func Fn145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var am, b, an, ao, g, u, h, ap, aq, ar, H, as, at, au, av, aw int32
	var I, ax, i, ay, J, K, n, L, az, aA, v, aB, aC, aD, o, N int32
	var aE, O, P, w, p, aF, aG, aH, aI, q, aJ, aK, r, Q, R, S int32
	var c, aL, T, aM, aN, d, aO, k, x, U, y, aP, aQ, aR, z, A int32
	var B, aS, aT, V, W, aU, aV, C, D, E int32
	var s, X, l, aW, Y, Z, aX, f, aY, F, aa, aZ, a0, e, ab, a1 int64
	var a2, a3, a4, ac, a5, a6, ad, a7, a8, ae, af, a9, ba, bb, bc, bd int64
	var be, bf, ag, ah, bg, ai, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br int64
	var aj, bs, bt, bu, ak, bv, j, bw, G, al, bx, by, t, bz, bA, bB float64
	var bC, bD float64
	am = m.G0
	b = am - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+320)) < 131073 {
		goto h
	}
	Fn475(m, b+320)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	aj = float64(0)
	X = 7
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(l7)))
	u = base.I32_trunc_sat_f64_u(bs)
	h = g + u
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 4 <= uint32(ap) {
		goto l
	}
	e = X
	j = float64(0)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = j
	i = g + l1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	bw = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	J = 7
	if e == 0 {
		t = aj
		o = J
		goto e
	}
	K = base.I32_trunc_sat_f64_u(j)
	if e != 7 {
		goto m
	}
	if K == 0 {
		t = aj
		o = J
		goto e
	}
m:
	G = *(*float64)(unsafe.Add(a, uint32(i)+40))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = G
	al = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if ab != 1 {
		goto n
	}
	if n != 1 {
		goto b
	}
	if base.F64_ne(al, G) != 0 {
		goto b
	}
i:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(l1)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+48)))
	bx = *(*float64)(unsafe.Add(a, uint32(i)+40))
	t = bx
	o = aA
e:
	bb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bc
	bz = *(*float64)(unsafe.Add(a, uint32(l6)))
	bd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bA = *(*float64)(unsafe.Add(a, uint32(l4)))
	N = b + 272
	aE = 5
	O = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[3]))))
	w = O * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	if uint32(aF) <= uint32(p) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4]))) = p + P
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	aH = 7
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(p)>>4)))) = uint8(aH)
	q = p
p:
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_convert_i32_u(q)
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	r = aK + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(aE)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aJ)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	Q = q + 16
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto q
	}
	S = R
r:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = S
	bB = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = g + base.I32_trunc_sat_f64_u(bB)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bw
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bA
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(be)
	bC = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bC
	bf = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(bd)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bz
	aL = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aL)
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	if T != 0 {
		goto s
	}
	aM = 0
	aN = m.G0
	d = aN - 32
	m.G0 = d
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[26])))
	x = Fn2073(m, k, k)
	a = m.M
	U = k << 3
	if U == aM {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+aP, y+76680, U)
t:
	if k < 1 {
		goto u
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	z = 76680
	A = aQ
	B = aR
v:
	ag = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if ag&-8796093022208 != -1618481116086272 {
		V = B
		goto w
	}
	aS = Fn2082(m, base.I32_wrap_i64(ag))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aS)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ah
	bg = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bg
	Fn2079(m, x, A, d)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	V = aT
w:
	W = A + 1
	if k != W {
		z = z + 8
		A = W
		B = V
		goto v
	}
u:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(x)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	bh = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	Fn1004(m, b+2368, b+48, 1054296, b+32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
x:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aV == 0 {
		goto y
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	C = b + 16
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D < 6 {
		goto j
	}
	if D&2147483519 == 67 {
		goto j
	}
	bD = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bD) != 0) != 0 {
		E = C
		goto z
	}
j:
	E = b
z:
	bo = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
A:
	m.G0 = b + 2384
	return
a:
	return
l:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aq) < 4 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = *(*int64)(unsafe.Add(a, uint32(g+ar)+24))
	if l == 0 {
		goto k
	}
	if uint64(l) <= 18444492273895866367 {
		goto f
	}
	if l&4398046511104 == 0 {
		goto B
	}
	H = b + 2368
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2376)))
	Y = aW
C:
	if Y != 0 {
		goto f
	}
k:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(u)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	aX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	Fn1096(m, b+2368, b+176, 3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if at != 0 {
		goto f
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.I32_trunc_sat_f64_u(bt) == 0 {
		e = X
		j = float64(0)
		goto c
	}
f:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(au) < 4 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(av) < 4 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(g+aw)+24))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto D
	}
	e = 1
	j = base.F64_reinterpret_i64(f)
	goto c
B:
	Y = int64(uint64(l)>>43) & 255
	goto C
d:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(u)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	Fn1096(m, b+2368, b+160, 3)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	bv = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	e = a0
	j = bv
	goto c
D:
	if f&4398046511104 == 0 {
		goto E
	}
	I = b + 2368
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	F = aY
	ak = bu
F:
	if base.I32_wrap_i64(F) != 0 {
		e = F
		j = ak
		goto c
	}
	goto d
E:
	F = int64(uint64(f)>>43) & 255
	ak = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto F
b:
	v = base.I32_wrap_i64(e)
	if v < 6 {
		goto g
	}
	if base.B2i32(v == 7)&base.B2i32(K == 0) != 0 {
		goto g
	}
	if v|128 == 195 {
		goto g
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	ad = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	Fn661(m, b+288, b+112, b+96)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
G:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	Fn898(m, b+2368, b+80, b+64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2376)))
	by = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	t = by
	o = aD
	goto e
n:
	L = base.I32_wrap_i64(ab)
	if L&-129 != 67 {
		goto H
	}
	if n&127 == 67 {
		goto I
	}
H:
	if L != n {
		goto b
	}
	if base.I32_trunc_sat_f64_u(al) == base.I32_trunc_sat_f64_u(G) {
		goto i
	}
	goto b
I:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	az = Fn2095(m, b+144, b+128)
	a = m.M
	if az == 0 {
		goto b
	}
	goto i
g:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a8
	goto G
o:
	aI = Fn2005(m, P, 7)
	a = m.M
	q = aI
	goto p
q:
	S = Q
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(T)
	goto x
y:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	goto A
}
func Fn152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, G, o, p, g, h, H, I, J, K, L, q, d, N int32
	var O, P, r, Q, R, S, T, U, s, V, W, X, Y int32
	var f, Z, aa, ab, i, ac, ad, ae, af, ag, ah, e, ai, j, t, aj int64
	var ak, k, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE, u, aF, v, w, aG, aH, x, y, z, A int64
	var B, aI, aJ, aK, C int64
	var aL, c, aM, l, aN, D, aO, n, aP float64
	_ = H
	E = m.G0
	b = E - 2480
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+416)) < 131073 {
		goto d
	}
	Fn475(m, b+416)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = base.I32_trunc_sat_f64_u(aL)
	g = o + p
	h = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	H = base.B2i32(h != 72)
	c = float64(0)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = c
	if h != 72 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	l = base.F64_convert_i32_u(I)
	i = 1
k:
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = i
	if i != 1 {
		goto l
	}
	if base.F64_lt(c, l) != 0 {
		goto e
	}
m:
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aF
	s = base.I32_wrap_i64(u)
	if s == 72 {
		goto n
	}
	if s == 0 {
		goto o
	}
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	Fn728(m, b+384, b+160, 304, b+144, 1092456, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto q
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
r:
	m.G0 = b + 2480
	return
a:
	return
j:
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	Fn1309(m, b+2464, b+256)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	l = aM
	i = ab
	goto k
e:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = c
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	if h != 72 {
		goto s
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto f
	}
	d = base.I32_trunc_sat_f64_u(c)
t:
	if 2147483646 < uint32(d) {
		goto g
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(N) <= uint32(d) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(O) <= uint32(d) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(o+P+d<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto u
	}
	n = base.F64_reinterpret_i64(e)
	k = 1
h:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = n
c:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn147(m, b+2464, l1, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto i
l:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	K = Fn2107(m, b+240, b+224)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != -1 {
		goto m
	}
	goto e
s:
	if h&-129 != 67 {
		goto v
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	Fn698(m, b+2464, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = au
	goto c
f:
	if base.F64_gt(c, float64(0)) != 0 {
		goto w
	}
	q = 0
x:
	d = q
	goto t
w:
	q = -1
	goto x
g:
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn1302(m, b+352, b+64, b+48)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(p)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	Fn1096(m, b+2464, b+32, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	n = aO
	k = ak
	goto h
u:
	if e&4398046511104 == 0 {
		goto y
	}
	r = b + 2464
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	D = aN
	j = ai
z:
	if base.I32_wrap_i64(j) != 0 {
		n = D
		k = j
		goto h
	}
	goto b
y:
	D = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	j = int64(uint64(e)>>43) & 255
	goto z
v:
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	Fn1302(m, b+2464, b+128, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	goto c
o:
	Fn2003(m, 42, 72808)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aP))
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	A = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	B = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	aI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aI
	Fn710(m, b+2464, b+208, b+192, b+176)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto p
q:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto r
}
func Fn163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var au, b, av, aw, k, G, H, I, x, l, ax, ay, az, h, n, J int32
	var aA, K, aB, y, L, N, aC, aD, O, P, aE, Q, R, S, aF, aG int32
	var T, U, o, aH, aI, V, p, W, X, aJ, Y, q, aK, r, Z, aL int32
	var s, aa, i, ab, ac, j, z, aM, A, B, aN, ad, ae, af, aO, ag int32
	var ah, aP, aQ, aR, C, D, E int32
	var t, aS, aT, ai, aj, ak, al, am, u, an, e, ao, aU, aV, ap, aW int64
	var aX, aY, aZ, aq, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs int64
	var d, bt, bu, c, ar, bv, g, bw, v, w, f, as, F, at, bx float64
	au = m.G0
	b = au - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(av-(b+368)) < 131073 {
		goto f
	}
	Fn475(m, b+368)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	H = 72
	I = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[3]))))
	x = G * 12
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	ax = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	if uint32(ax) <= uint32(l) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4]))) = l + I
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(l)>>4)))) = uint8(H)
	h = l
t:
	n = k + h
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	J = b + 256
	d = *(*float64)(unsafe.Add(a, uint32(J)))
	ai = *(*int64)(unsafe.Add(a, uint32(J)+8))
	aj = ai + -1
	if 3 < uint64(aj) {
		goto d
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto u
	}
	ak = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ak) {
		goto v
	}
	al = ak
w:
	u = al
g:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	O = aD + h
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	if u == 0 {
		goto x
	}
	an = u
y:
	*(*int64)(unsafe.Add(a, uint32(O+aC)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(h)
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	aU = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	P = k + l1
	Fn566(m, b+352, b+240, b+224, b+208)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Q = base.I32_trunc_sat_f64_u(bt)
	R = k + Q
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bu = *(*float64)(unsafe.Add(a, uint32(l4)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+360))
	c = float64(0)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = c
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ap
	if aV != ap {
		goto z
	}
	if base.F64_lt(c, bu) != 0 {
		goto h
	}
A:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aR == 0 {
		goto B
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	C = b + 160
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D < 6 {
		goto i
	}
	if D&2147483519 == 67 {
		goto i
	}
	bx = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bx) != 0) != 0 {
		E = C
		goto C
	}
i:
	E = b + 144
C:
	bp = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
D:
	m.G0 = b + 2432
	return
a:
	return
s:
	az = Fn2005(m, I, H)
	a = m.M
	h = az
	goto t
d:
	u = ai<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
u:
	if base.F64_ge(d, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
E:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	N = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
F:
	u = base.I64_extend_i32_u(N) | -2212217395085312
	goto g
v:
	al = 9221120237041090560
	goto w
j:
	aA = 0
	K = Fn1983(m, aA, 4)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	y = K + aB
	am = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(y))) = base.F64_lt(d, float64(0))
	if uint64(am) < 4294967296 {
		goto G
	}
	L = 2
H:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = L
	N = K
	goto F
G:
	L = 1
	goto H
x:
	an = -2243003720663040
	goto y
I:
	Fn2003(m, 42, 72808)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = c
	ar = *(*float64)(unsafe.Add(a, uint32(P)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ar
	T = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2752)))
	aq = base.I64_extend_i32_u(T) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	switch S + -72 {
	case 0:
		goto J
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto K
	case 9:
		goto L
	default:
	}
	if S == 0 {
		goto I
	}
K:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	Fn660(m, b+2416, b+32, b+16, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
k:
	c = base.F64_add(c, float64(1))
	goto b
z:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	aF = Fn2107(m, b+192, b+176)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != -1 {
		goto A
	}
	goto h
L:
	if T&255 == 1 {
		g = ar
		goto M
	}
	if base.I32_wrap_i64(aq) != 1 {
		goto N
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = a9
O:
	bv = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	g = bv
M:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto l
	}
	p = base.I32_trunc_sat_f64_u(c)
P:
	if base.F64_ne(c, base.F64_convert_i32_u(p)) != 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(R)))
	if W != -1 {
		af = W
		goto Q
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	X = b + 112
	aJ = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*float64)(unsafe.Add(a, uint32(X)))
	q = Y + base.I32_trunc_sat_f64_u(bw)
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Z = aK - r + Y
	aL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aL&2147483647 == 2147483646 {
		ad = aJ
		goto m
	}
	v = float64(0)
	s = *(*int32)(unsafe.Add(a, uint32(Z+-4)))
	if s < 0 {
		f = v
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if -1 < aa {
		B = aa
		goto n
	}
	be = *(*int64)(unsafe.Add(a, uint32(X)+8))
	i = base.I32_wrap_i64(be)
	if 83 <= i {
		goto R
	}
	j = 1
e:
	z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if -1 < z {
		goto S
	}
	if s < r {
		f = v
		goto c
	}
	w = base.F64_floor(base.F64_div(base.F64_convert_i32_s(s-r), base.F64_convert_i32_u(j)))
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto o
	}
	A = base.I32_trunc_sat_f64_s(w)
T:
	if A < 0 {
		f = v
		goto c
	}
	B = A
n:
	f = base.F64_convert_i32_u(B)
c:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto p
	}
	ae = base.I32_trunc_sat_f64_s(f)
U:
	af = ae
Q:
	if uint32(af) <= uint32(p) {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
W:
	*(*uint8)(unsafe.Add(a, uint32(k+aO+p)+4)) = uint8(ah)
	c = base.F64_add(c, float64(1))
	goto b
J:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto q
	}
	o = base.I32_trunc_sat_f64_u(c)
X:
	if 2147483646 < uint32(o) {
		goto r
	}
	if base.F64_ne(c, base.F64_convert_i32_u(o)) != 0 {
		goto r
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	Fn2079(m, Q, o, b+48)
	a = m.M
	c = base.F64_add(c, float64(1))
	goto b
q:
	if base.F64_gt(c, float64(0)) != 0 {
		goto Y
	}
	U = 0
Z:
	o = U
	goto X
Y:
	U = -1
	goto Z
r:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	Fn660(m, b+2416, b+96, b+80, b+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto b
N:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	Fn750(m, b+2416, b+128)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto O
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aa
	}
	V = 0
ab:
	p = V
	goto P
aa:
	V = -1
	goto ab
m:
	ae = ad
	goto U
R:
	if !(85 <= uint32(i)) {
		j = 2
		goto e
	}
	if !(87 <= uint32(i)) {
		j = 4
		goto e
	}
	if i == 90 {
		goto ac
	}
	ab = 8
ad:
	if i == 89 {
		goto ae
	}
	ac = ab
af:
	j = ac
	goto e
ac:
	ab = 4
	goto ad
ae:
	ac = 2
	goto af
o:
	aM = Fn1992(m, w)
	a = m.M
	A = aM
	goto T
S:
	if z*j+r <= s {
		B = z
		goto n
	}
	f = v
	goto c
p:
	aN = Fn1992(m, f)
	a = m.M
	ad = aN
	goto m
V:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		ag = 0
		goto ag
	}
	as = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), as)), g)
	if base.F64_lt(F, float64(0)) != 0 {
		goto ah
	}
	at = F
ai:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(at))
ag:
	ah = ag
	goto W
ah:
	at = base.F64_add(F, as)
	goto ai
B:
	br = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	goto D
}
func Fn166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aq, b, ar, as, at, x, au, y, av, z, A, p, f, aw, ax, ay int32
	var az, g, aA, aB, h, B, C, D, aC, c, aD, E, aE, F, G, aF int32
	var aG, aH, H, aI, I, J, aJ, aK, aL, K, aM, L, N, aN, aO, aP int32
	var O, aQ, P, Q, aR, aS, i, aT, R, aU, S, T, aV, aW, aX, q int32
	var r, aY, aZ, a0, j, k, a1, a2, a3, U, a4, V, W, a5, a6, d int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, X, bp, Y, Z, bq, br, bs, bt, bu int32
	var aa, bv, bw, ab, ac, ad, ae, bx, by, af, bz, bA, bB, bC, ag, bD int64
	var bE, ah, bF, bG, s, bH, bI, l, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, t, n, ai, aj, ak, bT, bU, u, bV, bW, bX, bY, o, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, e, ca, cb, cc, cd, v, al, am, an, w, ao, ap float64
	aq = m.G0
	b = aq - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ar-(b+320)) < 131073 {
		goto j
	}
	Fn475(m, b+320)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
j:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bw
	Fn2112(m, b+304, b+208, 101728, 1154808)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	x = base.I32_wrap_i64(ab)
	if x == 0 {
		goto m
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	Fn728(m, b+2368, b+192, 101728, b+176, 1154880, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = e
	y = b + 2368
	av = 2
	z = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[3]))))
	p = z * 12
	f = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	if uint32(aw) <= uint32(f) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4]))) = f + A
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	ay = 7
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(f)>>4)))) = uint8(ay)
	g = f
o:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(g)
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	h = aB + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(av)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aA)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	B = g + 16
	C = 2147483647
	if uint32(B) < uint32(C) {
		goto p
	}
	D = C
q:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	c = aC + l1
	af = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*uint8)(unsafe.Add(a, uint32(c)+2368)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(c)+2360)) = ca
	if uint32(base.I32_wrap_i64(af)) < 3 {
		goto b
	}
	aD = 0
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	if E == aD {
		goto b
	}
	if uint32(l1) < uint32(E) {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, _consts[9]))
	F = int32(uint32(l1) >> 5)
	G = aE + F&134217472 + F&224
	bz = *(*int64)(unsafe.Add(a, uint32(G)))
	bA = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if bz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bA^-1) == 0 {
		goto b
	}
r:
	aF = *(*int32)(unsafe.Add(a, _consts[10]))
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(l1)>>9)))) = uint8(aG)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+2496)) = uint8(ab)
	cb = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+2488)) = cb
	if uint32(x) < 3 {
		goto c
	}
	aH = 0
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	if H == aH {
		goto c
	}
	if uint32(l1) < uint32(H) {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, _consts[9]))
	I = int32(uint32(l1) >> 5)
	J = aI + I&134217472 + I&224
	bB = *(*int64)(unsafe.Add(a, uint32(J)))
	bC = *(*int64)(unsafe.Add(a, uint32(J)+16))
	if bB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bC^-1) == 0 {
		goto c
	}
s:
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(l1)>>9)))) = uint8(aK)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = e
	cc = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+2472)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2480)) = uint8(ag)
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto d
	}
	aL = 0
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	if K == aL {
		goto d
	}
	if uint32(l1) < uint32(K) {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, _consts[9]))
	L = int32(uint32(l1) >> 5)
	N = aM + L&134217472 + L&224
	bD = *(*int64)(unsafe.Add(a, uint32(N)))
	bE = *(*int64)(unsafe.Add(a, uint32(N)+16))
	if bD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bE^-1) == 0 {
		goto d
	}
t:
	aN = *(*int32)(unsafe.Add(a, _consts[10]))
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(l1)>>9)))) = uint8(aO)
d:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = e
	cd = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+2456)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2464)) = uint8(ah)
	if uint32(base.I32_wrap_i64(ah)) < 3 {
		goto e
	}
	aP = 0
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	if O == aP {
		goto e
	}
	if uint32(l1) < uint32(O) {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[9]))
	P = int32(uint32(l1) >> 5)
	Q = aQ + P&134217472 + P&224
	bF = *(*int64)(unsafe.Add(a, uint32(Q)))
	bG = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	if bF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bG^-1) == 0 {
		goto e
	}
u:
	aR = *(*int32)(unsafe.Add(a, _consts[10]))
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(l1)>>9)))) = uint8(aS)
e:
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2624)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+2608)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+2592)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+2704)) = uint8(i)
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2696)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+2616)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+2600)) = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(c)+2584)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+2448)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(c)+2440)) = b9
	if uint32(base.I32_wrap_i64(ac)) < 3 {
		goto f
	}
	aT = 0
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	if R == aT {
		goto f
	}
	if uint32(l1) < uint32(R) {
		goto v
	}
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	S = int32(uint32(l1) >> 5)
	T = aU + S&134217472 + S&224
	bH = *(*int64)(unsafe.Add(a, uint32(T)))
	bI = *(*int64)(unsafe.Add(a, uint32(T)+16))
	if bH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bI^-1) == 0 {
		goto f
	}
v:
	aV = *(*int32)(unsafe.Add(a, _consts[10]))
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(l1)>>9)))) = uint8(aW)
f:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	bN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bQ
	Fn1308(m, l2, b+160, b+144, b+128, b+112)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
w:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2512)))
	v = *(*float64)(unsafe.Add(a, uint32(c)+2504))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = base.I64_extend_i32_u(q) & 255
	if 1 < uint32((q+-1)&255) {
		goto x
	}
	al = float64(0)
	if base.F64_gt(v, al)|base.F64_lt(v, al) == 1 {
		goto k
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
z:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = e
	Fn161(m, b+2368, l1)
	a = m.M
	bu = m.ExcPending
	if bu == 0 {
		b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
		b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = b8
		m.G0 = b + 2384
		return
	}
a:
	return
m:
	Fn2003(m, 42, 72808)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	az = Fn2005(m, A, 7)
	a = m.M
	g = az
	goto o
p:
	D = B
	goto q
k:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2704)) = uint8(k)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2696)) = n
	a1 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2512)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(c)+2504)) = n
	*(*uint8)(unsafe.Add(a, uint32(c)+2624)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+2616)) = n
	*(*uint8)(unsafe.Add(a, uint32(c)+2608)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+2600)) = -4616189618054758400
	*(*uint8)(unsafe.Add(a, uint32(c)+2592)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+2584)) = n
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2384)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	ao = *(*float64)(unsafe.Add(a, uint32(c)+2376))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ao
	if ai != 1 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(c)+2376)) = base.F64_add(ao, float64(1))
g:
	bn = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2400)) = uint8(bn)
	*(*int64)(unsafe.Add(a, uint32(c)+2392)) = 0
	bo = 0
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	if X == bo {
		goto l
	}
	if uint32(l1) < uint32(X) {
		goto B
	}
	bp = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = int32(uint32(l1) >> 5)
	Z = bp + Y&134217472 + Y&224
	bX = *(*int64)(unsafe.Add(a, uint32(Z)))
	bY = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	if bX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bY^-1) == 0 {
		goto l
	}
B:
	bq = *(*int32)(unsafe.Add(a, _consts[10]))
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(l1)>>9)))) = uint8(br)
l:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	b1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b4
	Fn1308(m, b+2368, b+48, b+32, b+16, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b6
	goto w
x:
	if q&255 == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
		goto z
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	r = b + 96
	t = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if t != 1 {
		goto C
	}
	am = *(*float64)(unsafe.Add(a, uint32(r)))
	an = float64(0)
	j = base.F64_gt(am, an) | base.F64_lt(am, an)
h:
	if j == 0 {
		goto y
	}
	goto k
C:
	w = *(*float64)(unsafe.Add(a, uint32(r)))
	if t&-129 == 67 {
		aY = 0
		aZ = *(*int32)(unsafe.Add(a, _consts[0]))
		a0 = *(*int32)(unsafe.Add(a, uint32(aZ+base.I32_trunc_sat_f64_u(w))))
		j = base.B2i32(a0 != aY)
		goto h
	}
	if t == 4 {
		j = base.F64_ne(w, float64(0))
		goto h
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(w) != 0)
	goto h
A:
	aj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	bT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	Fn857(m, b+2368, b+80, b+64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	u = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*uint8)(unsafe.Add(a, uint32(c)+2384)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+2376)) = ap
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto i
	}
	a3 = 0
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	if U == a3 {
		goto i
	}
	if uint32(l1) < uint32(U) {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[9]))
	V = int32(uint32(l1) >> 5)
	W = a4 + V&134217472 + V&224
	bV = *(*int64)(unsafe.Add(a, uint32(W)))
	bW = *(*int64)(unsafe.Add(a, uint32(W)+16))
	if bV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bW^-1) == 0 {
		goto i
	}
D:
	a5 = *(*int32)(unsafe.Add(a, _consts[10]))
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(l1)>>9)))) = uint8(a6)
i:
	if u&-129 != 67 {
		goto g
	}
	d = base.I32_trunc_sat_f64_u(ap)
	a7 = *(*int32)(unsafe.Add(a, _consts[27]))
	if a7 != d {
		goto E
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = a8
E:
	a9 = *(*int32)(unsafe.Add(a, _consts[29]))
	if a9 != d {
		goto F
	}
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = ba
F:
	bb = *(*int32)(unsafe.Add(a, _consts[31]))
	if bb != d {
		goto G
	}
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = bc
G:
	bd = *(*int32)(unsafe.Add(a, _consts[33]))
	if bd != d {
		goto H
	}
	be = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = be
H:
	bf = *(*int32)(unsafe.Add(a, _consts[35]))
	if bf != d {
		goto I
	}
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = bg
I:
	bh = *(*int32)(unsafe.Add(a, _consts[37]))
	if bh != d {
		goto J
	}
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = bi
J:
	bj = *(*int32)(unsafe.Add(a, _consts[39]))
	if bj != d {
		goto K
	}
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = bk
K:
	bl = *(*int32)(unsafe.Add(a, _consts[41]))
	if bl != d {
		goto L
	}
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = bm
L:
	goto g
	goto g
}
func Fn223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, b, Z, aa, w, q, x, ab, ac, ad, ae, af, y, k, ag, e int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var z, f, ax, ay, az, A, aA, aB, B, C, r, l, aC, aD, aE, i int32
	var n, D, aF, E, aG, s, F, G, aH, aI, H, aJ, aK int32
	var g, I, j, aL, aM, J, K, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, h, a3, a4, a5, a6, L, N, a7, O int64
	var a8, a9, ba, bb, bc, P, Q, R, S, T, o, U, V, bd, t, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, u int64
	var W, p, c, X, bo, d, bp, bq, v float64
	Y = m.G0
	b = Y - 2432
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+352)) < 131073 {
		goto g
	}
	Fn475(m, b+352)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	w = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	W = float64(0)
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = I
	p = W
	c = W
o:
	if x == 72 {
		goto p
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
	Fn1309(m, b+2416, b+240)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	J = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = X
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = K
	if J != K {
		goto q
	}
	if base.F64_lt(c, X) != 0 {
		goto h
	}
i:
	if j&-129 != 67 {
		goto j
	}
	e = base.I32_trunc_sat_f64_u(p)
	ah = *(*int32)(unsafe.Add(a, _consts[27]))
	if ah != e {
		goto r
	}
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = ai
r:
	aj = *(*int32)(unsafe.Add(a, _consts[29]))
	if aj != e {
		goto s
	}
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = ak
s:
	al = *(*int32)(unsafe.Add(a, _consts[31]))
	if al != e {
		goto t
	}
	am = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = am
t:
	an = *(*int32)(unsafe.Add(a, _consts[33]))
	if an != e {
		goto u
	}
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = ao
u:
	ap = *(*int32)(unsafe.Add(a, _consts[35]))
	if ap != e {
		goto v
	}
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = aq
v:
	ar = *(*int32)(unsafe.Add(a, _consts[37]))
	if ar != e {
		goto w
	}
	as = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = as
w:
	at = *(*int32)(unsafe.Add(a, _consts[39]))
	if at != e {
		goto x
	}
	au = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = au
x:
	av = *(*int32)(unsafe.Add(a, _consts[41]))
	if av != e {
		goto j
	}
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = aw
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2432
	return
a:
	return
b:
	B = 72
	C = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[3]))))
	r = w * 12
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	if uint32(aC) <= uint32(l) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = l + C
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(l)>>4)))) = uint8(B)
	i = l
z:
	n = q + i
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	bb = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	D = b + 80
	d = *(*float64)(unsafe.Add(a, uint32(D)))
	P = *(*int64)(unsafe.Add(a, uint32(D)+8))
	Q = P + -1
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
	R = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(R) {
		goto B
	}
	S = R
C:
	o = S
k:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	H = aI + i
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	if o == 0 {
		goto D
	}
	U = o
E:
	*(*int64)(unsafe.Add(a, uint32(H+aH)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(i)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	bd = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	Fn1233(m, b+2416, b+64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	be = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	if j&4294967167 != 67 {
		goto F
	}
	if t&4294967167 != 67 {
		goto d
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	Fn2088(m, b+2416, b+16, b)
	a = m.M
G:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	bq = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	u = bn
	v = bq
H:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = v
	j = u
	p = v
	c = base.F64_add(c, float64(1))
	goto o
I:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto l
	}
	f = base.I32_trunc_sat_f64_u(c)
J:
	if 2147483646 < uint32(f) {
		goto m
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(ax) <= uint32(f) {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(ay) <= uint32(f) {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = *(*int64)(unsafe.Add(a, uint32(q+az+f<<3)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = h
f:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	if base.I32_wrap_i64(N) != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(y)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	Fn1096(m, b+288, b+96, f)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
L:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	goto b
p:
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = base.I32_trunc_sat_f64_u(bo)
	k = q + y
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(c, base.F64_convert_i32_u(ag)) != 0 {
		goto I
	}
	goto i
h:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = c
	if x&-129 != 67 {
		goto M
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	Fn698(m, b+2416, b+160, b+144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	goto b
q:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aQ
	ac = Fn2107(m, b+224, b+208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != -1 {
		goto i
	}
	goto h
M:
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	Fn1302(m, b+2416, b+192, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	goto b
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto N
	}
	z = 0
O:
	f = z
	goto J
N:
	z = -1
	goto O
e:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = L
	goto f
m:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	Fn1302(m, b+304, b+128, b+112)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
K:
	if h&4398046511104 != 0 {
		A = b + 2416
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
y:
	aE = Fn2005(m, C, B)
	a = m.M
	i = aE
	goto z
c:
	o = P<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto k
A:
	if base.F64_ge(d, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
P:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	G = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
Q:
	o = base.I64_extend_i32_u(G) | -2212217395085312
	goto k
B:
	S = 9221120237041090560
	goto C
n:
	aF = 0
	E = Fn1983(m, aF, 4)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	s = E + aG
	T = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(s))) = base.F64_lt(d, float64(0))
	if uint64(T) < 4294967296 {
		goto R
	}
	F = 2
S:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = F
	G = E
	goto Q
R:
	F = 1
	goto S
D:
	U = -2243003720663040
	goto E
d:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	Fn857(m, b+2416, b+48, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto G
F:
	if j != 1 {
		goto d
	}
	if t != 1 {
		goto d
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+288))
	u = 1
	v = base.F64_add(p, bp)
	goto H
}
func Fn228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var au, b, av, aw, A, i, r, ax, ay, az, aA, f, s, aB, aC, aD int32
	var j, aE, B, C, D, E, F, t, k, aF, aG, aH, g, l, G, aI int32
	var H, aJ, u, I, J, aK, aL, K, aM, aN, aO, L, aP, aQ, aR, aS int32
	var N, O, aT, aU, P, Q, R, v, n, aV, aW, aX, h, o, S, aY int32
	var T, aZ, w, U, V, a0, a1, W, a2, a3, a4, a5 int32
	var e, a6, a7, X, a8, a9, Y, ba, bb, x, bc, bd, be, Z, aa, ab int64
	var ac, ad, p, ae, af, bf, bg, bh, bi, bj, bk, bl, ag, bm, bn, bo int64
	var bp, bq, y, br, bs, bt, bu, ah, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, ai, aj, ak, al, am, q, an, ao, bE, bF, bG, bH, bI, ap, bJ int64
	var bK, bL, bM, bN int64
	var bO, aq, ar, as, at, z, bP, c, bQ, bR, bS, d, bT float64
	au = m.G0
	b = au - 4560
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(av-(b+432)) < 131073 {
		goto g
	}
	Fn475(m, b+432)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a7
	A = b + 320
	i = 0
	X = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if X&-129 == 67 {
		goto o
	}
	f = 0
b:
	if f == 0 {
		goto p
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
q:
	m.G0 = b + 4560
	return
a:
	return
h:
	Fn2003(m, 42, 73624)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(Y+-1) {
		goto r
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l5)))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto i
	}
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	if y != 7 {
		goto s
	}
	bR = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bR) == 0 {
		goto h
	}
s:
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	Fn366(m, b+2512, l1, b+176)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bu
	if 33030144 <= uint32(b+2512) {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aR-(b+2512)) < 131073 {
		goto j
	}
	Fn475(m, b+2512)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
j:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	O = N + l1
	bS = *(*float64)(unsafe.Add(a, uint32(O)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = bS
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(O)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	Fn2112(m, b+2480, b+160, 86240, 1089792)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bB
	Fn1301(m, b+400, b+144, b+128, b+112)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if base.I32_wrap_i64(y) != 72 {
		goto t
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	Q = 72
	R = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[3]))))
	v = P * 12
	n = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	if uint32(aV) <= uint32(n) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4]))) = n + R
	aW = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(n)>>4)))) = uint8(Q)
	h = n
v:
	o = N + h
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	bC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bD
	S = b + 32
	d = *(*float64)(unsafe.Add(a, uint32(S)))
	ai = *(*int64)(unsafe.Add(a, uint32(S)+8))
	aj = ai + -1
	if 3 < uint64(aj) {
		goto d
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	ak = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ak) {
		goto x
	}
	al = ak
y:
	q = al
k:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	W = a1 + h
	*(*int32)(unsafe.Add(a, uint32(W))) = 1
	if q == 0 {
		goto z
	}
	an = q
A:
	*(*int64)(unsafe.Add(a, uint32(W+a0)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(h)
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	Fn670(m, b+2512, b+16, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto q
o:
	bO = *(*float64)(unsafe.Add(a, uint32(A)))
	r = base.I32_trunc_sat_f64_u(bO)
	if i == r {
		f = 1
		goto b
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*int32)(unsafe.Add(a, uint32(ay+r)))
	if az != i {
		goto C
	}
	if X == 195 {
		goto D
	}
	aA = Fn2093(m, i, r, i)
	a = m.M
	f = aA
	goto b
C:
	f = ax
	goto b
D:
	f = 1
	goto b
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aE != 72 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(l1)
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	C = B + l1
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(C)+512)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bc
	bP = *(*float64)(unsafe.Add(a, uint32(C)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bP
	D = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	E = 72
	F = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[3]))))
	t = D * 12
	k = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if uint32(aF) <= uint32(k) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4]))) = k + F
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(k)>>4)))) = uint8(E)
	g = k
G:
	l = B + g
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	bd = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	G = b + 224
	c = *(*float64)(unsafe.Add(a, uint32(G)))
	Z = *(*int64)(unsafe.Add(a, uint32(G)+8))
	aa = Z + -1
	if 3 < uint64(aa) {
		goto e
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto H
	}
	ab = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ab) {
		goto I
	}
	ac = ab
J:
	p = ac
l:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aL + g
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	if p == 0 {
		goto K
	}
	ae = p
L:
	*(*int64)(unsafe.Add(a, uint32(K+aK)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(g)
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bf
	Fn670(m, b+416, b+208, b+192)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
r:
	if Y == 0 {
		goto c
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bb
	s = b + 304
	x = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if x != 1 {
		goto M
	}
	as = *(*float64)(unsafe.Add(a, uint32(s)))
	at = float64(0)
	j = base.F64_gt(as, at) | base.F64_lt(as, at)
f:
	if j == 0 {
		goto c
	}
	goto i
M:
	z = *(*float64)(unsafe.Add(a, uint32(s)))
	if x&-129 == 67 {
		aB = 0
		aC = *(*int32)(unsafe.Add(a, _consts[0]))
		aD = *(*int32)(unsafe.Add(a, uint32(aC+base.I32_trunc_sat_f64_u(z))))
		j = base.B2i32(aD != aB)
		goto f
	}
	if x == 4 {
		j = base.F64_ne(z, float64(0))
		goto f
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(z) != 0)
	goto f
E:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bl
	Fn2112(m, b+384, b+288, 108552, 1267416)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	L = aO + l1
	bQ = *(*float64)(unsafe.Add(a, uint32(L)+504))
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(L)+512)))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bQ
	bn = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bo
	Fn1301(m, b+416, b+272, b+256, b+240)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto c
F:
	aH = Fn2005(m, F, E)
	a = m.M
	g = aH
	goto G
e:
	p = Z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto l
H:
	if base.F64_ge(c, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
O:
	p = base.I64_extend_i32_u(J) | -2212217395085312
	goto l
I:
	ac = 9221120237041090560
	goto J
m:
	aI = 0
	H = Fn1983(m, aI, 4)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	u = H + aJ
	ad = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(u))) = base.F64_lt(c, float64(0))
	if uint64(ad) < 4294967296 {
		goto P
	}
	I = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = I
	J = H
	goto O
P:
	I = 1
	goto Q
K:
	ae = -2243003720663040
	goto L
t:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	Fn2112(m, b+2512, b+96, 108552, 1267488)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bT
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	Fn1301(m, b+2512, b+80, b+64, b+48)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto B
u:
	aX = Fn2005(m, R, Q)
	a = m.M
	h = aX
	goto v
d:
	q = ai<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto k
w:
	if base.F64_ge(d, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
R:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	V = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
S:
	q = base.I64_extend_i32_u(V) | -2212217395085312
	goto k
x:
	al = 9221120237041090560
	goto y
n:
	aY = 0
	T = Fn1983(m, aY, 4)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	w = T + aZ
	am = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(w))) = base.F64_lt(d, float64(0))
	if uint64(am) < 4294967296 {
		goto T
	}
	U = 2
U:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = U
	V = T
	goto S
T:
	U = 1
	goto U
z:
	an = -2243003720663040
	goto A
}
func Fn229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a5, b, a6, a7, y, a8, a9, ba, p, U, k, bb, bc, c, V, z int32
	var bd, be, bf, W, X, Y, Z, A, bg, B, C, bh, bi, o, aa, D int32
	var bj, bk, bl, q, E, bm, bn, bo, r, ab, l, bp, bq, br, bs, ac int32
	var ad, ae, F, s, bt, bu, bv, i, t, af, bw, ag, bx, G, ah, ai int32
	var by, bz, aj, ak, bA, al, bB, H, am, an, bC, ao, ap, bD, aq, bE int32
	var I, ar, as, bF, at, bG, bH, bI, bJ int32
	var h, d, bK, bL, J, bM, bN, au, j, av, aw, bO, bP, bQ, bR, bS int64
	var ax, bT, bU, bV, bW, ay, bX, K, L, bY, bZ, N, O, b0, az, b1 int64
	var b2, b3, b4, b5, b6, b7, b8, aA, b9, ca, aB, aC, aD, aE, aF, u int64
	var aG, cb, cc, aH, aI, aJ, aK, aL, v, aM, cd, ce, aN, aO, aP, aQ int64
	var aR, w, aS, aT, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, aU int64
	var n, aV, aW, aX, P, cu, cv, cw, x, aY, aZ, a0, Q, R, a1, a2 float64
	var S, a3, T, a4, cx, cy, cz, cA, e, f, g float64
	a5 = m.G0
	b = a5 - 4544
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a6-(b+416)) < 131073 {
		goto k
	}
	Fn475(m, b+416)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
k:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	n = *(*float64)(unsafe.Add(a, uint32(l4)))
	d = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = n
	if 1 < uint64(d+-1) {
		goto w
	}
	aV = float64(0)
	if base.F64_gt(n, aV)|base.F64_lt(n, aV) == 1 {
		goto l
	}
	x = n
	ay = d
x:
	aY = float64(0)
	if base.F64_gt(x, aY)|base.F64_lt(x, aY) != 1 {
		R = x
		L = ay
		goto m
	}
y:
	if base.I32_wrap_i64(d) != 5 {
		goto z
	}
	a3 = float64(0)
A:
	T = a3
B:
	a4 = float64(0)
	if base.F64_gt(T, a4)|base.F64_lt(T, a4) != 1 {
		goto b
	}
C:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O == 0 {
		goto n
	}
	if O != 7 {
		goto D
	}
	cx = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(cx) == 0 {
		goto n
	}
D:
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	l = ab + l1
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b0
	cy = *(*float64)(unsafe.Add(a, uint32(l)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = cy
	if 33030144 <= uint32(b+2496) {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bp-(b+2496)) < 131073 {
		goto o
	}
	Fn475(m, b+2496)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
o:
	cz = *(*float64)(unsafe.Add(a, uint32(l)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = cz
	az = int64(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b1
	Fn2112(m, b+2464, b+224, 86240, 1089792)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	Fn1301(m, b+384, b+208, b+192, b+176)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+656)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b8
	cA = *(*float64)(unsafe.Add(a, uint32(l)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = cA
	if base.I32_wrap_i64(O) != 72 {
		goto E
	}
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	ad = 72
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[3]))))
	F = ac * 12
	s = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	bt = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5])))
	if uint32(bt) <= uint32(s) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4]))) = s + ae
	bu = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(s)>>4)))) = uint8(ad)
	i = s
G:
	t = ab + i
	aA = 3
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	af = b + 64
	e = *(*float64)(unsafe.Add(a, uint32(af)))
	aB = *(*int64)(unsafe.Add(a, uint32(af)+8))
	aC = aB + -1
	if uint64(aA) < uint64(aC) {
		goto e
	}
	switch base.I32_wrap_i64(aC) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto H
	}
	aD = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aD) {
		goto I
	}
	aE = aD
J:
	u = aE
p:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = bz + i
	*(*int32)(unsafe.Add(a, uint32(aj))) = 1
	if u == 0 {
		goto K
	}
	aG = u
L:
	*(*int64)(unsafe.Add(a, uint32(aj+by)+16)) = aG
	cb = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cc
	ak = b + 48
	f = *(*float64)(unsafe.Add(a, uint32(ak)))
	aH = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	aI = aH + -1
	if 3 < uint64(aI) {
		goto f
	}
	switch base.I32_wrap_i64(aI) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto M
	}
	aJ = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aJ) {
		goto N
	}
	aK = aJ
O:
	v = aK
q:
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = bC + i
	*(*int32)(unsafe.Add(a, uint32(ao))) = 2
	if v == 0 {
		goto P
	}
	aM = v
Q:
	*(*int64)(unsafe.Add(a, uint32(ao+8)+16)) = aM
	cd = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ce
	ap = b + 32
	g = *(*float64)(unsafe.Add(a, uint32(ap)))
	aN = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	aO = aN + -1
	if 3 < uint64(aO) {
		goto g
	}
	switch base.I32_wrap_i64(aO) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto R
	}
	aP = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aP) {
		goto S
	}
	aQ = aP
T:
	w = aQ
r:
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	at = bF + i
	*(*int32)(unsafe.Add(a, uint32(at))) = 3
	if w == 0 {
		goto U
	}
	aS = w
V:
	*(*int64)(unsafe.Add(a, uint32(at+16)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(t))) = 3
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(i)
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	ch = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	Fn670(m, b+2496, b+16, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
b:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	m.G0 = b + 4544
	return
a:
	return
n:
	Fn2003(m, 42, 73624)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = L
	if uint64(L+-1) <= 1 {
		T = R
		goto B
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bZ
	E = b + 240
	N = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if N != 1 {
		goto W
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(E)))
	a2 = float64(0)
	r = base.F64_gt(a1, a2) | base.F64_lt(a1, a2)
h:
	if r == 0 {
		goto b
	}
	goto C
X:
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bX
	D = b + 288
	K = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if K != 1 {
		goto Y
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(D)))
	a0 = float64(0)
	q = base.F64_gt(aZ, a0) | base.F64_lt(aZ, a0)
i:
	if q != 0 {
		goto y
	}
	R = n
	L = d
	goto m
l:
	U = base.I32_wrap_i64(d)
	if U != 33 {
		goto Z
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bN
	k = b + 336
	bb = 0
	bc = m.G0
	c = bc - 48
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	cu = *(*float64)(unsafe.Add(a, uint32(b+272)))
	z = V + base.I32_trunc_sat_f64_u(cu)
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if bd == bb {
		goto aa
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if be != 0 {
		goto ab
	}
aa:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = au
c:
	aw = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw
	bO = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bO
	W = base.I32_wrap_i64(aw)
	if W == 33 {
		goto ac
	}
	if W != 6 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665131079630323712
s:
	m.G0 = c + 48
	bR = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bS
	X = b + 256
	Y = 7648
	Z = 8
	ax = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if ax&-129 == 67 {
		goto ae
	}
	o = 0
d:
	aa = base.B2i32(o == 0)
af:
	x = base.F64_convert_i32_u(aa)
	ay = 2
	goto x
w:
	if d == 0 {
		goto b
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bL
	y = b + 304
	J = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if J != 1 {
		goto ag
	}
	aW = *(*float64)(unsafe.Add(a, uint32(y)))
	aX = float64(0)
	p = base.F64_gt(aW, aX) | base.F64_lt(aW, aX)
j:
	if p == 0 {
		goto X
	}
	goto l
ag:
	P = *(*float64)(unsafe.Add(a, uint32(y)))
	if J&-129 == 67 {
		a8 = 0
		a9 = *(*int32)(unsafe.Add(a, _consts[0]))
		ba = *(*int32)(unsafe.Add(a, uint32(a9+base.I32_trunc_sat_f64_u(P))))
		p = base.B2i32(ba != a8)
		goto j
	}
	if J == 4 {
		p = base.F64_ne(P, float64(0))
		goto j
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(P) != 0)
	goto j
Z:
	aa = base.B2i32(U != 6)
	goto af
ab:
	bf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j = *(*int64)(unsafe.Add(a, uint32(V+bf)))
	if j == 0 {
		av = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = av
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = av
		goto c
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
		goto c
	}
	if j&4398046511104 != 0 {
		Fn1984(m, c+32, j)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto c
ad:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665148671816368128
	goto s
ac:
	bP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bQ
	Fn1046(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	cv = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cv))
	goto s
ae:
	cw = *(*float64)(unsafe.Add(a, uint32(X)))
	A = base.I32_trunc_sat_f64_u(cw)
	if Y == A {
		o = 1
		goto d
	}
	bg = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	C = B + A
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if bh != Z {
		goto ah
	}
	if ax == 195 {
		goto ai
	}
	bi = Fn2093(m, Y, A, Z)
	a = m.M
	o = bi
	goto d
ah:
	o = bg
	goto d
ai:
	bT = *(*int64)(unsafe.Add(a, uint32(C+4)))
	bU = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[43])))
	bV = *(*int64)(unsafe.Add(a, uint32(C+4)))
	bW = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[43])))
	o = base.B2i32(bT == bU) & base.B2i32(bV == bW)
	goto d
Y:
	Q = *(*float64)(unsafe.Add(a, uint32(D)))
	if K&-129 == 67 {
		bj = 0
		bk = *(*int32)(unsafe.Add(a, _consts[0]))
		bl = *(*int32)(unsafe.Add(a, uint32(bk+base.I32_trunc_sat_f64_u(Q))))
		q = base.B2i32(bl != bj)
		goto i
	}
	if K == 4 {
		q = base.F64_ne(Q, float64(0))
		goto i
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0)
	goto i
W:
	S = *(*float64)(unsafe.Add(a, uint32(E)))
	if N&-129 == 67 {
		bm = 0
		bn = *(*int32)(unsafe.Add(a, _consts[0]))
		bo = *(*int32)(unsafe.Add(a, uint32(bn+base.I32_trunc_sat_f64_u(S))))
		r = base.B2i32(bo != bm)
		goto h
	}
	if N == 4 {
		r = base.F64_ne(S, float64(0))
		goto h
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(S) != 0)
	goto h
z:
	a3 = float64(1)
	goto A
E:
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cj
	Fn2112(m, b+352, b+160, 108552, 1253160)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	co = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cm
	cs = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ct
	Fn1941(m, b+2496, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
F:
	bv = Fn2005(m, ae, ad)
	a = m.M
	i = bv
	goto G
e:
	u = aB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto p
H:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
aj:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	ai = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ak:
	u = base.I64_extend_i32_u(ai) | -2212217395085312
	goto p
I:
	aE = 9221120237041090560
	goto J
t:
	bw = 0
	ag = Fn1983(m, bw, 4)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	G = ag + bx
	aF = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(G))) = base.F64_lt(e, float64(0))
	if uint64(aF) < 4294967296 {
		goto al
	}
	ah = 2
am:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ah
	ai = ag
	goto ak
al:
	ah = 1
	goto am
K:
	aG = -2243003720663040
	goto L
f:
	v = aH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto q
M:
	if base.F64_ge(f, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
an:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	an = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ao:
	v = base.I64_extend_i32_u(an) | -2212217395085312
	goto q
N:
	aK = 9221120237041090560
	goto O
u:
	bA = 0
	al = Fn1983(m, bA, 4)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	H = al + bB
	aL = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(H))) = base.F64_lt(f, float64(0))
	if uint64(aL) < 4294967296 {
		goto ap
	}
	am = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = am
	an = al
	goto ao
ap:
	am = 1
	goto aq
P:
	aM = -2243003720663040
	goto Q
g:
	w = aN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto r
R:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto g
	}
ar:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	as = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
as:
	w = base.I64_extend_i32_u(as) | -2212217395085312
	goto r
S:
	aQ = 9221120237041090560
	goto T
v:
	bD = 0
	aq = Fn1983(m, bD, 4)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	I = aq + bE
	aR = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(I))) = base.F64_lt(g, float64(0))
	if uint64(aR) < 4294967296 {
		goto at
	}
	ar = 2
au:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ar
	as = aq
	goto as
at:
	ar = 1
	goto au
U:
	aS = -2243003720663040
	goto V
}
func Fn248(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, R, S, T, U, V, v, W, i, X, Y, Z, c, aa, ab int32
	var ac, ad, ae, w, af, j, ag, ah, ai, d, aj, ak, al, am, an, x int32
	var ao, k, ap, aq, ar, e, as, at, au, av, aw, ax int32
	var y, ay, az, aA, aB, aC, aD, aE, l, aF, aG, n, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, o, aR, aS, p, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, q, a5, a6, r, a7, a8, a9, ba, bb, bc int64
	var bd, be, z int64
	var bf, bg, A, B, f, C, D, E, s, bh, F, G, g, H, I, J float64
	var t, bi, K, L, h, N, O, P, u float64
	Q = m.G0
	b = Q - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(R-(b+320)) < 131073 {
		goto h
	}
	Fn475(m, b+320)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	Fn2112(m, b+2368, b+288, 88112, 1102536)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aA
	*(*float64)(unsafe.Add(a, uint32(l1))) = bf
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	Fn2112(m, b+2368, b+272, 88128, 1102608)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if V != 7 {
		f = float64(0)
		goto i
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	v = base.I32_trunc_sat_f64_u(bg)
	if v == 0 {
		goto o
	}
	if v != 0 {
		goto p
	}
	A = float64(1)
q:
	f = A
i:
	C = float64(0)
	if base.F64_gt(f, C)|base.F64_lt(f, C) == 1 {
		goto j
	}
b:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	Fn2112(m, b+2368, b+176, 88144, 1102896)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if ae != 7 {
		g = float64(0)
		goto k
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	w = base.I32_trunc_sat_f64_u(bh)
	if w == 0 {
		goto r
	}
	if w != 0 {
		goto s
	}
	F = float64(1)
t:
	g = F
k:
	H = float64(0)
	if base.F64_gt(g, H)|base.F64_lt(g, H) == 1 {
		goto l
	}
c:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	Fn2112(m, b+2368, b+80, 89368, 1103184)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if an != 7 {
		h = float64(0)
		goto m
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	x = base.I32_trunc_sat_f64_u(bi)
	if x == 0 {
		goto u
	}
	if x != 0 {
		goto v
	}
	K = float64(1)
w:
	h = K
m:
	N = float64(0)
	if base.F64_gt(h, N)|base.F64_lt(h, N) == 1 {
		goto n
	}
d:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2384
	return
a:
	return
x:
	Fn2003(m, 42, 72808)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn2003(m, 42, 72808)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2003(m, 42, 72808)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	Fn2112(m, b+304, b+224, 88128, 1102752)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto z
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	Fn728(m, b+2368, b+208, 88128, b+192, 1102824, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
A:
	if l == 0 {
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	i = b + 240
	n = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if n != 1 {
		goto B
	}
	D = *(*float64)(unsafe.Add(a, uint32(i)))
	E = float64(0)
	c = base.F64_gt(D, E) | base.F64_lt(D, E)
e:
	if c == 0 {
		goto b
	}
	goto j
o:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	Fn2112(m, b+2368, b+256, 88128, 1102680)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	l = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = B
	if 1 < uint64(l+-1) {
		goto A
	}
	f = B
	goto i
p:
	A = float64(0)
	goto q
B:
	s = *(*float64)(unsafe.Add(a, uint32(i)))
	if n&-129 == 67 {
		X = 0
		Y = *(*int32)(unsafe.Add(a, _consts[0]))
		Z = *(*int32)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(s))))
		c = base.B2i32(Z != X)
		goto e
	}
	if n == 4 {
		c = base.F64_ne(s, float64(0))
		goto e
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(s) != 0)
	goto e
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	Fn2112(m, b+2368, b+128, 88144, 1103040)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	if aj == 0 {
		goto y
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	Fn728(m, b+2368, b+112, 88144, b+96, 1103112, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
C:
	if o == 0 {
		goto c
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	j = b + 144
	p = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if p != 1 {
		goto D
	}
	I = *(*float64)(unsafe.Add(a, uint32(j)))
	J = float64(0)
	d = base.F64_gt(I, J) | base.F64_lt(I, J)
f:
	if d == 0 {
		goto c
	}
	goto l
r:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	Fn2112(m, b+2368, b+160, 88144, 1102968)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	o = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = G
	if 1 < uint64(o+-1) {
		goto C
	}
	g = G
	goto k
s:
	F = float64(0)
	goto t
D:
	t = *(*float64)(unsafe.Add(a, uint32(j)))
	if p&-129 == 67 {
		ag = 0
		ah = *(*int32)(unsafe.Add(a, _consts[0]))
		ai = *(*int32)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(t))))
		d = base.B2i32(ai != ag)
		goto f
	}
	if p == 4 {
		d = base.F64_ne(t, float64(0))
		goto f
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(t) != 0)
	goto f
n:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	Fn2112(m, b+2368, b+32, 89368, 1103328)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	if as == 0 {
		goto x
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn728(m, b+2368, b+16, 89368, b, 1103400, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto d
E:
	if q == 0 {
		goto d
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	k = b + 48
	r = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if r != 1 {
		goto F
	}
	O = *(*float64)(unsafe.Add(a, uint32(k)))
	P = float64(0)
	e = base.F64_gt(O, P) | base.F64_lt(O, P)
g:
	if e == 0 {
		goto d
	}
	goto n
u:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	Fn2112(m, b+2368, b+64, 89368, 1103256)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	q = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = L
	if 1 < uint64(q+-1) {
		goto E
	}
	h = L
	goto m
v:
	K = float64(0)
	goto w
F:
	u = *(*float64)(unsafe.Add(a, uint32(k)))
	if r&-129 == 67 {
		ap = 0
		aq = *(*int32)(unsafe.Add(a, _consts[0]))
		ar = *(*int32)(unsafe.Add(a, uint32(aq+base.I32_trunc_sat_f64_u(u))))
		e = base.B2i32(ar != ap)
		goto g
	}
	if r == 4 {
		e = base.F64_ne(u, float64(0))
		goto g
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(u) != 0)
	goto g
}
func Fn298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, b, ah, ai, aj, ak, w, x, y, al, am, an, z, A, B, C int32
	var ao, ap, aq, ar, as, D, E, F, at, au, av, aw, ax, G, H, n int32
	var j, ay, az, aA, aB, k, aC, aD, l, I, J, K, L, c, aE, aF int32
	var N, aG, aH, d, aI, i, o, O, p, aJ, aK, aL, q, r, s, aM int32
	var aN, P, Q, aO, aP int32
	var e, aQ, aR, aS, aT, aU, R, S, aV, aW, aX, aY, aZ, T, a0, a1 int64
	var a2, a3, a4, U, a5, a6, a7, V, W, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, X, Y, bj, Z, bk, bl, bm int64
	var f, aa, t, ab, g, ac, u, ad, bn, h, ae, v, af, bo, bp, bq float64
	ag = m.G0
	b = ag - 4480
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ah-(b+352)) < 131073 {
		goto b
	}
	Fn475(m, b+352)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	Fn2112(m, b+336, b+224, 101816, 1188072)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if aS == 1 {
		w = b + 336
		goto d
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	Fn783(m, b+2432, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = b + 2432
d:
	f = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
f:
	if y&32 == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto h
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = 4680817262267990016
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	Fn672(m, b+304, b+192, b+176, 2012170045)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if aX == 1 {
		z = b + 304
		goto i
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	Fn783(m, b+2432, b+160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	z = b + 2432
i:
	g = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
k:
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	C = 128
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(B | C)
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	Fn728(m, b+320, b+144, 88488, b+C, 1188144, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
g:
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	Fn2112(m, b+2432, b+112, 90312, 1188216)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = U
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a5
	bn = *(*float64)(unsafe.Add(a, uint32(b)+336))
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	Fn2112(m, b+2432, b+96, 102008, 1188288)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	Fn2112(m, b+288, b+80, 101816, 1188360)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if ba == 1 {
		D = b + 288
		goto l
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	Fn783(m, b+2432, b+64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	D = b + 2432
l:
	h = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
n:
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	Fn2112(m, b+272, b+48, 102032, 1188432)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	Fn367(m, b+2432, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	bo = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	bp = *(*float64)(unsafe.Add(a, uint32(b)+304))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 33030144 <= uint32(b+2432) {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(av-(b+2432)) < 131073 {
		goto c
	}
	Fn475(m, b+2432)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	ax = 4
	G = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[3]))))
	n = G * 12
	j = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	if uint32(ay) <= uint32(j) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4]))) = j + H
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	aA = 7
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(j)>>4)))) = uint8(aA)
	k = j
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aD + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(ax)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aC)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	I = k + 16
	J = 2147483647
	if uint32(I) < uint32(J) {
		goto q
	}
	K = J
r:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = K
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = L + base.I32_trunc_sat_f64_u(bq)
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bh)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bp
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bn
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_s(F | 12)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bo
	aF = 4
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aF)
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[45])))
	if N != 0 {
		goto s
	}
	aG = 0
	aH = m.G0
	d = aH - 32
	m.G0 = d
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[46])))
	o = Fn2073(m, i, i)
	a = m.M
	O = i << 3
	if O == aG {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*int32)(unsafe.Add(a, uint32(p+o)+4))
	base.MemoryCopy(m, p+aJ, p+102072, O)
t:
	if i < 1 {
		goto u
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	q = 102072
	r = aK
	s = aL
v:
	X = *(*int64)(unsafe.Add(a, uint32(s+q)))
	if X&-8796093022208 != -1618481116086272 {
		P = s
		goto w
	}
	aM = Fn2082(m, base.I32_wrap_i64(X))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aM)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Y
	bj = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bj
	Fn2079(m, o, r, d)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	P = aN
w:
	Q = r + 1
	if i != Q {
		q = q + 8
		r = Q
		s = P
		goto v
	}
u:
	m.G0 = d + 32
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(o)
	bk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn1004(m, b+2400, b+16, 1058328, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
x:
	m.G0 = b + 4480
	return
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		x = 0
		goto y
	}
	aa = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aa)), f)
	if base.F64_lt(t, float64(0)) != 0 {
		goto z
	}
	ab = t
A:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
y:
	y = x
	goto f
z:
	ab = base.F64_add(t, aa)
	goto A
h:
	Fn2003(m, 42, 72808)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		A = 0
		goto B
	}
	ac = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ac)), g)
	if base.F64_lt(u, float64(0)) != 0 {
		goto C
	}
	ad = u
D:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
B:
	B = A
	goto k
C:
	ad = base.F64_add(u, ac)
	goto D
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		E = 0
		goto E
	}
	ae = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ae)), h)
	if base.F64_lt(v, float64(0)) != 0 {
		goto F
	}
	af = v
G:
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(af))
E:
	F = E
	goto n
F:
	af = base.F64_add(v, ae)
	goto G
o:
	aB = Fn2005(m, H, 7)
	a = m.M
	k = aB
	goto p
q:
	K = I
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(N)
	goto x
}
func Fn304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, b, ae, af, g, r, s, o, h, ag, ah, ai, aj, d, ak, t int32
	var al, u, am, i, an, v, ao, w, x, ap, aq, ar, as, y, z, A int32
	var p, j, at, au, av, f, k, B, aw, C, ax, q, D, E, ay, az int32
	var F, aA, aB, aC, aD, aE, aF, G, aG, aH, H, aI, aJ, aK, aL, aM int32
	var aN, I, aO, aP, J, aQ, K, aR, aS, aT, L, aU, N, aV, aW, aX int32
	var c, O, aY, aZ, a0, a1, a2, a3, P, Q, R, S, T, l, U, V int64
	var a4, a5, a6, a7, a8, W, X, a9, ba, bb, bc, bd, be, Y, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var Z, n, bx, by, bz, aa, bA, ab int64
	var bB, e, bC, bD, ac, bE, bF, bG, bH float64
	ad = m.G0
	b = ad - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ae-(b+464)) < 131073 {
		goto e
	}
	Fn475(m, b+464)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[3]))))
	o = r * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if uint32(ag) <= uint32(h) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4]))) = h + s
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = 37
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(h)>>4)))) = uint8(ai)
	d = h
k:
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ak+d))) = l1
	t = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	u = al + d + t
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(t)
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(am+d)+4)) = 1
	i = g + d
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = bB
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(O)
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto c
	}
	an = 0
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	if v == an {
		goto c
	}
	if uint32(d) < uint32(v) {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, _consts[9]))
	w = int32(uint32(d) >> 5)
	x = ao + w&134217472 + w&224
	aY = *(*int64)(unsafe.Add(a, uint32(x)))
	aZ = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if aY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(aZ^-1) == 0 {
		goto c
	}
l:
	ap = *(*int32)(unsafe.Add(a, _consts[10]))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(d)>>9)))) = uint8(aq)
c:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a1
	Fn2112(m, b+448, b+288, 87952, 1144080)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if as != 72 {
		goto m
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	z = 72
	A = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[3]))))
	p = y * 12
	j = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	at = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	if uint32(at) <= uint32(j) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4]))) = j + A
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(j)>>4)))) = uint8(z)
	f = j
o:
	k = g + f
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	B = b + 208
	e = *(*float64)(unsafe.Add(a, uint32(B)))
	P = *(*int64)(unsafe.Add(a, uint32(B)+8))
	Q = P + -1
	if 3 < uint64(Q) {
		goto d
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto p
	}
	R = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(R) {
		goto q
	}
	S = R
r:
	l = S
f:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	F = az + f
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	if l == 0 {
		goto s
	}
	U = l
t:
	*(*int64)(unsafe.Add(a, uint32(F+ay)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(f)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	Fn670(m, b+336, b+192, b+176)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
u:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	Fn2112(m, b+336, b+160, 87952, 1144152)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	bf = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bf
	if base.I32_wrap_i64(Y) != 72 {
		goto v
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aE = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(bC))))
	G = 1
	ac = base.F64_convert_i32_u(aE)
w:
	if G == 0 {
		goto b
	}
	if base.F64_ne(ac, float64(1)) != 0 {
		goto b
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bm
	Fn2112(m, b+416, b+128, 87968, 1144224)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	aH = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+416))
	H = 0
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(base.B2i32(aH != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bE) != H))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if aI == H {
		goto x
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	Fn728(m, b+336, b+112, 87928, b+96, 1144296, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	Fn2112(m, b+336, b+80, 88856, 1144368)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if aL != 7 {
		goto g
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(bF) != 0 {
		goto g
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	Fn2112(m, b+336, b+64, 73776, 1144440)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if bv != 1 {
		goto h
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_ne(bG, float64(10)) != 0 {
		goto h
	}
g:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	I = g + aN
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(I)+2928)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bw
	bH = *(*float64)(unsafe.Add(a, uint32(I)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bH
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[19]))
	J = Fn1983(m, aO, 6)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	K = J + aQ
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(K))) = aP + 264
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(J)
	Z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Z
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	bx = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	Fn1301(m, b+336, b+48, b+32, b+16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
b:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = b + 2512
	return
a:
	return
j:
	aj = Fn2005(m, s, 37)
	a = m.M
	d = aj
	goto k
m:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	Fn2112(m, b+432, b+272, 108552, 1258344)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	Fn1301(m, b+336, b+256, b+240, b+224)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto u
n:
	av = Fn2005(m, A, z)
	a = m.M
	f = av
	goto o
d:
	l = P<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
p:
	if base.F64_ge(e, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
y:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	E = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
z:
	l = base.I64_extend_i32_u(E) | -2212217395085312
	goto f
q:
	S = 9221120237041090560
	goto r
i:
	aw = 0
	C = Fn1983(m, aw, 4)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	q = C + ax
	T = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(q))) = base.F64_lt(e, float64(0))
	if uint64(T) < 4294967296 {
		goto A
	}
	D = 2
B:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = D
	E = C
	goto z
A:
	D = 1
	goto B
s:
	U = -2243003720663040
	goto t
v:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bh
	Fn1309(m, b+336, b+144)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+344))
	bD = *(*float64)(unsafe.Add(a, uint32(b)+336))
	G = base.B2i32(bi == 1)
	ac = bD
	goto w
x:
	Fn2003(m, 42, 72808)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[19]))
	L = Fn1983(m, aS, 6)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	N = L + aU
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(N))) = aT + 265
	aa = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(L)
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	bA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = bA
	Fn293(m, b+336, aV, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, g, U, V, W, d, X, Y, Z int32
	var c, aa, ab, ac, ad, ae, af, j, k, ag, ah, l, ai, n, o, e int64
	var aj, ak, p, q, f, al, am, an, ao, ap, aq, r, ar, s, t, as int64
	var at, au, av, aw, ax, ay, az, u, v, aA, aB, aC, aD, w, aE, aF int64
	var h, aG, aH, aI, aJ, x int64
	var aK, aL, y, z, A, B, i float64
	C = m.G0
	b = C - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+528)) < 131073 {
		goto d
	}
	Fn475(m, b+528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	Fn2112(m, b+496, b+336, 101048, 1205856)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	Fn2112(m, b+416, b+320, 101064, 1205928)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	Fn2112(m, b+416, b+304, 88016, 1206000)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	ai = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ai
	if l != 1 {
		goto f
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_eq(aK, float64(0)) != 0 {
		goto g
	}
f:
	n = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	Fn1301(m, b+416, b+288, b+272, b+256)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
g:
	p = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	Fn1301(m, b+416, b+240, b+224, b+208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	Fn306(m, b+416, b+192)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	Fn2112(m, b+416, b+176, 87968, 1206072)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ar
	if base.I32_wrap_i64(r) != 7 {
		goto h
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(aL) == 0 {
		goto i
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N == 0 {
		goto j
	}
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	t = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	Fn728(m, b+464, b+160, 73776, b+144, 1206144, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	Fn2112(m, b+448, b+128, 87968, 1206432)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	Fn294(m, b+416, b+112, b+96)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2576
	return
a:
	return
k:
	Fn2003(m, 42, 72808)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2003(m, 42, 72808)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto k
	}
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	v = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn728(m, b+464, b+80, 73776, b+64, 1206504, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	Fn2112(m, b+448, b+48, 100776, 1206576)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(w+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+448))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto b
	}
e:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn728(m, b+432, b+16, 100760, b, 1206648, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
l:
	if w == 0 {
		goto e
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	g = b + 32
	h = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if h != 1 {
		goto m
	}
	A = *(*float64)(unsafe.Add(a, uint32(g)))
	B = float64(0)
	d = base.F64_gt(A, B) | base.F64_lt(A, B)
c:
	if d != 0 {
		goto b
	}
	goto e
m:
	i = *(*float64)(unsafe.Add(a, uint32(g)))
	if h&-129 == 67 {
		U = 0
		V = *(*int32)(unsafe.Add(a, _consts[0]))
		W = *(*int32)(unsafe.Add(a, uint32(V+base.I32_trunc_sat_f64_u(i))))
		d = base.B2i32(W != U)
		goto c
	}
	if h == 4 {
		d = base.F64_ne(i, float64(0))
		goto c
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) != 0)
	goto c
}
func Fn326(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, U, V, W, j, X, Y, Z, d, aa, ab, ac, ad, w, x int32
	var k, e, ae, af, ag, ah, c, ai, y, f, z, aj, ak, al, am, an int32
	var ao, ap, l, aq, ar, as, g, at, n, au, av, aw, h, ax, ay, az int32
	var aA, aB, aC int32
	var i, aD, aE, A, aF, aG, o, aH, aI, aJ, aK, B, C, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, D, E, aX, aY, aZ, a0, p int64
	var a1, a2, a3, q, a4, a5, r, a6, a7, a8, s, a9, ba, bb, bc, bd int64
	var be, bf, bg, F int64
	var G, H, I, J, t, bh, bi, K, L, N, O, u, P, Q, R, S float64
	var v float64
	T = m.G0
	b = T - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(U-(b+384)) < 131073 {
		goto h
	}
	Fn475(m, b+384)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
h:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	Fn2112(m, b+368, b+272, 88040, 1101816)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(A+-1) {
		goto k
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+368))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto i
	}
b:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 2432
	return
a:
	return
l:
	Fn2003(m, 42, 72808)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	Fn2112(m, b+352, b+240, 88064, 1101888)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if ab != 7 {
		goto b
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(bh) != 0 {
		goto b
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[3]))))
	k = w * 12
	e = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	if uint32(ae) <= uint32(e) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4]))) = e + x
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = 72
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(e)>>4)))) = uint8(ag)
	c = e
n:
	ai = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	f = y + c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	z = c + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	base.MemoryFill(m, y+z, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(ad+c))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(c)
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	Fn2112(m, b+288, b+224, 88096, 1101960)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	Fn2112(m, b+304, b+208, 88040, 1104120)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	Fn276(m, b+288, l1, b+192, b+176, b+160)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+288))
	am = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aW
	Fn2112(m, b+288, b+144, 85864, 1104192)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	Fn2112(m, b+288, b+128, 88112, 1104264)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	if am != 2 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(bi) == 0 {
		goto d
	}
o:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	Fn2112(m, b+288, b+112, 88144, 1104336)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a1
	if 1 < uint64(p+-1) {
		goto p
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+352))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto j
	}
c:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA == 0 {
		goto l
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	Fn728(m, b+288, b+48, 88096, b+32, 1104552, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
k:
	if A == 0 {
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	j = b + 256
	o = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if o != 1 {
		goto q
	}
	I = *(*float64)(unsafe.Add(a, uint32(j)))
	J = float64(0)
	d = base.F64_gt(I, J) | base.F64_lt(I, J)
e:
	if d == 0 {
		goto b
	}
	goto i
q:
	t = *(*float64)(unsafe.Add(a, uint32(j)))
	if o&-129 == 67 {
		X = 0
		Y = *(*int32)(unsafe.Add(a, _consts[0]))
		Z = *(*int32)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(t))))
		d = base.B2i32(Z != X)
		goto e
	}
	if o == 4 {
		d = base.F64_ne(t, float64(0))
		goto e
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(t) != 0)
	goto e
m:
	ah = Fn2005(m, x, 72)
	a = m.M
	c = ah
	goto n
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto r
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn728(m, b+288, b+16, 88064, b, 1104480, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
j:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	Fn2112(m, b+288, b+80, 89368, 1104408)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	if 1 < uint64(r+-1) {
		goto s
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+304))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) != 1 {
		goto c
	}
	goto d
p:
	if p == 0 {
		goto c
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	l = b + 96
	q = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if q != 1 {
		goto t
	}
	N = *(*float64)(unsafe.Add(a, uint32(l)))
	O = float64(0)
	g = base.F64_gt(N, O) | base.F64_lt(N, O)
f:
	if g == 0 {
		goto c
	}
	goto j
t:
	u = *(*float64)(unsafe.Add(a, uint32(l)))
	if q&-129 == 67 {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[0]))
		as = *(*int32)(unsafe.Add(a, uint32(ar+base.I32_trunc_sat_f64_u(u))))
		g = base.B2i32(as != aq)
		goto f
	}
	if q == 4 {
		g = base.F64_ne(u, float64(0))
		goto f
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(u) != 0)
	goto f
s:
	if r == 0 {
		goto c
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	n = b + 64
	s = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if s != 1 {
		goto u
	}
	R = *(*float64)(unsafe.Add(a, uint32(n)))
	S = float64(0)
	h = base.F64_gt(R, S) | base.F64_lt(R, S)
g:
	if h == 0 {
		goto c
	}
	goto d
u:
	v = *(*float64)(unsafe.Add(a, uint32(n)))
	if s&-129 == 67 {
		au = 0
		av = *(*int32)(unsafe.Add(a, _consts[0]))
		aw = *(*int32)(unsafe.Add(a, uint32(av+base.I32_trunc_sat_f64_u(v))))
		h = base.B2i32(aw != au)
		goto g
	}
	if s == 4 {
		h = base.F64_ne(v, float64(0))
		goto g
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(v) != 0)
	goto g
r:
	Fn2003(m, 42, 72808)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, b, O, P, n, f, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, o, p, q, k, h, ab, ac, ad, g, i, r, ae, s, af, l int32
	var t, u, ag, ah, v, ai, aj, ak int32
	var w, x, al, am, an, ao, ap, aq, ar, as, at, y, z, au, av, aw int64
	var ax, A, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, B, C, D, E, F, G, H, j, I, e, J, K, L, aO int64
	var c, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, d float64
	N = m.G0
	b = N - 4720
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(O-(b+608)) < 131073 {
		goto c
	}
	Fn475(m, b+608)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(l1)
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = w
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	f = n + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1040)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	aT = *(*float64)(unsafe.Add(a, uint32(f)+1032))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aT
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	Fn147(m, b+2672, l1, b+384, b+368)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if R != 7 {
		goto g
	}
	aU = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aU) == 0 {
		goto h
	}
g:
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	Fn2112(m, b+576, b+352, 89728, 1111824)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	Fn147(m, b+2672, l1, b+336, b+320)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	z = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = z
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = z
	Fn1314(m, b+2672, b+304, b+288)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ax
	aV = *(*float64)(unsafe.Add(a, uint32(f)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = aV
	A = int64(*(*uint8)(unsafe.Add(a, uint32(f)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	Fn2112(m, b+2656, b+272, 86240, 1089792)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	Fn1301(m, b+560, b+256, b+240, b+224)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	Fn147(m, b+2672, l1, b+208, b+192)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1056)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aJ
	aW = *(*float64)(unsafe.Add(a, uint32(f)+1048))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aW
	if 33030144 <= uint32(b+2672) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Y-(b+2672)) < 131073 {
		goto d
	}
	Fn475(m, b+2672)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	Fn147(m, b+2656, l1, b+176, b+160)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
		m.G0 = b + 4720
		return
	}
a:
	return
h:
	o = 72
	p = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[3]))))
	k = p * 12
	h = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	if uint32(ab) <= uint32(h) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4]))) = h + q
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(h)>>4)))) = uint8(o)
	g = h
j:
	i = n + g
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	B = 4645656529679155200
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	r = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(r)))
	D = *(*int64)(unsafe.Add(a, uint32(r)+8))
	E = D + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	F = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(F) {
		goto l
	}
	G = F
m:
	j = G
e:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	v = ah + g
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	if j == 0 {
		goto n
	}
	I = j
o:
	*(*int64)(unsafe.Add(a, uint32(v+ag)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	J = 4645656529679155200
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(g)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	aO = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	Fn241(m, b+592, b+128, b+112, b+96, b+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	aP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn752(m, b+464, b+64, b+48, b+32, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	Fn2001(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ad = Fn2005(m, q, o)
	a = m.M
	g = ad
	goto j
b:
	j = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
k:
	if base.F64_ge(d, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	u = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
q:
	j = base.I64_extend_i32_u(u) | -2212217395085312
	goto e
l:
	G = 9221120237041090560
	goto m
f:
	ae = 0
	s = Fn1983(m, ae, 4)
	a = m.M
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	l = s + af
	H = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l))) = base.F64_lt(d, float64(0))
	if uint64(H) < 4294967296 {
		goto r
	}
	t = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	u = s
	goto q
r:
	t = 1
	goto s
n:
	I = -2243003720663040
	goto o
}
func Fn486(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, S, T, U, V, q, r, W, X, Y, Z, aa, ab, s, t int32
	var u, l, h, ac, ad, ae, g, i, v, af, w, ag, n, x, y, ah int32
	var ai, z, aj, ak, al, am, an int32
	var d, ao, ap, aq, ar, A, as, at, au, av, B, aw, ax, ay, az, aA int64
	var aB, aC, aD, f, C, aE, aF, aG, aH, j, aI, aJ, aK, aL, aM, aN int64
	var D, E, F, G, H, k, I, e, J, aO, aP, aQ, K, L, aR, aS int64
	var aT, o, aU, aV, aW, aX, aY, aZ int64
	var N, O, P, Q, c, a0, p float64
	_, _ = W, X
	R = m.G0
	b = R - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(S-(b+592)) < 131073 {
		goto d
	}
	Fn475(m, b+592)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	ar = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	Fn657(m, b+576, b+352, b+336)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+576))
	A = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	if base.I32_wrap_i64(A) != 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto e
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	au = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	av = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	Fn657(m, b+576, b+320, b+304)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+576))
	B = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if B != 1 {
		goto i
	}
	q = base.F64_ne(O, float64(0))
	if q != 0 {
		goto b
	}
	if q != 0 {
		goto j
	}
	P = float64(0)
k:
	p = P
	o = 2
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if al == 0 {
		goto l
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	Fn660(m, b+384, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	m.G0 = b + 2640
	return
a:
	return
l:
	Fn2003(m, 42, 69368)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	W = 0
	aw = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aw
	X = 8
	ax = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	aC = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	Fn657(m, b+544, b+288, b+272)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	aE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	Fn1308(m, b+528, b+256, b+240, b+224, b+208)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	Fn1301(m, b+512, b+192, b+176, b+160)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	t = 72
	u = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[3]))))
	l = s * 12
	h = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	if uint32(ac) <= uint32(h) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4]))) = h + u
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(h)>>4)))) = uint8(t)
	g = h
n:
	i = ab + g
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	v = b + 144
	c = *(*float64)(unsafe.Add(a, uint32(v)))
	D = *(*int64)(unsafe.Add(a, uint32(v)+8))
	E = D + -1
	if 3 < uint64(E) {
		goto c
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto o
	}
	F = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(F) {
		goto p
	}
	G = F
q:
	k = G
g:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	z = ai + g
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	if k == 0 {
		goto r
	}
	I = k
s:
	*(*int64)(unsafe.Add(a, uint32(z+ah)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	aO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	Fn760(m, b+496, b+128, b+112, b+96, b+80)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	K = 4679501696605356032
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	Fn1303(m, b+384, b+64, b+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+392))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	p = a0
	o = aT
	goto f
i:
	if base.I32_wrap_i64(B) != 1 {
		goto b
	}
	r = base.I32_trunc_sat_f64_u(O)
	if r != 0 {
		goto b
	}
	if r != 0 {
		goto t
	}
	Q = float64(0)
u:
	p = Q
	o = 2
	goto f
j:
	P = float64(1)
	goto k
t:
	Q = float64(1)
	goto u
m:
	ae = Fn2005(m, u, t)
	a = m.M
	g = ae
	goto n
c:
	k = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto g
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
v:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	y = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
w:
	k = base.I64_extend_i32_u(y) | -2212217395085312
	goto g
p:
	G = 9221120237041090560
	goto q
h:
	af = 0
	w = Fn1983(m, af, 4)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	n = w + ag
	H = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(n))) = base.F64_lt(c, float64(0))
	if uint64(H) < 4294967296 {
		goto x
	}
	x = 2
y:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	y = w
	goto w
x:
	x = 1
	goto y
r:
	I = -2243003720663040
	goto s
}
func Fn572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, k, aa, ab, z, ac, ad, A, l, ae, af, B, ag, ah, C int32
	var ai, aj, ak, al, am, an, ao, ap int32
	var n, aq, ar, as, at, o, au, av, aw, ax, p, ay, az, aA, aB, q int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var r, aO, aP, D, E, F, s, aQ, aR, G, H, I, t, aS, aT, J float64
	var K, L, u, aU, aV, N, O, P, aW, aX, c, v, Q, R, g, aY float64
	var aZ, d, w, S, T, h, a0, a1, e, x, U, V, i, a2, a3, f float64
	var y, W, X, j, Y float64
	Z = m.G0
	b = Z - 240
	m.G0 = b
	k = 1
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(n) != k {
		z = k
		goto f
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	if n != 1 {
		goto g
	}
	D = r
	E = r
h:
	F = base.F64_sub(E, D)
	z = base.F64_ne(F, F)
f:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(o) != 1 {
		A = k
		goto i
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	if o != 1 {
		goto j
	}
	G = s
	H = s
k:
	I = base.F64_sub(H, G)
	A = base.F64_ne(I, I)
i:
	l = 1
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(p) != l {
		B = l
		goto l
	}
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	if p != 1 {
		goto m
	}
	J = t
	K = t
n:
	L = base.F64_sub(K, J)
	B = base.F64_ne(L, L)
l:
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(q) != 1 {
		C = l
		goto o
	}
	u = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	if q != 1 {
		goto p
	}
	N = u
	O = u
q:
	P = base.F64_sub(O, N)
	C = base.F64_ne(P, P)
o:
	if A|z|B|C != 0 {
		Y = math.Float64frombits(uint64(0x7ff8000000000000))
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai != 1 {
		goto s
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = aW
t:
	v = float64(0)
	if base.F64_gt(c, v)|base.F64_lt(c, v) != 1 {
		g = v
		goto b
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto u
	}
	g = c
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak != 1 {
		goto v
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = aY
w:
	w = float64(0)
	if base.F64_gt(d, w)|base.F64_lt(d, w) != 1 {
		h = w
		goto c
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto x
	}
	h = d
c:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am != 1 {
		goto y
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = a0
z:
	x = float64(0)
	if base.F64_gt(e, x)|base.F64_lt(e, x) != 1 {
		i = x
		goto d
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto A
	}
	i = e
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ao != 1 {
		goto B
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l4)))
	f = a2
C:
	y = float64(0)
	if base.F64_gt(f, y)|base.F64_lt(f, y) != 1 {
		j = y
		goto e
	}
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto D
	}
	j = f
e:
	Y = base.F64_add(base.F64_add(base.F64_mul(i, float64(1000)), base.F64_add(base.F64_mul(h, float64(60000)), base.F64_mul(g, float64(3.6e+06)))), j)
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 240
	return
g:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn783(m, b+224, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	aO = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn783(m, b+208, b+160)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		aP = *(*float64)(unsafe.Add(a, uint32(b)+208))
		D = aP
		E = aO
		goto h
	}
a:
	return
j:
	au = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	Fn783(m, b+224, b+144)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn783(m, b+208, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+208))
	G = aR
	H = aQ
	goto k
m:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	Fn783(m, b+224, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	aS = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn783(m, b+208, b+96)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+208))
	J = aT
	K = aS
	goto n
p:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	Fn783(m, b+224, b+80)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aU = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn783(m, b+208, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+208))
	N = aV
	O = aU
	goto q
s:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	Fn750(m, b+224, b+48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+224))
	c = aX
	goto t
u:
	Q = float64(0)
	R = base.F64_trunc(c)
	if base.F64_eq(R, Q) != 0 {
		g = Q
		goto b
	}
	g = R
	goto b
v:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	Fn750(m, b+224, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = aZ
	goto w
x:
	S = float64(0)
	T = base.F64_trunc(d)
	if base.F64_eq(T, S) != 0 {
		h = S
		goto c
	}
	h = T
	goto c
y:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	Fn750(m, b+224, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+224))
	e = a1
	goto z
A:
	U = float64(0)
	V = base.F64_trunc(e)
	if base.F64_eq(V, U) != 0 {
		i = U
		goto d
	}
	i = V
	goto d
B:
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	Fn750(m, b+224, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = a3
	goto C
D:
	W = float64(0)
	X = base.F64_trunc(f)
	if base.F64_eq(X, W) != 0 {
		j = W
		goto e
	}
	j = X
	goto e
}
func Fn584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, J, x, d, at, au, av, aw, K, L, ax, ay, y, N, az, aA int64
	var aB, O, aC, aD, aE, aF, P, aG, aH, aI, aJ, aK, aL, Q, l, aM int64
	var aN, aO, R, aP, aQ, S, n, aR, aS, aT, T int64
	var aU, b, aV, z, aW, aX, aY, aZ, U, o, a0, a1, V, a2, A, a3 int32
	var r, j, a4, e, W, a5, B, X, Y, C, Z, aa, a6, a7, a8, f int32
	var s, a9, g, ab, ba, D, ac, ad, E, ae, af, bb, bc, bd, h, be int32
	var bf, ag, t, bg, bh, k, F, ah, ai, G, u, v, aj, w, H, I float64
	var ak, al, am, an, p, ao, bi, ap, aq, q, ar, bj, as, c float64
	_, _, _ = a0, a5, ba
	i = 0
	aU = m.G0
	b = aU - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV != 0 {
		goto r
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l3))) = J
r:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto i
	}
	if x != 7 {
		goto s
	}
	bf = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bf) == 0 {
		goto i
	}
s:
	z = base.I32_wrap_i64(x)
	if uint32(z+-1) < 2 {
		goto j
	}
	if z == 195 {
		goto j
	}
	if z != 67 {
		goto t
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	Fn1134(m, b+208, b+192, b+176, b+160)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
u:
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	Fn705(m, b+288, b+144)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto d
	}
	ag = float64(0)
	t = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_eq(t, ag) != 0 {
		c = ag
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY != 1 {
		goto v
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l3)))
	k = bg
w:
	F = float64(0)
	if base.F64_gt(k, F)|base.F64_lt(k, F) != 1 {
		u = F
		goto k
	}
	if base.F64_eq(base.F64_abs(k), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		G = k
		goto x
	}
	ah = float64(0)
	ai = base.F64_trunc(k)
	if base.F64_eq(ai, ah) != 0 {
		u = ah
		goto k
	}
	G = ai
x:
	if base.F64_eq(G, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto f
	}
	u = G
k:
	if base.F64_eq(u, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto y
	}
	v = u
z:
	if base.F64_lt(v, float64(0)) == 0 {
		w = v
		goto l
	}
	aj = base.F64_add(t, v)
	if base.F64_lt(aj, float64(0)) == 0 {
		w = aj
		goto l
	}
	w = float64(0)
l:
	if base.F64_lt(w, t) == 0 {
		goto f
	}
	H = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = base.I32_trunc_sat_f64_u(H)
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	o = base.I32_wrap_i64(y)
	a0 = base.B2i32(o&-129 == 67)
	I = w
A:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = I
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	az = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	aB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	Fn658(m, b+224, b+112, b+96)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto d
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+224))
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if O != 1 {
		goto B
	}
	if y != 1 {
		goto e
	}
	if base.F64_ne(ak, H) != 0 {
		goto e
	}
	c = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 304
	return
i:
	Fn2003(m, 42, 5024)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	goto u
d:
	return
v:
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	Fn750(m, b+288, b+128)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto d
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+288))
	k = bh
	goto w
f:
	c = float64(0)
	goto a
y:
	v = float64(0)
	goto z
e:
	al = *(*float64)(unsafe.Add(a, uint32(b)+224))
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if P != 1 {
		goto C
	}
	if y != 1 {
		goto g
	}
	if base.F64_ne(al, H) != 0 {
		goto g
	}
	c = float64(1)
	goto a
B:
	V = base.I32_wrap_i64(O)
	if V&-129 != 67 {
		goto D
	}
	if o&-129 == 67 {
		goto E
	}
D:
	if V != o {
		goto e
	}
	if base.I32_trunc_sat_f64_u(ak) != U {
		goto e
	}
	c = float64(1)
	goto a
E:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	a2 = Fn2095(m, b+80, b+64)
	a = m.M
	if a2 == 0 {
		goto e
	}
	c = float64(1)
	goto a
h:
	as = base.F64_add(I, float64(1))
	if base.F64_lt(as, t) != 0 {
		I = as
		goto A
	}
	goto f
g:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	r = b + 288
	j = b + 16
	a4 = m.G0
	e = a4 - 32
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(j)+8)))
	if Q == 1 {
		goto F
	}
	am = float64(0)
G:
	*(*float64)(unsafe.Add(a, uint32(r))) = am
	if Q != 1 {
		goto H
	}
	an = *(*float64)(unsafe.Add(a, uint32(j)))
	l = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	aM = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aO
	W = Fn2108(m, e+16, e)
	a = m.M
	if W != 2 {
		f = W
		goto b
	}
	a5 = base.B2i32(base.I32_wrap_i64(l) == 2)
	if base.I32_wrap_i64(l) == 2 {
		goto I
	}
	p = an
J:
	if base.I32_wrap_i64(l) == 2 {
		goto K
	}
	R = l
L:
	B = base.I32_wrap_i64(R)
	X = B & -129
	if X != 67 {
		goto m
	}
	if B != 1 {
		goto m
	}
	if base.F64_eq(p, float64(0)) != 0 {
		goto M
	}
	f = 0
b:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	if f != 0 {
		goto N
	}
	ao = float64(1)
O:
	*(*float64)(unsafe.Add(a, uint32(r))) = ao
H:
	m.G0 = e + 32
	bi = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_eq(bi, float64(0)) != 0 {
		goto h
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	s = b + 288
	a9 = m.G0
	g = a9 - 32
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	S = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if S == 1 {
		goto P
	}
	ap = float64(0)
Q:
	*(*float64)(unsafe.Add(a, uint32(s))) = ap
	if S != 1 {
		goto R
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)))
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = n
	aR = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aT
	ab = Fn2108(m, g+16, g)
	a = m.M
	if ab != 2 {
		h = ab
		goto c
	}
	ba = base.B2i32(base.I32_wrap_i64(n) == 2)
	if base.I32_wrap_i64(n) == 2 {
		goto S
	}
	q = aq
T:
	if base.I32_wrap_i64(n) == 2 {
		goto U
	}
	T = n
V:
	D = base.I32_wrap_i64(T)
	ac = D & -129
	if ac != 67 {
		goto n
	}
	if D != 1 {
		goto n
	}
	if base.F64_eq(q, float64(0)) != 0 {
		goto W
	}
	h = 0
c:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	if h != 0 {
		goto X
	}
	ar = float64(1)
Y:
	*(*float64)(unsafe.Add(a, uint32(s))) = ar
R:
	m.G0 = g + 32
	bj = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_eq(bj, float64(0)) != 0 {
		goto h
	}
	c = float64(1)
	goto a
C:
	A = base.I32_wrap_i64(P)
	if A&-129 != 67 {
		goto Z
	}
	if o&-129 == 67 {
		goto aa
	}
Z:
	if A != o {
		goto o
	}
	if base.I32_trunc_sat_f64_u(al) == U {
		c = float64(1)
		goto a
	}
o:
	if A != 1 {
		goto h
	}
	goto g
aa:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	a3 = Fn2095(m, b+48, b+32)
	a = m.M
	if a3 == 0 {
		goto o
	}
	c = float64(1)
	goto a
F:
	am = float64(1)
	goto G
I:
	p = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(an))
	goto J
p:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+aa)))
	f = base.B2i32(a8 == a6)
	goto b
m:
	C = 0
	if B != 1 {
		f = C
		goto b
	}
	if X != 67 {
		f = C
		goto b
	}
	if base.F64_ne(p, float64(0)) != 0 {
		f = C
		goto b
	}
	Z = base.I32_trunc_sat_f64_u(p)
	if Z != 0 {
		aa = Z
		goto p
	}
	f = 1
	goto b
K:
	R = 1
	goto L
M:
	Y = base.I32_trunc_sat_f64_u(p)
	if Y != 0 {
		aa = Y
		goto p
	}
	f = 1
	goto b
N:
	ao = float64(0)
	goto O
P:
	ap = float64(1)
	goto Q
S:
	q = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aq))
	goto T
q:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+af)))
	h = base.B2i32(bd == bb)
	goto c
n:
	E = 0
	if D != 1 {
		h = E
		goto c
	}
	if ac != 67 {
		h = E
		goto c
	}
	if base.F64_ne(q, float64(0)) != 0 {
		h = E
		goto c
	}
	ae = base.I32_trunc_sat_f64_u(q)
	if ae != 0 {
		af = ae
		goto q
	}
	h = 1
	goto c
U:
	T = 1
	goto V
W:
	ad = base.I32_trunc_sat_f64_u(q)
	if ad != 0 {
		af = ad
		goto q
	}
	h = 1
	goto c
X:
	ar = float64(0)
	goto Y
}
func Fn609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, i, c, O, P, Q, R, S, T, p, q, U, V, W, X, r int64
	var s, Y, Z, aa, ab, t, u, v, w, ac, ad, x, y, z, A, ae int64
	var af, j, B, C, ag, ah, ai, e, aj, ak, al, am, D, E, an, ao int64
	var ap, aq, F int64
	var ar, b, k, as, at, au, av, G, H, I, l, f, aw, ax, ay, g int32
	var n, J, K, L, az, aA, aB, aC, aD, N, aE, aF, aG, aH int32
	var aI, aJ, aK, o, aL, h float64
	d = 0
	ar = m.G0
	b = ar - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if i == d {
		goto c
	}
	if i != 7 {
		goto f
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		goto c
	}
f:
	k = base.I32_wrap_i64(i)
	if uint32(k+-1) < 2 {
		goto d
	}
	if k == 195 {
		goto d
	}
	if k != 67 {
		goto g
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Fn1134(m, b+432, b+320, b+304, b+288)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
h:
	S = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = T
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at == 6 {
		goto i
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_ne(aJ, float64(0)) != 0 {
		goto j
	}
	Fn2003(m, 42, 45280)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2003(m, 42, 45248)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2003(m, 42, 5024)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = R
	goto h
a:
	return
i:
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	H = 7
	I = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[3]))))
	l = G * 12
	f = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	if uint32(aw) <= uint32(f) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4]))) = f + I
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(f)>>4)))) = uint8(H)
	g = f
l:
	n = av + g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 281474976841728
	J = g + 16
	K = 2147483647
	if uint32(J) < uint32(K) {
		goto m
	}
	L = K
n:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(g)
	aK = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(aK, float64(0)) != 0 {
		goto o
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	q = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Fn675(m, b+512, b+224, b+208, b+192, 1512546099)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
p:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	u = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	v = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	ac = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	Fn675(m, b+512, b+176, b+160, b+144, -2091850227)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	x = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	Fn675(m, b+512, b+128, b+112, b+96, 378559351)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(j) != 7 {
		e = j
		h = o
		goto e
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		e = j
		h = o
		goto e
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	C = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = C
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	Fn661(m, b+496, b+80, b+64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+504))
	e = ai
	h = aL
e:
	N = base.I32_wrap_i64(e)
	if N != 5 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = h
b:
	D = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = E
	an = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn673(m, b+512, b+32, b+16, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 528
	return
k:
	ay = Fn2005(m, I, H)
	a = m.M
	g = ay
	goto l
m:
	L = J
	goto n
o:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	Y = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	Fn675(m, b+512, b+272, b+256, b+240, -1892672149)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = h
	if N&-129 == 67 {
		aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
		*(*int64)(unsafe.Add(a, uint32(b)+504)) = aj
		ak = *(*int64)(unsafe.Add(a, uint32(b)+512))
		*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	Fn576(m, b+496, b+48)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, b, k, R, e, u, S, T, l, n, c, U, aI, V, aJ, W int32
	var X, aK, aL, Y, aM, Z, aa, aN, aO, v, d, ab, o, f, w, ac int32
	var aP, ad, ae, aQ, aR, aS, af, aT, aU, x, aV, ag, ah, ai, aj, aW int32
	var ak, al, aX, aY, am, an, y int32
	var aZ, p, ao, z, g, ap, A, aq, ar, B, C, as, D, h, at, E float64
	var au, av, F, G, aw, H, i, ax, I, ay, az, J, K, a0, a1, aA float64
	var L, j, aB, N, aC, aD, O, P float64
	var Q, q, aE, a2, r, aF, a3, s, a4, a5, t, aG, a6 int64
	_, _, _, _, _ = aJ, aM, aP, aS, aW
	aH = m.G0
	b = aH - 160
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = base.I32_trunc_sat_f64_u(aZ)
	e = k + R
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u < 1 {
		goto b
	}
	S = l1 - l0
	p = base.F64_convert_i32_u(R)
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	T = 0
	l = T
	n = T
q:
	c = l
r:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = base.B2i32(Q == 195)
	V = base.B2i32(-1 < c) & aI
	if V != 0 {
		goto s
	}
	z = base.F64_convert_i32_s(U)
t:
	g = base.F64_convert_i32_s(c)
	aJ = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	if base.F64_gt(z, g) == 0 {
		goto c
	}
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		B = g
		goto d
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		W = 0
		goto u
	}
	ap = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ap)), g)
	if base.F64_lt(A, float64(0)) != 0 {
		goto v
	}
	aq = A
w:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aq))
u:
	B = base.F64_convert_i32_s(W)
d:
	X = k + base.I32_trunc_sat_f64_u(base.F64_add(B, p))
x:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	C = base.F64_convert_i32_u(aK)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = C
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	aE = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a2
	aL = Fn2108(m, b+112, b+96)
	a = m.M
	switch aL {
	case 0, 2:
		goto y
	default:
	}
z:
	d = c
	ab = 1
A:
	if d-l != S {
		goto f
	}
	if S < 1 {
		y = n
		goto a
	}
	o = l0
	f = l
	w = l0<<1 + k + 4
B:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q != 195 {
		goto C
	}
	if -1 < f {
		goto D
	}
C:
	H = base.F64_convert_i32_s(ac)
E:
	i = base.F64_convert_i32_s(f)
	aP = base.B2i32(f < 0)
	if f < 0 {
		goto g
	}
	if base.F64_gt(H, i) == 0 {
		goto g
	}
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) != 0 {
		J = i
		goto h
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		ad = 0
		goto F
	}
	ax = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ax)), i)
	if base.F64_lt(I, float64(0)) != 0 {
		goto G
	}
	ay = I
H:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ay))
F:
	J = base.F64_convert_i32_s(ad)
h:
	ae = k + base.I32_trunc_sat_f64_u(base.F64_add(J, p))
I:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	K = base.F64_convert_i32_u(aQ)
i:
	aR = *(*int32)(unsafe.Add(a, _consts[56]))
	if aR <= o {
		x = -1
		goto j
	}
	aS = 0
	a0 = *(*float64)(unsafe.Add(a, _consts[57]))
	af = base.I32_trunc_sat_f64_u(a0)
	a1 = *(*float64)(unsafe.Add(a, _consts[58]))
	if base.F64_eq(a1, float64(0)) != 0 {
		goto J
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(w+af))))
	x = aT
j:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(x)
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	aV = Fn2108(m, b+48, b+32)
	a = m.M
	switch aV {
	case 0, 2:
		goto f
	default:
	}
	ag = 1
	ah = o + ag
	if l1 == ah {
		y = n
		goto a
	}
	o = ah
	f = f + ag
	w = w + 2
	goto B
a:
	m.G0 = b + 160
	return y
b:
	y = -1
	goto a
K:
	d = v
	ab = 0
	goto A
s:
	ao = base.F64_convert_i32_s(U)
	if base.F64_lt(base.F64_convert_i32_u(c), ao) == 0 {
		z = ao
		goto t
	}
	X = e + c
	goto x
c:
	ar = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < 0 {
		C = ar
		goto e
	}
	if base.F64_le(z, g) != 0 {
		C = ar
		goto e
	}
	B = g
	goto d
v:
	aq = base.F64_add(A, ap)
	goto w
y:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if V != 0 {
		goto L
	}
	D = base.F64_convert_i32_s(Y)
M:
	h = base.F64_convert_i32_s(c)
	aM = base.B2i32(c < 0)
	if c < 0 {
		goto k
	}
	if base.F64_gt(D, h) == 0 {
		goto k
	}
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) != 0 {
		F = h
		goto l
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		Z = 0
		goto N
	}
	at = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), at)), h)
	if base.F64_lt(E, float64(0)) != 0 {
		goto O
	}
	au = E
P:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(au))
N:
	F = base.F64_convert_i32_s(Z)
l:
	aa = k + base.I32_trunc_sat_f64_u(base.F64_add(F, p))
Q:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	G = base.F64_convert_i32_u(aN)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = G
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	aF = 4633500329122463744
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	aO = Fn2108(m, b+80, b+64)
	a = m.M
	switch aO {
	case 0, 2:
		goto R
	default:
		goto z
	}
L:
	as = base.F64_convert_i32_s(Y)
	if base.F64_lt(base.F64_convert_i32_u(c), as) == 0 {
		D = as
		goto M
	}
	aa = e + c
	goto Q
k:
	av = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < 0 {
		G = av
		goto m
	}
	if base.F64_le(D, h) != 0 {
		G = av
		goto m
	}
	F = h
	goto l
O:
	au = base.F64_add(E, at)
	goto P
R:
	v = c + 1
	if v < u {
		c = v
		goto r
	}
	goto K
f:
	ai = 0
	if ab == ai {
		am = ai
		goto S
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = base.B2i32(d < 0)
	if d < 0 {
		goto T
	}
	if Q == 195 {
		goto U
	}
T:
	L = base.F64_convert_i32_s(aj)
V:
	j = base.F64_convert_i32_s(d)
	if d < 0 {
		goto n
	}
	if base.F64_gt(L, j) == 0 {
		goto n
	}
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) != 0 {
		O = j
		goto o
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ak = 0
		goto W
	}
	aB = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aB)), j)
	if base.F64_lt(N, float64(0)) != 0 {
		goto X
	}
	aC = N
Y:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aC))
W:
	O = base.F64_convert_i32_s(ak)
o:
	al = k + base.I32_trunc_sat_f64_u(base.F64_add(O, p))
Z:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	P = base.F64_convert_i32_u(aX)
p:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = P
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	aG = 4633500329122463744
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	aY = Fn2108(m, b+16, b)
	a = m.M
	am = base.B2i32(aY&-3 != 0)
S:
	an = d + 1
	if an < u {
		l = an
		n = am + n
		goto q
	}
	goto b
D:
	aw = base.F64_convert_i32_s(ac)
	if base.F64_lt(base.F64_convert_i32_u(f), aw) == 0 {
		H = aw
		goto E
	}
	ae = e + f
	goto I
g:
	az = math.Float64frombits(uint64(0x7ff8000000000000))
	if f < 0 {
		K = az
		goto i
	}
	if base.F64_le(H, i) != 0 {
		K = az
		goto i
	}
	J = i
	goto h
G:
	ay = base.F64_add(I, ax)
	goto H
J:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(k+(o+af)+4))))
	x = aU
	goto j
U:
	aA = base.F64_convert_i32_s(aj)
	if base.F64_lt(base.F64_convert_i32_u(d), aA) == 0 {
		L = aA
		goto V
	}
	al = e + d
	goto Z
n:
	aD = math.Float64frombits(uint64(0x7ff8000000000000))
	if d < 0 {
		P = aD
		goto p
	}
	if base.F64_le(L, j) != 0 {
		P = aD
		goto p
	}
	O = j
	goto o
X:
	aC = base.F64_add(N, aB)
	goto Y
}
func Fn710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, e, an, ao, H, ap, aq, I, ar, as, at, au, J, K, av, aw int64
	var ax, f, L, ay, az, aA, aB, aC, aD, aE, N, aF, aG, aH, O int64
	var aI, b, aJ, aK, P, aL, Q, R, aM, aN, aO, q, r, g, aP, aQ int32
	var S, aR, aS, k, aT, T, aU, U, aV, s, V, t, W, X, Y, aW int32
	var Z, l, aa, u, ab, aX, v, aY, aZ, a0, a1, ac, ad, a2, a3, a4 int32
	var ae, a5, n, h, o, w, x, y, af, ag, a6, a7, z, d, p, A int32
	var B, C, ah, ai, a8, a9, D, aj, ba, bb, bc, bd, be, bf int32
	var bg, bh, ak, al, bi, E, i, bj, F, bk, am, c, G, bl, bm, bn float64
	_ = aZ
	j = 0
	aI = m.G0
	b = aI - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	aJ = Fn2106(m, b+176, b+160)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	H = 4746794007244308480
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	aK = Fn2106(m, b+144, b+128)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	P = base.I32_wrap_i64(I)
	if I != e {
		goto n
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l2)))
	ak = bg
o:
	al = base.F64_trunc(ak)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = al
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	av = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	Q = Fn2108(m, b+96, b+80)
	a = m.M
	if Q != 2 {
		q = Q
		goto e
	}
	if K == 2 {
		goto d
	}
	if K&4294967167 != 67 {
		goto d
	}
	if base.F64_ne(al, float64(0)) != 0 {
		goto d
	}
	R = base.I32_trunc_sat_f64_u(bi)
	if R != 0 {
		goto p
	}
	q = 1
e:
	r = 1
	if base.B2i32(aK < r)&(base.B2i32(uint32(aJ) < 2)&base.B2i32(P == r))^r|base.B2i32(q == 0) != 0 {
		goto d
	}
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 72 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = aP + base.I32_trunc_sat_f64_u(E) + 12
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if a5 != 0 {
		G = i
		goto f
	}
b:
	n = base.I32_trunc_sat_f64_u(E)
	if base.F64_gt(i, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto g
	}
	h = base.I32_trunc_sat_f64_u(i)
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	w = o + n
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(x) <= uint32(h) {
		z = o
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(y) <= uint32(h) {
		z = o
		goto h
	}
	if uint32(x) < uint32(y) {
		goto s
	}
	af = y
t:
	ag = (af - h) << 3
	if ag == 0 {
		goto u
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	base.MemoryFill(m, o+a6+h<<3, int32(0), ag)
u:
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	z = a7
h:
	*(*int32)(unsafe.Add(a, uint32(z+n))) = h
c:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 256
	return
n:
	if P != 1 {
		goto v
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
w:
	bh = *(*float64)(unsafe.Add(a, uint32(b)+240))
	ak = bh
	goto o
v:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	Fn750(m, b+240, b+112)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		goto w
	}
a:
	return
x:
	Fn2003(m, 42, 3272)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aj = Fn615(m, b+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if aj == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+aj)+16)))
	if bc&8 != 0 {
		goto i
	}
	bl = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(bl, float64(0)) != 0 {
		goto c
	}
	Fn2003(m, 42, 3088)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if L != 1 {
		goto y
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	bk = *(*float64)(unsafe.Add(a, uint32(b)+240))
	c = bk
j:
	if base.F64_gt(c, float64(4.294967295e+09)) != 0 {
		goto k
	}
	if base.F64_lt(c, float64(0)) != 0 {
		goto k
	}
	if base.F64_eq(base.F64_trunc(c), c) != 0 {
		G = c
		goto f
	}
k:
	Fn2003(m, 45, 3064)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+R)))
	q = base.B2i32(aO == aM)
	goto e
q:
	aQ = 0
	S = *(*int32)(unsafe.Add(a, _consts[59]))
	if S == aQ {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&28)+uint32(_consts[60])))
	if int32(uint32(aR)>>(uint(g)%32))&1 == 0 {
		goto b
	}
	aS = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*int32)(unsafe.Add(a, uint32(k+S)))
	if aT == aS {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[61]))
	if T != 0 {
		U = T
		goto z
	}
	Fn1190(m, b+240)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, _consts[61]))
	U = aU
z:
	aV = *(*int32)(unsafe.Add(a, _consts[62]))
	s = base.I32_trunc_sat_f64_u(E)
	V = 2147483647
	if uint32(s) < uint32(V) {
		goto A
	}
	t = V
B:
	W = (int32(uint32(t)>>16) ^ t) * 2146121005
	X = (aV + -1) & (int32(uint32(W)>>15) ^ g ^ W)
	Y = *(*int32)(unsafe.Add(a, uint32(k+U+X<<2)))
	if Y == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[59]))
	Z = Y
	l = aW
	aa = X
C:
	u = k + l + Z<<4
	f = *(*int64)(unsafe.Add(a, uint32(u+-8)))
	if 18444492273895866367 < uint64(f) {
		goto D
	}
	v = l
	F = base.F64_reinterpret_i64(f)
l:
	if base.I32_trunc_sat_f64_u(F) != s {
		goto E
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(u+4))))
	if g == aY {
		ae = u
		goto r
	}
E:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[61]))
	a1 = *(*int32)(unsafe.Add(a, _consts[62]))
	ac = (a1 + -1) & (aa + 1)
	ad = *(*int32)(unsafe.Add(a, uint32(k+a0+ac<<2)))
	if ad != 0 {
		Z = ad
		l = v
		aa = ac
		goto C
	}
	goto b
A:
	t = s
	goto B
D:
	if f&4398046511104 != 0 {
		ab = b + 240
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		aX = *(*int32)(unsafe.Add(a, _consts[59]))
		bj = *(*float64)(unsafe.Add(a, uint32(b)+240))
		v = aX
		F = bj
		goto l
	}
	v = l
	F = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto l
y:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	Fn750(m, b+240, b+64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if L != 7 {
		c = am
		goto j
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	Fn750(m, b+240, b+48)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	c = am
	goto j
g:
	if base.F64_gt(i, float64(0)) != 0 {
		goto F
	}
	d = 0
G:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	A = p + n
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(B) <= uint32(d) {
		D = p
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(C) <= uint32(d) {
		D = p
		goto m
	}
	if uint32(B) < uint32(C) {
		goto H
	}
	ah = C
I:
	ai = (ah - d) << 3
	if ai == 0 {
		goto J
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	base.MemoryFill(m, p+a8+d<<3, int32(0), ai)
J:
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	D = a9
m:
	*(*int32)(unsafe.Add(a, uint32(D+n))) = d
	goto c
s:
	af = x
	goto t
F:
	d = -1
	goto G
H:
	ah = B
	goto I
i:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = G
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn691(m, b+240, b+16, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_eq(bm, G) != 0 {
		goto c
	}
	bn = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(bn, float64(0)) != 0 {
		goto x
	}
	goto c
	goto c
}
func Fn721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ck, cl, l, f, c, b, A, cm, ae, aT, n, B, aU, P, cn, o int32
	var C, co, cp, cq, af, cr, Q, ag, p, cs, ct, cu, cv, cw, ah, cx int32
	var cy, cz, cA, aV, R, ai, q, cB, cC, cD, cE, cF, r, D, cG, cH int32
	var cI, aj, cJ, S, ak, s, cK, cL, cM, cN, cO, al, cP, cQ, cR, cS int32
	var E, aW, d, aX, aY, aZ, a0, a1, F, G, a2, a3, cT, a4, cU, a5 int32
	var a6, cV, a7, a8, cW, cX, cY, a9, g, am, an, cZ, ao, ba, ap, h int32
	var t, c0, c1, aq, c2, bb, bc, ar, bd, H, be, bf, bg, bh, bi, c3 int32
	var bj, bk, I, bl, bm, as, at, c4, u, J, c5, c6, c7, au, c8, T int32
	var av, v, c9, da, db, dc, dd, aw, de, df, dg, dh, bn, U, ax, w int32
	var di, dj, dk, dl, dm, x, K, dn, do, dp, ay, dq, V, az, y, dr int32
	var ds, dt, du, dv, aA, dw, dx, dy, dz, L, bo, e, bp, dA, bq, dB int32
	var dC, dD, dE, br, bs, dF, bt, W, dG, aB, aC, X, bu, bv, dH, Y int32
	var aD, Z, dI, bw, N, bx, by, dJ, bz, bA, dK, bB, aE, dL, dM, dN int32
	var bC, bD, dO, bE, bF, dP, dQ, dR, bG, bH, dS, dT, aF, dU, dV, dW int32
	var aG, dX, dY, bI, dZ, d0, d1, i, z int32
	var d2, d3, j, k, d4, O float64
	var d5, d6, bJ, aH, d7, d8, bK, bL, aI, bM, aJ, bN, bO, aa, bP, bQ int64
	var bR, d9, ea, eb, bS, aK, ec, ed, bT, bU, aL, bV, aM, bW, bX, ab int64
	var bY, bZ, b0, ee, ef, eg, eh, ei, ej, ek, b1, aN, el, em, b2, b3 int64
	var aO, b4, aP, b5, b6, ac, b7, b8, b9, en, eo, ep, ca, aQ, eq, er int64
	var cb, cc, aR, cd, aS, ce, cf, ad, cg, ch, ci, es, et, eu, cj, ev int64
	var ew int64
	_, _, _, _, _, _, _, _, _, _, _, _ = cp, cx, cA, cH, cP, cS, c6, de, dh, do, dw, dz
	ck = 0
	cl = m.G0
	l = cl - 32
	m.G0 = l
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d2 = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = base.I32_trunc_sat_f64_u(d2)
	b = f + c
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if cm == ck {
		goto v
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if l1 <= ae {
		z = A
		goto b
	}
	if ae != 0 {
		goto w
	}
	aT = 1
x:
	n = aT
y:
	if n < l1 {
		n = n << 1
		goto y
	}
	if 8 < uint32(n) {
		goto z
	}
	B = n
A:
	aU = 9
	if uint32(B) < uint32(aU) {
		goto B
	}
	P = B * aU
C:
	if uint32(P) < 8193 {
		goto D
	}
	cn = m.G0
	o = cn - 32
	m.G0 = o
	C = P
j:
	co = *(*int32)(unsafe.Add(a, _consts[8]))
	if co != 0 {
		goto E
	}
	Fn2007(m)
	a = m.M
	goto j
b:
	m.G0 = l + 32
	return z
a:
	z = i
	goto b
k:
	dS = 7
	dT = *(*int32)(unsafe.Add(a, _consts[63]))
	aF = int32(uint32(c) >> 13)
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT+aF))))
	switch dU + -1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
c:
	i = bH
	goto a
v:
	g = f + A
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	if l1 <= int32(1)<<(uint(am)%32) {
		z = A
		goto b
	}
	an = am & 31
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	if -1 < cZ {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if ao < 1 {
		H = 0
		goto I
	}
	ba = 0
	ap = ba
	h = g
	t = ba
J:
	c0 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if c0 != 0 {
		goto K
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+18))))
	if c1&255 == 5 {
		ar = t
		goto L
	}
K:
	if ap == t {
		goto M
	}
	eh = *(*int64)(unsafe.Add(a, uint32(h)))
	ei = *(*int64)(unsafe.Add(a, uint32(h)+8))
	aq = g + t*20
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = c2
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = ei
	*(*int64)(unsafe.Add(a, uint32(aq))) = eh
M:
	bb = t + 1
	if bb < t {
		goto N
	}
	bc = bb
O:
	ar = bc
L:
	bd = ap + 1
	if ao != bd {
		ap = bd
		h = h + 20
		t = ar
		goto J
	}
	H = ar
I:
	be = (ao - H) * 20
	if be == 0 {
		goto P
	}
	base.MemoryFill(m, g+H*20, int32(0), be)
P:
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bg = bf & 127
	if bf&8 != 0 {
		goto Q
	}
	j = base.F64_convert_i32_u(bg)
R:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto l
	}
	bj = base.I32_trunc_sat_f64_s(j)
	bk = H
S:
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bj)
	if bk<<2 <= int32(3)<<(uint(an)%32) {
		z = A
		goto b
	}
H:
	I = int32(2) << (uint(an) % 32)
	if I < 16 {
		as = 0
		goto m
	}
	if 32768 < uint32(I) {
		goto T
	}
	k = base.F64_convert_i32_u(I * 5)
U:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto n
	}
	as = base.I32_trunc_sat_f64_s(k)
m:
	at = int32(int64(as) + int64(int32(40)<<(uint(an)%32)))
	if uint32(at) < 8193 {
		goto V
	}
	c4 = m.G0
	u = c4 - 32
	m.G0 = u
	J = at
o:
	c5 = *(*int32)(unsafe.Add(a, _consts[8]))
	if c5 != 0 {
		goto W
	}
	Fn2007(m)
	a = m.M
	goto o
w:
	aT = ae
	goto x
d:
	aW = 2147483647
	if uint32(E) < uint32(aW) {
		goto X
	}
	d = aW
Y:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if aX == 0 {
		goto Z
	}
	aY = f + A
	aZ = 8
	a0 = f + d
	a1 = 0
	F = a1
	G = a1
aa:
	a2 = G & -8
	d3 = *(*float64)(unsafe.Add(a, uint32(aY+aZ+a2+F)))
	*(*float64)(unsafe.Add(a, uint32(a0+aZ+a2+F))) = d3
	a3 = F & -64
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aY+a3+G))))
	*(*uint8)(unsafe.Add(a, uint32(a0+a3+G))) = uint8(cT)
	a4 = F + 8
	if aX<<3 != a4 {
		F = a4
		G = G + 1
		goto aa
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(B)
	if c == 0 {
		i = d
		goto a
	}
	cU = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a5 == cU {
		i = d
		goto a
	}
	a6 = int32(uint32(c) >> 4)
	if uint32(c) < uint32(a5) {
		goto ab
	}
	cV = *(*int32)(unsafe.Add(a, _consts[9]))
	a7 = int32(uint32(c) >> 5)
	a8 = cV + a7&134217472 + a7&224
	ef = *(*int64)(unsafe.Add(a, uint32(a8)))
	eg = *(*int64)(unsafe.Add(a, uint32(a8)+16))
	if ef&(int64(1)<<(uint(base.I64_extend_i32_u(a6))%64))&(eg^-1) == 0 {
		goto ac
	}
ab:
	cW = *(*int32)(unsafe.Add(a, _consts[10]))
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(cW+int32(uint32(c)>>9)))) = uint8(cX)
ac:
	cY = *(*int32)(unsafe.Add(a, _consts[6]))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(cY+a6))))
	if a9 == 7 {
		i = d
		goto a
	}
	if a9 != 246 {
		bH = d
		goto k
	}
	z = d
	goto b
D:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[64]))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[3]))))
	ai = aV * 12
	q = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[4])))
	cB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[5])))
	if uint32(cB) <= uint32(q) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[4]))) = q + R
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[6]))
	cE = 254
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(q)>>4)))) = uint8(cE)
	if R == cC {
		E = q
		goto d
	}
	base.MemoryFill(m, f+q, int32(0), R)
	E = q
	goto d
z:
	B = (n + 7) & 2147483640
	goto A
B:
	P = B<<3 + 8
	goto C
ae:
	E = ah
	goto d
af:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = cy
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	d9 = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(d9) >> 20)
	cz = *(*int32)(unsafe.Add(a, _consts[67]))
	cA = Fn1977(m, cz, 33561946, o)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = o + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[4]))) = p + Q
	ct = *(*int32)(unsafe.Add(a, _consts[6]))
	cu = -2
	*(*uint8)(unsafe.Add(a, uint32(ct+int32(uint32(p)>>4)))) = uint8(cu)
	if Q == 0 {
		ah = p
		goto f
	}
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cw+p, cv, Q)
	ah = p
	goto f
E:
	cp = 0
	d5 = *(*int64)(unsafe.Add(a, _consts[68]))
	d6 = *(*int64)(unsafe.Add(a, _consts[69]))
	bJ = d5 + d6
	aH = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	d7 = *(*int64)(unsafe.Add(a, _consts[71]))
	if d7 < 51 {
		aJ = aH
		goto ah
	}
	d8 = *(*int64)(unsafe.Add(a, _consts[72]))
	bK = d8 << 1
	bL = 134217728
	if bK < bL {
		goto ai
	}
	aI = bL
aj:
	if aH < aI {
		goto ak
	}
	bM = aH
al:
	aJ = bM
ah:
	bN = 134217728
	bO = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(bO) < uint64(bN) {
		goto am
	}
	aa = 0
an:
	bP = 1048576
	if uint64(bP) < uint64(aa) {
		goto ao
	}
	bQ = bP
ap:
	if uint64(aa) < uint64(aJ) {
		goto aq
	}
	bR = aJ
ar:
	if bJ < bR {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn2026(m, bJ)
	a = m.M
as:
	if uint32(C) < 8193 {
		goto at
	}
	cq = Fn2027(m, C, 0)
	a = m.M
	ah = cq
	goto f
ai:
	aI = bK
	goto aj
ak:
	bM = aI
	goto al
am:
	aa = int64(uint64(bN-bO) >> 2)
	goto an
ao:
	bQ = aa
	goto ap
aq:
	bR = bQ
	goto ar
at:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+7)>>3))+uint32(_consts[64]))))
	cr = Fn2025(m, af)
	a = m.M
	if cr == 0 {
		goto af
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[3]))))
	ag = af * 12
	p = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
	cs = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[5])))
	if uint32(cs) <= uint32(p) {
		C = Q
		goto j
	}
	goto ag
ad:
	cF = m.G0
	r = cF - 32
	m.G0 = r
	D = R
p:
	cG = *(*int32)(unsafe.Add(a, _consts[8]))
	if cG != 0 {
		goto au
	}
	Fn2007(m)
	a = m.M
	goto p
av:
	E = al
	goto d
aw:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = cQ
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	ee = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(ee) >> 20)
	cR = *(*int32)(unsafe.Add(a, _consts[67]))
	cS = Fn1977(m, cR, 33561946, r)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = r + 32
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4]))) = s + S
	cL = *(*int32)(unsafe.Add(a, _consts[6]))
	cM = -2
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(s)>>4)))) = uint8(cM)
	if S == 0 {
		al = s
		goto g
	}
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cO+s, cN, S)
	al = s
	goto g
au:
	cH = 0
	ea = *(*int64)(unsafe.Add(a, _consts[68]))
	eb = *(*int64)(unsafe.Add(a, _consts[69]))
	bS = ea + eb
	aK = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	ec = *(*int64)(unsafe.Add(a, _consts[71]))
	if ec < 51 {
		aM = aK
		goto ay
	}
	ed = *(*int64)(unsafe.Add(a, _consts[72]))
	bT = ed << 1
	bU = 134217728
	if bT < bU {
		goto az
	}
	aL = bU
aA:
	if aK < aL {
		goto aB
	}
	bV = aK
aC:
	aM = bV
ay:
	bW = 134217728
	bX = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(bX) < uint64(bW) {
		goto aD
	}
	ab = 0
aE:
	bY = 1048576
	if uint64(bY) < uint64(ab) {
		goto aF
	}
	bZ = bY
aG:
	if uint64(ab) < uint64(aM) {
		goto aH
	}
	b0 = aM
aI:
	if bS < b0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn2026(m, bS)
	a = m.M
aJ:
	if uint32(D) < 8193 {
		goto aK
	}
	cI = Fn2027(m, D, 0)
	a = m.M
	al = cI
	goto g
az:
	aL = bT
	goto aA
aB:
	bV = aL
	goto aC
aD:
	ab = int64(uint64(bW-bX) >> 2)
	goto aE
aF:
	bZ = ab
	goto aG
aH:
	b0 = bZ
	goto aI
aK:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+7)>>3))+uint32(_consts[64]))))
	cJ = Fn2025(m, aj)
	a = m.M
	if cJ == 0 {
		goto aw
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[3]))))
	ak = aj * 12
	s = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4])))
	cK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[5])))
	if uint32(cK) <= uint32(s) {
		D = S
		goto p
	}
	goto ax
X:
	d = E
	goto Y
N:
	bc = 2147483647
	goto O
l:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aL
	}
	bh = 2147483647
aM:
	if base.F64_ne(j, j) != 0 {
		goto aN
	}
	bi = bh
aO:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)))
	bj = bi
	bk = c3
	goto S
Q:
	j = base.F64_convert_i32_u(bg | 32)
	goto R
aL:
	bh = -2147483648
	goto aM
aN:
	bi = 0
	goto aO
n:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aP
	}
	bl = 2147483647
aQ:
	if base.F64_ne(k, k) != 0 {
		goto aR
	}
	bm = bl
aS:
	as = bm
	goto m
T:
	k = base.F64_convert_i32_s(I * 10)
	goto U
aP:
	bl = -2147483648
	goto aQ
aR:
	bm = 0
	goto aS
e:
	bo = 2147483647
	if uint32(L) < uint32(bo) {
		goto aT
	}
	e = bo
aU:
	bp = f + e
	dA = *(*int32)(unsafe.Add(a, uint32(b)))
	bq = dA * 20
	if bq == 0 {
		goto aV
	}
	base.MemoryCopy(m, bp, g, bq)
aV:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	dC = dB + 1
	*(*uint8)(unsafe.Add(a, uint32(bp)+19)) = uint8(dC)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if I < 16 {
		goto aW
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	dE = dD | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dE)
	et = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l))) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = eu
	br = 16
	bs = l + br
	dF = 0
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	d4 = *(*float64)(unsafe.Add(a, uint32(l)))
	W = bt + base.I32_trunc_sat_f64_u(d4)
	dG = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aB = bt + dG
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+19)))
	X = aC & 31
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	bv = int32(1) << (uint(aC) % 32)
	if bv < br {
		Y = dF
		goto q
	}
	if 15 < uint32(X) {
		goto aX
	}
	O = base.F64_convert_i32_u(int32(5) << (uint(X) % 32))
aY:
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto r
	}
	Y = base.I32_trunc_sat_f64_s(O)
q:
	aD = int32(int64(aB) + int64(int32(20)<<(uint(aC)%32)))
	if Y == 0 {
		goto aZ
	}
	base.MemoryFill(m, aD, int32(0), Y)
aZ:
	if bu < 1 {
		goto a0
	}
	Z = 0
a1:
	dI = *(*int32)(unsafe.Add(a, uint32(aB+Z*20)))
	bw = dI
a2:
	N = bw & int32(int64(int32(2)<<(uint(X)%32))+int64(int32(-1)))
	if bv < 32769 {
		goto a3
	}
	bx = 2
	by = aD + int32(uint32(N)>>(uint(bx)%32))*20 + N<<(uint(bx)%32)&12
	dJ = *(*int32)(unsafe.Add(a, uint32(by)))
	if dJ != 0 {
		goto s
	}
	bz = Z + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	aE = bz
a4:
	if aE != bu {
		Z = aE
		goto a1
	}
a0:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(bs))) = cj
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = cj
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	dM = dL & 223
	*(*uint8)(unsafe.Add(a, uint32(W)+4)) = uint8(dM)
aW:
	if c == 0 {
		i = e
		goto a
	}
	dN = 0
	bC = *(*int32)(unsafe.Add(a, _consts[8]))
	if bC == dN {
		i = e
		goto a
	}
	bD = int32(uint32(c) >> 4)
	if uint32(c) < uint32(bC) {
		goto a5
	}
	dO = *(*int32)(unsafe.Add(a, _consts[9]))
	bE = int32(uint32(c) >> 5)
	bF = dO + bE&134217472 + bE&224
	ev = *(*int64)(unsafe.Add(a, uint32(bF)))
	ew = *(*int64)(unsafe.Add(a, uint32(bF)+16))
	if ev&(int64(1)<<(uint(base.I64_extend_i32_u(bD))%64))&(ew^-1) == 0 {
		goto a6
	}
a5:
	dP = *(*int32)(unsafe.Add(a, _consts[10]))
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(dP+int32(uint32(c)>>9)))) = uint8(dQ)
a6:
	dR = *(*int32)(unsafe.Add(a, _consts[6]))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(dR+bD))))
	if bG == 7 {
		i = e
		goto a
	}
	if bG == 246 {
		z = e
		goto b
	}
	bH = e
	goto k
V:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at+7)>>3))+uint32(_consts[64]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[3]))))
	ax = bn * 12
	w = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[4])))
	di = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[5])))
	if uint32(di) <= uint32(w) {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[4]))) = w + U
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[6]))
	dl = 254
	*(*uint8)(unsafe.Add(a, uint32(dk+int32(uint32(w)>>4)))) = uint8(dl)
	if U == dj {
		L = w
		goto e
	}
	base.MemoryFill(m, f+w, int32(0), U)
	L = w
	goto e
a8:
	L = aw
	goto e
a9:
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = df
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	en = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(en) >> 20)
	dg = *(*int32)(unsafe.Add(a, _consts[67]))
	dh = Fn1977(m, dg, 33561946, u)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = u + 32
	goto a8
ba:
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[4]))) = v + T
	da = *(*int32)(unsafe.Add(a, _consts[6]))
	db = -2
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(v)>>4)))) = uint8(db)
	if T == 0 {
		aw = v
		goto h
	}
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, dd+v, dc, T)
	aw = v
	goto h
W:
	c6 = 0
	ej = *(*int64)(unsafe.Add(a, _consts[68]))
	ek = *(*int64)(unsafe.Add(a, _consts[69]))
	b1 = ej + ek
	aN = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	el = *(*int64)(unsafe.Add(a, _consts[71]))
	if el < 51 {
		aP = aN
		goto bb
	}
	em = *(*int64)(unsafe.Add(a, _consts[72]))
	b2 = em << 1
	b3 = 134217728
	if b2 < b3 {
		goto bc
	}
	aO = b3
bd:
	if aN < aO {
		goto be
	}
	b4 = aN
bf:
	aP = b4
bb:
	b5 = 134217728
	b6 = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(b6) < uint64(b5) {
		goto bg
	}
	ac = 0
bh:
	b7 = 1048576
	if uint64(b7) < uint64(ac) {
		goto bi
	}
	b8 = b7
bj:
	if uint64(ac) < uint64(aP) {
		goto bk
	}
	b9 = aP
bl:
	if b1 < b9 {
		goto bm
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn2026(m, b1)
	a = m.M
bm:
	if uint32(J) < 8193 {
		goto bn
	}
	c7 = Fn2027(m, J, 0)
	a = m.M
	aw = c7
	goto h
bc:
	aO = b2
	goto bd
be:
	b4 = aO
	goto bf
bg:
	ac = int64(uint64(b5-b6) >> 2)
	goto bh
bi:
	b8 = ac
	goto bj
bk:
	b9 = b8
	goto bl
bn:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[64]))))
	c8 = Fn2025(m, au)
	a = m.M
	if c8 == 0 {
		goto a9
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[3]))))
	av = au * 12
	v = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[4])))
	c9 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[5])))
	if uint32(c9) <= uint32(v) {
		J = T
		goto o
	}
	goto ba
a7:
	dm = m.G0
	x = dm - 32
	m.G0 = x
	K = U
t:
	dn = *(*int32)(unsafe.Add(a, _consts[8]))
	if dn != 0 {
		goto bo
	}
	Fn2007(m)
	a = m.M
	goto t
bp:
	L = aA
	goto e
bq:
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = dx
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	es = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(es) >> 20)
	dy = *(*int32)(unsafe.Add(a, _consts[67]))
	dz = Fn1977(m, dy, 33561946, x)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = x + 32
	goto bp
br:
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[4]))) = y + V
	ds = *(*int32)(unsafe.Add(a, _consts[6]))
	dt = -2
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(y)>>4)))) = uint8(dt)
	if V == 0 {
		aA = y
		goto i
	}
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, dv+y, du, V)
	aA = y
	goto i
bo:
	do = 0
	eo = *(*int64)(unsafe.Add(a, _consts[68]))
	ep = *(*int64)(unsafe.Add(a, _consts[69]))
	ca = eo + ep
	aQ = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	eq = *(*int64)(unsafe.Add(a, _consts[71]))
	if eq < 51 {
		aS = aQ
		goto bs
	}
	er = *(*int64)(unsafe.Add(a, _consts[72]))
	cb = er << 1
	cc = 134217728
	if cb < cc {
		goto bt
	}
	aR = cc
bu:
	if aQ < aR {
		goto bv
	}
	cd = aQ
bw:
	aS = cd
bs:
	ce = 134217728
	cf = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(cf) < uint64(ce) {
		goto bx
	}
	ad = 0
by:
	cg = 1048576
	if uint64(cg) < uint64(ad) {
		goto bz
	}
	ch = cg
bA:
	if uint64(ad) < uint64(aS) {
		goto bB
	}
	ci = aS
bC:
	if ca < ci {
		goto bD
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn2026(m, ca)
	a = m.M
bD:
	if uint32(K) < 8193 {
		goto bE
	}
	dp = Fn2027(m, K, 0)
	a = m.M
	aA = dp
	goto i
bt:
	aR = cb
	goto bu
bv:
	cd = aR
	goto bw
bx:
	ad = int64(uint64(ce-cf) >> 2)
	goto by
bz:
	ch = ad
	goto bA
bB:
	ci = ch
	goto bC
bE:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[64]))))
	dq = Fn2025(m, ay)
	a = m.M
	if dq == 0 {
		goto bq
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[3]))))
	az = ay * 12
	y = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[4])))
	dr = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[5])))
	if uint32(dr) <= uint32(y) {
		K = V
		goto t
	}
	goto br
aT:
	e = L
	goto aU
r:
	dH = Fn1992(m, O)
	a = m.M
	Y = dH
	goto q
aX:
	O = base.F64_convert_i32_s(int32(10) << (uint(X) % 32))
	goto aY
bF:
	bB = Z + 1
	*(*uint16)(unsafe.Add(a, uint32(bA))) = uint16(bB)
	aE = bB
	goto a4
s:
	bw = N + 1
	goto a2
a3:
	bA = aD + N>>3*20 + N<<1&14
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	if dK == 0 {
		goto bF
	}
	goto s
u:
	d1 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(d1+int32(uint32(c)>>4)))) = uint8(dS)
	goto c
G:
	if c&8191 != 0 {
		goto c
	}
	goto u
F:
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[73]))
	aG = dW + aF*12
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	if dX&8 == dV {
		bI = aF
		goto bG
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	bI = dY
bG:
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	d0 = base.I32_rem_u_s(c-bI<<13, dZ)
	if d0 == 0 {
		goto u
	}
	goto c
	goto c
}
func Fn744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, at, au, I, av, aw, B, J, ax, ay, az, aA, aB int64
	var aC, b, c, aD, C, e, aE, t, u, K, L, N, r, D, O, P int32
	var E, F, Q, R, k, aF, aG, S, T, U, V, l, aH, aI, aJ, W int32
	var X, Y, Z, n, aa, ab, ac, aK, ad, ae, aL, af, ag, v, aM, aN int32
	var ah, aO, aP int32
	var w, aQ, o, d, aR, aS, p, G, ai, aj, x, y, ak, f, al, am float64
	var g, aT, aU, q, H, an, ao, z, A, ap, h, aq, ar, i, j, as float64
	s = 0
	aC = m.G0
	b = aC - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c+-92) <= 4294967283 {
		goto q
	}
	w = float64(0)
	aD = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = C + base.I32_trunc_sat_f64_u(aQ)
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = *(*int32)(unsafe.Add(a, uint32(C+(aE-t)+-4)))
	if u < aD {
		d = w
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if -1 < K {
		F = K
		goto g
	}
	if 83 <= uint32(c) {
		goto r
	}
	r = 1
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if -1 < D {
		goto s
	}
	if u < t {
		d = w
		goto a
	}
	o = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(r)))
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto h
	}
	E = base.I32_trunc_sat_f64_s(o)
t:
	if E < 0 {
		d = w
		goto a
	}
	F = E
g:
	d = base.F64_convert_i32_u(F)
a:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto i
	}
	k = base.I32_trunc_sat_f64_s(d)
u:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF != 1 {
		goto v
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = aR
w:
	G = float64(0)
	if base.F64_gt(p, G)|base.F64_lt(p, G) != 1 {
		y = G
		goto j
	}
	if base.F64_eq(base.F64_abs(p), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		x = p
		goto x
	}
	ai = float64(0)
	aj = base.F64_trunc(p)
	if base.F64_eq(aj, ai) != 0 {
		y = ai
		goto j
	}
	x = aj
x:
	if base.F64_lt(x, float64(0)) != 0 {
		goto y
	}
	y = x
j:
	ak = base.F64_convert_i32_s(k)
	if base.F64_gt(y, ak) != 0 {
		goto z
	}
	f = y
A:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto k
	}
	l = base.I32_trunc_sat_f64_s(f)
d:
	I = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	aH = base.B2i32(I == 0)
	if I == 0 {
		n = k
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI != 1 {
		goto B
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l3)))
	q = aT
C:
	H = float64(0)
	if base.F64_gt(q, H)|base.F64_lt(q, H) != 1 {
		A = H
		goto l
	}
	if base.F64_eq(base.F64_abs(q), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		z = q
		goto D
	}
	an = float64(0)
	ao = base.F64_trunc(q)
	if base.F64_eq(ao, an) != 0 {
		A = an
		goto l
	}
	z = ao
D:
	if base.F64_lt(z, float64(0)) != 0 {
		goto E
	}
	A = z
l:
	ap = base.F64_convert_i32_s(k)
	if base.F64_gt(A, ap) != 0 {
		goto F
	}
	h = A
G:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto m
	}
	n = base.I32_trunc_sat_f64_s(h)
b:
	if l < n {
		goto H
	}
	j = float64(0)
I:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto n
	}
	ac = base.I32_trunc_sat_f64_s(j)
J:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = aK - ad + -4
	aL = *(*int32)(unsafe.Add(a, uint32(C+ae)+4))
	if uint32(c) < 83 {
		v = 1
		goto e
	}
	if 85 <= uint32(c) {
		goto K
	}
	v = 2
e:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(ae)
	if -1 < aL {
		goto L
	}
	B = 14
M:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_s(v*l + ad)
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = base.B2i32(aM&aN < 0) & aH
	if ah != 0 {
		goto N
	}
	as = base.F64_convert_i32_s(ac)
O:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = as
	J = base.I64_extend_i32_u(ah ^ 1)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	az = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	aA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	aB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	Fn733(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto f
	}
	m.G0 = b + 160
	return
q:
	Fn2003(m, 42, 36784)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if !(85 <= uint32(c)) {
		r = 2
		goto c
	}
	if !(87 <= uint32(c)) {
		r = 4
		goto c
	}
	if c == 90 {
		goto P
	}
	L = 8
Q:
	if c == 89 {
		goto R
	}
	N = L
S:
	r = N
	goto c
P:
	L = 4
	goto Q
R:
	N = 2
	goto S
h:
	if base.F64_lt(o, float64(0)) != 0 {
		goto T
	}
	O = 2147483647
U:
	if base.F64_ne(o, o) != 0 {
		goto V
	}
	P = O
W:
	E = P
	goto t
s:
	if D*r+t <= u {
		F = D
		goto g
	}
	d = w
	goto a
T:
	O = -2147483648
	goto U
V:
	P = 0
	goto W
i:
	if base.F64_lt(d, float64(0)) != 0 {
		goto X
	}
	Q = 2147483647
Y:
	if base.F64_ne(d, d) != 0 {
		goto Z
	}
	R = Q
aa:
	k = R
	goto u
X:
	Q = -2147483648
	goto Y
Z:
	R = 0
	goto aa
v:
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	Fn750(m, b+144, b+80)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		aS = *(*float64)(unsafe.Add(a, uint32(b)+144))
		p = aS
		goto w
	}
f:
	return
k:
	if base.F64_lt(f, float64(0)) != 0 {
		goto ab
	}
	U = 2147483647
ac:
	if base.F64_ne(f, f) != 0 {
		goto ad
	}
	V = U
ae:
	l = V
	goto d
y:
	al = float64(0)
	am = base.F64_add(x, base.F64_convert_i32_s(k))
	if base.F64_lt(am, al) != 0 {
		goto af
	}
	g = am
ag:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto o
	}
	l = base.I32_trunc_sat_f64_s(g)
	goto d
z:
	f = ak
	goto A
o:
	if base.F64_lt(g, float64(0)) != 0 {
		goto ah
	}
	S = 2147483647
ai:
	if base.F64_ne(g, g) != 0 {
		goto aj
	}
	T = S
ak:
	l = T
	goto d
af:
	g = al
	goto ag
ah:
	S = -2147483648
	goto ai
aj:
	T = 0
	goto ak
ab:
	U = -2147483648
	goto ac
ad:
	V = 0
	goto ae
B:
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	Fn750(m, b+144, b+64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto f
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+144))
	q = aU
	goto C
m:
	if base.F64_lt(h, float64(0)) != 0 {
		goto al
	}
	Y = 2147483647
am:
	if base.F64_ne(h, h) != 0 {
		goto an
	}
	Z = Y
ao:
	n = Z
	goto b
E:
	aq = float64(0)
	ar = base.F64_add(z, base.F64_convert_i32_s(k))
	if base.F64_lt(ar, aq) != 0 {
		goto ap
	}
	i = ar
aq:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto p
	}
	n = base.I32_trunc_sat_f64_s(i)
	goto b
F:
	h = ap
	goto G
p:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ar
	}
	W = 2147483647
as:
	if base.F64_ne(i, i) != 0 {
		goto at
	}
	X = W
au:
	n = X
	goto b
ap:
	i = aq
	goto aq
ar:
	W = -2147483648
	goto as
at:
	X = 0
	goto au
al:
	Y = -2147483648
	goto am
an:
	Z = 0
	goto ao
n:
	if base.F64_lt(j, float64(0)) != 0 {
		goto av
	}
	aa = 2147483647
aw:
	if base.F64_ne(j, j) != 0 {
		goto ax
	}
	ab = aa
ay:
	ac = ab
	goto J
H:
	j = base.F64_convert_i32_s(n - l)
	goto I
av:
	aa = -2147483648
	goto aw
ax:
	ab = 0
	goto ay
K:
	if !(87 <= uint32(c)) {
		v = 4
		goto e
	}
	if c == 90 {
		goto az
	}
	af = 8
aA:
	if c == 89 {
		goto aB
	}
	ag = af
aC:
	v = ag
	goto e
az:
	af = 4
	goto aA
aB:
	ag = 2
	goto aC
L:
	B = 13
	goto M
N:
	as = float64(0)
	goto O
}
func Fn745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, n, ae, af, ag, ah, o, ai, aj, ak, al, p, am, an, ao, ap int64
	var aq, ar, as, at, au, av, A, f, aw, ax int64
	var ay, b, q, az, aA, B, aB, aC, C, D, aD, aE, E, aF, aG, aH int32
	var aI, aJ, aK int32
	var r, aL, aM, F, G, H, s, aN, aO, I, J, K, t, aP, aQ, L float64
	var N, O, P, aR, aS, c, u, Q, R, g, aT, aU, d, v, S, T float64
	var h, aV, aW, e, w, U, V, k, W, X, l, Y, x, Z, i, aa float64
	var ab, ac, y, ad, aX, z float64
	j = 0
	ay = m.G0
	b = ay - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	q = 1
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(n) != q {
		B = q
		goto f
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	if n != 1 {
		goto g
	}
	F = r
	G = r
h:
	H = base.F64_sub(G, F)
	B = base.F64_ne(H, H)
f:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(o) != 1 {
		C = q
		goto i
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	if o != 1 {
		goto j
	}
	I = s
	J = s
k:
	K = base.F64_sub(J, I)
	C = base.F64_ne(K, K)
i:
	D = 1
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(p) != D {
		E = D
		goto l
	}
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	if p != 1 {
		goto m
	}
	L = t
	N = t
n:
	O = base.F64_sub(N, L)
	E = base.F64_ne(O, O)
l:
	P = math.Float64frombits(uint64(0x7ff8000000000000))
	if C|B|E != 0 {
		z = P
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aF != 1 {
		goto o
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = aR
p:
	u = float64(0)
	if base.F64_gt(c, u)|base.F64_lt(c, u) != 1 {
		g = u
		goto b
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto q
	}
	g = c
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH != 1 {
		goto r
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = aT
s:
	v = float64(0)
	if base.F64_gt(d, v)|base.F64_lt(d, v) != 1 {
		h = v
		goto c
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto t
	}
	h = d
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ != 1 {
		goto u
	}
	aV = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = aV
v:
	w = float64(0)
	if base.F64_gt(e, w)|base.F64_lt(e, w) != 1 {
		k = w
		goto d
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto w
	}
	k = e
d:
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	W = base.F64_div(h, float64(12))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	X = base.F64_floor(W)
	l = base.F64_add(g, X)
	Y = base.F64_sub(l, l)
	if base.F64_ne(Y, Y) != 0 {
		z = P
		goto e
	}
	x = base.F64_add(h, base.F64_mul(X, float64(-12)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = x
	if base.F64_gt(x, float64(1)) != 0 {
		goto x
	}
	Z = float64(10)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Z
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	aw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	Fn2105(m, b+240, b+16, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	if base.F64_le(x, float64(1)) != 0 {
		goto z
	}
	i = l
A:
	if base.F64_ge(i, float64(0)) != 0 {
		goto B
	}
	aa = base.F64_add(i, float64(-399))
C:
	ab = float64(400)
	ac = base.F64_trunc(base.F64_div(aa, ab))
	y = base.F64_sub(i, base.F64_mul(ac, ab))
	ad = base.F64_mul(y, float64(0.25))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ad
	aX = *(*float64)(unsafe.Add(a, uint32(b)+240))
	z = base.F64_add(base.F64_add(k, base.F64_add(base.F64_add(base.F64_mul(ac, float64(146097)), base.F64_add(base.F64_trunc(base.F64_div(base.F64_add(base.F64_mul(aX, float64(153)), float64(2)), float64(5))), base.F64_sub(base.F64_add(base.F64_mul(y, float64(365)), base.F64_trunc(ad)), base.F64_trunc(base.F64_div(y, float64(100)))))), float64(-719468))), float64(-1))
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 256
	return
g:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	Fn783(m, b+240, b+160)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	aL = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Fn783(m, b+224, b+144)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		aM = *(*float64)(unsafe.Add(a, uint32(b)+224))
		F = aM
		G = aL
		goto h
	}
a:
	return
j:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	Fn783(m, b+240, b+128)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	aN = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Fn783(m, b+224, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+224))
	I = aO
	J = aN
	goto k
m:
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	Fn783(m, b+240, b+96)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aP = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Fn783(m, b+224, b+80)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+224))
	L = aQ
	N = aP
	goto n
o:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	Fn750(m, b+240, b+64)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+240))
	c = aS
	goto p
q:
	Q = float64(0)
	R = base.F64_trunc(c)
	if base.F64_eq(R, Q) != 0 {
		g = Q
		goto b
	}
	g = R
	goto b
r:
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	Fn750(m, b+240, b+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = aU
	goto s
t:
	S = float64(0)
	T = base.F64_trunc(d)
	if base.F64_eq(T, S) != 0 {
		h = S
		goto c
	}
	h = T
	goto c
u:
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	Fn750(m, b+240, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+240))
	e = aW
	goto v
w:
	U = float64(0)
	V = base.F64_trunc(e)
	if base.F64_eq(V, U) != 0 {
		k = U
		goto d
	}
	k = V
	goto d
x:
	Z = float64(-2)
	goto y
z:
	i = base.F64_add(l, float64(-1))
	goto A
B:
	aa = i
	goto C
}
func Fn753(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, b, B, aj, ak, j, k, al, e, C, l, D, n, am, an, ao int32
	var f, ap, o, E, aq, ar, F, G, H, p, g, as, at, au, h, q int32
	var I, J, K, av, r, L, aw, ax, ay, N, s, t, az, aA, aB, i int32
	var aC, u, O, aD, c, aE, aF int32
	var v, w, d, aG, aH, aI, aJ, aK, aL, P, Q, aM, aN, x, R, S int64
	var aO, aP, aQ, aR, aS, aT, T, U, aU, aV, V, aW, aX, aY, aZ, W int64
	var a0, a1, y, X, Y, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, Z, aa, ab, ac, z, be, ad, ae, af, ag, ah, A float64
	var bf float64
	ai = m.G0
	b = ai - 368
	m.G0 = b
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto p
	}
	ba = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = base.I32_trunc_sat_f64_u(ba)
	if v != 7 {
		goto g
	}
	if B != 0 {
		goto g
	}
p:
	aj = Fn1010(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(aj)
h:
	P = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	bc = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(bc)
	if base.B2i32(P != 6)|base.B2i32(e != 62344) != 1 {
		goto i
	}
	C = 0
	if base.B2i32(P != 0)|base.B2i32(e != C) == C {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l&-129 == 67 {
		goto c
	}
	if l < 6 {
		goto c
	}
	bd = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bd) != D) == D {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(Q+-1) {
		goto q
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
		c = l2
		goto a
	}
	if e != 62344 {
		goto j
	}
	c = l2
a:
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	m.G0 = b + 368
	return
i:
	Fn2003(m, 42, 44336)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2003(m, 42, 5024)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	j = base.I32_wrap_i64(v)
	if j < 6 {
		goto l
	}
	if base.B2i32(B == 0)&base.B2i32(j == 7) != 0 {
		goto l
	}
	if j|128 != 195 {
		goto h
	}
l:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto k
	}
	if w != 7 {
		goto r
	}
	bb = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bb) == 0 {
		goto k
	}
r:
	k = base.I32_wrap_i64(w)
	if uint32(k+-1) < 2 {
		goto m
	}
	if k == 195 {
		goto m
	}
	if k != 67 {
		goto s
	}
m:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	Fn1134(m, b+320, b+256, b+240, b+224)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
t:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aL
	goto h
b:
	return
s:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aJ
	goto t
c:
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	G = 7
	H = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[3]))))
	p = F * 12
	g = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	as = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	if uint32(as) <= uint32(g) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4]))) = g + H
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(g)>>4)))) = uint8(G)
	h = g
v:
	q = ar + h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 281474976841728
	I = h + 16
	J = 2147483647
	if uint32(I) < uint32(J) {
		goto w
	}
	K = J
x:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(h)
	T = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	Fn672(m, b+352, b+208, b+192, 132808088)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	ad = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ad
	r = base.I32_wrap_i64(V)
	if r&-129 == 67 {
		goto n
	}
	if r < 6 {
		goto n
	}
	L = 0
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ad) == L) == L {
		goto y
	}
n:
	aw = Fn969(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(aw)
y:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	Fn682(m, b+352, b+176, b+160)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(W+-1) {
		goto z
	}
	N = b + 304
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		c = N
		goto a
	}
	if e != 62344 {
		goto o
	}
	c = N
	goto a
j:
	R = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn672(m, b+352, b+48, b+32, 132808088)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if o&-129 == 67 {
		c = l2
		goto a
	}
	if o < 6 {
		c = l2
		goto a
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+352))
	E = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(be) != E) == E {
		c = l2
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	Fn682(m, b+320, b+16, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	c = l2
	goto a
q:
	if Q == 0 {
		c = l2
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	n = b + 64
	x = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if x != 1 {
		goto A
	}
	ab = *(*float64)(unsafe.Add(a, uint32(n)))
	ac = float64(0)
	f = base.F64_gt(ab, ac) | base.F64_lt(ab, ac)
d:
	if f == 0 {
		c = l2
		goto a
	}
	if e == 62344 {
		c = l2
		goto a
	}
	goto j
A:
	z = *(*float64)(unsafe.Add(a, uint32(n)))
	if x&-129 == 67 {
		am = 0
		an = *(*int32)(unsafe.Add(a, _consts[0]))
		ao = *(*int32)(unsafe.Add(a, uint32(an+base.I32_trunc_sat_f64_u(z))))
		f = base.B2i32(ao != am)
		goto d
	}
	if x == 4 {
		f = base.F64_ne(z, float64(0))
		goto d
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(z) != 0)
	goto d
u:
	au = Fn2005(m, H, G)
	a = m.M
	h = au
	goto v
w:
	K = I
	goto x
o:
	X = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Fn672(m, b+352, b+128, b+112, 132808088)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if u&-129 == 67 {
		goto e
	}
	if u < 6 {
		goto e
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+352))
	O = 0
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bf) != O) == O {
		goto e
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	Fn682(m, b+320, b+96, b+80)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
e:
	c = b + 304
	goto a
z:
	s = b + 304
	if W == 0 {
		c = s
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	t = b + 144
	y = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if y != 1 {
		goto B
	}
	ag = *(*float64)(unsafe.Add(a, uint32(t)))
	ah = float64(0)
	i = base.F64_gt(ag, ah) | base.F64_lt(ag, ah)
f:
	if i == 0 {
		c = s
		goto a
	}
	if e == 62344 {
		c = s
		goto a
	}
	goto o
B:
	A = *(*float64)(unsafe.Add(a, uint32(t)))
	if y&-129 == 67 {
		az = 0
		aA = *(*int32)(unsafe.Add(a, _consts[0]))
		aB = *(*int32)(unsafe.Add(a, uint32(aA+base.I32_trunc_sat_f64_u(A))))
		i = base.B2i32(aB != az)
		goto f
	}
	if y == 4 {
		i = base.F64_ne(A, float64(0))
		goto f
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(A) != 0)
	goto f
}
func Fn757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aw, b, y, L, ax, N, ay, r, h, O, j, s, k, az, P, Q int32
	var R, S, z, A, T, U, t, aA, aB, aC, B, aD, aE, aF, u, aG int32
	var C, V, aH, aI, aJ, W, X, Y, D, v, aK, aL, aM, E, F, aN int32
	var aO, aP, w, aQ, G, Z, aR int32
	var l, aS, g, aT, x, aa, aU, e, ab, ac, ad, ae, H, aV, aW, f float64
	var af, ag, ah, ai, I, aX, aY, c float64
	var i, aj, ak, aZ, a0, n, a1, a2, al, am, a3, a4, a5, a6, o, an int64
	var a7, a8, J, p, ao, ap, a9, ba, bb, bc, bd, be, aq, ar, as, at int64
	var bf, bg, K, q, au, av, bh, bi, bj, bk, bl, bm, d int64
	aw = m.G0
	b = aw - 272
	m.G0 = b
	l = *(*float64)(unsafe.Add(a, uint32(l3)))
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	y = base.I32_wrap_i64(i)
	if y&-129 == 67 {
		g = l
		n = i
		goto c
	}
	if y < 6 {
		g = l
		n = i
		goto c
	}
	L = 0
	if base.B2i32(y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(l) != L) == L {
		g = l
		n = i
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	aj = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ak
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	Fn661(m, b+224, b+192, b+176)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+224))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	g = aS
	n = a0
c:
	N = base.I32_wrap_i64(n)
	if N != 4 {
		goto k
	}
	if base.F64_lt(g, float64(2.251799813685248e+15)) != 0 {
		e = g
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	r = ay + base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
	h = *(*int32)(unsafe.Add(a, uint32(r)+4))
	O = 2
	j = r + 4 + h<<(uint(O)%32)
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if h != O {
		goto l
	}
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(j+-4))))
	x = base.F64_convert_i64_u(base.I64_extend_i32_u(s)<<32 | a1)
h:
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if aA != 0 {
		goto m
	}
	aa = x
n:
	e = aa
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC != 0 {
		goto o
	}
	o = 1
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(o) < uint64(an+-1) {
		goto p
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto i
	}
	c = e
	d = o
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 272
	return
b:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = g
	if N != 1 {
		goto q
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
r:
	aU = *(*float64)(unsafe.Add(a, uint32(b)+240))
	e = aU
	goto g
l:
	if !(3 <= uint32(h)) {
		x = base.F64_convert_i32_u(s)
		goto h
	}
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(j+-4))))
	al = base.I64_extend_i32_u(s)<<32 | a2
	k = base.I32_clz(s)
	if k != 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(j+-8)))
	Q = az
	am = al
t:
	R = Q << (uint(k) % 32)
	S = base.B2i32(R != 0)
	if h == 3 {
		t = S
		goto d
	}
	if R != 0 {
		t = S
		goto d
	}
	z = r + 8
	A = 3
u:
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	U = base.B2i32(T != 0)
	if T != 0 {
		t = U
		goto d
	}
	if base.B2i32(uint32(h+-1) <= uint32(A)) == 0 {
		z = z + 4
		A = A + 1
		goto u
	}
	t = U
d:
	aT = Fn442(m, base.F64_convert_i64_u(am|base.I64_extend_i32_u(t)), h<<5-k+-64)
	a = m.M
	x = aT
	goto h
s:
	P = *(*int32)(unsafe.Add(a, uint32(j+-8)))
	Q = P
	am = al<<(uint(base.I64_extend_i32_u(k))%64) | base.I64_extend_i32_u(int32(uint32(P)>>(uint(32-k)%32)))
	goto t
m:
	aa = base.F64_neg(x)
	goto n
q:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	Fn750(m, b+240, b+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto r
o:
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = 1
	W = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	X = 35
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(W<<(uint(aJ)%32))+uint32(_consts[3]))))
	D = W * 12
	v = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	aK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	if uint32(aK) <= uint32(v) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4]))) = v + Y
	aL = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(v)>>4)))) = uint8(X)
	E = v
w:
	aq = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aq) {
		goto x
	}
	ar = aq
y:
	*(*int64)(unsafe.Add(a, uint32(aI+E))) = ar
	f = base.F64_convert_i32_u(E)
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(as+-1) {
		goto z
	}
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto j
	}
	c = f
	d = 35
	goto a
i:
	aV = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aV) == 62360 {
		c = e
		d = o
		goto a
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = e
	ao = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	Fn672(m, b+256, b+48, b+32, 132808088)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if C&-129 == 67 {
		c = e
		d = p
		goto a
	}
	if C < 6 {
		c = e
		d = p
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+256))
	V = 0
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aW) != V) == V {
		c = e
		d = p
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn682(m, b+224, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	c = e
	d = p
	goto a
p:
	if an == 0 {
		c = e
		d = o
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	B = b + 64
	J = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if J != 1 {
		goto A
	}
	ad = *(*float64)(unsafe.Add(a, uint32(B)))
	ae = float64(0)
	u = base.F64_gt(ad, ae) | base.F64_lt(ad, ae)
e:
	if u == 0 {
		c = e
		d = o
		goto a
	}
	goto i
A:
	H = *(*float64)(unsafe.Add(a, uint32(B)))
	if J&-129 == 67 {
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[0]))
		aF = *(*int32)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(H))))
		u = base.B2i32(aF != aD)
		goto e
	}
	if J == 4 {
		u = base.F64_ne(H, float64(0))
		goto e
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(H) != 0)
	goto e
v:
	aM = Fn2005(m, Y, X)
	a = m.M
	E = aM
	goto w
x:
	ar = 9221120237041090560
	goto y
j:
	q = 35
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aX) == 62360 {
		c = f
		d = q
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 35
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = f
	au = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	Fn672(m, b+256, b+128, b+112, 132808088)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if G&-129 == 67 {
		c = f
		d = q
		goto a
	}
	if G < 6 {
		c = f
		d = q
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+256))
	Z = 0
	if base.B2i32(G != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aY) != Z) == Z {
		c = f
		d = q
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	Fn682(m, b+224, b+96, b+80)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	c = f
	d = q
	goto a
z:
	at = 35
	if as == 0 {
		c = f
		d = at
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	F = b + 144
	K = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if K != 1 {
		goto B
	}
	ah = *(*float64)(unsafe.Add(a, uint32(F)))
	ai = float64(0)
	w = base.F64_gt(ah, ai) | base.F64_lt(ah, ai)
f:
	if w == 0 {
		c = f
		d = at
		goto a
	}
	goto j
B:
	I = *(*float64)(unsafe.Add(a, uint32(F)))
	if K&-129 == 67 {
		aN = 0
		aO = *(*int32)(unsafe.Add(a, _consts[0]))
		aP = *(*int32)(unsafe.Add(a, uint32(aO+base.I32_trunc_sat_f64_u(I))))
		w = base.B2i32(aP != aN)
		goto f
	}
	if K == 4 {
		w = base.F64_ne(I, float64(0))
		goto f
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(I) != 0)
	goto f
}
func Fn809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, s, t, k, f, l, W, X, u, v, Y, Z, n, aa, ab, ac int64
	var ad, ae, w, x, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, aw, ax, y, z, A, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, g, aH, aI, B, d, C, D, aJ, aK, aL, E, F, aM int64
	var aN, G int64
	var aO, b, o, i, H, p, I, J, K, L, N, aP, aQ, aR, aS, aT int32
	var j, aU, aV, aW, aX, O, aY, h, aZ, a0, c, P, q, a1, a2, a3 int32
	var Q, R, S, T, a4, a5 int32
	var a6, U, a7, a8, a9, r, V, ba, bb, bc float64
	e = 0
	aO = m.G0
	b = aO - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	t = 4294967295
	k = s & t
	a6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	o = base.I32_trunc_sat_f64_u(a6)
	i = base.I32_wrap_i64(s)
	H = i & -129
	U = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = base.I32_trunc_sat_f64_u(U)
	f = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	l = f & t
	if l != e {
		goto e
	}
	if p != 0 {
		goto e
	}
	I = 1
	J = base.B2i32(k == 2)
	K = 0
	L = base.B2i32(o == K)
	if base.B2i32(i == I)|(base.B2i32(H == 67)|(J&L|(J&base.B2i32(o == I)|base.B2i32(k == 7)&L))) == K {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
b:
	m.G0 = b + 304
	return
j:
	Fn2003(m, 42, 39200)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2003(m, 42, 39152)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if i == 4 {
		goto k
	}
	N = 0
	if base.B2i32(H != 67)&(base.B2i32(5 < i)&(base.B2i32(k != 7)|base.B2i32(o != N))) == N {
		goto g
	}
k:
	u = 4675611624466284544
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	Fn672(m, b+288, b+208, b+192, -811401934)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if base.I32_wrap_i64(n) != 6 {
		goto g
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa&4294967167 != 67 {
		goto l
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
m:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = a7
	w = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	Fn1301(m, b+256, b+160, b+144, b+128)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aj
g:
	if l != 0 {
		goto n
	}
	if p == 0 {
		goto o
	}
	if f == 0 {
		goto f
	}
n:
	if f != 7 {
		goto p
	}
	if p == 0 {
		goto f
	}
p:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ak&4294967167 != 67 {
		goto q
	}
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
r:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	if l != 6 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	ar = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	au = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	Fn1308(m, b+288, b+96, b+80, b+64, b+48)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l3))) = z
o:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	j = base.I32_wrap_i64(A)
	switch j + -4 {
	case 0:
		goto s
	default:
	case 29:
		goto t
	case 30:
		goto u
	case 31:
		goto v
	case 32:
		goto w
	}
x:
	if 6 < j {
		goto c
	}
	if j == 1 {
		goto c
	}
	if j&-129 == 67 {
		goto c
	}
	F = A & 4294967295
	R = base.B2i32(F == 2)
	bc = *(*float64)(unsafe.Add(a, uint32(l3)))
	S = base.I32_trunc_sat_f64_u(bc)
	T = base.B2i32(S == 0)
	if R&T != 0 {
		goto c
	}
	if R&base.B2i32(S == 1) != 0 {
		goto c
	}
	if base.B2i32(F == 7)&T == 0 {
		goto y
	}
c:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto b
a:
	return
l:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	Fn576(m, b+288, b+176)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto m
q:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	Fn576(m, b+288, b+112)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto r
t:
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	h = b + 288
	aZ = 0
	a0 = m.G0
	c = a0 - 48
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = *(*float64)(unsafe.Add(a, uint32(b+32)))
	q = P + base.I32_trunc_sat_f64_u(ba)
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a1 == aZ {
		goto z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if a2 != 0 {
		goto A
	}
z:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = B
d:
	D = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = D
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aJ
	Q = base.I32_wrap_i64(D)
	if Q == 33 {
		goto B
	}
	if Q != 6 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 4607182418800017408
h:
	m.G0 = c + 48
	bb = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_eq(bb, float64(0)) != 0 {
		goto x
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto b
s:
	Fn2003(m, 42, 39336)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = *(*int64)(unsafe.Add(a, uint32(aX+base.I32_trunc_sat_f64_u(a8))))
	if 18444492273895866367 < uint64(g) {
		goto D
	}
	r = base.F64_reinterpret_i64(g)
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if base.I32_trunc_sat_f64_u(r) != 0 {
		goto E
	}
	V = float64(0)
F:
	*(*float64)(unsafe.Add(a, uint32(l0))) = V
	goto b
w:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aC&4294967167 != 67 {
		goto G
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto b
v:
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU == 1 {
		ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
		az = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = az
		goto b
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	Fn750(m, l0, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
G:
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	Fn576(m, l0, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
D:
	if g&4398046511104 != 0 {
		O = b + 288
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		a9 = *(*float64)(unsafe.Add(a, uint32(b)+288))
		r = a9
		goto i
	}
	r = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto i
E:
	V = float64(1)
	goto F
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = *(*int64)(unsafe.Add(a, uint32(P+a3)))
	if d == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
		goto d
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto d
	}
	if d&4398046511104 != 0 {
		Fn1984(m, c+32, d)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto d
C:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto h
B:
	aK = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aL
	Fn1045(m, h, c)
	a = m.M
	goto h
y:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto b
}
func Fn820(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, L, g, j, u, e, v, N, O, w, x, P, Q, k, y int64
	var R, S, T, U, V, W, X, Y, Z, aa, ab, z, ac, ad, l, ae int64
	var af, ag, ah, A, B, ai, aj, C, ak, al, am int64
	var an, b, n, f, ao, ap, aq, D, ar, as, at, E, au, av, aw, o int32
	var ax, ay, az, h, p, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, i, q, F, G, H, I, J, r, K, s, aK, aL, aM, t float64
	c = 0
	an = m.G0
	b = an - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = n + base.I32_trunc_sat_f64_u(aI)
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(ao) < 2 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ap) < 2 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(n+aq)+8))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto h
	}
	q = base.F64_reinterpret_i64(d)
	j = 1
e:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = q
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if ar == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if as != 0 {
		goto j
	}
i:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
c:
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	w = 4675756760001150976
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	P = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	Fn1192(m, b+336, b+208, b+192)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = *(*int64)(unsafe.Add(a, uint32(b)+344))
	y = k & 4294967295
	if y != 0 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(F) != 0 {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn614(m, l0, b+16, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
k:
	m.G0 = b + 352
	return
l:
	Fn2003(m, 42, 51776)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2003(m, 42, 51712)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2003(m, 42, 51640)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2003(m, 42, 7248)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if d&4398046511104 == 0 {
		goto o
	}
	D = b + 336
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+336))
	i = aJ
	g = L
p:
	if g == 0 {
		goto b
	}
	if g != 7 {
		q = i
		j = g
		goto e
	}
	if base.I32_trunc_sat_f64_u(i) == 0 {
		goto b
	}
	q = i
	j = g
	goto e
o:
	i = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	g = int64(uint64(d)>>43) & 255
	goto p
j:
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(n+at)))
	if e == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		E = b + 336
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
a:
	return
f:
	if y != 6 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	Fn1308(m, b+288, b+176, b+160, b+144, b+128)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(z+-1) {
		goto q
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+288))
	H = float64(0)
	p = base.F64_gt(G, H) | base.F64_lt(G, H)
r:
	K = base.F64_convert_i32_s(p)
	if p != 0 {
		t = K
		goto g
	}
	s = K
s:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn674(m, b+256, b+96, b+80)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if aB != 0 {
		goto t
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(aK) == 0 {
		t = s
		goto g
	}
t:
	A = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	ai = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	Fn672(m, b+336, b+64, b+48, 378559351)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	if base.I32_wrap_i64(C) != 2 {
		goto u
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(aL) == 0 {
		goto m
	}
u:
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	Fn789(m, b+336, b+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_eq(aM, float64(0)) != 0 {
		goto l
	}
	t = s
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = t
	goto k
q:
	if base.B2i32(z == 0) != 0 {
		s = float64(0)
		goto s
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	o = b + 112
	l = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if l != 1 {
		goto v
	}
	I = *(*float64)(unsafe.Add(a, uint32(o)))
	J = float64(0)
	h = base.F64_gt(I, J) | base.F64_lt(I, J)
d:
	p = h
	goto r
v:
	r = *(*float64)(unsafe.Add(a, uint32(o)))
	if l&-129 == 67 {
		ax = 0
		ay = *(*int32)(unsafe.Add(a, _consts[0]))
		az = *(*int32)(unsafe.Add(a, uint32(ay+base.I32_trunc_sat_f64_u(r))))
		h = base.B2i32(az != ax)
		goto d
	}
	if l == 4 {
		h = base.F64_ne(r, float64(0))
		goto d
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(r) != 0)
	goto d
}
func Fn828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, ah, ai, aj, ak, v, e, w, x, y, al, am, z, f, A, B int64
	var C, D, E, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, F, G, aB, aC, aD, aE, aF, aG, H, I, aH, aI, n, aJ, J int64
	var aK, aL, aM, aN, K, L, aO, aP, aQ, aR, aS, aT int64
	var aU, b, aV, h, o, aW, c, N, aX, O, p, aY, aZ, a0, a1, a2 int32
	var a3, i, q, a4, d, P, a5, Q, r, a6, a7, a8, a9, ba, bb, bc int32
	var R, S, T, s, j, bd, be, bf, k, t, U, V, W, bg, bh, bi int32
	var X, Y, bj, Z, bk, bl, aa, ab, bm, l, bn, u, ac, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, ad, ae, af, ag, bx float64
	g = 0
	aU = m.G0
	b = aU - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV != 0 {
		goto i
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ai
i:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	h = b + 432
	o = b + 320
	aW = m.G0
	c = aW - 48
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if N == 6 {
		goto j
	}
	if N != 33 {
		goto k
	}
	aX = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	br = *(*float64)(unsafe.Add(a, uint32(o)))
	p = O + base.I32_trunc_sat_f64_u(br)
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if aY == aX {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aZ != 0 {
		goto m
	}
l:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
d:
	x = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	Fn1041(m, h, c)
	a = m.M
g:
	m.G0 = c + 48
	bt = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_eq(bt, float64(0)) != 0 {
		goto n
	}
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	i = b + 432
	q = b + 304
	a4 = m.G0
	d = a4 - 48
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if P == 6 {
		goto o
	}
	if P != 33 {
		goto p
	}
	a5 = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*float64)(unsafe.Add(a, uint32(q)))
	r = Q + base.I32_trunc_sat_f64_u(bu)
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a6 == a5 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if a7 != 0 {
		goto r
	}
q:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = z
e:
	B = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(d))) = C
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = B
	Fn1041(m, i, d)
	a = m.M
h:
	m.G0 = d + 48
	bw = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_eq(bw, float64(0)) != 0 {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	R = 7
	S = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[3]))))
	s = S * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	if uint32(bd) <= uint32(j) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = j + T
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(j)>>4)))) = uint8(R)
	k = j
u:
	t = bc + k
	*(*int64)(unsafe.Add(a, uint32(t))) = 281474976972800
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	U = k + 16
	V = 2147483647
	if uint32(U) < uint32(V) {
		goto v
	}
	W = V
w:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = W
	D = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(k)
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	Fn672(m, b+416, b+288, b+272, 132808088)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	Fn682(m, b+368, b+256, b+240)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	Fn1948(m, l0, b+224, b+208, b+192, b+176)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if G != 1 {
		goto x
	}
	if F != 1 {
		goto c
	}
	if base.F64_ne(ad, ae) != 0 {
		goto c
	}
b:
	m.G0 = b + 448
	return
j:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(o)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+base.I32_trunc_sat_f64_u(bs))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[75]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(a3)>>4) & 1)
	goto g
k:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto g
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = *(*int64)(unsafe.Add(a, uint32(O+a0)))
	if e == 0 {
		w = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		Fn1984(m, c+32, e)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
s:
	Fn2003(m, 42, 40624)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2003(m, 42, 40592)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = *(*float64)(unsafe.Add(a, uint32(q)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+base.I32_trunc_sat_f64_u(bv))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[75]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(bb)>>4) & 1)
	goto h
p:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto h
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = *(*int64)(unsafe.Add(a, uint32(Q+a8)))
	if f == 0 {
		A = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = A
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = A
		goto e
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
		goto e
	}
	if f&4398046511104 != 0 {
		Fn1984(m, d+32, f)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
t:
	bf = Fn2005(m, T, R)
	a = m.M
	k = bf
	goto u
v:
	W = U
	goto w
a:
	return
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	Fn796(m, b+432, b+128)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	I = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = I
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	Fn672(m, b+368, b+112, b+96, 132808088)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	af = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+416))
	J = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if J != 1 {
		goto y
	}
	l = base.B2i32(n == 1) & base.F64_eq(af, ag)
f:
	if base.B2i32(Z != 33)&base.B2i32(uint32(Z+-8) < 4294967294)|l != 1 {
		goto b
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	L = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn672(m, b+400, b+48, b+32, 132808088)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if u&-129 == 67 {
		goto b
	}
	if u < 6 {
		goto b
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ac = 0
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bx) != ac) == ac {
		goto b
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	Fn667(m, b+368, b+16, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
x:
	X = base.I32_wrap_i64(F)
	Y = base.I32_wrap_i64(G)
	if Y&-129 != 67 {
		goto z
	}
	if X&-129 == 67 {
		goto A
	}
z:
	if Y != X {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ad) != base.I32_trunc_sat_f64_u(ae) {
		goto c
	}
	goto b
A:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	bj = Fn2095(m, b+160, b+144)
	a = m.M
	if bj != 0 {
		goto b
	}
	goto c
y:
	aa = base.I32_wrap_i64(n)
	ab = base.I32_wrap_i64(J)
	if ab&-129 != 67 {
		goto B
	}
	if aa&-129 == 67 {
		aK = *(*int64)(unsafe.Add(a, uint32(b)+440))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
		aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
		aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
		aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
		bm = Fn2095(m, b+80, b+64)
		a = m.M
		l = base.B2i32(bm != 0)
		goto f
	}
B:
	if ab != aa {
		l = 0
		goto f
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(af) == base.I32_trunc_sat_f64_u(ag))
	goto f
}
func Fn836(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bD, r, z, aq, ar, bE, bF, bG, H, bH, k, as, A, i, l, at int32
	var c, bI, bJ, au, bK, av, aw, j, ax, ay, az, bL, n, s, bM, bN int32
	var bO, I, bP, aA, J, B, bQ, bR, aB, bS, bT, bU, bV, aC, aD, K int32
	var C, bW, bX, bY, aE, bZ, o, t, b0, b1, b2, L, b3, aF, N, D int32
	var b4, b5, aG, b6, b7, b8, b9, E, b, aH, g, ca, cb, aI, cc, aJ int32
	var aK, h, O, cd, aL, aM, aN, u, ce, cf, cg, aO, aP, P, Q, aQ int32
	var aR, R, ch, aS, aT, S, ci, aU, aV, T, cj, aW, aX, U, ck, aY int32
	var V, W, cl, aZ, a0, cm, X, a1, a2, v, a3, a4, Y, a5, Z, w int32
	var a6, aa, p int32
	var a7, cn, co, a8, ab, cp, cq, a9, ba, ac, bb, ad, bc, bd, F, be int64
	var bf, bg, cr, cs, ct, bh, ae, cu, cv, bi, bj, af, bk, ag, bl, bm int64
	var G, bn, bo, bp, cw int64
	var cx, cy, bq, cz, br, x, ah, d, bs, ai, bt, bu, bv, aj, e, ak float64
	var f, bw, al, bx, by, bz, am, an, bA, ao, ap, y, bB, bC, q float64
	_, _, _, _, _, _ = bN, bS, bV, b1, b6, b9
	bD = m.G0
	r = bD - 16
	m.G0 = r
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	z = base.I32_wrap_i64(a7)
	if z == 9 {
		goto t
	}
	if z&-129 == 67 {
		goto a
	}
	if z < 6 {
		goto a
	}
	cx = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = base.I32_trunc_sat_f64_u(cx)
	ar = 0
	if base.B2i32(a7&4294967295 != 7)|base.B2i32(aq != ar) == ar {
		goto a
	}
	Fn1040(m, r, 9)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if z != bF {
		goto a
	}
	cy = *(*float64)(unsafe.Add(a, uint32(r)))
	if aq != base.I32_trunc_sat_f64_u(cy) {
		goto a
	}
	p = 195
	q = float64(42032)
b:
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(p) & 255
	m.G0 = r + 16
	return
t:
	H = 195
	bq = float64(42032)
	bH = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	cz = *(*float64)(unsafe.Add(a, uint32(l1)))
	as = k + base.I32_trunc_sat_f64_u(cz)
	A = *(*int32)(unsafe.Add(a, uint32(as)))
	if A == bH {
		p = H
		q = bq
		goto b
	}
	i = k + A
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 0 {
		p = H
		q = bq
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+22)))
	br = base.F64_convert_i32_s(A)
	if 1 <= l {
		goto u
	}
	p = at
	q = br
	goto b
a:
	Fn2003(m, 42, 42040)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	return
u:
	x = base.F64_convert_i32_u(A)
	c = 0
v:
	if c < 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = base.F64_convert_i32_s(bI)
	if base.F64_lt(base.F64_convert_i32_u(c), ah) == 0 {
		goto w
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(i+c)+4)))
	j = bJ
i:
	if 91 < j {
		goto x
	}
	switch j + -10 {
	case 0, 3:
		goto j
	case 1, 2:
		w = c
		goto c
	default:
	}
	if j != 47 {
		w = c
		goto c
	}
j:
	ax = l * 6
	ay = ax + 8
	if uint32(ay) < 8193 {
		goto y
	}
	az = 195
	bL = m.G0
	n = bL - 32
	m.G0 = n
	s = ay
k:
	bM = *(*int32)(unsafe.Add(a, _consts[8]))
	if bM != 0 {
		goto z
	}
	Fn2007(m)
	a = m.M
	goto k
A:
	p = at
	q = br
	goto b
h:
	aj = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(aj, float64(0)) != 0 {
		goto B
	}
	av = 2147483647
C:
	if base.F64_ne(aj, aj) != 0 {
		goto D
	}
	aw = av
E:
	j = aw
	goto i
w:
	d = base.F64_convert_i32_s(c)
	if base.F64_gt(ah, d) == 0 {
		goto F
	}
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) != 0 {
		bu = d
		goto G
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		au = 0
		goto H
	}
	bs = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), bs)), d)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto I
	}
	bt = ai
J:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bt))
H:
	bu = base.F64_convert_i32_s(au)
G:
	bv = base.F64_add(bu, x)
K:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(bv))+4)))
	j = bK
	goto i
F:
	if base.F64_le(ah, d) != 0 {
		goto h
	}
	bv = base.F64_add(x, d)
	goto K
I:
	bt = base.F64_add(ai, bs)
	goto J
B:
	av = -2147483648
	goto C
D:
	aw = 0
	goto E
c:
	a6 = w + 1
	if a6 < w {
		goto L
	}
	aa = a6
M:
	if aa < l {
		c = aa
		goto v
	}
	goto A
x:
	if j == 92 {
		goto N
	}
	if 2 <= uint32(j+-8232) {
		w = c
		goto c
	}
	goto j
N:
	w = c + 1
	goto c
e:
	b = k + E
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	g = aH
	e = float64(0)
O:
	if g < 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = base.F64_convert_i32_s(ca)
	if base.F64_lt(base.F64_convert_i32_u(g), ak) == 0 {
		goto P
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(i+g)+4)))
	h = cb
m:
	switch h + -91 {
	case 0:
		ap = float64(1)
		goto f
	case 1:
		goto Q
	case 2:
		goto R
	default:
	}
	if h != 47 {
		goto n
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	ch = 12124
	*(*uint16)(unsafe.Add(a, uint32(b+R)+4)) = uint16(ch)
	aS = -2
	if aS < R {
		goto S
	}
	aT = aS
T:
	y = e
	v = aT + 2
d:
	a3 = g
	bB = y
	a4 = v
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	Y = a3
	bC = bB
V:
	a5 = Y + 1
	if a5 < Y {
		goto W
	}
	Z = a5
X:
	if Z < l {
		g = Z
		e = bC
		goto O
	}
	p = H
	q = base.F64_convert_i32_u(E)
	goto b
y:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax+15)>>3))+uint32(_consts[64]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[3]))))
	K = aC * 12
	C = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	bW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	if uint32(bW) <= uint32(C) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4]))) = C + aD
	bX = *(*int32)(unsafe.Add(a, _consts[6]))
	bY = 195
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(C)>>4)))) = uint8(bY)
	E = C
	goto e
Z:
	E = aB
	goto e
aa:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = bT
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	cr = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(cr) >> 20)
	bU = *(*int32)(unsafe.Add(a, _consts[67]))
	bV = Fn1977(m, bU, 33561946, n)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = n + 32
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4]))) = B + aA
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bR+int32(uint32(B)>>4)))) = uint8(az)
	aB = B
	goto o
z:
	bN = 0
	cn = *(*int64)(unsafe.Add(a, _consts[68]))
	co = *(*int64)(unsafe.Add(a, _consts[69]))
	a8 = cn + co
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	cp = *(*int64)(unsafe.Add(a, _consts[71]))
	if cp < 51 {
		ad = ab
		goto ac
	}
	cq = *(*int64)(unsafe.Add(a, _consts[72]))
	a9 = cq << 1
	ba = 134217728
	if a9 < ba {
		goto ad
	}
	ac = ba
ae:
	if ab < ac {
		goto af
	}
	bb = ab
ag:
	ad = bb
ac:
	bc = 134217728
	bd = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(bd) < uint64(bc) {
		goto ah
	}
	F = 0
ai:
	be = 1048576
	if uint64(be) < uint64(F) {
		goto aj
	}
	bf = be
ak:
	if uint64(F) < uint64(ad) {
		goto al
	}
	bg = ad
am:
	if a8 < bg {
		goto an
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn2026(m, a8)
	a = m.M
an:
	if uint32(s) < 8193 {
		goto ao
	}
	bO = Fn2027(m, s, az)
	a = m.M
	aB = bO
	goto o
ad:
	ac = a9
	goto ae
af:
	bb = ac
	goto ag
ah:
	F = int64(uint64(bc-bd) >> 2)
	goto ai
aj:
	bf = F
	goto ak
al:
	bg = bf
	goto am
ao:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[64]))))
	bP = Fn2025(m, I)
	a = m.M
	if bP == 0 {
		goto aa
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[3]))))
	J = I * 12
	B = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[5])))
	if uint32(bQ) <= uint32(B) {
		s = aA
		goto k
	}
	goto ab
Y:
	aE = 195
	bZ = m.G0
	o = bZ - 32
	m.G0 = o
	t = aD
p:
	b0 = *(*int32)(unsafe.Add(a, _consts[8]))
	if b0 != 0 {
		goto ap
	}
	Fn2007(m)
	a = m.M
	goto p
aq:
	E = aG
	goto e
ar:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = b7
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	cw = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(cw) >> 20)
	b8 = *(*int32)(unsafe.Add(a, _consts[67]))
	b9 = Fn1977(m, b8, 33561946, o)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = o + 32
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4]))) = D + aF
	b5 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(D)>>4)))) = uint8(aE)
	aG = D
	goto q
ap:
	b1 = 0
	cs = *(*int64)(unsafe.Add(a, _consts[68]))
	ct = *(*int64)(unsafe.Add(a, _consts[69]))
	bh = cs + ct
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	cu = *(*int64)(unsafe.Add(a, _consts[71]))
	if cu < 51 {
		ag = ae
		goto at
	}
	cv = *(*int64)(unsafe.Add(a, _consts[72]))
	bi = cv << 1
	bj = 134217728
	if bi < bj {
		goto au
	}
	af = bj
av:
	if ae < af {
		goto aw
	}
	bk = ae
ax:
	ag = bk
at:
	bl = 134217728
	bm = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(bm) < uint64(bl) {
		goto ay
	}
	G = 0
az:
	bn = 1048576
	if uint64(bn) < uint64(G) {
		goto aA
	}
	bo = bn
aB:
	if uint64(G) < uint64(ag) {
		goto aC
	}
	bp = ag
aD:
	if bh < bp {
		goto aE
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn2026(m, bh)
	a = m.M
aE:
	if uint32(t) < 8193 {
		goto aF
	}
	b2 = Fn2027(m, t, aE)
	a = m.M
	aG = b2
	goto q
au:
	af = bi
	goto av
aw:
	bk = af
	goto ax
ay:
	G = int64(uint64(bl-bm) >> 2)
	goto az
aA:
	bo = G
	goto aB
aC:
	bp = bo
	goto aD
aF:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[64]))))
	b3 = Fn2025(m, L)
	a = m.M
	if b3 == 0 {
		goto ar
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[3]))))
	N = L * 12
	D = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4])))
	b4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[5])))
	if uint32(b4) <= uint32(D) {
		t = aF
		goto p
	}
	goto as
l:
	am = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(am, float64(0)) != 0 {
		goto aG
	}
	aJ = 2147483647
aH:
	if base.F64_ne(am, am) != 0 {
		goto aI
	}
	aK = aJ
aJ:
	h = aK
	goto m
P:
	f = base.F64_convert_i32_s(g)
	if base.F64_gt(ak, f) == 0 {
		goto aK
	}
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) != 0 {
		by = f
		goto aL
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		aI = 0
		goto aM
	}
	bw = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), bw)), f)
	if base.F64_lt(al, float64(0)) != 0 {
		goto aN
	}
	bx = al
aO:
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bx))
aM:
	by = base.F64_convert_i32_s(aI)
aL:
	bz = base.F64_add(by, x)
aP:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(bz))+4)))
	h = cc
	goto m
aK:
	if base.F64_le(ak, f) != 0 {
		goto l
	}
	bz = base.F64_add(x, f)
	goto aP
aN:
	bx = base.F64_add(al, bw)
	goto aO
aG:
	aJ = -2147483648
	goto aH
aI:
	aK = 0
	goto aJ
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(b+X)+4)) = uint8(h)
	a1 = -1
	if a1 < X {
		goto aQ
	}
	a2 = a1
aR:
	y = ap
	v = a2 + 1
	goto d
R:
	ap = float64(0)
	goto f
Q:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	cd = 92
	*(*uint8)(unsafe.Add(a, uint32(b+O)+4)) = uint8(cd)
	aL = -1
	if aL < O {
		goto aS
	}
	aM = aL
aT:
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + aN
	u = g + aN
	if l <= u {
		Y = u
		bC = e
		goto V
	}
	if g < -1 {
		goto r
	}
	an = base.F64_convert_i32_s(u)
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = base.F64_convert_i32_s(ce)
	if base.F64_lt(an, bA) == 0 {
		goto aU
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i+u)+4)))
	P = cf
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(b+Q)+4)) = uint8(P)
	aQ = -1
	if aQ < Q {
		goto aV
	}
	aR = aQ
aW:
	a3 = u
	bB = e
	a4 = aR + 1
	goto U
aS:
	aM = O
	goto aT
r:
	ao = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(ao, float64(0)) != 0 {
		goto aX
	}
	aO = 2147483647
aY:
	if base.F64_ne(ao, ao) != 0 {
		goto aZ
	}
	aP = aO
a0:
	P = aP
	goto s
aU:
	if base.F64_ge(an, bA) != 0 {
		goto r
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(base.F64_add(an, x)))+4)))
	P = cg
	goto s
aX:
	aO = -2147483648
	goto aY
aZ:
	aP = 0
	goto a0
aV:
	aR = Q
	goto aW
n:
	switch h + -10 {
	case 0:
		goto a1
	default:
	case 3:
		goto a2
	}
	if h&-2 == 8232 {
		goto a3
	}
	ap = e
	goto f
S:
	aT = R
	goto T
a2:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	cj = 29276
	*(*uint16)(unsafe.Add(a, uint32(b+T)+4)) = uint16(cj)
	aW = -2
	if aW < T {
		goto a4
	}
	aX = aW
a5:
	y = e
	v = aX + 2
	goto d
a1:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	ci = 28252
	*(*uint16)(unsafe.Add(a, uint32(b+S)+4)) = uint16(ci)
	aU = -2
	if aU < S {
		goto a6
	}
	aV = aU
a7:
	y = e
	v = aV + 2
	goto d
a6:
	aV = S
	goto a7
a4:
	aX = T
	goto a5
a3:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	ck = 30044
	*(*uint16)(unsafe.Add(a, uint32(b+U)+4)) = uint16(ck)
	aY = -2
	if aY < U {
		goto a8
	}
	V = aY
a9:
	W = b + V
	cl = 50
	*(*uint8)(unsafe.Add(a, uint32(W+8))) = uint8(cl)
	if h == 8232 {
		goto ba
	}
	aZ = 57
bb:
	*(*uint8)(unsafe.Add(a, uint32(W+9))) = uint8(aZ)
	a0 = 6
	cm = 12338
	*(*uint16)(unsafe.Add(a, uint32(W+a0))) = uint16(cm)
	y = e
	v = V + a0
	goto d
a8:
	V = U
	goto a9
ba:
	aZ = 56
	goto bb
aQ:
	a2 = X
	goto aR
W:
	Z = 2147483647
	goto X
L:
	aa = 2147483647
	goto M
}
func Fn876(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, n, o, R, S, T, U, p, q, r, V, W, X, Y, f, s int64
	var Z, aa, ab, t, ac, ad, u, v, w, ae, af, ag, ah, ai, g, x int64
	var aj, ak, al, y, am, an, ao, ap int64
	var aq, b, z, A, ar, as, at, B, C, D, au, av, aw, E, F, G int32
	var H, k, d, ax, e, ay, I, i, az, aA, aB, J, aC, K, aD, L int32
	var j, aE, aF, aG, N, aH, O, l, aI int32
	var aJ, aK, aL, aM, P, h, aN, Q float64
	_ = ay
	c = 0
	aq = m.G0
	b = aq - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	o = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	z = Fn2108(m, b+192, b+176)
	a = m.M
	if z != 2 {
		B = z
		goto k
	}
	if o == 2 {
		goto a
	}
	if o&4294967167 != 67 {
		goto a
	}
	A = base.I32_trunc_sat_f64_u(aJ)
	if A == 0 {
		goto l
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(as+A)))
	B = base.B2i32(at == ar)
k:
	if B == 0 {
		goto a
	}
l:
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
h:
	m.G0 = b + 336
	return
a:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	r = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	C = Fn2108(m, b+160, b+144)
	a = m.M
	if C != 2 {
		E = C
		goto m
	}
	if r == 2 {
		goto b
	}
	if r&4294967167 != 67 {
		goto b
	}
	D = base.I32_trunc_sat_f64_u(aK)
	if D == 0 {
		goto n
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+D)))
	E = base.B2i32(aw == au)
m:
	if E == 0 {
		goto b
	}
n:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto h
b:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 72
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	F = base.I32_trunc_sat_f64_u(aL)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(F)
	G = 0
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = base.I32_trunc_sat_f64_u(aM)
	P = base.F64_convert_i32_u(H)
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	d = k + F
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax == G {
		goto o
	}
	e = G
	h = float64(0)
p:
	ay = base.B2i32(-1 < e)
	if -1 < e {
		i = e
		goto q
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto r
	}
	I = 0
s:
	i = I
q:
	if 2147483646 < uint32(i) {
		goto i
	}
	if base.F64_ne(h, base.F64_convert_i32_u(i)) != 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(az) <= uint32(i) {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aA) <= uint32(i) {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int64)(unsafe.Add(a, uint32(k+aB+i<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
d:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
u:
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	K = Fn2108(m, b+96, b+80)
	a = m.M
	if K == 2 {
		goto v
	}
	if K != 0 {
		goto w
	}
v:
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	Fn1202(m, b+224, b+64, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto e
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_ne(aN, float64(0)) != 0 {
		goto x
	}
w:
	if -1 < e {
		j = e
		goto y
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto z
	}
	L = 0
A:
	j = L
y:
	if 2147483646 < uint32(j) {
		goto j
	}
	if base.F64_ne(h, base.F64_convert_i32_u(j)) != 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(aE) <= uint32(j) {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aF) <= uint32(j) {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int64)(unsafe.Add(a, uint32(k+aG+j<<3)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
C:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn2087(m, b+320, H, b)
	a = m.M
x:
	O = e + 1
	if O < e {
		goto D
	}
	l = O
E:
	Q = base.F64_convert_i32_s(l)
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(Q, base.F64_convert_i32_u(aI)) != 0 {
		e = l
		h = Q
		goto p
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = P
	goto h
r:
	I = -1
	goto s
c:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	goto d
i:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = h
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	Fn657(m, b+272, b+128, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	goto u
t:
	if f&4398046511104 != 0 {
		J = b + 320
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
e:
	return
z:
	L = -1
	goto A
f:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = y
	goto g
j:
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = h
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	Fn657(m, b+256, b+32, b+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	goto C
B:
	if g&4398046511104 != 0 {
		N = b + 320
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
D:
	l = 2147483647
	goto E
}
func Fn891(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aC, b, c, aD, j, L, N, x, k, aE, aF, aG, l, h, aH, aI int32
	var aJ, O, P, y, n, aK, aL, aM, o, i, aN, aO, aP, Q, R, S int32
	var z, p, aQ, aR, aS, f, e, q, T, A, U, V, r, B, aT, W int32
	var X, Y, Z, C, aa, D, aU, E, ab, F, ac, ad, ae, s, G, aV int32
	var af, ag, ah, ai, aj, H, ak, aW, I, al, J, am, aX, aY int32
	var g, aZ, a0, a1, a2, t, an, a3, a4, a5, u, ao, a6, a7, a8 int64
	var v, ap, aq, ar, as, at, a9, au, av, aw, d, ax, ay, az, aA, K float64
	var w, ba, aB float64
	_, _ = aW, aY
	aC = m.G0
	b = aC - 224
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = 1
	j = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	L = 195
	N = int32(*(*uint16)(unsafe.Add(a, uint32(j<<(uint(aD)%32))+uint32(_consts[3]))))
	x = j * 12
	k = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	aE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	if uint32(aE) <= uint32(k) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4]))) = k + N
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(k)>>4)))) = uint8(L)
	l = k
d:
	h = c + l
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	ap = base.F64_add(base.F64_floor(base.F64_div(v, float64(8.64e+07))), float64(4))
	aq = float64(7)
	ar = base.F64_add(base.F64_mul(base.F64_sub(ap, base.F64_mul(base.F64_floor(base.F64_div(ap, aq)), aq)), float64(3)), float64(30448))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ar))+4)))
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(aH)
	as = float64(1)
	at = base.F64_add(ar, as)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(at))+4)))
	*(*uint8)(unsafe.Add(a, uint32(h+5))) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(base.F64_add(at, as)))+4)))
	*(*uint8)(unsafe.Add(a, uint32(h+6))) = uint8(aJ)
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	Fn655(m, b+208, b+112)
	a = m.M
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+208))
	O = 195
	P = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[3]))))
	y = j * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	if uint32(aK) <= uint32(n) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4]))) = n + P
	aL = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(n)>>4)))) = uint8(O)
	o = n
f:
	i = c + o
	*(*int32)(unsafe.Add(a, uint32(i))) = 3
	au = base.F64_add(base.F64_mul(a9, float64(3)), float64(30480))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(au))+4)))
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(aN)
	av = float64(1)
	aw = base.F64_add(au, av)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aw))+4)))
	*(*uint8)(unsafe.Add(a, uint32(i+5))) = uint8(aO)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(base.F64_add(aw, av)))+4)))
	*(*uint8)(unsafe.Add(a, uint32(i+6))) = uint8(aP)
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	Fn653(m, b+208, b+96)
	a = m.M
	d = base.F64_add(base.F64_floor(base.F64_div(v, float64(3.1556952e+10))), float64(1970))
	ax = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(d, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(d, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(d, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(d, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(ax, v) == 0 {
		goto g
	}
	w = base.F64_add(d, float64(-1))
a:
	ba = *(*float64)(unsafe.Add(a, uint32(b)+208))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	R = 195
	S = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[3]))))
	z = Q * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	if uint32(aQ) <= uint32(p) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4]))) = p + S
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(p)>>4)))) = uint8(R)
	f = p
i:
	e = c + f
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	aB = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aB
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q < 1 {
		goto j
	}
	T = 2147483647
	if uint32(l) < uint32(T) {
		goto k
	}
	A = T
l:
	U = 2147483647
	if uint32(f) < uint32(U) {
		goto m
	}
	V = U
n:
	r = V
	B = A
o:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+B))))
	*(*uint8)(unsafe.Add(a, uint32(c+r)+4)) = uint8(aT)
	W = r + 1
	if W < r {
		goto p
	}
	X = W
q:
	Y = B + 1
	if Y < q+A {
		r = X
		B = Y
		goto o
	}
j:
	Z = 0
	if Z < q {
		goto r
	}
	C = Z
s:
	aa = 1
	D = C + aa
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	aU = 32
	*(*uint8)(unsafe.Add(a, uint32(e+C)+4)) = uint8(aU)
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if E < aa {
		goto t
	}
	ab = 2147483647
	if uint32(o) < uint32(ab) {
		goto u
	}
	F = ab
v:
	ac = D + f
	ad = 2147483647
	if uint32(ac) < uint32(ad) {
		goto w
	}
	ae = ad
x:
	s = ae
	G = F
y:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+G))))
	*(*uint8)(unsafe.Add(a, uint32(c+s)+4)) = uint8(aV)
	af = s + 1
	if af < s {
		goto z
	}
	ag = af
A:
	ah = G + 1
	if ah < E+F {
		s = ag
		G = ah
		goto y
	}
t:
	ai = E + D
	aj = 0
	if aj < ai {
		goto B
	}
	H = aj
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	ak = 32
	*(*uint8)(unsafe.Add(a, uint32(e+H)+4)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ba
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	an = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	aW = Fn712(m, b+80, b+64, b+48)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(e+I)+4)) = uint8(ak)
	al = -1
	if al < I {
		goto D
	}
	J = al
E:
	am = J + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if base.F64_lt(w, float64(0)) == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 2
	aX = 45
	*(*uint8)(unsafe.Add(a, uint32(e+am)+4)) = uint8(aX)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_abs(w)
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	ao = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	aY = Fn712(m, b+32, b+16, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = aB
	m.G0 = b + 224
	return
c:
	aG = Fn2005(m, N, L)
	a = m.M
	l = aG
	goto d
e:
	aM = Fn2005(m, P, O)
	a = m.M
	o = aM
	goto f
g:
	ay = float64(366)
	az = float64(400)
	if base.F64_eq(base.F64_sub(d, base.F64_mul(base.F64_floor(base.F64_div(d, az)), az)), float64(0)) != 0 {
		K = ay
		goto b
	}
	aA = float64(100)
	if base.F64_eq(base.F64_sub(d, base.F64_mul(base.F64_floor(base.F64_div(d, aA)), aA)), float64(0)) != 0 {
		goto G
	}
	if base.F64_eq(base.F64_add(d, base.F64_mul(base.F64_floor(base.F64_mul(d, float64(0.25))), float64(-4))), float64(0)) != 0 {
		K = ay
		goto b
	}
G:
	K = float64(365)
b:
	if base.F64_le(base.F64_add(base.F64_mul(K, float64(8.64e+07)), ax), v) == 0 {
		w = d
		goto a
	}
	w = base.F64_add(d, float64(1))
	goto a
h:
	aS = Fn2005(m, S, R)
	a = m.M
	f = aS
	goto i
k:
	A = l
	goto l
m:
	V = f
	goto n
p:
	X = 2147483647
	goto q
r:
	C = q
	goto s
u:
	F = o
	goto v
w:
	ae = ac
	goto x
z:
	ag = 2147483647
	goto A
B:
	H = ai
	goto C
D:
	J = I
	goto E
}
func Fn907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var eL, c, bH, bI, bJ, az, eM, d, b, bK, O, P, Q, eN, j, x int32
	var aA, eO, R, bL, aB, aC, aD, aE, eP, bM, S, aF, bN, bO, bP, T int32
	var bQ, bR, bS, bT, aG, U, V, bU, bV, aH, bW, bX, W, aI, bY, bZ int32
	var aJ, b0, b1, aK, eQ, eR, b2, aL, eS, b3, e, eT, b4, X, aM, k int32
	var eU, eV, eW, eX, eY, eZ, e0, y, b5, aN, e1, e2, b6, b7, e3, e4 int32
	var e5, b8, b9, ca, cb, cc, e6, e7, cd, ce, aO, cf, aP, e8, cg, ch int32
	var ci, e9, fa, cj, aQ, fb, ck, f, fc, cl, Y, aR, l, fd, fe, ff int32
	var fg, fh, fi, fj, z, cm, aS, fk, fl, cn, co, fm, cp, fn, cq, fo int32
	var fp, fq, aT, cr, fr, aU, aV, cs, n, aW, ct, fs, cu, A, cv, cw int32
	var cx, cy, cz, cA, cB, ft, cC, cD, aX, cE, cF, cG, cH, cI, aY, fu int32
	var Z, aa, cJ, ab, o, cK, aZ, a0, cL, cM, cN, fv, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, ac, cW, a1, ad, cX, ae, af, fw, p, B, a2, cY int32
	var ag, cZ, fx, a3, fy, a4, a5, a6, fz, c0, ah, a7, c1, c2, c3, ai int32
	var c4, c5, c6, c7, a8, aj, ak, c8, c9, a9, da, db, al, ba, dc, dd int32
	var bb, de, df, am, fA, fB, dg, bc, fC, dh, g, fD, di, an, bd, q int32
	var fE, fF, fG, fH, fI, fJ, fK, C, dj, be, fL, fM, dk, dl, fN, fO int32
	var fP, dm, dn, do, dp, fQ, fR, dq, dr, bf, ds, bg, fS, dt, du, ao int32
	var dv, dw, dx, fT, bh, bi, dy, r, bj, dz, fU, dA, D, dB, dC, dD int32
	var dE, dF, dG, dH, fV, dI, dJ, bk, dK, dL, dM, dN, dO, bl, fW, ap int32
	var aq, dP, ar, s, dQ, bm, bn, dR, dS, dT, fX, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, as, d2, bo int32
	var fY, fZ, at, E, t, d3, d4, F, h, f0, d5, G, d6, d7, au, H float64
	var d8, f1, f2, f3, f4, av, I, u, d9, ea, J, i, f5, eb, K, ec float64
	var ed, aw, f6, f7, f8 float64
	var L, bp, v, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, bq, br int64
	var bs, bt, ep, eq, bu, bv, ax, bw, er, bx, es, et, eu, N, by, w int64
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, bz, bA, bB, bC, eG int64
	var eH, bD, bE, ay, bF, eI, bG, eJ, eK int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eM, eQ, e3, e4, e6, e9, fm, fn, fp, fr, fu, fA, fN, fO, fQ, fT
	_ = fW
	eL = m.G0
	c = eL - 16
	m.G0 = c
	Fn880(m, c, l2)
	a = m.M
	if l2 != 0 {
		goto H
	}
	bH = 33741336
I:
	fY = *(*float64)(unsafe.Add(a, uint32(bH)))
	bI = base.I32_trunc_sat_f64_u(fY)
	bJ = 2147483647
	if uint32(bI) < uint32(bJ) {
		goto J
	}
	az = bJ
K:
	eM = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	b = *(*int32)(unsafe.Add(a, _consts[76]))
	if l2 != 0 {
		goto L
	}
	bK = 33742252
M:
	O = *(*int32)(unsafe.Add(a, uint32(bK)))
	if O < 1 {
		cg = b
		goto N
	}
	P = 0
O:
	if l1 < 1 {
		goto P
	}
	Q = d + az + P<<4
	eN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	j = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	x = *(*int32)(unsafe.Add(a, uint32(Q)))
	aA = (eN+-1)*j + x
	eO = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	fZ = *(*float64)(unsafe.Add(a, _consts[77]))
	at = base.F64_convert_i32_s(j)
	E = fZ
	R = l0
Q:
	bL = d + base.I32_trunc_sat_f64_u(E) + R<<3
	aB = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if aB < x {
		au = E
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(bL)))
	if aA < aC {
		au = E
		goto c
	}
	if x < aC {
		goto R
	}
	aD = x
S:
	aE = aD - x
	if j < 1 {
		goto h
	}
	if aE < 1 {
		goto h
	}
	eP = base.I32_rem_u_s(aE, j)
	h = base.F64_convert_i32_u(eP)
T:
	if aB < aA {
		goto U
	}
	aI = aA
V:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto i
	}
	aJ = base.I32_trunc_sat_f64_s(h)
	d5 = E
W:
	if aJ != 0 {
		goto X
	}
	b0 = 0
Y:
	b1 = b0 + aD
	if aI < b1 {
		au = d5
		goto c
	}
	aK = b1
Z:
	eQ = 0
	eR = *(*int32)(unsafe.Add(a, _consts[76]))
	b2 = (eR + 1) << 3
	aL = *(*int32)(unsafe.Add(a, _consts[78]))
	if b2 <= aL {
		goto aa
	}
	if aL != 0 {
		goto ab
	}
	G = float64(4096)
ac:
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto j
	}
	b3 = base.I32_trunc_sat_f64_s(G)
ad:
	e = b3
ae:
	if e < b2 {
		e = e << 1
		goto ae
	}
	if uint32(e) < 8193 {
		goto af
	}
	eT = Fn2005(m, e, 0)
	a = m.M
	y = eT
d:
	b5 = 2147483647
	if uint32(y) < uint32(b5) {
		goto ag
	}
	aN = b5
ah:
	d6 = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(d6, float64(0)) != 0 {
		goto k
	}
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[76]))
	b6 = e2 << 3
	if b6 == e1 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, b7+aN, b7+base.I32_trunc_sat_f64_u(d6), b6)
k:
	*(*int64)(unsafe.Add(a, _consts[79])) = 195
	e3 = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = base.F64_convert_i32_u(aN)
	*(*int32)(unsafe.Add(a, _consts[78])) = e
aa:
	et = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(c))) = et
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[76]))
	d7 = *(*float64)(unsafe.Add(a, _consts[77]))
	b8 = e5<<3 + base.I32_trunc_sat_f64_u(d7)
	b9 = 2147483647
	if uint32(b8) < uint32(b9) {
		goto ai
	}
	ca = b9
aj:
	cb = d + ca
	cc = eO + aK
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	e6 = 0
	e7 = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = e7 + 1
	cd = aK + j
	if cd <= aI {
		aK = cd
		goto Z
	}
	au = d7
c:
	ce = R + 1
	if ce < R {
		goto ak
	}
	aO = ce
al:
	if aO < l1+l0 {
		E = au
		R = aO
		goto Q
	}
P:
	cf = P + 1
	if cf < P {
		goto am
	}
	aP = cf
an:
	if aP < O {
		P = aP
		goto O
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[76]))
	cg = e8
N:
	ch = 3
	ci = l0 << (uint(ch) % 32)
	e9 = 0
	fa = *(*int32)(unsafe.Add(a, _consts[76]))
	cj = (fa + l1) << (uint(ch) % 32)
	aQ = *(*int32)(unsafe.Add(a, _consts[78]))
	if cj <= aQ {
		goto ao
	}
	if aQ != 0 {
		goto ap
	}
	H = float64(4096)
aq:
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto l
	}
	ck = base.I32_trunc_sat_f64_s(H)
ar:
	f = ck
as:
	if f < cj {
		f = f << 1
		goto as
	}
	if uint32(f) < 8193 {
		goto at
	}
	fc = Fn2005(m, f, 0)
	a = m.M
	z = fc
e:
	cm = 2147483647
	if uint32(z) < uint32(cm) {
		goto au
	}
	aS = cm
av:
	d8 = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(d8, float64(0)) != 0 {
		goto m
	}
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[76]))
	cn = fl << 3
	if cn == fk {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, co+aS, co+base.I32_trunc_sat_f64_u(d8), cn)
m:
	*(*int64)(unsafe.Add(a, _consts[79])) = 195
	fm = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = base.F64_convert_i32_u(aS)
	*(*int32)(unsafe.Add(a, _consts[78])) = f
ao:
	eu = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eu
	*(*int64)(unsafe.Add(a, uint32(c))) = eu
	cp = l1 << 3
	if cp == 0 {
		goto aw
	}
	fn = 0
	f1 = *(*float64)(unsafe.Add(a, _consts[77]))
	cq = d + base.I32_trunc_sat_f64_u(f1)
	fo = *(*int32)(unsafe.Add(a, _consts[76]))
	base.MemoryCopy(m, cq+fo<<3, cq+ci, cp)
aw:
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = fq + l1
	aT = l1 - b + cg
	cr = aT + b
	if aT < 2 {
		goto ax
	}
	fr = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	f2 = *(*float64)(unsafe.Add(a, _consts[77]))
	aV = base.I32_trunc_sat_f64_u(f2)
	cs = aU + aV
	n = b + 1
ay:
	aW = n << 3
	ct = cs + aW
	fs = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if n <= b {
		aX = aW
		goto n
	}
	A = aW
	cv = n + -1
az:
	cw = cs + A
	cx = *(*int32)(unsafe.Add(a, uint32(cw+-8)))
	if cx <= cu {
		aX = A
		goto n
	}
	cy = aV + A
	cz = 2147483647
	if uint32(cy) < uint32(cz) {
		goto aA
	}
	cA = cz
aB:
	cB = aU + cA
	ft = *(*int32)(unsafe.Add(a, uint32(cw+-4)))
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(cB))) = cx
	cC = A + -8
	cD = cv + -1
	if b <= cD {
		A = cC
		cv = cD
		goto az
	}
	aX = cC
n:
	cE = aX + aV
	cF = 2147483647
	if uint32(cE) < uint32(cF) {
		goto aC
	}
	cG = cF
aD:
	cH = aU + cG
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = fs
	*(*int32)(unsafe.Add(a, uint32(cH))) = cu
	cI = n + 1
	if cI < n {
		goto aE
	}
	aY = cI
aF:
	if aY < cr {
		n = aY
		goto ay
	}
ax:
	if aT < 1 {
		a1 = b
		goto aG
	}
	fu = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	f3 = *(*float64)(unsafe.Add(a, _consts[77]))
	aa = base.I32_trunc_sat_f64_u(f3)
	cJ = Z + aa
	ab = Z + (aa + b<<3)
	o = b
	cK = b
aH:
	aZ = o << 3
	a0 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if o <= b {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(cJ+aZ+-4)))
	if cM+1 < cL {
		goto o
	}
	if a0 <= cM {
		ac = o
		goto p
	}
	cN = aZ + -8
	fv = *(*int32)(unsafe.Add(a, uint32(cJ+cN)))
	cO = cN + aa
	cP = 2147483647
	if uint32(cO) < uint32(cP) {
		goto aI
	}
	cQ = cP
aJ:
	cR = Z + cQ
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(cR))) = fv
	ac = o
p:
	cW = cK + 1
	if cW < cr {
		ab = ab + 8
		o = ac
		cK = cW
		goto aH
	}
	a1 = ac
aG:
	*(*int32)(unsafe.Add(a, _consts[76])) = a1
	ad = a1 - b
	cX = *(*int32)(unsafe.Add(a, _consts[76]))
	if O < 1 {
		dt = cX
		goto aK
	}
	ae = 0
aL:
	if ad < 1 {
		goto aM
	}
	af = d + az + ae<<4
	fw = *(*int32)(unsafe.Add(a, uint32(af)+4))
	p = *(*int32)(unsafe.Add(a, uint32(af)+8))
	B = *(*int32)(unsafe.Add(a, uint32(af)))
	a2 = (fw+-1)*p + B
	cY = *(*int32)(unsafe.Add(a, uint32(af)+12))
	f4 = *(*float64)(unsafe.Add(a, _consts[77]))
	av = base.F64_convert_i32_s(p)
	I = f4
	ag = b
aN:
	cZ = d + base.I32_trunc_sat_f64_u(I) + ag<<3
	fx = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	a3 = fx - cY
	if a3 < B {
		aw = I
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a4 = fy - cY
	if a2 < a4 {
		aw = I
		goto f
	}
	if B < a4 {
		goto aO
	}
	a5 = B
aP:
	a6 = a5 - B
	if p < 1 {
		goto q
	}
	if a6 < 1 {
		goto q
	}
	fz = base.I32_rem_u_s(a6, p)
	i = base.F64_convert_i32_u(fz)
aQ:
	if a3 < a2 {
		goto aR
	}
	ba = a2
aS:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto r
	}
	bb = base.I32_trunc_sat_f64_s(i)
	eb = I
aT:
	if bb != 0 {
		goto aU
	}
	de = 0
aV:
	df = de + a5
	if ba < df {
		aw = eb
		goto f
	}
	am = df
aW:
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[76]))
	dg = (fB + 1) << 3
	bc = *(*int32)(unsafe.Add(a, _consts[78]))
	if dg <= bc {
		goto aX
	}
	if bc != 0 {
		goto aY
	}
	K = float64(4096)
aZ:
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto s
	}
	dh = base.I32_trunc_sat_f64_s(K)
a0:
	g = dh
a1:
	if g < dg {
		g = g << 1
		goto a1
	}
	if uint32(g) < 8193 {
		goto a2
	}
	fD = Fn2005(m, g, 0)
	a = m.M
	C = fD
g:
	dj = 2147483647
	if uint32(C) < uint32(dj) {
		goto a3
	}
	be = dj
a4:
	ec = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(ec, float64(0)) != 0 {
		goto t
	}
	fL = 0
	fM = *(*int32)(unsafe.Add(a, _consts[76]))
	dk = fM << 3
	if dk == fL {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dl+be, dl+base.I32_trunc_sat_f64_u(ec), dk)
t:
	*(*int64)(unsafe.Add(a, _consts[79])) = 195
	fN = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = base.F64_convert_i32_u(be)
	*(*int32)(unsafe.Add(a, _consts[78])) = g
aX:
	eK = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eK
	*(*int64)(unsafe.Add(a, uint32(c))) = eK
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[76]))
	ed = *(*float64)(unsafe.Add(a, _consts[77]))
	dm = fP<<3 + base.I32_trunc_sat_f64_u(ed)
	dn = 2147483647
	if uint32(dm) < uint32(dn) {
		goto a5
	}
	do = dn
a6:
	dp = d + do
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(dp))) = am
	fQ = 0
	fR = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = fR + 1
	dq = am + p
	if dq <= ba {
		am = dq
		goto aW
	}
	aw = ed
f:
	dr = ag + 1
	if dr < ag {
		goto a7
	}
	bf = dr
a8:
	if bf < ad+b {
		I = aw
		ag = bf
		goto aN
	}
aM:
	ds = ae + 1
	if ds < ae {
		goto a9
	}
	bg = ds
ba:
	if bg < O {
		ae = bg
		goto aL
	}
	fS = *(*int32)(unsafe.Add(a, _consts[76]))
	dt = fS
aK:
	du = dt - cX
	ao = du + ad
	dv = ao << 3
	if dv == 0 {
		goto bb
	}
	f6 = *(*float64)(unsafe.Add(a, _consts[77]))
	dw = d + base.I32_trunc_sat_f64_u(f6)
	base.MemoryCopy(m, dw+ci, dw+b<<3, dv)
bb:
	*(*int32)(unsafe.Add(a, _consts[76])) = ad + l0 + du
	dx = ao + l0
	if ao < 2 {
		goto bc
	}
	fT = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	f7 = *(*float64)(unsafe.Add(a, _consts[77]))
	bi = base.I32_trunc_sat_f64_u(f7)
	dy = bh + bi
	r = l0 + 1
bd:
	bj = r << 3
	dz = dy + bj
	fU = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	if r <= l0 {
		bk = bj
		goto u
	}
	D = bj
	dB = r + -1
be:
	dC = dy + D
	dD = *(*int32)(unsafe.Add(a, uint32(dC+-8)))
	if dD <= dA {
		bk = D
		goto u
	}
	dE = bi + D
	dF = 2147483647
	if uint32(dE) < uint32(dF) {
		goto bf
	}
	dG = dF
bg:
	dH = bh + dG
	fV = *(*int32)(unsafe.Add(a, uint32(dC+-4)))
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = fV
	*(*int32)(unsafe.Add(a, uint32(dH))) = dD
	dI = D + -8
	dJ = dB + -1
	if l0 <= dJ {
		D = dI
		dB = dJ
		goto be
	}
	bk = dI
u:
	dK = bk + bi
	dL = 2147483647
	if uint32(dK) < uint32(dL) {
		goto bh
	}
	dM = dL
bi:
	dN = bh + dM
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = fU
	*(*int32)(unsafe.Add(a, uint32(dN))) = dA
	dO = r + 1
	if dO < r {
		goto bj
	}
	bl = dO
bk:
	if bl < dx {
		r = bl
		goto bd
	}
bc:
	if ao < 1 {
		bo = l0
		goto bl
	}
	fW = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	f8 = *(*float64)(unsafe.Add(a, _consts[77]))
	aq = base.I32_trunc_sat_f64_u(f8)
	dP = ap + aq
	ar = ap + (aq + l0<<3)
	s = l0
	dQ = l0
bm:
	bm = s << 3
	bn = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	dR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if s <= l0 {
		goto v
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dP+bm+-4)))
	if dS+1 < dR {
		goto v
	}
	if bn <= dS {
		as = s
		goto w
	}
	dT = bm + -8
	fX = *(*int32)(unsafe.Add(a, uint32(dP+dT)))
	dU = dT + aq
	dV = 2147483647
	if uint32(dU) < uint32(dV) {
		goto bn
	}
	dW = dV
bo:
	dX = ap + dW
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(dX))) = fX
	as = s
w:
	d2 = dQ + 1
	if d2 < dx {
		ar = ar + 8
		s = as
		dQ = d2
		goto bm
	}
	bo = as
bl:
	*(*int32)(unsafe.Add(a, _consts[76])) = bo
	m.G0 = c + 16
	return bo - l0
H:
	bH = 33741352
	goto I
J:
	az = bI
	goto K
L:
	bK = 33742256
	goto M
R:
	aD = aC
	goto S
h:
	t = base.F64_convert_i32_s(aE)
	L = base.I64_reinterpret_f64(at)
	bp = L << 1
	if bp == 0 {
		goto x
	}
	if base.F64_ne(at, at) != 0 {
		goto x
	}
	v = base.I64_reinterpret_f64(t)
	bM = 2047
	S = base.I32_wrap_i64(int64(uint64(v)>>52)) & bM
	if S != bM {
		goto bp
	}
x:
	d3 = base.F64_mul(t, at)
	F = base.F64_div(d3, d3)
a:
	h = F
	goto T
bp:
	ee = v << 1
	if uint64(bp) < uint64(ee) {
		goto bq
	}
	if ee == bp {
		goto br
	}
	d4 = t
bs:
	F = d4
	goto a
bq:
	aF = base.I32_wrap_i64(int64(uint64(L)>>52)) & 2047
	if S != 0 {
		goto bt
	}
	bN = 0
	ef = v << 12
	if ef < 0 {
		T = bN
		goto bu
	}
	eg = ef
	bO = bN
bv:
	bP = bO + -1
	eh = eg << 1
	if -1 < eh {
		eg = eh
		bO = bP
		goto bv
	}
	T = bP
bu:
	ei = v << (uint(base.I64_extend_i32_u(1-T)) % 64)
	if aF != 0 {
		ek = ei
		bQ = T
		goto y
	}
	el = ei
	bR = T
bw:
	em = L << 12
	if 0 <= em {
		goto bx
	}
	aG = 0
by:
	bq = L << (uint(base.I64_extend_i32_u(1-aG)) % 64)
	br = el
	U = bR
	V = aG
bz:
	if U <= V {
		bu = br
		aH = U
		goto z
	}
	bs = br
	bU = U
bA:
	bt = bs - bq
	if bt <= -1 {
		ep = bs
		goto A
	}
	if bt != 0 {
		ep = bt
		goto A
	}
	F = base.F64_mul(t, float64(0))
	goto a
br:
	d4 = base.F64_mul(t, float64(0))
	goto bs
y:
	bq = L&4503599627370495 | 4503599627370496
	br = ek
	U = bQ
	V = aF
	goto bz
bt:
	ej = v&4503599627370495 | 4503599627370496
	if aF == 0 {
		el = ej
		bR = S
		goto bw
	}
	ek = ej
	bQ = S
	goto y
bx:
	en = em
	bS = 0
bB:
	bT = bS + -1
	eo = en << 1
	if -1 < eo {
		en = eo
		bS = bT
		goto bB
	}
	aG = bT
	goto by
z:
	bv = bu - bq
	if bv <= -1 {
		ax = bu
		goto B
	}
	if bv != 0 {
		ax = bv
		goto B
	}
	F = base.F64_mul(t, float64(0))
	goto a
bC:
	bu = eq
	aH = V
	goto z
A:
	eq = ep << 1
	bV = bU + -1
	if V < bV {
		bs = eq
		bU = bV
		goto bA
	}
	goto bC
B:
	if 4503599627370495 < uint64(ax) {
		bx = ax
		W = aH
		goto bD
	}
	bw = ax
	bW = aH
bE:
	bX = bW + -1
	er = bw << 1
	if uint64(bw) < 2251799813685248 {
		bw = er
		bW = bX
		goto bE
	}
	bx = er
	W = bX
bD:
	if W <= 0 {
		goto bF
	}
	es = bx + -4503599627370496 | base.I64_extend_i32_u(W)<<52
bG:
	F = base.F64_reinterpret_i64(es | v&int64(-9223372036854775807-1))
	goto a
bF:
	es = int64(uint64(bx) >> (uint(base.I64_extend_i32_u(1-W)) % 64))
	goto bG
U:
	aI = aB
	goto V
i:
	if base.F64_lt(h, float64(0)) != 0 {
		goto bH
	}
	bY = 2147483647
bI:
	if base.F64_ne(h, h) != 0 {
		goto bJ
	}
	bZ = bY
bK:
	f0 = *(*float64)(unsafe.Add(a, _consts[77]))
	aJ = bZ
	d5 = f0
	goto W
bH:
	bY = -2147483648
	goto bI
bJ:
	bZ = 0
	goto bK
X:
	b0 = j - aJ
	goto Y
j:
	eS = Fn1992(m, G)
	a = m.M
	b3 = eS
	goto ad
ab:
	G = base.F64_convert_i32_s(aL)
	goto ac
af:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[64]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b4<<1)+uint32(_consts[3]))))
	aM = b4 * 12
	k = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[4])))
	eU = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[5])))
	if uint32(eU) <= uint32(k) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[4]))) = k + X
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[6]))
	eX = 254
	*(*uint8)(unsafe.Add(a, uint32(eW+int32(uint32(k)>>4)))) = uint8(eX)
	if X == eV {
		y = k
		goto d
	}
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, eZ+k, eY, X)
	y = k
	goto d
bL:
	e0 = Fn2005(m, X, 0)
	a = m.M
	y = e0
	goto d
ag:
	aN = y
	goto ah
ai:
	ca = b8
	goto aj
ak:
	aO = 2147483647
	goto al
am:
	aP = 2147483647
	goto an
l:
	fb = Fn1992(m, H)
	a = m.M
	ck = fb
	goto ar
ap:
	H = base.F64_convert_i32_s(aQ)
	goto aq
at:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[64]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(cl<<1)+uint32(_consts[3]))))
	aR = cl * 12
	l = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[4])))
	fd = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[5])))
	if uint32(fd) <= uint32(l) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[4]))) = l + Y
	fe = 0
	ff = *(*int32)(unsafe.Add(a, _consts[6]))
	fg = 254
	*(*uint8)(unsafe.Add(a, uint32(ff+int32(uint32(l)>>4)))) = uint8(fg)
	if Y == fe {
		z = l
		goto e
	}
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, fi+l, fh, Y)
	z = l
	goto e
bM:
	fj = Fn2005(m, Y, 0)
	a = m.M
	z = fj
	goto e
au:
	aS = z
	goto av
aA:
	cA = cy
	goto aB
aC:
	cG = cE
	goto aD
aE:
	aY = 2147483647
	goto aF
o:
	cS = aZ + aa
	cT = 2147483647
	if uint32(cS) < uint32(cT) {
		goto bN
	}
	cU = cT
bO:
	cV = Z + cU
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(cV))) = cL
	ac = o + 1
	goto p
aI:
	cQ = cO
	goto aJ
bN:
	cU = cS
	goto bO
aO:
	a5 = a4
	goto aP
q:
	u = base.F64_convert_i32_s(a6)
	N = base.I64_reinterpret_f64(av)
	by = N << 1
	if by == 0 {
		goto C
	}
	if base.F64_ne(av, av) != 0 {
		goto C
	}
	w = base.I64_reinterpret_f64(u)
	c0 = 2047
	ah = base.I32_wrap_i64(int64(uint64(w)>>52)) & c0
	if ah != c0 {
		goto bP
	}
C:
	d9 = base.F64_mul(u, av)
	J = base.F64_div(d9, d9)
b:
	i = J
	goto aQ
bP:
	ev = w << 1
	if uint64(by) < uint64(ev) {
		goto bQ
	}
	if ev == by {
		goto bR
	}
	ea = u
bS:
	J = ea
	goto b
bQ:
	a7 = base.I32_wrap_i64(int64(uint64(N)>>52)) & 2047
	if ah != 0 {
		goto bT
	}
	c1 = 0
	ew = w << 12
	if ew < 0 {
		ai = c1
		goto bU
	}
	ex = ew
	c2 = c1
bV:
	c3 = c2 + -1
	ey = ex << 1
	if -1 < ey {
		ex = ey
		c2 = c3
		goto bV
	}
	ai = c3
bU:
	ez = w << (uint(base.I64_extend_i32_u(1-ai)) % 64)
	if a7 != 0 {
		eB = ez
		c4 = ai
		goto D
	}
	eC = ez
	c5 = ai
bW:
	eD = N << 12
	if 0 <= eD {
		goto bX
	}
	a8 = 0
bY:
	bz = N << (uint(base.I64_extend_i32_u(1-a8)) % 64)
	bA = eC
	aj = c5
	ak = a8
bZ:
	if aj <= ak {
		bD = bA
		a9 = aj
		goto E
	}
	bB = bA
	c8 = aj
b0:
	bC = bB - bz
	if bC <= -1 {
		eG = bB
		goto F
	}
	if bC != 0 {
		eG = bC
		goto F
	}
	J = base.F64_mul(u, float64(0))
	goto b
bR:
	ea = base.F64_mul(u, float64(0))
	goto bS
D:
	bz = N&4503599627370495 | 4503599627370496
	bA = eB
	aj = c4
	ak = a7
	goto bZ
bT:
	eA = w&4503599627370495 | 4503599627370496
	if a7 == 0 {
		eC = eA
		c5 = ah
		goto bW
	}
	eB = eA
	c4 = ah
	goto D
bX:
	eE = eD
	c6 = 0
b1:
	c7 = c6 + -1
	eF = eE << 1
	if -1 < eF {
		eE = eF
		c6 = c7
		goto b1
	}
	a8 = c7
	goto bY
E:
	bE = bD - bz
	if bE <= -1 {
		ay = bD
		goto G
	}
	if bE != 0 {
		ay = bE
		goto G
	}
	J = base.F64_mul(u, float64(0))
	goto b
b2:
	bD = eH
	a9 = ak
	goto E
F:
	eH = eG << 1
	c9 = c8 + -1
	if ak < c9 {
		bB = eH
		c8 = c9
		goto b0
	}
	goto b2
G:
	if 4503599627370495 < uint64(ay) {
		bG = ay
		al = a9
		goto b3
	}
	bF = ay
	da = a9
b4:
	db = da + -1
	eI = bF << 1
	if uint64(bF) < 2251799813685248 {
		bF = eI
		da = db
		goto b4
	}
	bG = eI
	al = db
b3:
	if al <= 0 {
		goto b5
	}
	eJ = bG + -4503599627370496 | base.I64_extend_i32_u(al)<<52
b6:
	J = base.F64_reinterpret_i64(eJ | w&int64(-9223372036854775807-1))
	goto b
b5:
	eJ = int64(uint64(bG) >> (uint(base.I64_extend_i32_u(1-al)) % 64))
	goto b6
aR:
	ba = a3
	goto aS
r:
	if base.F64_lt(i, float64(0)) != 0 {
		goto b7
	}
	dc = 2147483647
b8:
	if base.F64_ne(i, i) != 0 {
		goto b9
	}
	dd = dc
ca:
	f5 = *(*float64)(unsafe.Add(a, _consts[77]))
	bb = dd
	eb = f5
	goto aT
b7:
	dc = -2147483648
	goto b8
b9:
	dd = 0
	goto ca
aU:
	de = p - bb
	goto aV
s:
	fC = Fn1992(m, K)
	a = m.M
	dh = fC
	goto a0
aY:
	K = base.F64_convert_i32_s(bc)
	goto aZ
a2:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[64]))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(di<<1)+uint32(_consts[3]))))
	bd = di * 12
	q = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[4])))
	fE = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[5])))
	if uint32(fE) <= uint32(q) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[4]))) = q + an
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[6]))
	fH = 254
	*(*uint8)(unsafe.Add(a, uint32(fG+int32(uint32(q)>>4)))) = uint8(fH)
	if an == fF {
		C = q
		goto g
	}
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, fJ+q, fI, an)
	C = q
	goto g
cb:
	fK = Fn2005(m, an, 0)
	a = m.M
	C = fK
	goto g
a3:
	be = C
	goto a4
a5:
	do = dm
	goto a6
a7:
	bf = 2147483647
	goto a8
a9:
	bg = 2147483647
	goto ba
bf:
	dG = dE
	goto bg
bh:
	dM = dK
	goto bi
bj:
	bl = 2147483647
	goto bk
v:
	dY = bm + aq
	dZ = 2147483647
	if uint32(dY) < uint32(dZ) {
		goto cc
	}
	d0 = dZ
cd:
	d1 = ap + d0
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(d1))) = dR
	as = s + 1
	goto w
bn:
	dW = dU
	goto bo
cc:
	d0 = dY
	goto cd
}
func Fn1002(m *base.Module) int32 {
	b := m.M
	var S, a, g, T, h, i, j, e, d, U, V, W, c, f, k, l int32
	var n, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, o int32
	var p, q, r, s, t, ak, u, v, w, x, al, am, y, z, A, B int64
	var an, ao, C, D, E, F, ap, aq, G, H, I, J, ar, as, K, L int64
	var N, at, au, av, aw, ax, O, P, ay, az, aA, aB, Q, R, aC, aD int64
	var aE, aF int64
	S = m.G0
	a = S - 704
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[80]))
	if g != 0 {
		o = g
		goto b
	}
	T = *(*int32)(unsafe.Add(b, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[81])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[3]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[4])))
	U = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[5])))
	if uint32(U) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[4]))) = d + j
	V = *(*int32)(unsafe.Add(b, _consts[6]))
	*(*uint8)(unsafe.Add(b, uint32(V+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = T + c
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
	*(*int32)(unsafe.Add(b, _consts[80])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(c)
	p = 4675756760001150976
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = p
	q = 4679445621512339456
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = t
	ak = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = q
	Fn956(m, a+688, a+384, a+368, a+352, 10)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = 4663626947723526144
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = v
	w = 4679445071756525568
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = x
	al = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = am
	Fn956(m, a+688, a+336, a+320, a+304, 10)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 4663635743816548352
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = z
	A = 4679446171268153344
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = B
	an = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ao
	Fn956(m, a+688, a+288, a+272, a+256, 10)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = 4676906849163804672
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = D
	E = 4679444522000711680
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = F
	ap = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aq
	Fn956(m, a+688, a+240, a+224, a+208, 10)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	G = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = H
	I = 4679446721023967232
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = J
	ar = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = as
	Fn956(m, a+688, a+192, a+176, a+160, 10)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = 4625196817309499392
	ac = *(*int32)(unsafe.Add(b, _consts[82]))
	if ac != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, _consts[82])) = 1
	K = 4678819999396134912
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = L
	Fn663(m, a+688, a+144)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = 4644477853214179328
	ae = Fn1002(m)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = base.F64_convert_i32_u(ae)
	N = 7
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = N
	at = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ax
	Fn725(m, a+624, a+128, a+112, a+96, 0)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = O
	P = 4678819999396134912
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = P
	ay = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = O
	Fn956(m, a+688, a+80, a+64, a+48, 10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Q = 4674637457164075008
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = R
	*(*int64)(unsafe.Add(b, uint32(a))) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	aC = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aD
	aE = *(*int64)(unsafe.Add(b, _consts[83]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aE
	aF = *(*int64)(unsafe.Add(b, _consts[84]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aF
	Fn956(m, a+688, a+32, a+16, a, 2)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, _consts[80]))
	o = aj
b:
	m.G0 = a + 704
	return o
c:
	W = Fn2005(m, j, i)
	b = m.M
	c = W
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1113(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, bE, b float64
	var an, o, w, x, f, ao, ap, p, h, q, i, aq, j, c, r, y int32
	var z, ar, A, as, B, at, au, av, aw, ax, C, D, ay, E, az, aA int32
	var aB, F, G, aC, H, aD, aE, aF, aG, aH, aI, s, g, I, J, aJ int32
	var K, aK, L, aL, aM, aN, aO, aP, N, O, aQ, P, aR, aS, aT, Q int32
	var R, aU, S, aV, aW, aX, aY, aZ, a0, a1, t, a2, k, l, a3, n int32
	var d, u, T, U, a4, V, a5, W, a6, a7, a8, a9, ba, X, Y, bb int32
	var Z, bc, bd, be, aa, ab, bf, ac, bg, bh, bi, bj, bk, bl, v, ad int32
	var ae, bm, af, bn, ag, bo, bp, bq, br, bs, ah, bt, ai, aj, bu, bv int32
	var bw, ak, al, bx, am, by, bz, bA, bB, bC, bD int32
	e = float64(0)
	an = l2 + -1
	if an < 0 {
		b = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = base.I32_trunc_sat_f64_u(bE)
	x = *(*int32)(unsafe.Add(a, uint32(o+w)))
	f = o + 34572
	ao = 2147483647
	if uint32(w) < uint32(ao) {
		goto g
	}
	ap = ao
h:
	p = o + ap
	h = an
i:
	q = h + -1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(p+h<<1)+4)))
	if h != 0 {
		goto j
	}
	j = q
	c = i
c:
	r = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = r
	y = r
	z = r
	ar = r
k:
	A = y + 1
	as = int32(*(*int8)(unsafe.Add(a, uint32(f+y))))
	B = int32(int64(as&127<<(uint(z)%32)) | int64(ar))
	if as < 0 {
		y = A
		z = z + 7
		ar = B
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = A
	if B < 1 {
		goto e
	}
	at = 0
	au = A
	av = at
	aw = at
l:
	ax = 0
	C = au
	D = ax
	ay = ax
m:
	E = C + 1
	az = int32(*(*int8)(unsafe.Add(a, uint32(f+C))))
	aA = int32(int64(az&127<<(uint(D)%32)) | int64(ay))
	if az < 0 {
		C = E
		D = D + 7
		ay = aA
		goto m
	}
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = E
	F = E
	G = aB
	aC = aB
n:
	H = F + 1
	aD = int32(*(*int8)(unsafe.Add(a, uint32(f+F))))
	aE = int32(int64(aD&127<<(uint(G)%32)) | int64(aC))
	if aD < 0 {
		F = H
		G = G + 7
		aC = aE
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = H
	aF = aA + aw
	if c < aF {
		goto e
	}
	aG = aE + aF
	if c <= aG {
		goto o
	}
	aH = 1
	aI = av + aH
	if aI != B {
		au = H
		av = aI
		aw = aG + aH
		goto l
	}
e:
	s = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = s
	g = o + 34212
	I = s
	J = s
	aJ = s
p:
	K = I + 1
	aK = int32(*(*int8)(unsafe.Add(a, uint32(g+I))))
	L = int32(int64(aK&127<<(uint(J)%32)) | int64(aJ))
	if aK < 0 {
		I = K
		J = J + 7
		aJ = L
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = K
	if L < 1 {
		b = e
		goto a
	}
	aL = 0
	aM = K
	aN = aL
	aO = aL
q:
	aP = 0
	N = aM
	O = aP
	aQ = aP
r:
	P = N + 1
	aR = int32(*(*int8)(unsafe.Add(a, uint32(g+N))))
	aS = int32(int64(aR&127<<(uint(O)%32)) | int64(aQ))
	if aR < 0 {
		N = P
		O = O + 7
		aQ = aS
		goto r
	}
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = P
	Q = P
	R = aT
	aU = aT
s:
	S = Q + 1
	aV = int32(*(*int8)(unsafe.Add(a, uint32(g+Q))))
	aW = int32(int64(aV&127<<(uint(R)%32)) | int64(aU))
	if aV < 0 {
		Q = S
		R = R + 7
		aU = aW
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = S
	aX = aS + aO
	if c < aX {
		b = e
		goto a
	}
	aY = aW + aX
	if c <= aY {
		goto t
	}
	aZ = 1
	a0 = aN + aZ
	if a0 != L {
		aM = S
		aN = a0
		aO = aY + aZ
		goto q
	}
	b = e
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = b
	return
g:
	ap = w
	goto h
u:
	b = e
	goto a
j:
	if i&64512 != 56320 {
		j = q
		c = i
		goto c
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(p+q<<1)+4)))
	if aq&64512 != 55296 {
		j = q
		c = i
		goto c
	}
	j = h + -2
	c = i + aq<<10 + -56613888
	goto c
o:
	if 0 <= j {
		h = j
		goto i
	}
	goto u
t:
	a1 = l2 + 1
	if x <= a1 {
		goto b
	}
	t = a1
v:
	a2 = 1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(p+t<<(uint(a2)%32))+4)))
	l = t + a2
	if l < x {
		goto w
	}
	n = l
	d = k
d:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = u
	T = u
	U = u
	a4 = u
x:
	V = T + 1
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(f+T))))
	W = int32(int64(a5&127<<(uint(U)%32)) | int64(a4))
	if a5 < 0 {
		T = V
		U = U + 7
		a4 = W
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = V
	if W < 1 {
		goto f
	}
	a6 = 0
	a7 = V
	a8 = a6
	a9 = a6
y:
	ba = 0
	X = a7
	Y = ba
	bb = ba
z:
	Z = X + 1
	bc = int32(*(*int8)(unsafe.Add(a, uint32(f+X))))
	bd = int32(int64(bc&127<<(uint(Y)%32)) | int64(bb))
	if bc < 0 {
		X = Z
		Y = Y + 7
		bb = bd
		goto z
	}
	be = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = Z
	aa = Z
	ab = be
	bf = be
A:
	ac = aa + 1
	bg = int32(*(*int8)(unsafe.Add(a, uint32(f+aa))))
	bh = int32(int64(bg&127<<(uint(ab)%32)) | int64(bf))
	if bg < 0 {
		aa = ac
		ab = ab + 7
		bf = bh
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = ac
	bi = bd + a9
	if d < bi {
		goto f
	}
	bj = bh + bi
	if d <= bj {
		goto B
	}
	bk = 1
	bl = a8 + bk
	if bl != W {
		a7 = ac
		a8 = bl
		a9 = bj + bk
		goto y
	}
f:
	v = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = v
	ad = v
	ae = v
	bm = v
C:
	af = ad + 1
	bn = int32(*(*int8)(unsafe.Add(a, uint32(g+ad))))
	ag = int32(int64(bn&127<<(uint(ae)%32)) | int64(bm))
	if bn < 0 {
		ad = af
		ae = ae + 7
		bm = ag
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = af
	if ag < 1 {
		goto b
	}
	bo = 0
	bp = af
	bq = bo
	br = bo
D:
	bs = 0
	ah = bp
	bt = bs
	ai = bs
E:
	aj = ah + 1
	bu = int32(*(*int8)(unsafe.Add(a, uint32(g+ah))))
	bv = int32(int64(bu&127<<(uint(ai)%32)) | int64(bt))
	if bu < 0 {
		ah = aj
		bt = bv
		ai = ai + 7
		goto E
	}
	bw = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = aj
	ak = aj
	al = bw
	bx = bw
F:
	am = ak + 1
	by = int32(*(*int8)(unsafe.Add(a, uint32(g+ak))))
	bz = int32(int64(by&127<<(uint(al)%32)) | int64(bx))
	if by < 0 {
		ak = am
		al = al + 7
		bx = bz
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = am
	bA = bv + br
	if d < bA {
		goto b
	}
	bB = bz + bA
	if d <= bB {
		b = e
		goto a
	}
	bC = 1
	bD = bq + bC
	if bD != ag {
		bp = am
		bq = bD
		br = bB + bC
		goto D
	}
b:
	b = float64(1)
	goto a
w:
	if k&64512 != 55296 {
		n = l
		d = k
		goto d
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(p+l<<1)+4)))
	if a3&64512 != 56320 {
		n = l
		d = k
		goto d
	}
	n = t + 2
	d = k<<10 + a3 + -56613888
	goto d
B:
	if n < x {
		t = n
		goto v
	}
	goto b
	goto b
}
func Fn1196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aY, b, aa, aZ, a0, a1, d, a2, B, e, ab, ac, ad, a3, f, k int32
	var a4, a5, a6, C, a7, ae, D, p, a8, a9, af, ba, bb, bc, bd, ag int32
	var ah, E, q, be, bf, bg, ai, bh, g, l, bi, bj, bk, F, bl, aj int32
	var G, r, bm, bn, ak, bo, bp, bq, br, h, al, am, H, I, s, t int32
	var u, bs, an, bt, ao, bu, bv, J, K, ap, L, N, aq, bw, ar, O int32
	var as, bx, by, bz, bA, bB, at, au, av, bC int32
	var v, bD, bE, bF, bG, bH, bI, bJ, bK, bL, aw, P, bM, bN, ax, ay int64
	var Q, az, R, aA, aB, w, aC, aD, aE, bO, bP, bQ, aF, S, bR, bS int64
	var aG, aH, T, aI, U, aJ, aK, x, aL, aM, aN, bT, bU, bV, bW, bX int64
	var y, bY, bZ, b0, b1 int64
	var b2, b3, aO, aP, V, b4, b5, i, W, aQ, aR, n, b6, b7, j, X float64
	var aS, aT, o, z, aU, Y, A, aV, Z, c, aW, aX float64
	_, _, _, _, _, _ = a5, ba, bd, bj, bo, br
	aY = m.G0
	b = aY - 144
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch aa {
	case 0:
		goto m
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto n
	default:
	}
	if aa != 67 {
		goto b
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	V = b2
	O = aZ
f:
	as = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(V))))
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bx != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(as)
o:
	by = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if by != 1 {
		goto p
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = b4
q:
	W = float64(0)
	if base.F64_gt(i, W)|base.F64_lt(i, W) != 1 {
		n = W
		goto c
	}
	if base.F64_ne(base.F64_abs(i), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto r
	}
	n = i
c:
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA != 1 {
		goto s
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = b6
t:
	X = float64(0)
	if base.F64_gt(j, X)|base.F64_lt(j, X) != 1 {
		o = X
		goto d
	}
	if base.F64_ne(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto u
	}
	o = j
d:
	z = base.F64_convert_i32_s(as)
	aU = float64(0)
	if base.F64_lt(n, aU) != 0 {
		goto v
	}
	Y = n
w:
	if base.F64_gt(Y, z) != 0 {
		goto x
	}
	A = Y
y:
	aV = float64(0)
	if base.F64_lt(o, aV) != 0 {
		goto z
	}
	Z = o
A:
	if base.F64_gt(Z, z) != 0 {
		goto B
	}
	c = Z
C:
	if base.F64_gt(A, c) != 0 {
		goto D
	}
	aW = c
	aX = A
E:
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn1197(m, l0, b+32, b+16, b)
	a = m.M
	m.G0 = b + 144
	return
F:
	Fn2003(m, 42, 28952)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bD&4294967167 != 67 {
		goto G
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bF
H:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bJ
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a2 != 195 {
		V = aO
		O = d
		goto f
	}
	B = base.I32_trunc_sat_f64_u(aO)
	e = *(*int32)(unsafe.Add(a, uint32(d+B)))
	ab = e << 1
	ac = ab + 6
	if uint32(ac) < 8193 {
		goto I
	}
	ad = 67
	a3 = m.G0
	f = a3 - 32
	m.G0 = f
	k = ac
g:
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a4 != 0 {
		goto J
	}
	Fn2007(m)
	a = m.M
	goto g
n:
	b3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b3) == 0 {
		goto F
	}
	goto b
m:
	Fn2003(m, 42, 28952)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
G:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	Fn576(m, b+128, b+80)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto H
e:
	*(*int32)(unsafe.Add(a, uint32(d+h))) = e
	if e == 0 {
		goto h
	}
	al = e & 3
	if uint32(e) < 4 {
		K = 0
		goto K
	}
	am = 0
	H = h
	I = B
L:
	s = d + H
	t = 4
	u = d + I
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(u+t))))
	*(*uint16)(unsafe.Add(a, uint32(s+t))) = uint16(bs)
	an = 6
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(u+5))))
	*(*uint16)(unsafe.Add(a, uint32(s+an))) = uint16(bt)
	ao = 8
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(u+an))))
	*(*uint16)(unsafe.Add(a, uint32(s+ao))) = uint16(bu)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(u+7))))
	*(*uint16)(unsafe.Add(a, uint32(s+10))) = uint16(bv)
	J = am + t
	if e&-4 != J {
		am = J
		H = H + ao
		I = I + t
		goto L
	}
	if al == 0 {
		goto h
	}
	K = J
K:
	ap = 4
	L = K + B + d + ap
	N = h + K<<1 + d + ap
	aq = al
M:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(bw)
	ar = aq + -1
	if ar != 0 {
		L = L + 1
		N = N + 2
		aq = ar
		goto M
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	aP = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aP
	V = aP
	O = d
	goto f
I:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab+13)>>3))+uint32(_consts[64]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[3]))))
	E = ag * 12
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	be = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	if uint32(be) <= uint32(q) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4]))) = q + ah
	bf = *(*int32)(unsafe.Add(a, _consts[6]))
	bg = 67
	*(*uint8)(unsafe.Add(a, uint32(bf+int32(uint32(q)>>4)))) = uint8(bg)
	h = q
	goto e
O:
	h = af
	goto e
P:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bb
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	bO = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bO) >> 20)
	bc = *(*int32)(unsafe.Add(a, _consts[67]))
	bd = Fn1977(m, bc, 33561946, f)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = f + 32
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4]))) = p + ae
	a9 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(p)>>4)))) = uint8(ad)
	af = p
	goto i
J:
	a5 = 0
	bK = *(*int64)(unsafe.Add(a, _consts[68]))
	bL = *(*int64)(unsafe.Add(a, _consts[69]))
	aw = bK + bL
	P = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	bM = *(*int64)(unsafe.Add(a, _consts[71]))
	if bM < 51 {
		R = P
		goto R
	}
	bN = *(*int64)(unsafe.Add(a, _consts[72]))
	ax = bN << 1
	ay = 134217728
	if ax < ay {
		goto S
	}
	Q = ay
T:
	if P < Q {
		goto U
	}
	az = P
V:
	R = az
R:
	aA = 134217728
	aB = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(aB) < uint64(aA) {
		goto W
	}
	w = 0
X:
	aC = 1048576
	if uint64(aC) < uint64(w) {
		goto Y
	}
	aD = aC
Z:
	if uint64(w) < uint64(R) {
		goto aa
	}
	aE = R
ab:
	if aw < aE {
		goto ac
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn2026(m, aw)
	a = m.M
ac:
	if uint32(k) < 8193 {
		goto ad
	}
	a6 = Fn2027(m, k, ad)
	a = m.M
	af = a6
	goto i
S:
	Q = ax
	goto T
U:
	az = Q
	goto V
W:
	w = int64(uint64(aA-aB) >> 2)
	goto X
Y:
	aD = w
	goto Z
aa:
	aE = aD
	goto ab
ad:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[64]))))
	a7 = Fn2025(m, C)
	a = m.M
	if a7 == 0 {
		goto P
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[3]))))
	D = C * 12
	p = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	if uint32(a8) <= uint32(p) {
		k = ae
		goto g
	}
	goto Q
N:
	ai = 67
	bh = m.G0
	g = bh - 32
	m.G0 = g
	l = ah
j:
	bi = *(*int32)(unsafe.Add(a, _consts[8]))
	if bi != 0 {
		goto ae
	}
	Fn2007(m)
	a = m.M
	goto j
af:
	h = ak
	goto e
ag:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bp
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	bT = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bT) >> 20)
	bq = *(*int32)(unsafe.Add(a, _consts[67]))
	br = Fn1977(m, bq, 33561946, g)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = g + 32
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4]))) = r + aj
	bn = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(r)>>4)))) = uint8(ai)
	ak = r
	goto k
ae:
	bj = 0
	bP = *(*int64)(unsafe.Add(a, _consts[68]))
	bQ = *(*int64)(unsafe.Add(a, _consts[69]))
	aF = bP + bQ
	S = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	bR = *(*int64)(unsafe.Add(a, _consts[71]))
	if bR < 51 {
		U = S
		goto ai
	}
	bS = *(*int64)(unsafe.Add(a, _consts[72]))
	aG = bS << 1
	aH = 134217728
	if aG < aH {
		goto aj
	}
	T = aH
ak:
	if S < T {
		goto al
	}
	aI = S
am:
	U = aI
ai:
	aJ = 134217728
	aK = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(aK) < uint64(aJ) {
		goto an
	}
	x = 0
ao:
	aL = 1048576
	if uint64(aL) < uint64(x) {
		goto ap
	}
	aM = aL
aq:
	if uint64(x) < uint64(U) {
		goto ar
	}
	aN = U
as:
	if aF < aN {
		goto at
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn2026(m, aF)
	a = m.M
at:
	if uint32(l) < 8193 {
		goto au
	}
	bk = Fn2027(m, l, ai)
	a = m.M
	ak = bk
	goto k
aj:
	T = aG
	goto ak
al:
	aI = T
	goto am
an:
	x = int64(uint64(aJ-aK) >> 2)
	goto ao
ap:
	aM = x
	goto aq
ar:
	aN = aM
	goto as
au:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[64]))))
	bl = Fn2025(m, F)
	a = m.M
	if bl == 0 {
		goto ag
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[3]))))
	G = F * 12
	r = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	bm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	if uint32(bm) <= uint32(r) {
		l = aj
		goto j
	}
	goto ah
p:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	Fn750(m, b+128, b+64)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	i = b5
	goto q
r:
	aQ = float64(0)
	aR = base.F64_trunc(i)
	if base.F64_eq(aR, aQ) != 0 {
		n = aQ
		goto c
	}
	n = aR
	goto c
s:
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bX
	Fn750(m, b+128, b+48)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	j = b7
	goto t
u:
	aS = float64(0)
	aT = base.F64_trunc(j)
	if base.F64_eq(aT, aS) != 0 {
		o = aS
		goto d
	}
	o = aT
	goto d
D:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto l
	}
	av = base.I32_trunc_sat_f64_s(c)
av:
	aW = A
	aX = base.F64_convert_i32_s(av)
	goto E
v:
	Y = aU
	goto w
x:
	A = z
	goto y
z:
	Z = aV
	goto A
B:
	c = z
	goto C
l:
	if base.F64_lt(c, float64(0)) != 0 {
		goto aw
	}
	at = 2147483647
ax:
	if base.F64_ne(c, c) != 0 {
		goto ay
	}
	au = at
az:
	av = au
	goto av
aw:
	at = -2147483648
	goto ax
ay:
	au = 0
	goto az
}
func Fn1199(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, T, U, V, W, p, q, r, s, c, t, u, d, X, Y int32
	var Z, aa, v, ab, ac, ad, o, w, x, y, z, ae, af, ag int32
	var ah, ai, e, A, B, C, D, E, F, G float64
	var H, f, aj, ak, al, I, g, am, an, ao, J, K, h, ap, aq, L int64
	var N, i, ar, as, O, j, at, au, av, P, k, aw, ax, ay, Q, l int64
	var az, aA, aB, R, n, aC, aD, aE int64
	_ = W
	S = m.G0
	b = S - 464
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T != 6 {
		goto c
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ah) != 62408 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[86]))
	switch U {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	W = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, _consts[87]))
	q = base.I32_trunc_sat_f64_u(ai)
	r = 2147483647
	if uint32(q) < uint32(r) {
		goto f
	}
	s = r
g:
	c = p + s
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, _consts[88]))
	e = *(*float64)(unsafe.Add(a, _consts[89]))
	switch l2 {
	case 0:
		goto h
	default:
		w = l2
	case 10:
		goto i
	case 11:
		goto j
	case 12:
		goto k
	}
l:
	x = c + w<<3
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if y == -1 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if z != -1 {
		goto n
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = b + 464
	return
c:
	Fn2003(m, 42, 49304)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
e:
	Fn2003(m, 42, 49376)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
f:
	s = q
	goto g
i:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
k:
	v = base.I32_trunc_sat_f64_u(e)
	ab = *(*int32)(unsafe.Add(a, uint32(p+v)))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(v)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	D = base.F64_convert_i32_s(ab)
	E = base.F64_convert_i32_s(t)
	if d != 195 {
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = D
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = O
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	at = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	Fn1155(m, l0, b+320, b+304, b+288)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
j:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	C = base.F64_convert_i32_s(u)
	if d != 195 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = C
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	aq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	Fn1155(m, l0, b+224, b+208, b+192)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
h:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	A = base.F64_convert_i32_s(t)
	B = base.F64_convert_i32_s(u)
	if d != 195 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = A
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	ak = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	Fn1155(m, l0, b+128, b+112, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
r:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = A
	I = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	Fn1196(m, l0, b+176, b+160, b+144)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
q:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = C
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = L
	N = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	Fn1196(m, l0, b+272, b+256, b+240)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
p:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = D
	P = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	ax = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
	Fn1196(m, l0, b+368, b+352, b+336)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
o:
	if o < 10 {
		w = o
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
n:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	F = base.F64_convert_i32_s(z)
	G = base.F64_convert_i32_s(y)
	if d != 195 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = F
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	Fn1155(m, l0, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
s:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = F
	R = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	aC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn1196(m, l0, b+80, b+64, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, I, ai, x, f, J, aj, ak, al, am, h, K, y, L, an, ao int64
	var ap, aq, ar, N, as, at, au, O, av, aw, ax, ay, az, aA, aB, aC int64
	var aD, P int64
	var aE, b, aF, g, aG, l, c, aH, o, p, Q, R, S, n, z, T int32
	var U, A, q, aI, V, d, W, i, aJ, aK, aL, X, aM, Y, r, Z int32
	var aN, s, t, B, aa, ab, ac, ad, C, aO, aP, aQ, aR, aS, ae, D int32
	var aT, aU, aV int32
	var aW, j, u, E, aX, k, F, af, v, e, G, ag, ah, w float64
	H = 0
	aE = m.G0
	b = aE - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF != 0 {
		goto p
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l3))) = I
p:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g = base.I32_wrap_i64(ai)
	if uint32(g+-92) <= 4294967283 {
		goto q
	}
	aG = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = l + base.I32_trunc_sat_f64_u(aW)
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l+(aH-o)+-4)))
	if p < aG {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < Q {
		q = Q
		goto e
	}
	if 83 <= uint32(g) {
		goto r
	}
	n = 1
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < z {
		goto s
	}
	if p < o {
		goto d
	}
	j = base.F64_floor(base.F64_div(base.F64_convert_i32_s(p-o), base.F64_convert_i32_u(n)))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto h
	}
	A = base.I32_trunc_sat_f64_s(j)
t:
	if -1 < A {
		q = A
		goto e
	}
d:
	Fn2003(m, 42, 36816)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2003(m, 42, 36784)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aI != 6 {
		goto u
	}
	if q == 0 {
		goto v
	}
	V = g & 255
	d = 0
w:
	switch V + -67 {
	case 0:
		goto i
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto x
	case 5:
		goto y
	case 14:
		goto z
	default:
	}
	if V == 195 {
		goto i
	}
x:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	ag = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ag
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	Fn657(m, b+240, b+96, b+80)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	w = ag
g:
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = w
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	az = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	aA = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn1941(m, b+240, b+64, b+48, b+32, b+16, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ae = d + 1
	if ae < d {
		goto A
	}
	D = ae
B:
	if D < q {
		d = D
		goto w
	}
v:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 272
	return
r:
	if !(85 <= uint32(g)) {
		n = 2
		goto f
	}
	if !(87 <= uint32(g)) {
		n = 4
		goto f
	}
	if g == 90 {
		goto C
	}
	R = 8
D:
	if g == 89 {
		goto E
	}
	S = R
F:
	n = S
	goto f
C:
	R = 4
	goto D
E:
	S = 2
	goto F
s:
	if p < z*n+o {
		goto d
	}
	q = z
	goto e
h:
	if base.F64_lt(j, float64(0)) != 0 {
		goto G
	}
	T = 2147483647
H:
	if base.F64_ne(j, j) != 0 {
		goto I
	}
	U = T
J:
	A = U
	goto t
G:
	T = -2147483648
	goto H
I:
	U = 0
	goto J
u:
	Fn2003(m, 42, 38616)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	ah = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ah
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	Fn698(m, b+256, b+160, b+144)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	w = ah
	goto g
z:
	F = base.F64_convert_i32_s(d)
	if -1 < d {
		r = d
		goto K
	}
	if base.F64_gt(F, float64(0)) != 0 {
		goto L
	}
	Y = 0
M:
	r = Y
K:
	af = float64(0)
	K = 0
	if base.F64_ne(F, base.F64_convert_i32_u(r)) != 0 {
		G = af
		y = K
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z != -1 {
		C = Z
		goto k
	}
	v = float64(0)
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l+(aN-s)+-4)))
	if t < 0 {
		e = v
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < B {
		goto N
	}
	if t < s {
		e = v
		goto c
	}
	aa = t - s
	if 0 <= aa {
		ab = aa
		goto l
	}
	e = v
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto m
	}
	C = base.I32_trunc_sat_f64_s(e)
k:
	if uint32(C) <= uint32(r) {
		G = af
		y = K
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l+aO+r)+4)))
	G = base.F64_convert_i32_u(aP)
	y = 1
j:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = G
	w = F
	goto g
y:
	u = base.F64_convert_i32_s(d)
	if -1 < d {
		i = d
		goto O
	}
	if base.F64_gt(u, float64(0)) != 0 {
		goto P
	}
	W = 0
Q:
	i = W
O:
	if 2147483646 < uint32(i) {
		goto n
	}
	if base.F64_ne(u, base.F64_convert_i32_u(i)) != 0 {
		goto n
	}
	E = float64(0)
	x = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aJ) <= uint32(i) {
		k = E
		h = x
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aK) <= uint32(i) {
		k = E
		h = x
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int64)(unsafe.Add(a, uint32(l+aL+i<<3)))
	if f == 0 {
		k = E
		h = x
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto R
	}
	k = base.F64_reinterpret_i64(f)
	h = 1
b:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = k
	w = u
	goto g
P:
	W = -1
	goto Q
o:
	am = *(*int64)(unsafe.Add(a, uint32(b)+248))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+240))
	k = aX
	h = am
	goto b
n:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = u
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	Fn657(m, b+240, b+128, b+112)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto o
R:
	if f&4398046511104 != 0 {
		X = b + 240
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto o
	}
	k = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	h = int64(uint64(f)>>43) & 255
	goto b
a:
	return
L:
	Y = -1
	goto M
l:
	e = base.F64_convert_i32_u(ab)
	goto c
N:
	if t < B+s {
		e = v
		goto c
	}
	ab = B
	goto l
m:
	if base.F64_lt(e, float64(0)) != 0 {
		goto S
	}
	ac = 2147483647
T:
	if base.F64_ne(e, e) != 0 {
		goto U
	}
	ad = ac
V:
	C = ad
	goto k
S:
	ac = -2147483648
	goto T
U:
	ad = 0
	goto V
A:
	D = 2147483647
	goto B
}
func Fn1299(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, i, z, A, B, f, C, D, E, F, l, n int32
	var G, H, I, J, K, L, N, o, p, O, P, Q, g, R, S, T int32
	var h, U, V, W int32
	var e, X, Y, q, Z, aa, j, ab, ac, ad, ae, af, ag, ah, ai, c int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, d, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var r, s, t, u, k, aN, aO float64
	_, _ = S, V
	v = m.G0
	b = v - 2560
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+464)) < 131073 {
		goto d
	}
	Fn475(m, b+464)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch y + -12 {
	case 0:
		goto h
	default:
	case 19:
		goto i
	}
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	Fn2112(m, b+432, b+128, 6280, 1272168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if K == 6 {
		goto j
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	Fn1300(m, b+384, b+112, b+96, b+80)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
f:
	m.G0 = b + 2560
	return
a:
	return
g:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto f
b:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	Fn603(m, b+448, b+160, b+144)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto g
k:
	T = m.G0
	h = T - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(h))) = 33561770
	U = *(*int32)(unsafe.Add(a, _consts[67]))
	V = Fn1977(m, U, 33561788, h)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Q = m.G0
	g = Q - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(g))) = 33561770
	R = *(*int32)(unsafe.Add(a, _consts[67]))
	S = Fn1977(m, R, 33561788, g)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	Fn843(m, l0, b+368, b+352)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
h:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	Fn582(m, b+400, b+336)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(q+-1) {
		goto m
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+400))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto b
	}
n:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	Fn2112(m, b+416, b+304, 6280, 1272096)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if D == 6 {
		goto o
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	Fn1300(m, b+384, b+288, b+272, b+256)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
p:
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ao
	goto g
m:
	if q == 0 {
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aa
	i = b + 320
	j = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if j != 1 {
		goto q
	}
	t = *(*float64)(unsafe.Add(a, uint32(i)))
	u = float64(0)
	f = base.F64_gt(t, u) | base.F64_lt(t, u)
c:
	if f == 0 {
		goto b
	}
	goto n
q:
	k = *(*float64)(unsafe.Add(a, uint32(i)))
	if j&-129 == 67 {
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[0]))
		B = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(k))))
		f = base.B2i32(B != z)
		goto c
	}
	if j == 4 {
		f = base.F64_ne(k, float64(0))
		goto c
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(k) != 0)
	goto c
o:
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+416))
	l = base.I32_trunc_sat_f64_u(aN)
	n = *(*int32)(unsafe.Add(a, uint32(F+l)))
	if 1432 <= uint32(n) {
		goto l
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	G = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[90])))
	m.T0[G].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+384, base.I64_extend_i32_u(l)|4294967296, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto p
j:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+432))
	o = base.I32_trunc_sat_f64_u(aO)
	p = *(*int32)(unsafe.Add(a, uint32(N+o)))
	if 1432 <= uint32(p) {
		goto k
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	O = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[90])))
	m.T0[O].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+384, base.I64_extend_i32_u(o)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aE, b, aF, aG, A, aH, aI, B, C, D, u, j, aJ, aK, aL, h int32
	var k, E, aM, F, aN, v, G, H, aO, aP, I, J, aQ, K, aR, w int32
	var L, N, aS, O, aT, aU, P, Q, R, x, l, aV, aW, aX, i, n int32
	var S, aY, T, aZ, y, U, V, a0, a1, W, X, a2, Y, a3, z, Z int32
	var aa, a4, ab, a5, a6, a7, a8, a9, ac, ad, ba, bb, bc, o, bd, be int32
	var bf int32
	var p, bg, bh, bi, bj, bk, bl, bm, bn, ae, af, ag, ah, ai, q, aj int64
	var bo, bp, ak, al, am, an, ao, r, ap, aq, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, ar, as, at, au, av, s, aw, bz, bA, ax, ay, az, aA int64
	var aB, t, aC, aD, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, g, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5 int64
	var c, d, e, f, b6 float64
	_ = be
	aE = m.G0
	b = aE - 2592
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aF-(b+512)) < 131073 {
		goto g
	}
	Fn475(m, b+512)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
g:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch A + -67 {
	case 0:
		goto q
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto r
	case 5:
		goto s
	case 14:
		goto t
	default:
	}
	if A == 195 {
		goto u
	}
r:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bJ
	Fn2112(m, b+496, b+144, 112400, 1274256)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if a7 == 6 {
		goto v
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	Fn1307(m, b+448, b+128, b+112, b+96, b+80)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
h:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
b:
	m.G0 = b + 2592
	return
a:
	return
u:
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b5
	Fn778(m, l0, b+336, b+320, b+304)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
t:
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	Q = 72
	R = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[3]))))
	x = P * 12
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	if uint32(aV) <= uint32(l) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4]))) = l + R
	aW = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(l)>>4)))) = uint8(Q)
	i = l
x:
	n = aU + i
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = by
	S = b + 432
	e = *(*float64)(unsafe.Add(a, uint32(S)))
	ar = *(*int64)(unsafe.Add(a, uint32(S)+8))
	as = ar + -1
	if 3 < uint64(as) {
		goto c
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto y
	}
	at = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(at) {
		goto z
	}
	au = at
A:
	s = au
i:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	W = a1 + i
	*(*int32)(unsafe.Add(a, uint32(W))) = 1
	if s == 0 {
		goto B
	}
	aw = s
C:
	*(*int64)(unsafe.Add(a, uint32(W+a0)+16)) = aw
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bA
	X = b + 416
	f = *(*float64)(unsafe.Add(a, uint32(X)))
	ax = *(*int64)(unsafe.Add(a, uint32(X)+8))
	ay = ax + -1
	if 3 < uint64(ay) {
		goto d
	}
	switch base.I32_wrap_i64(ay) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto D
	}
	az = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(az) {
		goto E
	}
	aA = az
F:
	t = aA
j:
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = a4 + i
	*(*int32)(unsafe.Add(a, uint32(ab))) = 2
	if t == 0 {
		goto G
	}
	aC = t
H:
	*(*int64)(unsafe.Add(a, uint32(ab+8)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(i)
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	bH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bF
	Fn1243(m, l0, b+400, b+384, b+368, b+352)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
s:
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	C = 72
	D = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[3]))))
	u = B * 12
	j = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if uint32(aJ) <= uint32(j) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = j + D
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(j)>>4)))) = uint8(C)
	h = j
J:
	k = aI + h
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bn
	E = b + 288
	c = *(*float64)(unsafe.Add(a, uint32(E)))
	ae = *(*int64)(unsafe.Add(a, uint32(E)+8))
	af = ae + -1
	if 3 < uint64(af) {
		goto e
	}
	switch base.I32_wrap_i64(af) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto K
	}
	ag = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ag) {
		goto L
	}
	ah = ag
M:
	q = ah
k:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	I = aP + h
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	if q == 0 {
		goto N
	}
	aj = q
O:
	*(*int64)(unsafe.Add(a, uint32(I+aO)+16)) = aj
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bp
	J = b + 272
	d = *(*float64)(unsafe.Add(a, uint32(J)))
	ak = *(*int64)(unsafe.Add(a, uint32(J)+8))
	al = ak + -1
	if 3 < uint64(al) {
		goto f
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto P
	}
	am = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(am) {
		goto Q
	}
	an = am
R:
	r = an
l:
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	O = aS + h
	*(*int32)(unsafe.Add(a, uint32(O))) = 2
	if r == 0 {
		goto S
	}
	ap = r
T:
	*(*int64)(unsafe.Add(a, uint32(O+8)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(h)
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	bw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bu
	Fn585(m, l0, b+256, b+240, b+224, b+208)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
q:
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bl
	Fn1235(m, l0, b+192, b+176, b+160)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
I:
	aL = Fn2005(m, D, C)
	a = m.M
	h = aL
	goto J
e:
	q = ae<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto k
K:
	if base.F64_ge(c, float64(0)) == 0 {
		goto U
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto e
	}
U:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	H = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
V:
	q = base.I64_extend_i32_u(H) | -2212217395085312
	goto k
L:
	ah = 9221120237041090560
	goto M
m:
	aM = 0
	F = Fn1983(m, aM, 4)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	v = F + aN
	ai = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(v))) = base.F64_lt(c, float64(0))
	if uint64(ai) < 4294967296 {
		goto W
	}
	G = 2
X:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = G
	H = F
	goto V
W:
	G = 1
	goto X
N:
	aj = -2243003720663040
	goto O
f:
	r = ak<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto l
P:
	if base.F64_ge(d, float64(0)) == 0 {
		goto Y
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto f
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
	r = base.I64_extend_i32_u(N) | -2212217395085312
	goto l
Q:
	an = 9221120237041090560
	goto R
n:
	aQ = 0
	K = Fn1983(m, aQ, 4)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	w = K + aR
	ao = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(w))) = base.F64_lt(d, float64(0))
	if uint64(ao) < 4294967296 {
		goto aa
	}
	L = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = L
	N = K
	goto Z
aa:
	L = 1
	goto ab
S:
	ap = -2243003720663040
	goto T
w:
	aX = Fn2005(m, R, Q)
	a = m.M
	i = aX
	goto x
c:
	s = ar<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto i
y:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
ac:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	V = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ad:
	s = base.I64_extend_i32_u(V) | -2212217395085312
	goto i
z:
	au = 9221120237041090560
	goto A
o:
	aY = 0
	T = Fn1983(m, aY, 4)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	y = T + aZ
	av = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(y))) = base.F64_lt(e, float64(0))
	if uint64(av) < 4294967296 {
		goto ae
	}
	U = 2
af:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = U
	V = T
	goto ad
ae:
	U = 1
	goto af
B:
	aw = -2243003720663040
	goto C
d:
	t = ax<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto j
D:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
ag:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	aa = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ah:
	t = base.I64_extend_i32_u(aa) | -2212217395085312
	goto j
E:
	aA = 9221120237041090560
	goto F
p:
	a2 = 0
	Y = Fn1983(m, a2, 4)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	z = Y + a3
	aB = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(f, float64(0))
	if uint64(aB) < 4294967296 {
		goto ai
	}
	Z = 2
aj:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Z
	aa = Y
	goto ah
ai:
	Z = 1
	goto aj
G:
	aC = -2243003720663040
	goto H
ak:
	bc = m.G0
	o = bc - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(o))) = 33561770
	bd = *(*int32)(unsafe.Add(a, _consts[67]))
	be = Fn1977(m, bd, 33561788, o)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ac = base.I32_trunc_sat_f64_u(b6)
	ad = *(*int32)(unsafe.Add(a, uint32(a9+ac)))
	if 1432 <= uint32(ad) {
		goto ak
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = g
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	ba = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[90])))
	m.T0[ba].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+448, base.I64_extend_i32_u(ac)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1332(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, b, ah, ai, y, aj, ak, z, A, B, u, h, al, am, an, f int32
	var i, C, ao, D, ap, v, E, F, aq, ar, G, as, at, H, I, J int32
	var w, j, au, av, aw, g, k, K, ax, L, ay, x, N, O, az, aA int32
	var P, aB, aC, aD, aE, aF, Q, R, aG, aH, aI, l, aJ, aK, aL int32
	var n, o, aM, aN, aO, aP, aQ, aR, S, T, U, V, W, p, X, Y int64
	var q, aS, aT, aU, aV, aW, aX, aY, Z, aa, ab, ac, ad, r, ae, af int64
	var s, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, c, bc int64
	var bd, be, bf, bg, bh, t, bi, bj, bk, bl int64
	var d, e, bm float64
	_ = aK
	ag = m.G0
	b = ag - 2624
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ah-(b+528)) < 131073 {
		goto e
	}
	Fn475(m, b+528)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch y + -67 {
	case 0:
		goto k
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto l
	case 5:
		goto m
	case 14:
		goto n
	default:
	}
	if y == 195 {
		goto o
	}
l:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	Fn2112(m, b+512, b+128, 112400, 1274328)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if aD == 6 {
		goto p
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	Fn1300(m, b+400, b+112, b+96, b+80)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
f:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
b:
	m.G0 = b + 2624
	return
a:
	return
o:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	Fn778(m, l0, b+304, b+288, b+272)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
n:
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	H = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	I = 72
	J = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[3]))))
	w = H * 12
	j = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	au = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	if uint32(au) <= uint32(j) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4]))) = j + J
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(j)>>4)))) = uint8(I)
	g = j
r:
	k = at + g
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aY
	K = b + 384
	e = *(*float64)(unsafe.Add(a, uint32(K)))
	Z = *(*int64)(unsafe.Add(a, uint32(K)+8))
	aa = Z + -1
	if 3 < uint64(aa) {
		goto c
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto s
	}
	ab = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ab) {
		goto t
	}
	ac = ab
u:
	r = ac
g:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	P = aA + g
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	if r == 0 {
		goto v
	}
	ae = r
w:
	*(*int64)(unsafe.Add(a, uint32(P+az)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = af
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(g)
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a1
	Fn1243(m, l0, b+368, b+352, b+336, b+320)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
m:
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	A = 72
	B = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[3]))))
	u = z * 12
	h = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	al = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if uint32(al) <= uint32(h) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = h + B
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(h)>>4)))) = uint8(A)
	f = h
y:
	i = ak + f
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	C = b + 256
	d = *(*float64)(unsafe.Add(a, uint32(C)))
	S = *(*int64)(unsafe.Add(a, uint32(C)+8))
	T = S + -1
	if 3 < uint64(T) {
		goto d
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto z
	}
	U = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(U) {
		goto A
	}
	V = U
B:
	p = V
h:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	G = ar + f
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	if p == 0 {
		goto C
	}
	X = p
D:
	*(*int64)(unsafe.Add(a, uint32(G+aq)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Y
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(f)
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	Fn585(m, l0, b+240, b+224, b+208, b+192)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	Fn1235(m, l0, b+176, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
x:
	an = Fn2005(m, B, A)
	a = m.M
	f = an
	goto y
d:
	p = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
z:
	if base.F64_ge(d, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
E:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	F = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
F:
	p = base.I64_extend_i32_u(F) | -2212217395085312
	goto h
A:
	V = 9221120237041090560
	goto B
i:
	ao = 0
	D = Fn1983(m, ao, 4)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	v = D + ap
	W = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(v))) = base.F64_lt(d, float64(0))
	if uint64(W) < 4294967296 {
		goto G
	}
	E = 2
H:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = E
	F = D
	goto F
G:
	E = 1
	goto H
C:
	X = -2243003720663040
	goto D
q:
	aw = Fn2005(m, J, I)
	a = m.M
	g = aw
	goto r
c:
	r = Z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto g
s:
	if base.F64_ge(e, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
I:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	O = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
J:
	r = base.I64_extend_i32_u(O) | -2212217395085312
	goto g
t:
	ac = 9221120237041090560
	goto u
j:
	ax = 0
	L = Fn1983(m, ax, 4)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	x = L + ay
	ad = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(e, float64(0))
	if uint64(ad) < 4294967296 {
		goto K
	}
	N = 2
L:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = N
	O = L
	goto J
K:
	N = 1
	goto L
v:
	ae = -2243003720663040
	goto w
M:
	aI = m.G0
	l = aI - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(l))) = 33561770
	aJ = *(*int32)(unsafe.Add(a, _consts[67]))
	aK = Fn1977(m, aJ, 33561788, l)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+512))
	Q = base.I32_trunc_sat_f64_u(bm)
	R = *(*int32)(unsafe.Add(a, uint32(aF+Q)))
	if 1432 <= uint32(R) {
		goto M
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	aG = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[90])))
	m.T0[aG].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+400, base.I64_extend_i32_u(Q)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2091(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b0, b, g, h, w, b1, b2, b3, b4, e, c, o, aD, aE, b5, i int32
	var p, b6, b7, b8, P, b9, aF, Q, x, ca, cb, aG, cc, cd, ce, cf int32
	var aH, aI, R, y, cg, ch, ci, aJ, cj, j, q, ck, cl, cm, S, cn int32
	var aK, T, z, co, cp, aL, cq, cr, cs, ct, r, cu, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, cv, k, s, cw, cx, cy, U, cz, aU, V, A, cA int32
	var cB, aV, cC, cD, cE, cF, aW, aX, W, B, cG, cH, cI, aY, cJ, l int32
	var t, cK, cL, cM, X, cN, aZ, Y, C, cO, cP, a0, cQ, cR, cS, cT int32
	var d, f, a1, a2, a3, Z, aa, a4, D, E, F, cU, a5, cV, a6, cW int32
	var cX, ab, ac, a7, ad, ae, a8, cY, a9, ba, bb, cZ, bc, af, ag, G int32
	var ah, H, c0, bd, c1, be, c2, c3, ai, aj, bf, bg, ak, al, bh, c4 int32
	var bi, bj, c5, u, c6, I, n, c7, c8, c9, da, db, dc, bk, am, dd int32
	var de, bl, bm, J, df, dg, dh, an, bn, di, ao, dj int32
	var dk, dl float64
	var ap, bo, dm, dn, bp, aq, do, dp, bq, br, ar, bs, as, bt, bu, K int64
	var bv, bw, bx, dq, dr, ds, by, at, dt, du, bz, bA, au, bB, av, bC int64
	var bD, L, bE, bF, bG, dv, dw, dx, bH, aw, dy, dz, bI, bJ, ax, bK int64
	var ay, bL, bM, N, bN, bO, bP, dA, dB, dC, bQ, az, dD, dE, bR, bS int64
	var aA, bT, aB, bU, bV, O, bW, bX, bY, dF, aC, v, bZ, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = b7, cc, cf, cl, cq, ct, cx, cC, cF, cL, cQ, cT, dd
	b0 = m.G0
	b = b0 - 112
	m.G0 = b
	dk = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = base.I32_trunc_sat_f64_u(dk)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	dl = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = base.I32_trunc_sat_f64_u(dl)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ap == 58 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b2 = *(*int32)(unsafe.Add(a, uint32(w+b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b4 = *(*int32)(unsafe.Add(a, uint32(w+b3)))
	if 1023 < uint32(b2+b4) {
		goto q
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	e = *(*int32)(unsafe.Add(a, uint32(w+h)))
	c = *(*int32)(unsafe.Add(a, uint32(w+g)))
	o = e + c
	if ap != 195 {
		goto f
	}
	if bo != 195 {
		goto f
	}
	aD = o + 4
	if uint32(aD) < 8193 {
		goto r
	}
	aE = 195
	b5 = m.G0
	i = b5 - 32
	m.G0 = i
	p = aD
g:
	b6 = *(*int32)(unsafe.Add(a, _consts[8]))
	if b6 != 0 {
		goto s
	}
	Fn2007(m)
	a = m.M
	goto g
h:
	m.G0 = b + 112
	return
e:
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dO
	Fn2090(m, l0, b+16, b)
	a = m.M
	goto h
q:
	c6 = 0
	I = int32(*(*uint16)(unsafe.Add(a, _consts[3])))
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	c7 = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(c7) <= uint32(n) {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = n + I
	c8 = *(*int32)(unsafe.Add(a, _consts[6]))
	c9 = -2
	*(*uint8)(unsafe.Add(a, uint32(c8+int32(uint32(n)>>4)))) = uint8(c9)
	if I == 0 {
		bk = n
		goto i
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, db+n, da, I)
	am = n
u:
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(am+de)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	bl = 58
	bm = int32(*(*uint16)(unsafe.Add(a, _consts[3])))
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	df = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(df) <= uint32(J) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = J + bm
	dg = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(J)>>4)))) = uint8(bl)
	an = J
w:
	bn = 0
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = an + di
	*(*int32)(unsafe.Add(a, uint32(ao))) = bn
	dj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = dj
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(an)
	bZ = 58
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	dG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dI
	Fn2090(m, b+80, b+48, b+32)
	a = m.M
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = dK
	goto e
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(u)
	goto h
f:
	aR = o << 1
	aS = aR + 4
	if uint32(aS) < 8193 {
		goto x
	}
	aT = 67
	cv = m.G0
	k = cv - 32
	m.G0 = k
	s = aS
j:
	cw = *(*int32)(unsafe.Add(a, _consts[8]))
	if cw != 0 {
		goto y
	}
	Fn2007(m)
	a = m.M
	goto j
c:
	cu = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = aM + r
	*(*int32)(unsafe.Add(a, uint32(aN))) = o
	if c == cu {
		goto z
	}
	aO = 4
	base.MemoryCopy(m, aN+aO, aM+g+aO, c)
z:
	if e == 0 {
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = 4
	base.MemoryCopy(m, aP+r+c+aQ, aP+h+aQ, e)
A:
	v = 195
	u = r
	goto a
r:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+11)>>3))+uint32(_consts[64]))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[3]))))
	R = aH * 12
	y = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	cg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	if uint32(cg) <= uint32(y) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))) = y + aI
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	ci = 195
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(y)>>4)))) = uint8(ci)
	r = y
	goto c
C:
	r = aG
	goto c
D:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cd
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	dq = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(dq) >> 20)
	ce = *(*int32)(unsafe.Add(a, _consts[67]))
	cf = Fn1977(m, ce, 33561946, i)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = i + 32
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4]))) = x + aF
	cb = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(x)>>4)))) = uint8(aE)
	aG = x
	goto k
s:
	b7 = 0
	dm = *(*int64)(unsafe.Add(a, _consts[68]))
	dn = *(*int64)(unsafe.Add(a, _consts[69]))
	bp = dm + dn
	aq = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	do = *(*int64)(unsafe.Add(a, _consts[71]))
	if do < 51 {
		as = aq
		goto F
	}
	dp = *(*int64)(unsafe.Add(a, _consts[72]))
	bq = dp << 1
	br = 134217728
	if bq < br {
		goto G
	}
	ar = br
H:
	if aq < ar {
		goto I
	}
	bs = aq
J:
	as = bs
F:
	bt = 134217728
	bu = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(bu) < uint64(bt) {
		goto K
	}
	K = 0
L:
	bv = 1048576
	if uint64(bv) < uint64(K) {
		goto M
	}
	bw = bv
N:
	if uint64(K) < uint64(as) {
		goto O
	}
	bx = as
P:
	if bp < bx {
		goto Q
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn2026(m, bp)
	a = m.M
Q:
	if uint32(p) < 8193 {
		goto R
	}
	b8 = Fn2027(m, p, aE)
	a = m.M
	aG = b8
	goto k
G:
	ar = bq
	goto H
I:
	bs = ar
	goto J
K:
	K = int64(uint64(bt-bu) >> 2)
	goto L
M:
	bw = K
	goto N
O:
	bx = bw
	goto P
R:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[64]))))
	b9 = Fn2025(m, P)
	a = m.M
	if b9 == 0 {
		goto D
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[3]))))
	Q = P * 12
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	ca = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	if uint32(ca) <= uint32(x) {
		p = aF
		goto g
	}
	goto E
B:
	aJ = 195
	cj = m.G0
	j = cj - 32
	m.G0 = j
	q = aI
l:
	ck = *(*int32)(unsafe.Add(a, _consts[8]))
	if ck != 0 {
		goto S
	}
	Fn2007(m)
	a = m.M
	goto l
T:
	r = aL
	goto c
U:
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cr
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	dv = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(dv) >> 20)
	cs = *(*int32)(unsafe.Add(a, _consts[67]))
	ct = Fn1977(m, cs, 33561946, j)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = j + 32
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4]))) = z + aK
	cp = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(z)>>4)))) = uint8(aJ)
	aL = z
	goto m
S:
	cl = 0
	dr = *(*int64)(unsafe.Add(a, _consts[68]))
	ds = *(*int64)(unsafe.Add(a, _consts[69]))
	by = dr + ds
	at = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	dt = *(*int64)(unsafe.Add(a, _consts[71]))
	if dt < 51 {
		av = at
		goto W
	}
	du = *(*int64)(unsafe.Add(a, _consts[72]))
	bz = du << 1
	bA = 134217728
	if bz < bA {
		goto X
	}
	au = bA
Y:
	if at < au {
		goto Z
	}
	bB = at
aa:
	av = bB
W:
	bC = 134217728
	bD = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(bD) < uint64(bC) {
		goto ab
	}
	L = 0
ac:
	bE = 1048576
	if uint64(bE) < uint64(L) {
		goto ad
	}
	bF = bE
ae:
	if uint64(L) < uint64(av) {
		goto af
	}
	bG = av
ag:
	if by < bG {
		goto ah
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn2026(m, by)
	a = m.M
ah:
	if uint32(q) < 8193 {
		goto ai
	}
	cm = Fn2027(m, q, aJ)
	a = m.M
	aL = cm
	goto m
X:
	au = bz
	goto Y
Z:
	bB = au
	goto aa
ab:
	L = int64(uint64(bC-bD) >> 2)
	goto ac
ad:
	bF = L
	goto ae
af:
	bG = bF
	goto ag
ai:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[64]))))
	cn = Fn2025(m, S)
	a = m.M
	if cn == 0 {
		goto U
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[3]))))
	T = S * 12
	z = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	co = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	if uint32(co) <= uint32(z) {
		q = aK
		goto l
	}
	goto V
d:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = f + d
	*(*int32)(unsafe.Add(a, uint32(a1))) = o
	a2 = a1 + 4
	if ap != 195 {
		goto aj
	}
	if c == 0 {
		goto b
	}
	a3 = c & 3
	if uint32(c) < 4 {
		ac = 0
		goto ak
	}
	Z = d
	aa = g
	a4 = 0
al:
	D = f + Z
	E = 4
	F = f + aa
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(F+E))))
	*(*uint16)(unsafe.Add(a, uint32(D+E))) = uint16(cU)
	a5 = 6
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(F+5))))
	*(*uint16)(unsafe.Add(a, uint32(D+a5))) = uint16(cV)
	a6 = 8
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(F+a5))))
	*(*uint16)(unsafe.Add(a, uint32(D+a6))) = uint16(cW)
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(F+7))))
	*(*uint16)(unsafe.Add(a, uint32(D+10))) = uint16(cX)
	ab = a4 + E
	if c&-4 != ab {
		Z = Z + a6
		aa = aa + E
		a4 = ab
		goto al
	}
	if a3 == 0 {
		goto b
	}
	ac = ab
ak:
	a7 = 4
	ad = ac + g + f + a7
	ae = d + ac<<1 + f + a7
	a8 = a3
am:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(cY)
	a9 = a8 + -1
	if a9 != 0 {
		ad = ad + 1
		ae = ae + 2
		a8 = a9
		goto am
	}
b:
	if bo != 195 {
		goto an
	}
	aC = 67
	if e == 0 {
		v = aC
		u = d
		goto a
	}
	bb = e & 3
	cZ = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e) < 4 {
		aj = cZ
		goto ao
	}
	af = 0
	ag = f + c<<1
ap:
	G = ag + d
	ah = 4
	H = bc + h + af
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(H+ah))))
	*(*uint16)(unsafe.Add(a, uint32(G+ah))) = uint16(c0)
	bd = 6
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(H+5))))
	*(*uint16)(unsafe.Add(a, uint32(G+bd))) = uint16(c1)
	be = 8
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(H+bd))))
	*(*uint16)(unsafe.Add(a, uint32(G+be))) = uint16(c2)
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(H+7))))
	*(*uint16)(unsafe.Add(a, uint32(G+10))) = uint16(c3)
	ai = af + ah
	if e&-4 != ai {
		af = ai
		ag = ag + be
		goto ap
	}
	if bb == 0 {
		v = aC
		u = d
		goto a
	}
	aj = ai
ao:
	bf = 1
	bg = 4
	ak = d + aj<<(uint(bf)%32) + c<<(uint(bf)%32) + f + bg
	al = aj + h + bc + bg
	bh = bb
aq:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(c4)
	bi = bh + -1
	if bi != 0 {
		ak = ak + 2
		al = al + 1
		bh = bi
		goto aq
	}
	v = aC
	u = d
	goto a
x:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aR+11)>>3))+uint32(_consts[64]))))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[3]))))
	W = aW * 12
	B = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	cG = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5])))
	if uint32(cG) <= uint32(B) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4]))) = B + aX
	cH = *(*int32)(unsafe.Add(a, _consts[6]))
	cI = 67
	*(*uint8)(unsafe.Add(a, uint32(cH+int32(uint32(B)>>4)))) = uint8(cI)
	d = B
	goto d
as:
	d = aV
	goto d
at:
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = cD
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	dA = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(dA) >> 20)
	cE = *(*int32)(unsafe.Add(a, _consts[67]))
	cF = Fn1977(m, cE, 33561946, k)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = k + 32
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4]))) = A + aU
	cB = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cB+int32(uint32(A)>>4)))) = uint8(aT)
	aV = A
	goto n
y:
	cx = 0
	dw = *(*int64)(unsafe.Add(a, _consts[68]))
	dx = *(*int64)(unsafe.Add(a, _consts[69]))
	bH = dw + dx
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	dy = *(*int64)(unsafe.Add(a, _consts[71]))
	if dy < 51 {
		ay = aw
		goto av
	}
	dz = *(*int64)(unsafe.Add(a, _consts[72]))
	bI = dz << 1
	bJ = 134217728
	if bI < bJ {
		goto aw
	}
	ax = bJ
ax:
	if aw < ax {
		goto ay
	}
	bK = aw
az:
	ay = bK
av:
	bL = 134217728
	bM = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(bM) < uint64(bL) {
		goto aA
	}
	N = 0
aB:
	bN = 1048576
	if uint64(bN) < uint64(N) {
		goto aC
	}
	bO = bN
aD:
	if uint64(N) < uint64(ay) {
		goto aE
	}
	bP = ay
aF:
	if bH < bP {
		goto aG
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn2026(m, bH)
	a = m.M
aG:
	if uint32(s) < 8193 {
		goto aH
	}
	cy = Fn2027(m, s, aT)
	a = m.M
	aV = cy
	goto n
aw:
	ax = bI
	goto ax
ay:
	bK = ax
	goto az
aA:
	N = int64(uint64(bL-bM) >> 2)
	goto aB
aC:
	bO = N
	goto aD
aE:
	bP = bO
	goto aF
aH:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[64]))))
	cz = Fn2025(m, U)
	a = m.M
	if cz == 0 {
		goto at
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[3]))))
	V = U * 12
	A = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	cA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	if uint32(cA) <= uint32(A) {
		s = aU
		goto j
	}
	goto au
ar:
	aY = 67
	cJ = m.G0
	l = cJ - 32
	m.G0 = l
	t = aX
o:
	cK = *(*int32)(unsafe.Add(a, _consts[8]))
	if cK != 0 {
		goto aI
	}
	Fn2007(m)
	a = m.M
	goto o
aJ:
	d = a0
	goto d
aK:
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = cR
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	dF = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(dF) >> 20)
	cS = *(*int32)(unsafe.Add(a, _consts[67]))
	cT = Fn1977(m, cS, 33561946, l)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = l + 32
	goto aJ
aL:
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4]))) = C + aZ
	cP = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cP+int32(uint32(C)>>4)))) = uint8(aY)
	a0 = C
	goto p
aI:
	cL = 0
	dB = *(*int64)(unsafe.Add(a, _consts[68]))
	dC = *(*int64)(unsafe.Add(a, _consts[69]))
	bQ = dB + dC
	az = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	dD = *(*int64)(unsafe.Add(a, _consts[71]))
	if dD < 51 {
		aB = az
		goto aM
	}
	dE = *(*int64)(unsafe.Add(a, _consts[72]))
	bR = dE << 1
	bS = 134217728
	if bR < bS {
		goto aN
	}
	aA = bS
aO:
	if az < aA {
		goto aP
	}
	bT = az
aQ:
	aB = bT
aM:
	bU = 134217728
	bV = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	if uint64(bV) < uint64(bU) {
		goto aR
	}
	O = 0
aS:
	bW = 1048576
	if uint64(bW) < uint64(O) {
		goto aT
	}
	bX = bW
aU:
	if uint64(O) < uint64(aB) {
		goto aV
	}
	bY = aB
aW:
	if bQ < bY {
		goto aX
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn2026(m, bQ)
	a = m.M
aX:
	if uint32(t) < 8193 {
		goto aY
	}
	cM = Fn2027(m, t, aY)
	a = m.M
	a0 = cM
	goto p
aN:
	aA = bR
	goto aO
aP:
	bT = aA
	goto aQ
aR:
	O = int64(uint64(bU-bV) >> 2)
	goto aS
aT:
	bX = O
	goto aU
aV:
	bY = bX
	goto aW
aY:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[64]))))
	cN = Fn2025(m, X)
	a = m.M
	if cN == 0 {
		goto aK
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[3]))))
	Y = X * 12
	C = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4])))
	cO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[5])))
	if uint32(cO) <= uint32(C) {
		t = aZ
		goto o
	}
	goto aL
aj:
	ba = c << 1
	if ba == 0 {
		goto b
	}
	base.MemoryCopy(m, a2, f+g+4, ba)
	goto b
an:
	bj = e << 1
	if bj == 0 {
		goto aZ
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, a2+c<<1, c5+h+4, bj)
aZ:
	v = 67
	u = d
	goto a
i:
	am = bk
	goto u
t:
	dc = Fn2005(m, I, c6)
	a = m.M
	bk = dc
	goto i
v:
	dh = Fn2005(m, bm, bl)
	a = m.M
	an = dh
	goto w
}
func Fn2153(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var bd, b, az, aA, aB, aC, aD, aE, l, J, aF, n, K, aG, o, d int32
	var aH, e, aI, aJ, aK int32
	var aL, p, j, k, aM, aN, q, aO, r, aP, aQ, aR, L, N, aS, be int64
	var O, P, Q, aT, aU, R, S, bf, bg, T, v, w, U, V, W, aV int64
	var aW, x, c, y, aX, z, X, A, Y, aY, B, C, aZ, Z, a0, D int64
	var aa, ab, E, a1, ac, F, ad, ae, a2, af, a3, ag, ah, a4, ai, aj int64
	var ak, al, G, am, an, H, f, g, h, i, a5, ao, ap, a6, aq, ar int64
	var a7, as, at, a8, au, av, bh, bi, bj, bk, bl, bm, bn, bo, s, I int64
	var aw, a9, ax, ba, ay, bb, bc, t, u int64
	bd = m.G0
	b = bd - 96
	m.G0 = b
	aL = 281474976710655
	p = l4 & aL
	j = (l4 ^ l2) & int64(-9223372036854775807-1)
	k = l2 & aL
	aM = int64(uint64(k) >> 32)
	aN = 48
	az = 32767
	aA = base.I32_wrap_i64(int64(uint64(l4)>>(uint(aN)%64))) & az
	aB = base.I32_wrap_i64(int64(uint64(l2)>>(uint(aN)%64))) & az
	if uint32(aB+-32767) < 4294934530 {
		goto l
	}
	if 4294934530 <= uint32(aA+-32767) {
		v = l1
		w = l3
		U = p
		V = k
		W = aM
		K = 0
		goto c
	}
l:
	q = l2 & 9223372036854775807
	aO = 9223090561878065152
	if q == aO {
		goto m
	}
	aC = base.B2i32(uint64(q) < uint64(aO))
n:
	if aC != 0 {
		goto o
	}
	t = l1
	u = l2 | 140737488355328
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	m.G0 = b + 96
	return
d:
	ba = int64(-9223372036854775807 - 1)
	if I == ba {
		goto p
	}
	aK = base.B2i32(uint64(ba) < uint64(I))
q:
	ay = aw + base.I64_extend_i32_u(aK)
	bb = base.I64_extend_i32_u(base.B2i32(ax|(I^int64(-9223372036854775807-1)) == 0)) & ay & 1
	bc = bb + ay
	t = bc
	u = a9 + base.I64_extend_i32_u(base.B2i32(uint64(ay) < uint64(aw))) + base.I64_extend_i32_u(base.B2i32(uint64(bc) < uint64(bb))) | j
	goto b
a:
	t = 0
	u = s
	goto b
c:
	aV = 15
	aW = w << (uint(aV) % 64)
	x = aW & 4294934528
	c = 32
	y = int64(uint64(v) >> (uint(c) % 64))
	aX = x * y
	z = int64(uint64(aW) >> (uint(c) % 64))
	X = 4294967295
	A = v & X
	Y = aX + z*A
	aY = Y << (uint(c) % 64)
	B = aY + x*A
	C = V & X
	aZ = C * x
	Z = aZ + z*y
	a0 = U << (uint(aV) % 64)
	D = (int64(uint64(w)>>49) | a0) & X
	aa = Z + D*A
	ab = aa + (int64(uint64(Y)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(Y) < uint64(aX)))<<(uint(c)%64))
	E = W | 65536
	a1 = E * x
	ac = a1 + C*z
	F = int64(uint64(a0)>>(uint(c)%64)) | 2147483648
	ad = ac + F*A
	ae = ad + D*y
	a2 = ab + ae<<(uint(c)%64)
	af = base.I64_extend_i32_u(base.B2i32(uint64(B) < uint64(aY))) + a2
	aG = aB + aA + K
	a3 = F * y
	ag = a3 + E*z
	ah = ag + D*C
	a4 = D * E
	ai = a4 + F*C
	aj = ah + ai<<(uint(c)%64)
	ak = aj + (base.I64_extend_i32_u(base.B2i32(uint64(Z) < uint64(aZ))) + base.I64_extend_i32_u(base.B2i32(uint64(aa) < uint64(Z))))
	al = ak + (int64(uint64(ae)>>(uint(c)%64)) | (base.I64_extend_i32_u(base.B2i32(uint64(ac) < uint64(a1)))+base.I64_extend_i32_u(base.B2i32(uint64(ad) < uint64(ac)))+base.I64_extend_i32_u(base.B2i32(uint64(ae) < uint64(ad))))<<(uint(c)%64))
	G = al + (base.I64_extend_i32_u(base.B2i32(uint64(ab) < uint64(aa))) + base.I64_extend_i32_u(base.B2i32(uint64(a2) < uint64(ab))))
	am = base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(a3))) + base.I64_extend_i32_u(base.B2i32(uint64(ah) < uint64(ag))) + F*E + (base.I64_extend_i32_u(base.B2i32(uint64(ai) < uint64(a4)))<<(uint(c)%64) | int64(uint64(ai)>>(uint(c)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(aj) < uint64(ah))) + base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(aj))) + base.I64_extend_i32_u(base.B2i32(uint64(al) < uint64(ak))) + base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(al)))
	if am&281474976710656 == 0 {
		goto r
	}
	f = af
	g = G
	h = am
	o = aG + -16382
	i = B
s:
	if o <= 32766 {
		goto t
	}
	s = j | 9223090561878065152
	goto a
o:
	r = l4 & 9223372036854775807
	aP = 9223090561878065152
	if r == aP {
		goto u
	}
	aD = base.B2i32(uint64(r) < uint64(aP))
v:
	if aD != 0 {
		goto w
	}
	t = l3
	u = l4 | 140737488355328
	goto b
m:
	aC = base.B2i32(l1 == 0)
	goto n
w:
	if l1|(q^9223090561878065152) != 0 {
		goto x
	}
	if base.B2i32(l3|r == 0) == 0 {
		goto y
	}
	s = 9223231299366420480
	goto a
u:
	aD = base.B2i32(l3 == 0)
	goto v
z:
	T = 0
	if base.B2i32(l1|q == T) == 0 {
		goto A
	}
	t = T
	u = 9223231299366420480
	goto b
e:
	if 281474976710656 <= uint64(r) {
		v = O
		w = l3
		U = p
		V = P
		W = Q
		K = J
		goto c
	}
	aF = b + 64
	if p != 0 {
		goto B
	}
	aT = base.I64_clz(l3) + 64
C:
	n = (base.I32_wrap_i64(aT) + -15) & 255
	if n <= 63 {
		goto D
	}
	R = 0
	S = l3 << (uint(base.I64_extend_i32_u(n)) % 64)
f:
	*(*int64)(unsafe.Add(a, uint32(aF))) = R
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = S
	bf = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	v = O
	w = bg
	U = bf
	V = P
	W = Q
	K = J - n + 1
	goto c
E:
	aE = b + 80
	if k != 0 {
		goto F
	}
	aQ = base.I64_clz(l1) + 64
G:
	l = (base.I32_wrap_i64(aQ) + -15) & 255
	if l <= 63 {
		goto H
	}
	L = 0
	N = l1 << (uint(base.I64_extend_i32_u(l)) % 64)
g:
	*(*int64)(unsafe.Add(a, uint32(aE))) = L
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = N
	aS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	be = *(*int64)(unsafe.Add(a, uint32(b)+80))
	O = be
	P = aS
	Q = int64(uint64(aS) >> 32)
	J = 1 - l
	goto e
y:
	s = j | 9223090561878065152
	goto a
x:
	if l3|(r^9223090561878065152) == 0 {
		goto z
	}
	if l1|q == 0 {
		s = j
		goto a
	}
	if l3|r == 0 {
		s = j
		goto a
	}
	if uint64(q) < 281474976710656 {
		goto E
	}
	O = l1
	P = k
	Q = aM
	J = 0
	goto e
F:
	aQ = base.I64_clz(k)
	goto G
H:
	if l == 0 {
		L = l1
		N = k
		goto g
	}
	aR = base.I64_extend_i32_u(l)
	L = l1 << (uint(aR) % 64)
	N = int64(uint64(l1)>>(uint(base.I64_extend_i32_u(0-l))%64)) | k<<(uint(aR)%64)
	goto g
B:
	aT = base.I64_clz(p)
	goto C
D:
	if n == 0 {
		R = l3
		S = p
		goto f
	}
	aU = base.I64_extend_i32_u(n)
	R = l3 << (uint(aU) % 64)
	S = int64(uint64(l3)>>(uint(base.I64_extend_i32_u(0-n))%64)) | p<<(uint(aU)%64)
	goto f
A:
	t = T
	u = j | 9223090561878065152
	goto b
r:
	an = 63
	H = 1
	f = int64(uint64(B)>>(uint(an)%64)) | af<<(uint(H)%64)
	g = G<<(uint(H)%64) | int64(uint64(af)>>(uint(an)%64))
	h = am<<(uint(H)%64) | int64(uint64(G)>>(uint(an)%64))
	o = aG + -16383
	i = B << (uint(H) % 64)
	goto s
t:
	if !(o < 1) {
		I = f
		aw = g
		a9 = base.I64_extend_i32_u(o)<<48 | h&281474976710655
		ax = i
		goto d
	}
	d = 1 - o
	if 127 < uint32(d) {
		s = j
		goto a
	}
	aH = b + 48
	e = (o + -1) & 127
	if e <= 63 {
		goto I
	}
	ao = 0
	ap = g << (uint(base.I64_extend_i32_u(e)) % 64)
h:
	*(*int64)(unsafe.Add(a, uint32(aH))) = ao
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = ap
	aI = b + 16
	if d <= 63 {
		goto J
	}
	aq = int64(uint64(f) >> (uint(base.I64_extend_i32_u(d)) % 64))
	ar = 0
i:
	*(*int64)(unsafe.Add(a, uint32(aI))) = aq
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = ar
	aJ = b + 32
	if d <= 63 {
		goto K
	}
	as = int64(uint64(h) >> (uint(base.I64_extend_i32_u(d)) % 64))
	at = 0
j:
	*(*int64)(unsafe.Add(a, uint32(aJ))) = as
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = at
	if e <= 63 {
		goto L
	}
	au = 0
	av = i << (uint(base.I64_extend_i32_u(e)) % 64)
k:
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	bh = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bj = *(*int64)(unsafe.Add(a, uint32(b)))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+32))
	I = bl | bm
	aw = bo
	a9 = bn
	ax = bh | bi | base.I64_extend_i32_u(base.B2i32(bj|bk != 0))
	goto d
I:
	if e == 0 {
		ao = g
		ap = h
		goto h
	}
	a5 = base.I64_extend_i32_u(e)
	ao = g << (uint(a5) % 64)
	ap = int64(uint64(g)>>(uint(base.I64_extend_i32_u(0-e))%64)) | h<<(uint(a5)%64)
	goto h
J:
	if d == 0 {
		aq = i
		ar = f
		goto i
	}
	a6 = base.I64_extend_i32_u(d)
	aq = f<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(i)>>(uint(a6)%64))
	ar = int64(uint64(f) >> (uint(a6) % 64))
	goto i
K:
	if d == 0 {
		as = g
		at = h
		goto j
	}
	a7 = base.I64_extend_i32_u(d)
	as = h<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(g)>>(uint(a7)%64))
	at = int64(uint64(h) >> (uint(a7) % 64))
	goto j
L:
	if e == 0 {
		au = i
		av = f
		goto k
	}
	a8 = base.I64_extend_i32_u(e)
	au = i << (uint(a8) % 64)
	av = int64(uint64(i)>>(uint(base.I64_extend_i32_u(0-e))%64)) | f<<(uint(a8)%64)
	goto k
p:
	aK = base.B2i32(ax != 0)
	goto q
}
