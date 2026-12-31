package p31

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p30"
	"math"
	"unsafe"
)

func Fn53(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, J, K, k, L, N, O, l, n int32
	var o, i, f, P, Q, R, e, g, p, S, q, T, j, r, s, U int32
	var V, t, W, X, Y, Z int32
	var d, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, u, v, w, x, y, h, z, A, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, B int64
	var aE, aF, aG, c float64
	C = m.G0
	b = C - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+304)) < 131073 {
		goto d
	}
	Fn390(m, b+304)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	Fn1867(m, b+240, b+208, 92504, 1146360)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+240))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ac
	*(*float64)(unsafe.Add(a, uint32(l3))) = aE
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	Fn1867(m, b+240, b+192, 92528, 1146432)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if H != 7 {
		goto g
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.I32_trunc_sat_f64_u(aF) == 0 {
		goto b
	}
g:
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	Fn1867(m, b+288, b+176, 92528, 1146504)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if J != 72 {
		goto h
	}
	K = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+288))
	L = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(aG))+12))
	if L == K {
		goto i
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	Fn1867(m, b+272, b+96, 68168, 1146576)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn1159(m, b+240, b+80, b+64, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z == 0 {
		goto j
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
k:
	m.G0 = b + 2352
	return
a:
	return
h:
	au = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	Fn1867(m, b+256, b+160, 68168, 1273152)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	Fn1159(m, b+240, b+144, b+128, b+112)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
i:
	l = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	n = 72
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[3]))))
	i = l * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	P = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if uint32(P) <= uint32(f) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4]))) = f + o
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(f)>>4)))) = uint8(n)
	e = f
m:
	g = k + e
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	p = b + 32
	c = *(*float64)(unsafe.Add(a, uint32(p)))
	u = *(*int64)(unsafe.Add(a, uint32(p)+8))
	v = u + -1
	if 3 < uint64(v) {
		goto c
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	w = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(w) {
		goto o
	}
	x = w
p:
	h = x
e:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	t = V + e
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	if h == 0 {
		goto q
	}
	z = h
r:
	*(*int64)(unsafe.Add(a, uint32(t+U)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(e)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	Fn804(m, b+240, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
l:
	R = Fn1760(m, o, n)
	a = m.M
	e = R
	goto m
c:
	h = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
n:
	if base.F64_ge(c, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
s:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
t:
	h = base.I64_extend_i32_u(s) | -2212217395085312
	goto e
o:
	x = 9221120237041090560
	goto p
f:
	S = 0
	q = Fn1738(m, S, 4)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	j = q + T
	y = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(c, float64(0))
	if uint64(y) < 4294967296 {
		goto u
	}
	r = 2
v:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	s = q
	goto t
u:
	r = 1
	goto v
q:
	z = -2243003720663040
	goto r
j:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto k
}
func Fn71(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var am, b, an, ao, g, j, ap, H, I, aq, J, K, r, k, ar, as int32
	var at, au, l, av, aw, n, L, N, O, c, ax, ay, az, P, aA, aB int32
	var d, aC, h, s, Q, t, aD, aE, aF, u, v, w, aG, aH, R, S int32
	var aI, aJ, aK, T, aL, U, V, x, o, aM, aN, aO, aP, p, aQ, aR int32
	var q, W, X, Y, f, aS, Z, aT, aU, e, aV, i, y, aa, z, aW int32
	var aX, aY, A, B, C, aZ, a0, ab, ac, a1, a2, a3, D, E, F int32
	var a4, ad, a5, a6, a7, a8, a9 float64
	var G, ae, af, ba, ag, bb, bc, bd, be, bf, ah, ai, bg, bh, bi, bj int64
	var bk, aj, ak, bl, al, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA int64
	am = m.G0
	b = am - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(an-(b+240)) < 131073 {
		goto b
	}
	Fn390(m, b+240)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(l1)
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	j = g + l1
	a4 = *(*float64)(unsafe.Add(a, uint32(j)+296))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j)+304)))
	ad = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	I = b + 208
	aq = 6
	J = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[3]))))
	r = J * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	ar = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	if uint32(ar) <= uint32(k) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = k + K
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(k)>>4)))) = uint8(at)
	l = k
e:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_convert_i32_u(l)
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	n = aw + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(aq)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	L = l + 16
	N = 2147483647
	if uint32(L) < uint32(N) {
		goto f
	}
	O = N
g:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = O
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+208))
	c = g + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(H)
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ax)
	ay = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(ay)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ad
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = a4
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ad
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = G
	az = 6
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(az)
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if P != 0 {
		goto h
	}
	aA = 0
	aB = m.G0
	d = aB - 32
	m.G0 = d
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[11])))
	s = Fn1828(m, h, h)
	a = m.M
	Q = h << 3
	if Q == aA {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = *(*int32)(unsafe.Add(a, uint32(t+s)+4))
	base.MemoryCopy(m, t+aD, t+69296, Q)
i:
	if h < 1 {
		goto j
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	u = 69296
	v = aE
	w = aF
k:
	ae = *(*int64)(unsafe.Add(a, uint32(w+u)))
	if ae&-8796093022208 != -1618481116086272 {
		R = w
		goto l
	}
	aG = Fn1837(m, base.I32_wrap_i64(ae))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aG)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = af
	ba = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = ba
	Fn1834(m, s, v, d)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	R = aH
l:
	S = v + 1
	if h != S {
		u = u + 8
		v = S
		w = R
		goto k
	}
j:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(s)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	bb = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	Fn721(m, b+176, b+144, 1053120, b+128)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
m:
	be = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bf
	ah = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	Fn529(m, b+176, b+112, 69248, b+96, 1053192, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	a6 = *(*float64)(unsafe.Add(a, uint32(j)+312))
	a7 = *(*float64)(unsafe.Add(a, uint32(l4)))
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+320)))
	T = b + 176
	aL = 2
	U = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[3]))))
	x = U * 12
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	aM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	if uint32(aM) <= uint32(o) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4]))) = o + V
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
	aO = 7
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(o)>>4)))) = uint8(aO)
	p = o
o:
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_convert_i32_u(p)
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	q = aR + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(aL)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aQ)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	W = p + 16
	X = 2147483647
	if uint32(W) < uint32(X) {
		goto p
	}
	Y = X
q:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Y
	bj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bk
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+208))
	f = g + base.I32_trunc_sat_f64_u(a8)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bi)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = a7
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = a6
	aS = 2
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aS)
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if Z != 0 {
		goto r
	}
	aT = 0
	aU = m.G0
	e = aU - 32
	m.G0 = e
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[12])))
	y = Fn1828(m, i, i)
	a = m.M
	aa = i << 3
	if aa == aT {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*int32)(unsafe.Add(a, uint32(z+y)+4))
	base.MemoryCopy(m, z+aW, z+69376, aa)
s:
	if i < 1 {
		goto t
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	A = 69376
	B = aX
	C = aY
u:
	aj = *(*int64)(unsafe.Add(a, uint32(C+A)))
	if aj&-8796093022208 != -1618481116086272 {
		ab = C
		goto v
	}
	aZ = Fn1837(m, base.I32_wrap_i64(aj))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(aZ)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ak
	bl = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bl
	Fn1834(m, y, B, e)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = a0
v:
	ac = B + 1
	if i != ac {
		A = A + 8
		B = ac
		C = ab
		goto u
	}
t:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(y)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	bm = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	Fn721(m, b+176, b+80, 1053264, b+64)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
w:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	Fn529(m, b+176, b+48, 69264, b+32, 1053336, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 0 {
		goto x
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	D = b + 16
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E < 6 {
		goto c
	}
	if E&2147483519 == 67 {
		goto c
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.B2i32(E != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a9) != 0) != 0 {
		F = D
		goto y
	}
c:
	F = b
y:
	bx = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
z:
	m.G0 = b + 2288
	return
a:
	return
d:
	au = Fn1760(m, K, 7)
	a = m.M
	l = au
	goto e
f:
	O = L
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(P)
	goto m
n:
	aP = Fn1760(m, V, 7)
	a = m.M
	p = aP
	goto o
p:
	Y = W
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(Z)
	goto w
x:
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	goto z
}
func Fn84(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, b, E, F, G, c, k, l, H, n, I, o, p, J, K, L int32
	var N, O, P, q, Q, r, s, R, S, T, U, e, f, V, W, X int32
	var d, Y, Z int32
	var g, aa, ab, ac, h, t, u, v, i, ad float64
	var w, ae, af, ag, ah, x, ai, aj, ak, al, am, an, ao, ap, aq, y int64
	var z, A, ar, as, at, j, B, C, au, av, aw int64
	D = m.G0
	b = D - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+208)) < 131073 {
		goto e
	}
	Fn390(m, b+208)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	c = G + l1
	k = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+496)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = 4607182418800017408
	g = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	aa = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+472)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+480)) = uint8(w)
	l = base.I32_wrap_i64(w)
	if uint32(l) < 3 {
		goto b
	}
	H = 0
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	if n == H {
		goto b
	}
	if uint32(l1) < uint32(n) {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, _consts[15]))
	o = int32(uint32(l1) >> 5)
	p = I + o&134217472 + o&224
	ae = *(*int64)(unsafe.Add(a, uint32(p)))
	af = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if ae&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(af^-1) == 0 {
		goto b
	}
h:
	J = *(*int32)(unsafe.Add(a, _consts[14]))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(l1)>>9)))) = uint8(K)
b:
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	Fn1867(m, b+192, b+144, 82544, 1127640)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+528)))
	ab = *(*float64)(unsafe.Add(a, uint32(c)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	ak = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	Fn1180(m, b+2256, b+128, b+112, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	O = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+480)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = 0
	P = 0
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	if q == P {
		goto f
	}
	if uint32(l1) < uint32(q) {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, _consts[15]))
	r = int32(uint32(l1) >> 5)
	s = Q + r&134217472 + r&224
	an = *(*int64)(unsafe.Add(a, uint32(s)))
	ao = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if an&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ao^-1) == 0 {
		goto f
	}
i:
	R = *(*int32)(unsafe.Add(a, _consts[14]))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(l1)>>9)))) = uint8(S)
f:
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	Fn1867(m, b+2256, b+80, 83064, 1129008)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+544)))
	ac = *(*float64)(unsafe.Add(a, uint32(c)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	ar = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	Fn1183(m, b+2256, b+64, b+48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+512)))
	h = *(*float64)(unsafe.Add(a, uint32(c)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = base.I64_extend_i32_u(e) & 255
	if 1 < uint32((e+-1)&255) {
		goto j
	}
	t = float64(0)
	if base.F64_gt(h, t)|base.F64_lt(h, t) == 1 {
		goto g
	}
c:
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+496)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ad = *(*float64)(unsafe.Add(a, uint32(c)+488))
	*(*float64)(unsafe.Add(a, uint32(l0))) = ad
	m.G0 = b + 2272
	return
a:
	return
k:
	Fn1758(m, 42, 67216)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l == 0 {
		goto k
	}
	B = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	C = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn529(m, b+176, b+16, 85896, b, 1129152, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
j:
	if e&255 == 0 {
		goto c
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	f = b + 32
	j = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if j != 1 {
		goto l
	}
	u = *(*float64)(unsafe.Add(a, uint32(f)))
	v = float64(0)
	d = base.F64_gt(u, v) | base.F64_lt(u, v)
d:
	if d == 0 {
		goto c
	}
	goto g
l:
	i = *(*float64)(unsafe.Add(a, uint32(f)))
	if j&-129 == 67 {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[1]))
		X = *(*int32)(unsafe.Add(a, uint32(W+base.I32_trunc_sat_f64_u(i))))
		d = base.B2i32(X != V)
		goto d
	}
	if j == 4 {
		d = base.F64_ne(i, float64(0))
		goto d
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) != 0)
	goto d
}
func Fn98(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, b, Z, aa, ab, k, c, ac, w, ad, x, y, ae, af, ag, l int32
	var ah, z, ai, A, B, aj, ak, al, C, am, D, an, E, F, n, g int32
	var ao, ap, aq, ar, h, as, at, i, G, H, I, j, au, J, av, aw int32
	var d, ax, f, o, K, p, ay, az, aA, q, r, s, aB, aC, L, N int32
	var aD, aE, aF, t, u, v, aG int32
	var e, O, aH, aI, aJ, aK, P, aL, Q, aM, aN, aO, aP, aQ, R, S int64
	var aR, T, aS, aT, aU, U, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8 int64
	var a9, V, ba, W, X, bb, bc, bd, be float64
	Y = m.G0
	b = Y - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+224)) < 131073 {
		goto c
	}
	Fn390(m, b+224)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	Fn92(m, b+192, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = k + l1
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(c)+1176)) = a9
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(c)+1184)) = uint8(O)
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto b
	}
	ac = 0
	w = *(*int32)(unsafe.Add(a, _consts[13]))
	if w == ac {
		goto b
	}
	if uint32(l1) < uint32(w) {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, _consts[15]))
	x = int32(uint32(l1) >> 5)
	y = ad + x&134217472 + x&224
	aH = *(*int64)(unsafe.Add(a, uint32(y)))
	aI = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if aH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aI^-1) == 0 {
		goto b
	}
g:
	ae = *(*int32)(unsafe.Add(a, _consts[14]))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(l1)>>9)))) = uint8(af)
b:
	Fn233(m, b+192, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(c)+1208)) = V
	l = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(c)+1216)) = uint8(l)
	if uint32(l) < 3 {
		W = V
		C = l
		goto h
	}
	ah = 0
	z = *(*int32)(unsafe.Add(a, _consts[13]))
	if z == ah {
		goto d
	}
	if uint32(l1) < uint32(z) {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, _consts[15]))
	A = int32(uint32(l1) >> 5)
	B = ai + A&134217472 + A&224
	aJ = *(*int64)(unsafe.Add(a, uint32(B)))
	aK = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if aJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aK^-1) == 0 {
		goto d
	}
i:
	aj = *(*int32)(unsafe.Add(a, _consts[14]))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(l1)>>9)))) = uint8(ak)
d:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1216)))
	ba = *(*float64)(unsafe.Add(a, uint32(c)+1208))
	W = ba
	C = al
h:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = W
	P = base.I64_extend_i32_u(C) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	aL = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Fn1867(m, b+176, b+96, 92792, 1149816)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+176))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if base.I32_wrap_i64(Q) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(X) != 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	D = b + 128
	an = 2
	E = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[3]))))
	n = E * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	if uint32(ao) <= uint32(g) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4]))) = g + F
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	aq = 7
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(g)>>4)))) = uint8(aq)
	h = g
k:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_convert_i32_u(h)
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	i = at + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(an)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(as)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	G = h + 16
	H = 2147483647
	if uint32(G) < uint32(H) {
		goto l
	}
	I = H
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	aO = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	bb = *(*float64)(unsafe.Add(a, uint32(b)+176))
	j = k + base.I32_trunc_sat_f64_u(bb)
	bc = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bc
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(aQ)
	au = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(au)
	J = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	if J != 0 {
		goto n
	}
	av = 0
	aw = m.G0
	d = aw - 32
	m.G0 = d
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[17])))
	o = Fn1828(m, f, f)
	a = m.M
	K = f << 3
	if K == av {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*int32)(unsafe.Add(a, uint32(p+o)+4))
	base.MemoryCopy(m, p+ay, p+92960, K)
o:
	if f < 1 {
		goto p
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	q = 92960
	r = az
	s = aA
q:
	R = *(*int64)(unsafe.Add(a, uint32(s+q)))
	if R&-8796093022208 != -1618481116086272 {
		L = s
		goto r
	}
	aB = Fn1837(m, base.I32_wrap_i64(R))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aB)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
	aR = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aR
	Fn1834(m, o, r, d)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	L = aC
r:
	N = r + 1
	if f != N {
		q = q + 8
		r = N
		s = L
		goto q
	}
p:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(o)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	aS = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	Fn721(m, b+128, b+80, 1056936, b+64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
s:
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1216)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	bd = *(*float64)(unsafe.Add(a, uint32(c)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = bd
	if U == 0 {
		goto t
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	Fn529(m, b+144, b+48, 92792, b+32, 1149888, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
u:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto v
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	t = b + 16
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u < 6 {
		goto f
	}
	if u&2147483519 == 67 {
		goto f
	}
	be = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(be) != 0) != 0 {
		v = t
		goto w
	}
f:
	v = b
w:
	a5 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
x:
	m.G0 = b + 2272
	return
a:
	return
t:
	Fn1758(m, 42, 67216)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = X
	goto u
j:
	ar = Fn1760(m, F, 7)
	a = m.M
	h = ar
	goto k
l:
	I = G
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(J)
	goto s
v:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	goto x
}
func Fn162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, t, u, v, e, R, w, x, S, T, f, g, h int32
	var y, z, A, B, i, d, U, V, W, X, Y, j, k, l, Z, n int32
	var o, p, aa, q, r, s int32
	var ab, ac, C, ad, D, ae, af, ag, ah, ai, E, aj, ak, al, am, c int64
	var F, G, an, ao, H, I, ap, aq, ar, as, J, K, at, au, av, aw int64
	var L, N, ax, ay, az, aA int64
	var aB, aC, aD, aE float64
	O = m.G0
	b = O - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+384)) < 131073 {
		goto e
	}
	Fn390(m, b+384)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
e:
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	t = b + 240
	u = 80208
	v = 1
	C = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if C&-129 == 67 {
		goto i
	}
	d = 0
c:
	if d != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4680568222884298752
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	D = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = D
	if ad&4294967167 != D {
		goto k
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	U = Fn1850(m, b+192, b+176)
	a = m.M
	if U != 0 {
		goto l
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4680568772640112640
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = E
	if ai&4294967167 != E {
		goto m
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	V = Fn1850(m, b+128, b+112)
	a = m.M
	if V != 0 {
		goto n
	}
m:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	F = 4680572620930809856
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn471(m, b+320, b+64, b+48, b+32, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	Fn1756(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
a:
	m.G0 = b + 2448
	return
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680569322395926528
	goto a
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		goto p
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	N = 4680571521419182080
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	q = b + 96
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto f
	}
	if r&2147483519 == 67 {
		goto f
	}
	aE = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0) != 0 {
		s = q
		goto q
	}
f:
	s = b + 80
q:
	az = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto a
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z == 0 {
		goto r
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	K = 4680570421907554304
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	n = b + 160
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o < 6 {
		goto g
	}
	if o&2147483519 == 67 {
		goto g
	}
	aD = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0) != 0 {
		p = n
		goto s
	}
g:
	p = b + 144
s:
	av = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto a
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == 0 {
		goto o
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	I = 4680569322395926528
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	j = b + 224
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k < 6 {
		goto h
	}
	if k&2147483519 == 67 {
		goto h
	}
	aC = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aC) != 0) != 0 {
		l = j
		goto t
	}
h:
	l = b + 208
t:
	ar = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto a
i:
	aB = *(*float64)(unsafe.Add(a, uint32(t)))
	e = base.I32_trunc_sat_f64_u(aB)
	if u == e {
		d = 1
		goto c
	}
	R = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = w + e
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if S != v {
		i = R
		goto d
	}
	if C == 195 {
		goto u
	}
	T = Fn1848(m, u, e, v)
	a = m.M
	d = T
	goto c
d:
	d = i
	goto c
u:
	f = x + 4
	g = w + 80212
	h = 0
v:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	A = base.B2i32(y == z)
	if y != z {
		i = A
		goto d
	}
	B = 1
	if h != 0 {
		f = f + B
		g = g + B
		h = h + -1
		goto v
	}
	i = A
	goto d
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680570421907554304
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680571521419182080
	goto a
}
func Fn181(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ax, b, ay, az, v, i, aA, aB, c, O, w, aC, aD, aE, P, Q int32
	var R, S, x, aF, y, z, aG, aH, aI, aJ, aK, aL, k, aM, r, A int32
	var B, aN, aO, aP, s, aQ, C, aR, aS, aT, t, aU, T, j, aV, aW int32
	var d, U, D, aX, aY, aZ, V, W, X, E, a0, F, G, a1, a2, l int32
	var Y int32
	var Z, aa, ab, a3, a4, ac, e, ad, ae, a5, a6, a7, a8, a9, af, ag int64
	var H, ba, bb, I, ah, bc, bd, be, bf, f, bg, bh, J, bi, bj, bk int64
	var n, bl, bm, ai, g, aj, ak, bn, bo, bp, K, bq, br, bs, bt, bu int64
	var al, o int64
	var bv, bw, bx, by, am, p, an, ao, ap, L, bz, bA, h, aq, ar, as float64
	var N, bB, u, bC, bD, bE, at, au, av, aw, q float64
	ax = m.G0
	b = ax - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+192)) < 131073 {
		goto j
	}
	Fn390(m, b+192)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto g
	}
j:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = 7
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ab != aa {
		goto k
	}
	bv = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bv) != 0 {
		goto k
	}
	o = aa
	q = float64(0)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2256
	return
g:
	return
k:
	v = base.I32_wrap_i64(ab)
	if v != 33 {
		goto q
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	i = b + 160
	aA = 0
	aB = m.G0
	c = aB - 48
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	bw = *(*float64)(unsafe.Add(a, uint32(b+128)))
	w = O + base.I32_trunc_sat_f64_u(bw)
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if aC == aA {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aD != 0 {
		goto s
	}
r:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ac
b:
	ae = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a5
	P = base.I32_wrap_i64(ae)
	if P == 33 {
		goto t
	}
	if P != 6 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665131079630323712
l:
	m.G0 = c + 48
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	Q = b + 112
	R = 7664
	S = 6
	af = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if af&-129 == 67 {
		goto v
	}
	k = 0
c:
	if k == 0 {
		o = 7
		q = float64(0)
		goto a
	}
w:
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	r = aM + l1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	p = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = p
	H = base.I64_extend_i32_u(A) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = H
	if 1 < uint32((A+-1)&255) {
		goto x
	}
	an = float64(0)
	if base.F64_gt(p, an)|base.F64_lt(p, an) == 1 {
		goto m
	}
	f = H
	h = p
n:
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = f
	if 1 < uint64(f+-1) {
		goto y
	}
	aq = float64(0)
	if base.F64_gt(h, aq)|base.F64_lt(h, aq) != 1 {
		goto d
	}
	n = f
	u = h
o:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(l2))) = u
	T = base.I32_wrap_i64(n)
	if T != 33 {
		goto z
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	j = b + 144
	aV = 0
	aW = m.G0
	d = aW - 48
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = *(*float64)(unsafe.Add(a, uint32(b+16)))
	D = U + base.I32_trunc_sat_f64_u(bC)
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if aX == aV {
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if aY != 0 {
		goto B
	}
A:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ai
e:
	ak = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ak
	bn = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bn
	V = base.I32_wrap_i64(ak)
	if V == 33 {
		goto C
	}
	if V != 6 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665131079630323712
p:
	m.G0 = d + 48
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	bq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	W = 7648
	X = 8
	if K&-129 == 67 {
		goto E
	}
	l = 0
f:
	au = base.F64_convert_i32_s(l)
F:
	av = float64(0)
	Y = base.F64_ne(au, av)
	if Y != 0 {
		goto G
	}
	aw = av
H:
	if Y != 0 {
		goto I
	}
	al = 7
J:
	o = al
	q = aw
	goto a
q:
	ag = 7
	am = float64(0)
	if uint32(v&-5) < 3 {
		o = ag
		q = am
		goto a
	}
	if v&-129 == 67 {
		o = ag
		q = am
		goto a
	}
	goto w
s:
	aE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = *(*int64)(unsafe.Add(a, uint32(O+aE)))
	if e == 0 {
		ad = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ad
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ad
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn1739(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665148671816368128
	goto l
t:
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a7
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	bx = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bx))
	goto l
v:
	by = *(*float64)(unsafe.Add(a, uint32(Q)))
	x = base.I32_trunc_sat_f64_u(by)
	if R == x {
		k = 1
		goto c
	}
	aF = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = y + x
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if aG != S {
		goto K
	}
	if af == 195 {
		goto L
	}
	aH = Fn1848(m, R, x, S)
	a = m.M
	k = aH
	goto c
K:
	k = aF
	goto c
L:
	aI = *(*int32)(unsafe.Add(a, uint32(z+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[18])))
	aK = *(*int32)(unsafe.Add(a, uint32(z+6)))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	k = base.B2i32(aI == aJ) & base.B2i32(aK == aL)
	goto c
d:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	Fn1867(m, b+176, b+32, 68176, 1195680)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto g
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+184))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+176))
	n = bk
	u = bB
	goto o
m:
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	bz = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = bz
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	Fn1160(m, b+2240, b+80, b+64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto g
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	bA = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	f = bf
	h = bA
	goto n
x:
	if A&255 == 0 {
		goto d
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	B = b + 96
	I = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if I != 1 {
		goto M
	}
	ao = *(*float64)(unsafe.Add(a, uint32(B)))
	ap = float64(0)
	s = base.F64_gt(ao, ap) | base.F64_lt(ao, ap)
h:
	if s == 0 {
		f = H
		h = p
		goto n
	}
	goto m
M:
	L = *(*float64)(unsafe.Add(a, uint32(B)))
	if I&-129 == 67 {
		aN = 0
		aO = *(*int32)(unsafe.Add(a, _consts[1]))
		aP = *(*int32)(unsafe.Add(a, uint32(aO+base.I32_trunc_sat_f64_u(L))))
		s = base.B2i32(aP != aN)
		goto h
	}
	if I == 4 {
		s = base.F64_ne(L, float64(0))
		goto h
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(L) != 0)
	goto h
y:
	if f == 0 {
		goto d
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	C = b + 48
	J = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if J != 1 {
		goto N
	}
	ar = *(*float64)(unsafe.Add(a, uint32(C)))
	as = float64(0)
	t = base.F64_gt(ar, as) | base.F64_lt(ar, as)
i:
	if t != 0 {
		n = f
		u = h
		goto o
	}
	goto d
N:
	N = *(*float64)(unsafe.Add(a, uint32(C)))
	if J&-129 == 67 {
		aR = 0
		aS = *(*int32)(unsafe.Add(a, _consts[1]))
		aT = *(*int32)(unsafe.Add(a, uint32(aS+base.I32_trunc_sat_f64_u(N))))
		t = base.B2i32(aT != aR)
		goto i
	}
	if J == 4 {
		t = base.F64_ne(N, float64(0))
		goto i
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(N) != 0)
	goto i
z:
	if T == 6 {
		goto O
	}
	at = float64(0)
P:
	au = at
	goto F
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g = *(*int64)(unsafe.Add(a, uint32(U+aZ)))
	if g == 0 {
		aj = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aj
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aj
		goto e
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto e
	}
	if g&4398046511104 != 0 {
		Fn1739(m, d+32, g)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
D:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665148671816368128
	goto p
C:
	bo = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bp
	Fn732(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	bD = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bD))
	goto p
E:
	bE = *(*float64)(unsafe.Add(a, uint32(b)))
	E = base.I32_trunc_sat_f64_u(bE)
	if W == E {
		l = 1
		goto f
	}
	a0 = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = F + E
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a1 != X {
		goto Q
	}
	if K == 195 {
		goto R
	}
	a2 = Fn1848(m, W, E, X)
	a = m.M
	l = a2
	goto f
Q:
	l = a0
	goto f
R:
	br = *(*int64)(unsafe.Add(a, uint32(G+4)))
	bs = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	bt = *(*int64)(unsafe.Add(a, uint32(G+4)))
	bu = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	l = base.B2i32(br == bs) & base.B2i32(bt == bu)
	goto f
O:
	at = float64(1)
	goto P
G:
	aw = u
	goto H
I:
	al = n
	goto J
}
func Fn206(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var z, a, A, B, C, D, E, j, F, G, k, l, n, H, o, p int32
	var q, I, J int32
	var e, K, L, N, O, P, Q, r, s, f, t, R, S, T, U, V int64
	var W, X, g, u, Y, Z, aa, ab, ac, ad, ae int64
	var af, c, v, h, w, ag, d, x, i, y, ah, ai float64
	z = m.G0
	a = z - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(A-(a+336)) < 131073 {
		goto b
	}
	Fn390(m, a+336)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = e
	K = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = L
	Fn1867(m, a+304, a+160, 92600, 1149960)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Q
	Fn1867(m, a+288, a+144, 82880, 1150032)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = s
	E = *(*int32)(unsafe.Add(b, _consts[1]))
	j = E + l1
	af = *(*float64)(unsafe.Add(b, uint32(j)+1064))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = af
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	t = int64(*(*uint8)(unsafe.Add(b, uint32(j)+1072)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = r
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = R
	Fn1159(m, a+272, a+128, a+112, a+96)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+312))
	if S == 1 {
		k = a + 304
		goto e
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = U
	Fn489(m, a+208, a+80)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = a + 208
e:
	c = *(*float64)(unsafe.Add(b, uint32(k)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
g:
	V = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if V == 1 {
		o = a + 272
		goto h
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = X
	Fn489(m, a+192, a+64)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = a + 192
h:
	ag = *(*float64)(unsafe.Add(b, uint32(o)))
	d = base.F64_add(base.F64_sub(float64(32), ag), float64(-1))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
j:
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = base.F64_convert_i32_s(n & base.I32_rotl(int32(-2), q))
	g = 1
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g
	u = 4629700416936869888
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	Y = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = Y
	Fn703(m, a+240, a+48, a+32)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+248))
	if Z != 1 {
		goto c
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+328))
	if aa != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	ah = *(*float64)(unsafe.Add(b, uint32(a)+240))
	ai = *(*float64)(unsafe.Add(b, uint32(a)+320))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(ah, ai)
d:
	m.G0 = a + 2384
	return
a:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		l = 0
		goto k
	}
	v = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), v)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto l
	}
	w = h
m:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
k:
	n = l
	goto g
l:
	w = base.F64_add(h, v)
	goto m
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		p = 0
		goto n
	}
	x = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), x)), d)
	if base.F64_lt(i, float64(0)) != 0 {
		goto o
	}
	y = i
p:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
n:
	q = p
	goto j
o:
	y = base.F64_add(i, x)
	goto p
c:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a))) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ae
	Fn1037(m, l0, a+16, a)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, b, K, L, l, e, N, O, c, t, n, P, Q, R, u, v int32
	var w, x, o, S, p, q, T, U, V, W, X, Y, f, Z, y, aa int32
	var ab, ac, ad, ae, af, z, h, r, ag, ah, ai, aj, g int32
	var A, B, ak, al, C, d, D, E, am, an, ao, ap, aq, F, G, ar int64
	var as, at, au, av, i, aw, ax, ay, az, aA, aB, aC, aD, j, aE, aF int64
	var aG, aH, aI, aJ, k, aK, H, s, aL, I, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX float64
	J = m.G0
	b = J - 2384
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+288)) < 131073 {
		goto g
	}
	Fn390(m, b+288)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	aQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	l = base.I32_wrap_i64(B)
	if l != 33 {
		goto k
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	e = b + 2352
	N = 0
	O = m.G0
	c = O - 48
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = *(*float64)(unsafe.Add(a, uint32(b+224)))
	n = t + base.I32_trunc_sat_f64_u(aR)
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if P == N {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if Q != 0 {
		goto m
	}
l:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
c:
	E = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	am = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = am
	u = base.I32_wrap_i64(E)
	if u == 33 {
		goto n
	}
	if u != 6 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
h:
	m.G0 = c + 48
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	v = b + 208
	w = 7664
	x = 6
	F = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if F&-129 == 67 {
		goto p
	}
	f = 0
d:
	if f != 0 {
		goto i
	}
b:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	Fn1867(m, b+272, b+80, 83672, 1100784)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	aE = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	Fn1166(m, b+2368, b+64, b+48, b+32, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = k
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aK
	if k == 0 {
		goto f
	}
	if k&4294967167 == 67 {
		goto f
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l3)))
	z = 0
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aW) != z) == z {
		goto f
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
j:
	m.G0 = b + 2384
	return
a:
	return
i:
	if B&4294967295 != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(aQ) == 0 {
		goto b
	}
q:
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	y = Z + l1
	aU = *(*float64)(unsafe.Add(a, uint32(y)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = aU
	G = int64(*(*uint8)(unsafe.Add(a, uint32(y)+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = G
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	Fn1160(m, b+2336, b+192, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+2344))
	if ab != 2 {
		goto b
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	if base.I32_trunc_sat_f64_u(aV) != 1 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	Fn1867(m, b+272, b+160, 83648, 1100712)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	aw = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	Fn1166(m, b+2368, b+144, b+128, b+112, b+96)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto j
k:
	if uint32(l&-5) < 3 {
		goto b
	}
	if l&-129 == 67 {
		goto b
	}
	goto i
m:
	R = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = *(*int64)(unsafe.Add(a, uint32(t+R)))
	if d == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = D
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		Fn1739(m, c+32, d)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto h
n:
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ao
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	aS = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aS))
	goto h
p:
	aT = *(*float64)(unsafe.Add(a, uint32(v)))
	o = base.I32_trunc_sat_f64_u(aT)
	if w == o {
		f = 1
		goto d
	}
	S = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = p + o
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if T != x {
		goto r
	}
	if F == 195 {
		goto s
	}
	U = Fn1848(m, w, o, x)
	a = m.M
	f = U
	goto d
r:
	f = S
	goto d
s:
	V = *(*int32)(unsafe.Add(a, uint32(q+4)))
	W = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18])))
	X = *(*int32)(unsafe.Add(a, uint32(q+6)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19])))
	f = base.B2i32(V == W) & base.B2i32(X == Y)
	goto d
f:
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	h = 0
	if s&-129 == 67 {
		goto t
	}
	g = 0
e:
	if g == 0 {
		goto u
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
v:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	goto j
u:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aN
	goto v
t:
	aX = *(*float64)(unsafe.Add(a, uint32(b)))
	r = base.I32_trunc_sat_f64_u(aX)
	if h == r {
		g = 1
		goto e
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+r)))
	if ai != h {
		goto w
	}
	if s == 195 {
		goto x
	}
	aj = Fn1848(m, h, r, h)
	a = m.M
	g = aj
	goto e
w:
	g = ag
	goto e
x:
	g = 1
	goto e
}
func Fn233(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, c, d, z, A, B, e, C, j, D, k, l int32
	var E, F, G, H, I, J, K, L, N, O, P, n, Q, o, p, R int32
	var S, T int32
	var f, g, U, V, W, q, X, Y, Z, aa, r, s, ab, t, ac, ad int64
	var ae int64
	var u, h, i, af, ag, ah, ai, aj, ak float64
	v = m.G0
	b = v - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+128)) < 131073 {
		goto d
	}
	Fn390(m, b+128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	c = y + l1
	u = *(*float64)(unsafe.Add(a, uint32(c)+1208))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1216)))
	if g != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		goto e
	}
	h = *(*float64)(unsafe.Add(a, uint32(c)+1224))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1232)))
	if d != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		goto i
	}
	z = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+1248)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+1240)) = 4607182418800017408
	*(*uint8)(unsafe.Add(a, uint32(c)+1216)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(c)+1208)) = h
c:
	P = 0
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	if n == P {
		goto b
	}
	if uint32(l1) < uint32(n) {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, _consts[15]))
	o = int32(uint32(l1) >> 5)
	p = Q + o&134217472 + o&224
	ac = *(*int64)(unsafe.Add(a, uint32(p)))
	ad = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if ac&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ad^-1) == 0 {
		goto b
	}
j:
	R = *(*int32)(unsafe.Add(a, _consts[14]))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(l1)>>9)))) = uint8(S)
b:
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1216)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	ak = *(*float64)(unsafe.Add(a, uint32(c)+1208))
	*(*float64)(unsafe.Add(a, uint32(l0))) = ak
	m.G0 = b + 2176
	return
a:
	return
k:
	Fn1758(m, 42, 67216)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	W = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	Fn1867(m, b+64, b+48, 4208, 1148448)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I != 7 {
		goto f
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+64))
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto f
	}
	J = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+1248)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(c)+1240)) = 0
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1216)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	ag = *(*float64)(unsafe.Add(a, uint32(c)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = ag
	Fn232(m, b+80, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q == 0 {
		goto k
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn529(m, b+64, b+16, 4208, b, 1148520, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+64))
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*uint8)(unsafe.Add(a, uint32(c)+1216)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+1208)) = ah
	if 3 <= uint32(base.I32_wrap_i64(r)) {
		goto c
	}
	goto b
h:
	G = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+1248)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(c)+1240)) = 4607182418800017408
	*(*uint8)(unsafe.Add(a, uint32(c)+1216)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(c)+1208)) = h
	if 3 <= uint32(d) {
		goto c
	}
	goto b
i:
	A = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+1248)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+1240)) = 0
	Fn232(m, b+112, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+112))
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*uint8)(unsafe.Add(a, uint32(c)+1216)) = uint8(e)
	*(*float64)(unsafe.Add(a, uint32(c)+1208)) = i
	if !(2 < uint32(e)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+1232)) = uint8(e)
		*(*float64)(unsafe.Add(a, uint32(c)+1224)) = i
		goto b
	}
	C = 0
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	if j == C {
		goto g
	}
	if uint32(l1) < uint32(j) {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[15]))
	k = int32(uint32(l1) >> 5)
	l = D + k&134217472 + k&224
	U = *(*int64)(unsafe.Add(a, uint32(l)))
	V = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if U&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(V^-1) == 0 {
		goto g
	}
l:
	E = *(*int32)(unsafe.Add(a, _consts[14]))
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(E+int32(uint32(l1)>>9)))) = uint8(F)
g:
	*(*uint8)(unsafe.Add(a, uint32(c)+1232)) = uint8(e)
	*(*float64)(unsafe.Add(a, uint32(c)+1224)) = i
	goto c
f:
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+1248)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(c)+1240)) = 4607182418800017408
	ai = *(*float64)(unsafe.Add(a, uint32(c)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = ai
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1216)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	ab = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn1867(m, b+80, b+32, 4208, 1148592)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+80))
	*(*float64)(unsafe.Add(a, uint32(c)+1208)) = aj
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(c)+1216)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto b
	}
	goto c
	goto c
}
func Fn244(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, u, d, v, w, e, x, y, f, z, A, B int32
	var c, g, C, D, E, h, i, F, G, H, I, j, k, J, K, l int64
	var L, N, n, O, P, o, p, Q, R, S, T, q, U, V, W, X int64
	var Y int64
	var Z, aa, ab, ac, ad float64
	r = m.G0
	b = r - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+352)) < 131073 {
		goto d
	}
	Fn390(m, b+352)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	d = u + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+432)))
	Z = *(*float64)(unsafe.Add(a, uint32(d)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	C = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	Fn1157(m, l0, b+192, b+176)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w != 0 {
		goto e
	}
	aa = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(aa) != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e < 6 {
		goto b
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ab) == 0) != 0 {
		goto b
	}
	if e|128 == 195 {
		goto b
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	Fn795(m, b+336, b+160, b+144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 4680529190221512704
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	J = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	Fn740(m, b+320, b+128, b+112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if f < 6 {
		goto c
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ac) == 0) != 0 {
		goto c
	}
	if f|128 == 195 {
		goto c
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	L = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	n = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn795(m, b+304, b+96, b+80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	o = 4680402196628504576
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	Fn740(m, b+224, b+64, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	ad = *(*float64)(unsafe.Add(a, uint32(d)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ad
	q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn1164(m, b+224, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	m.G0 = b + 2400
	return
a:
	return
b:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	goto f
c:
	O = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	goto g
}
func Fn267(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, z, A, B, C, D, E, F, h, G, H, I int32
	var J, d, K, L, N, c, O, P, Q int32
	var i, R, S, T, U, V, W, X, Y, Z, j, aa, k, l, ab, ac int64
	var ad, ae, af, ag, e, ah, ai, aj, f, ak, al, am, an, n, o, ao int64
	var ap, p int64
	var aq, ar, as, q, at, r, s, t, u, g float64
	v = m.G0
	b = v - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+256)) < 131073 {
		goto d
	}
	Fn390(m, b+256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	Fn1867(m, b+224, b+176, 82240, 1088400)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if z != 2 {
		goto b
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(aq) != 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn1867(m, b+240, b+160, 82264, 1088472)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if B != 72 {
		goto g
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+240))
	E = *(*int32)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(ar))))
	h = C
	q = base.F64_convert_i32_u(E)
h:
	if h != 0 {
		goto b
	}
	if base.F64_ne(q, float64(0)) != 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	Fn1867(m, b+224, b+128, 82280, 1088544)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	if base.I32_wrap_i64(j) != 7 {
		goto i
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.I32_trunc_sat_f64_u(at) == 0 {
		goto b
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto j
	}
	k = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	Fn529(m, b+224, b+112, 82240, b+96, 1088616, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn1867(m, b+224, b+80, 82280, 1088688)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	if 1 < uint64(e+-1) {
		goto k
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+240))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto e
	}
f:
	n = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	Fn529(m, b+224, b+16, 82240, b, 1136712, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2304
	return
a:
	return
g:
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	Fn1167(m, b+224, b+144)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	as = *(*float64)(unsafe.Add(a, uint32(b)+224))
	h = base.B2i32(X != 1)
	q = as
	goto h
j:
	Fn1758(m, 42, 67216)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	Fn249(m, b+224, l1, b+48, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
k:
	if e == 0 {
		goto f
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	d = b + 64
	f = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if f != 1 {
		goto l
	}
	t = *(*float64)(unsafe.Add(a, uint32(d)))
	u = float64(0)
	c = base.F64_gt(t, u) | base.F64_lt(t, u)
c:
	if c == 0 {
		goto f
	}
	goto e
l:
	g = *(*float64)(unsafe.Add(a, uint32(d)))
	if f&-129 == 67 {
		K = 0
		L = *(*int32)(unsafe.Add(a, _consts[1]))
		N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(g))))
		c = base.B2i32(N != K)
		goto c
	}
	if f == 4 {
		c = base.F64_ne(g, float64(0))
		goto c
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(g) != 0)
	goto c
}
func Fn288(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ax, b, ay, az, v, i, aA, aB, c, O, w, aC, aD, aE, P, Q int32
	var R, S, x, aF, y, z, aG, aH, aI, aJ, aK, aL, k, aM, r, A int32
	var B, aN, aO, aP, s, aQ, C, aR, aS, aT, t, aU, T, j, aV, aW int32
	var d, U, D, aX, aY, aZ, V, W, X, E, a0, F, G, a1, a2, l int32
	var Y int32
	var Z, aa, ab, a3, a4, ac, e, ad, ae, a5, a6, a7, a8, a9, af, ag int64
	var H, ba, bb, I, ah, bc, bd, be, bf, f, bg, bh, J, bi, bj, bk int64
	var n, bl, bm, ai, g, aj, ak, bn, bo, bp, K, bq, br, bs, bt, bu int64
	var al, o int64
	var bv, bw, bx, by, am, p, an, ao, ap, L, bz, bA, h, aq, ar, as float64
	var N, bB, u, bC, bD, bE, at, au, av, aw, q float64
	ax = m.G0
	b = ax - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+192)) < 131073 {
		goto j
	}
	Fn390(m, b+192)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto g
	}
j:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = 7
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ab != aa {
		goto k
	}
	bv = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bv) != 0 {
		goto k
	}
	o = aa
	q = float64(0)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2256
	return
g:
	return
k:
	v = base.I32_wrap_i64(ab)
	if v != 33 {
		goto q
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	i = b + 160
	aA = 0
	aB = m.G0
	c = aB - 48
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	bw = *(*float64)(unsafe.Add(a, uint32(b+128)))
	w = O + base.I32_trunc_sat_f64_u(bw)
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if aC == aA {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aD != 0 {
		goto s
	}
r:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ac
b:
	ae = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a5
	P = base.I32_wrap_i64(ae)
	if P == 33 {
		goto t
	}
	if P != 6 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665131079630323712
l:
	m.G0 = c + 48
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	Q = b + 112
	R = 7664
	S = 6
	af = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if af&-129 == 67 {
		goto v
	}
	k = 0
c:
	if k == 0 {
		o = 7
		q = float64(0)
		goto a
	}
w:
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	r = aM + l1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	p = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = p
	H = base.I64_extend_i32_u(A) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = H
	if 1 < uint32((A+-1)&255) {
		goto x
	}
	an = float64(0)
	if base.F64_gt(p, an)|base.F64_lt(p, an) == 1 {
		goto m
	}
	f = H
	h = p
n:
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = f
	if 1 < uint64(f+-1) {
		goto y
	}
	aq = float64(0)
	if base.F64_gt(h, aq)|base.F64_lt(h, aq) != 1 {
		goto d
	}
	n = f
	u = h
o:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(l2))) = u
	T = base.I32_wrap_i64(n)
	if T != 33 {
		goto z
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	j = b + 144
	aV = 0
	aW = m.G0
	d = aW - 48
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = *(*float64)(unsafe.Add(a, uint32(b+16)))
	D = U + base.I32_trunc_sat_f64_u(bC)
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if aX == aV {
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if aY != 0 {
		goto B
	}
A:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ai
e:
	ak = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ak
	bn = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bn
	V = base.I32_wrap_i64(ak)
	if V == 33 {
		goto C
	}
	if V != 6 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665131079630323712
p:
	m.G0 = d + 48
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	bq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	W = 7648
	X = 8
	if K&-129 == 67 {
		goto E
	}
	l = 0
f:
	au = base.F64_convert_i32_s(l)
F:
	av = float64(0)
	Y = base.F64_ne(au, av)
	if Y != 0 {
		goto G
	}
	aw = av
H:
	if Y != 0 {
		goto I
	}
	al = 7
J:
	o = al
	q = aw
	goto a
q:
	ag = 7
	am = float64(0)
	if uint32(v&-5) < 3 {
		o = ag
		q = am
		goto a
	}
	if v&-129 == 67 {
		o = ag
		q = am
		goto a
	}
	goto w
s:
	aE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = *(*int64)(unsafe.Add(a, uint32(O+aE)))
	if e == 0 {
		ad = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ad
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ad
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn1739(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665148671816368128
	goto l
t:
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a7
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	bx = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bx))
	goto l
v:
	by = *(*float64)(unsafe.Add(a, uint32(Q)))
	x = base.I32_trunc_sat_f64_u(by)
	if R == x {
		k = 1
		goto c
	}
	aF = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = y + x
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if aG != S {
		goto K
	}
	if af == 195 {
		goto L
	}
	aH = Fn1848(m, R, x, S)
	a = m.M
	k = aH
	goto c
K:
	k = aF
	goto c
L:
	aI = *(*int32)(unsafe.Add(a, uint32(z+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[18])))
	aK = *(*int32)(unsafe.Add(a, uint32(z+6)))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	k = base.B2i32(aI == aJ) & base.B2i32(aK == aL)
	goto c
d:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	Fn1867(m, b+176, b+32, 68176, 1066512)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto g
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+184))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+176))
	n = bk
	u = bB
	goto o
m:
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	bz = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = bz
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	Fn1160(m, b+2240, b+80, b+64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto g
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	bA = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	f = bf
	h = bA
	goto n
x:
	if A&255 == 0 {
		goto d
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	B = b + 96
	I = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if I != 1 {
		goto M
	}
	ao = *(*float64)(unsafe.Add(a, uint32(B)))
	ap = float64(0)
	s = base.F64_gt(ao, ap) | base.F64_lt(ao, ap)
h:
	if s == 0 {
		f = H
		h = p
		goto n
	}
	goto m
M:
	L = *(*float64)(unsafe.Add(a, uint32(B)))
	if I&-129 == 67 {
		aN = 0
		aO = *(*int32)(unsafe.Add(a, _consts[1]))
		aP = *(*int32)(unsafe.Add(a, uint32(aO+base.I32_trunc_sat_f64_u(L))))
		s = base.B2i32(aP != aN)
		goto h
	}
	if I == 4 {
		s = base.F64_ne(L, float64(0))
		goto h
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(L) != 0)
	goto h
y:
	if f == 0 {
		goto d
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	C = b + 48
	J = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if J != 1 {
		goto N
	}
	ar = *(*float64)(unsafe.Add(a, uint32(C)))
	as = float64(0)
	t = base.F64_gt(ar, as) | base.F64_lt(ar, as)
i:
	if t != 0 {
		n = f
		u = h
		goto o
	}
	goto d
N:
	N = *(*float64)(unsafe.Add(a, uint32(C)))
	if J&-129 == 67 {
		aR = 0
		aS = *(*int32)(unsafe.Add(a, _consts[1]))
		aT = *(*int32)(unsafe.Add(a, uint32(aS+base.I32_trunc_sat_f64_u(N))))
		t = base.B2i32(aT != aR)
		goto i
	}
	if J == 4 {
		t = base.F64_ne(N, float64(0))
		goto i
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(N) != 0)
	goto i
z:
	if T == 6 {
		goto O
	}
	at = float64(0)
P:
	au = at
	goto F
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g = *(*int64)(unsafe.Add(a, uint32(U+aZ)))
	if g == 0 {
		aj = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aj
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aj
		goto e
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto e
	}
	if g&4398046511104 != 0 {
		Fn1739(m, d+32, g)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
D:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665148671816368128
	goto p
C:
	bo = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bp
	Fn732(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	bD = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bD))
	goto p
E:
	bE = *(*float64)(unsafe.Add(a, uint32(b)))
	E = base.I32_trunc_sat_f64_u(bE)
	if W == E {
		l = 1
		goto f
	}
	a0 = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = F + E
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a1 != X {
		goto Q
	}
	if K == 195 {
		goto R
	}
	a2 = Fn1848(m, W, E, X)
	a = m.M
	l = a2
	goto f
Q:
	l = a0
	goto f
R:
	br = *(*int64)(unsafe.Add(a, uint32(G+4)))
	bs = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	bt = *(*int64)(unsafe.Add(a, uint32(G+4)))
	bu = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	l = base.B2i32(br == bs) & base.B2i32(bt == bu)
	goto f
O:
	at = float64(1)
	goto P
G:
	aw = u
	goto H
I:
	al = n
	goto J
}
func Fn293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, h, f, J, K, c, o, i, L, N, O, p, q int32
	var r, s, j, P, k, l, Q, R, S, T, U, V, g, W, X, n int32
	var Y, Z, aa, ab int32
	var d, t, ac, ad, u, e, v, w, ae, af, ag, ah, ai, x, aj, ak int64
	var y, al, am, z, an, ao, A, ap, aq, B, C, ar, as, at, au, av int64
	var aw, D, E, ax, ay, az, aA int64
	var aB, aC, aD, F, aE, aF, aG float64
	G = m.G0
	b = G - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+304)) < 131073 {
		goto f
	}
	Fn390(m, b+304)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = base.I32_wrap_i64(t)
	if h != 33 {
		goto h
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	f = b + 240
	J = 0
	K = m.G0
	c = K - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = *(*float64)(unsafe.Add(a, uint32(b+160)))
	i = o + base.I32_trunc_sat_f64_u(aB)
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if L == J {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if N != 0 {
		goto j
	}
i:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
b:
	w = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	ae = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae
	p = base.I32_wrap_i64(w)
	if p == 33 {
		goto k
	}
	if p != 6 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665131079630323712
g:
	m.G0 = c + 48
	ah = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	q = b + 144
	r = 7664
	s = 6
	x = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if x&-129 == 67 {
		goto m
	}
	g = 0
c:
	F = base.F64_convert_i32_s(g)
n:
	if base.F64_eq(F, float64(0)) != 0 {
		goto d
	}
	if t&4294967295 != 7 {
		goto o
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aE) == 0 {
		goto d
	}
o:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	Fn1867(m, l0, b+128, 67952, 1065720)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if y == 0 {
		goto d
	}
	if y != 7 {
		goto p
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(aF) == 0 {
		goto d
	}
p:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	Fn1867(m, b+288, b+112, 67952, 1065792)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if n < 6 {
		goto e
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aG) == 0) != 0 {
		goto e
	}
	if n|128 == 195 {
		goto e
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	A = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn795(m, b+272, b+96, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
q:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	Fn740(m, b+256, b+64, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	Fn292(m, b+192, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
r:
	m.G0 = b + 2352
	return
a:
	return
h:
	F = base.F64_convert_i32_u(base.B2i32(2 < uint32(h&-5)) & base.B2i32(h&-129 != 67))
	goto n
j:
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(o+O)))
	if e == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn1739(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665148671816368128
	goto g
k:
	af = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ag
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	aC = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aC))
	goto g
m:
	aD = *(*float64)(unsafe.Add(a, uint32(q)))
	j = base.I32_trunc_sat_f64_u(aD)
	if r == j {
		g = 1
		goto c
	}
	P = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = k + j
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if Q != s {
		goto s
	}
	if x == 195 {
		goto t
	}
	R = Fn1848(m, r, j, s)
	a = m.M
	g = R
	goto c
s:
	g = P
	goto c
t:
	S = *(*int32)(unsafe.Add(a, uint32(l+4)))
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	U = *(*int32)(unsafe.Add(a, uint32(l+6)))
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	g = base.B2i32(S == T) & base.B2i32(U == V)
	goto c
d:
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	E = 4630263366890291200
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	Fn1172(m, b+192, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto r
e:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	goto q
}
func Fn296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Y, b, Z, aa, v, w, x, l, g, ab, ac, ad, ae, c, af, h int32
	var y, z, ag, A, ah, B, n, ai, aj, C, ak, e, al, D, am, E int32
	var F, an, ao, ap, G, aq, H, I, ar, as, at, o, p, q, J, K int32
	var r, i, au, av, aw, ax, f, ay, L, j, N, O, az, P, Q, aA int32
	var R, aB, aC, aD, S, aE, aF, aG, s, t, u int32
	var T, U, V, aH, aI, W, aJ, aK, X, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, d, k, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, a8 int64
	var a9, ba, bb, bc, bd float64
	Y = m.G0
	b = Y - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+320)) < 131073 {
		goto d
	}
	Fn390(m, b+320)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
d:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[3]))))
	l = w * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	if uint32(ab) <= uint32(g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4]))) = g + x
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = 37
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(g)>>4)))) = uint8(ad)
	c = g
j:
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(af+c))) = l1
	h = c + 32
	y = 0
k:
	z = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	A = ag + h
	*(*uint8)(unsafe.Add(a, uint32(A+-16))) = uint8(z)
	U = 0
	*(*int64)(unsafe.Add(a, uint32(A+-24))) = U
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	B = ah + h
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(B+-8))) = U
	n = y + 2
	if 2 != n {
		h = h + 32
		y = n
		goto k
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	C = aj + c + n<<4
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(ai)
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ak+c)+4)) = 3
	e = v + c
	a9 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = a9
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(V)
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto a
	}
	al = 0
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	if D == al {
		goto a
	}
	if uint32(c) < uint32(D) {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, _consts[15]))
	E = int32(uint32(c) >> 5)
	F = am + E&134217472 + E&224
	aH = *(*int64)(unsafe.Add(a, uint32(F)))
	aI = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if aH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aI^-1) == 0 {
		goto a
	}
l:
	an = *(*int32)(unsafe.Add(a, _consts[14]))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(c)>>9)))) = uint8(ao)
a:
	ba = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ba
	W = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(W)
	if uint32(base.I32_wrap_i64(W)) < 3 {
		goto b
	}
	ap = 0
	G = *(*int32)(unsafe.Add(a, _consts[13]))
	if G == ap {
		goto b
	}
	if uint32(c) < uint32(G) {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, _consts[15]))
	H = int32(uint32(c) >> 5)
	I = aq + H&134217472 + H&224
	aJ = *(*int64)(unsafe.Add(a, uint32(I)))
	aK = *(*int64)(unsafe.Add(a, uint32(I)+16))
	if aJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aK^-1) == 0 {
		goto b
	}
m:
	ar = *(*int32)(unsafe.Add(a, _consts[14]))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(c)>>9)))) = uint8(as)
b:
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if X == 0 {
		goto n
	}
	if X != 7 {
		goto f
	}
	bb = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bb) != 0 {
		goto f
	}
n:
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at == 0 {
		goto o
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	o = b + 16
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto g
	}
	if p&2147483519 == 67 {
		goto g
	}
	bc = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bc) != 0) != 0 {
		q = o
		goto p
	}
g:
	q = b
p:
	aP = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
c:
	m.G0 = b + 2368
	return
e:
	return
i:
	ae = Fn1760(m, x, 37)
	a = m.M
	c = ae
	goto j
f:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[3]))))
	r = J * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	au = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	if uint32(au) <= uint32(i) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = i + K
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	aw = 72
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(i)>>4)))) = uint8(aw)
	f = i
r:
	ay = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	j = L + f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	N = f + 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	base.MemoryFill(m, L+N, int32(0), int32(32))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(v+f))) = O
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(f)
	P = *(*int32)(unsafe.Add(a, _consts[23]))
	Q = Fn1738(m, O, 6)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	R = Q + aA
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(R))) = P + 31
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(Q)
	aB = 0
	aC = Fn1738(m, aB, 6)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	S = aC + aD
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(S))) = P + 28
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	aT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	Fn295(m, b+192, b+176, aE, b+160, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aG == 0 {
		goto s
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	s = b + 48
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t < 6 {
		goto h
	}
	if t&2147483519 == 67 {
		goto h
	}
	bd = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bd) != 0) != 0 {
		u = s
		goto t
	}
h:
	u = b + 32
t:
	a5 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	goto c
o:
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	goto c
q:
	ax = Fn1760(m, K, 72)
	a = m.M
	f = ax
	goto r
s:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	goto c
}
func Fn299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, B, k, e, C, D, E, d, F, G, H, I, J int32
	var K, f, g, h int32
	var c, l, L, N, n, O, P, i, Q, R, o, p, S, T, U, V int64
	var W, X, Y, Z, q, r, aa, ab, ac, ad, ae, af, s, t, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, u, v, w, x, j, av float64
	y = m.G0
	b = y - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+416)) < 131073 {
		goto c
	}
	Fn390(m, b+416)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	k = B + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	au = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = au
	if l != 6 {
		goto g
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	Fn993(m, b+320, b+176)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(n+-1) {
		goto h
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+320))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto d
	}
e:
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	ag = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	Fn1005(m, b+368, b+64, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
j:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto k
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto f
	}
	if g&2147483519 == 67 {
		goto f
	}
	av = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(av) != 0) != 0 {
		h = f
		goto l
	}
f:
	h = b
l:
	aq = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
m:
	m.G0 = b + 2464
	return
a:
	return
g:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	Fn1867(m, b+336, b+256, 7544, 1255224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	Fn1166(m, b+384, b+240, b+224, b+208, b+192)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto j
d:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn1867(m, b+352, b+144, 7544, 1069896)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	S = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Fn1166(m, b+368, b+128, b+112, b+96, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
h:
	if n == 0 {
		goto e
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	e = b + 160
	i = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if i != 1 {
		goto n
	}
	w = *(*float64)(unsafe.Add(a, uint32(e)))
	x = float64(0)
	d = base.F64_gt(w, x) | base.F64_lt(w, x)
b:
	if d == 0 {
		goto e
	}
	goto d
n:
	j = *(*float64)(unsafe.Add(a, uint32(e)))
	if i&-129 == 67 {
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[1]))
		E = *(*int32)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(j))))
		d = base.B2i32(E != C)
		goto b
	}
	if i == 4 {
		d = base.F64_ne(j, float64(0))
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(j) != 0)
	goto b
k:
	as = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto m
}
func Fn319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ah, b, ai, aj, f, z, A, o, g, ak, al, am, an, c, ao, B int32
	var ap, C, aq, p, ar, D, as, E, F, at, au, av, aw, G, ax, H int32
	var I, ay, J, K, q, h, az, aA, aB, aC, i, aD, aE, j, L, N int32
	var O, k, aF, P, aG, aH, d, aI, e, r, Q, s, aJ, aK, aL, t int32
	var u, v, aM, aN, R, S, aO, aP, w, aQ, aR, aS, l, aT, T, aU int32
	var aV int32
	var n, U, aW, aX, V, aY, aZ, W, X, a0, Y, a1, a2, a3, Z, aa int64
	var a4, a5, a6, a7, ab, a8, a9, x, ac, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi int64
	var bj, bk, bl, ad, ae, af, ag, y, bm float64
	ah = m.G0
	b = ah - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ai-(b+256)) < 131073 {
		goto d
	}
	Fn390(m, b+256)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[3]))))
	o = z * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if uint32(ak) <= uint32(g) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4]))) = g + A
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	am = 37
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(g)>>4)))) = uint8(am)
	c = g
h:
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ao+c))) = l1
	B = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	C = ap + c + B
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(B)
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aq+c)+4)) = 1
	p = f + c
	bj = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(p)+8)) = bj
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(U)
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto b
	}
	ar = 0
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	if D == ar {
		goto b
	}
	if uint32(c) < uint32(D) {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, _consts[15]))
	E = int32(uint32(c) >> 5)
	F = as + E&134217472 + E&224
	aW = *(*int64)(unsafe.Add(a, uint32(F)))
	aX = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if aW&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aX^-1) == 0 {
		goto b
	}
i:
	at = *(*int32)(unsafe.Add(a, _consts[14]))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(c)>>9)))) = uint8(au)
b:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[23]))
	G = Fn1738(m, av, 6)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	H = G + ax
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(H))) = aw + 324
	V = 6
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(G)
	aY = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	bk = *(*float64)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	I = b + 224
	ay = 2
	J = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[3]))))
	q = J * 12
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
	az = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	if uint32(az) <= uint32(h) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4]))) = h + K
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	aB = 7
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(h)>>4)))) = uint8(aB)
	i = h
k:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_convert_i32_u(i)
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	j = aE + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(ay)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aD)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	L = i + 16
	N = 2147483647
	if uint32(L) < uint32(N) {
		goto l
	}
	O = N
m:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	bl = *(*float64)(unsafe.Add(a, uint32(b)+224))
	k = f + base.I32_trunc_sat_f64_u(bl)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(aZ)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = bk
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aF)
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	if P != 0 {
		goto n
	}
	aG = 0
	aH = m.G0
	d = aH - 32
	m.G0 = d
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[26])))
	r = Fn1828(m, e, e)
	a = m.M
	Q = e << 3
	if Q == aG {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = *(*int32)(unsafe.Add(a, uint32(s+r)+4))
	base.MemoryCopy(m, s+aJ, s+100728, Q)
o:
	if e < 1 {
		goto p
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	t = 100728
	u = aK
	v = aL
q:
	W = *(*int64)(unsafe.Add(a, uint32(v+t)))
	if W&-8796093022208 != -1618481116086272 {
		R = v
		goto r
	}
	aM = Fn1837(m, base.I32_wrap_i64(W))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aM)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = X
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = a0
	Fn1834(m, r, u, d)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	R = aN
r:
	S = u + 1
	if e != S {
		t = t + 8
		u = S
		v = R
		goto q
	}
p:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(r)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	Fn721(m, b+176, b+144, 1062912, b+128)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
s:
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	Fn808(m, b+176, b+112, b+96, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(ab+-1) {
		goto t
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l3)))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto e
	}
f:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
u:
	m.G0 = b + 2304
	return
a:
	return
g:
	an = Fn1760(m, A, 37)
	a = m.M
	c = an
	goto h
j:
	aC = Fn1760(m, K, 7)
	a = m.M
	i = aC
	goto k
l:
	O = L
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(P)
	goto s
e:
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	T = f + aT
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(T)+208)))
	bm = *(*float64)(unsafe.Add(a, uint32(T)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ba = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	Fn1867(m, b+208, b+48, 69688, 1253352)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	Fn1159(m, l0, b+32, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto u
t:
	if ab == 0 {
		goto f
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	w = b + 64
	x = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if x != 1 {
		goto v
	}
	af = *(*float64)(unsafe.Add(a, uint32(w)))
	ag = float64(0)
	l = base.F64_gt(af, ag) | base.F64_lt(af, ag)
c:
	if l == 0 {
		goto f
	}
	goto e
v:
	y = *(*float64)(unsafe.Add(a, uint32(w)))
	if x&-129 == 67 {
		aQ = 0
		aR = *(*int32)(unsafe.Add(a, _consts[1]))
		aS = *(*int32)(unsafe.Add(a, uint32(aR+base.I32_trunc_sat_f64_u(y))))
		l = base.B2i32(aS != aQ)
		goto c
	}
	if x == 4 {
		l = base.F64_ne(y, float64(0))
		goto c
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(y) != 0)
	goto c
}
func Fn340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, r, H, d, I, J, K, s, t, L, e, f, g int32
	var N, h, i, j, O, k, l, n, P, o, p, q, Q, R int32
	var S, T, U, V, W float64
	var u, v, X, Y, Z, aa, w, x, ab, ac, ad, ae, y, z, af, ag int64
	var ah, ai, A, B, aj, ak, al, am, c, C, D, an, ao int64
	E = m.G0
	b = E - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+352)) < 131073 {
		goto d
	}
	Fn390(m, b+352)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r|128 != 195 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*float64)(unsafe.Add(a, uint32(l3)))
	d = H + base.I32_trunc_sat_f64_u(S)
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I != 1 {
		goto c
	}
	if r != 195 {
		goto i
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	s = J
j:
	t = s & 65535
	switch t + -10 {
	case 0:
		goto k
	case 1, 2:
		goto c
	case 3:
		goto l
	default:
	}
	switch t + -60 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	C = 4680251013779685376
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn471(m, b+272, b+64, b+48, b+32, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	Fn1756(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
a:
	m.G0 = b + 2400
	return
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680248814756429824
	goto a
i:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	s = K
	goto j
l:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		goto p
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	B = 4680250464023871488
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	o = b + 192
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto e
	}
	if p&2147483519 == 67 {
		goto e
	}
	W = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(W) != 0) != 0 {
		q = o
		goto q
	}
e:
	q = b + 176
q:
	al = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto a
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		goto r
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	z = 4680249914268057600
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	k = b + 160
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto f
	}
	if l&2147483519 == 67 {
		goto f
	}
	V = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(V) != 0) != 0 {
		n = k
		goto s
	}
f:
	n = b + 144
s:
	ah = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto a
n:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		goto t
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	x = 4680249364512243712
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	h = b + 128
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto g
	}
	if i&2147483519 == 67 {
		goto g
	}
	U = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(U) != 0) != 0 {
		j = h
		goto u
	}
g:
	j = b + 112
u:
	ad = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto a
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto o
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	v = 4680248814756429824
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	e = b + 96
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto h
	}
	if f&2147483519 == 67 {
		goto h
	}
	T = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(T) != 0) != 0 {
		g = e
		goto v
	}
h:
	g = b + 80
v:
	Z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680249364512243712
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680249914268057600
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680250464023871488
	goto a
}
func Fn373(m *base.Module, l0 float64) float64 {
	B := m.M
	var A, i, e, p, j, c int32
	var q, r, g, h, s, a, k, t, d, u, v, w, f, x, l, y float64
	var n, z, b float64
	var o int64
	A = m.G0
	i = A - 16
	m.G0 = i
	if base.F64_eq(l0, l0) != 0 {
		goto d
	}
	b = math.Float64frombits(uint64(0x7ff8000000000000))
a:
	m.G0 = i + 16
	return b
d:
	q = float64(-1)
	if base.F64_eq(l0, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		b = q
		goto a
	}
	o = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(o)>>32)) & 2147483647
	if 1078159481 < uint32(e) {
		goto e
	}
	if uint32(e) <= 1071001154 {
		goto f
	}
	if 1072734898 <= uint32(e) {
		goto b
	}
	if o <= -1 {
		goto g
	}
	g = base.F64_add(l0, float64(-0.6931471803691238))
	j = 1
	h = float64(1.9082149292705877e-10)
c:
	s = base.F64_sub(g, h)
	a = s
	c = j
	k = base.F64_sub(base.F64_sub(g, s), h)
h:
	t = base.F64_mul(a, float64(0.5))
	d = base.F64_mul(a, t)
	u = base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	v = base.F64_sub(float64(3), base.F64_mul(t, u))
	w = base.F64_mul(d, base.F64_div(base.F64_sub(u, v), base.F64_sub(float64(6), base.F64_mul(a, v))))
	if c != 0 {
		goto i
	}
	b = base.F64_sub(a, base.F64_sub(base.F64_mul(a, w), d))
	goto a
j:
	if uint32(e) <= 1048575 {
		goto k
	}
	b = l0
	goto a
g:
	g = base.F64_add(l0, float64(0.6931471803691238))
	j = -1
	h = float64(-1.9082149292705877e-10)
	goto c
b:
	p = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l0, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), l0)))
	r = base.F64_convert_i32_s(p)
	g = base.F64_add(l0, base.F64_mul(r, float64(-0.6931471803691238)))
	j = p
	h = base.F64_mul(r, float64(1.9082149292705877e-10))
	goto c
f:
	if uint32(e) < 1016070144 {
		goto j
	}
	a = l0
	c = 0
	k = float64(0)
	goto h
e:
	if !(uint32(e) <= 2146435072) {
		b = l0
		goto a
	}
	if o < 0 {
		b = q
		goto a
	}
	if base.F64_gt(l0, float64(709.782712893384)) == 0 {
		goto b
	}
	b = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a
k:
	*(*float32)(unsafe.Add(B, uint32(i)+12)) = base.F32_demote_f64(l0)
	b = l0
	goto a
i:
	f = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(w, k)), k), d)
	switch c + 1 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	l = base.F64_reinterpret_i64(base.I64_extend_i32_u(c+1023) << 52)
	if 56 < uint32(c) {
		goto n
	}
	y = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-c) << 52)
	if 19 < uint32(c) {
		goto o
	}
	b = base.F64_mul(base.F64_add(base.F64_sub(float64(1), y), base.F64_sub(a, f)), l)
	goto a
p:
	b = base.F64_mul(base.F64_sub(f, base.F64_add(a, float64(0.5))), float64(-2))
	goto a
m:
	if base.F64_lt(a, float64(-0.25)) != 0 {
		goto p
	}
	x = base.F64_sub(a, f)
	b = base.F64_add(base.F64_add(x, x), float64(1))
	goto a
l:
	b = base.F64_add(base.F64_mul(base.F64_sub(a, f), float64(0.5)), float64(-0.5))
	goto a
n:
	n = base.F64_add(base.F64_sub(a, f), float64(1))
	if c == 1024 {
		goto q
	}
	z = base.F64_mul(n, l)
r:
	b = base.F64_add(z, float64(-1))
	goto a
o:
	b = base.F64_mul(base.F64_add(base.F64_sub(a, base.F64_add(f, y)), float64(1)), l)
	goto a
q:
	z = base.F64_mul(base.F64_add(n, n), float64(8.98846567431158e+307))
	goto r
}
func Fn397(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, Q, R, h, e, S, T, c, q, i, U, V, W, r, s int32
	var t, u, j, X, k, l, Y, Z, aa, ab, ac, ad, f, v, w, ae int32
	var af, n, ag, ah, ai, g, aj, ak, al, x, am int32
	var y, an, ao, z, d, A, B, ap, aq, ar, as, at, C, D, E, au int64
	var av, aw, ax, ay, az, aA, aB, F, aC, aD, o, aE, aF, aG, aH, aI int64
	var aJ, G int64
	var aK, aL, aM, aN, H, I, J, K, L, N, O, p, aO, aP float64
	P = m.G0
	b = P - 4288
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+192)) < 131073 {
		goto g
	}
	Fn390(m, b+192)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
g:
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if y != 7 {
		goto k
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aK) == 0 {
		goto a
	}
k:
	h = base.I32_wrap_i64(y)
	if h != 33 {
		goto l
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	e = b + 176
	S = 0
	T = m.G0
	c = T - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = *(*float64)(unsafe.Add(a, uint32(b+144)))
	i = q + base.I32_trunc_sat_f64_u(aL)
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U == S {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if V != 0 {
		goto n
	}
m:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
c:
	B = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	ap = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	r = base.I32_wrap_i64(B)
	if r == 33 {
		goto o
	}
	if r != 6 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
h:
	m.G0 = c + 48
	as = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	s = b + 128
	t = 7664
	u = 6
	C = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if C&-129 == 67 {
		goto q
	}
	f = 0
d:
	H = base.F64_convert_i32_s(f)
r:
	if base.F64_eq(H, float64(0)) != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = *(*int64)(unsafe.Add(a, _consts[27]))
	J = *(*float64)(unsafe.Add(a, _consts[28]))
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if E != 1 {
		goto s
	}
	if D != 1 {
		goto e
	}
	if base.F64_eq(I, J) != 0 {
		goto a
	}
e:
	ay = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	Fn1163(m, b+160, b+80, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(F+-1) {
		goto t
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+160))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto a
	}
i:
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	Fn1867(m, b+2240, b+32, 63912, 1050664)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if 33030144 <= uint32(b+2240) {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+2240)) < 131073 {
		goto j
	}
	Fn390(m, b+2240)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
j:
	x = base.I32_trunc_sat_f64_u(aO) << 4
	*(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[31]))) = 6
	*(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[32]))) = aP
u:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 4288
	return
b:
	return
a:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn392(m, b+2240, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto u
l:
	H = base.F64_convert_i32_u(base.B2i32(2 < uint32(h&-5)) & base.B2i32(h&-129 != 67))
	goto r
n:
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = *(*int64)(unsafe.Add(a, uint32(q+W)))
	if d == 0 {
		A = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = A
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = A
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		Fn1739(m, c+32, d)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto h
o:
	aq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	aM = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aM))
	goto h
q:
	aN = *(*float64)(unsafe.Add(a, uint32(s)))
	j = base.I32_trunc_sat_f64_u(aN)
	if t == j {
		f = 1
		goto d
	}
	X = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = k + j
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if Y != u {
		goto v
	}
	if C == 195 {
		goto w
	}
	Z = Fn1848(m, t, j, u)
	a = m.M
	f = Z
	goto d
v:
	f = X
	goto d
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	ac = *(*int32)(unsafe.Add(a, uint32(l+6)))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	f = base.B2i32(aa == ab) & base.B2i32(ac == ad)
	goto d
s:
	v = base.I32_wrap_i64(D)
	w = base.I32_wrap_i64(E)
	if w&-129 != 67 {
		goto x
	}
	if v&-129 == 67 {
		goto y
	}
x:
	if w != v {
		goto e
	}
	if base.I32_trunc_sat_f64_u(I) != base.I32_trunc_sat_f64_u(J) {
		goto e
	}
	goto a
y:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ae = Fn1850(m, b+112, b+96)
	a = m.M
	if ae != 0 {
		goto a
	}
	goto e
t:
	if F == 0 {
		goto i
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	n = b + 48
	o = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if o != 1 {
		goto z
	}
	N = *(*float64)(unsafe.Add(a, uint32(n)))
	O = float64(0)
	g = base.F64_gt(N, O) | base.F64_lt(N, O)
f:
	if g != 0 {
		goto a
	}
	goto i
z:
	p = *(*float64)(unsafe.Add(a, uint32(n)))
	if o&-129 == 67 {
		ag = 0
		ah = *(*int32)(unsafe.Add(a, _consts[1]))
		ai = *(*int32)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(p))))
		g = base.B2i32(ai != ag)
		goto f
	}
	if o == 4 {
		g = base.F64_ne(p, float64(0))
		goto f
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(p) != 0)
	goto f
}
func Fn405(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, e, v, w, x, d, y, z, A int32
	var B, C int32
	var c, h, D, E, F, i, G, H, f, I, J, K, L, N, O, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak int64
	var j, k, l, n, g float64
	o = m.G0
	b = o - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+352)) < 131073 {
		goto c
	}
	Fn390(m, b+352)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	r = Fn663(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(r)
	h = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	D = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	Fn1867(m, b+320, b+240, 63984, 1049656)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if u != 6 {
		goto f
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	Fn993(m, b+256, b+144)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(i+-1) {
		goto g
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+256))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto d
	}
e:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1159(m, b+304, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
i:
	m.G0 = b + 2400
	return
a:
	return
f:
	T = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	Fn1867(m, b+272, b+224, 63816, 1051888)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	Fn1166(m, l0, b+208, b+192, b+176, b+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
d:
	I = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	Fn1867(m, b+288, b+112, 63816, 1050736)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn1166(m, b+304, b+96, b+80, b+64, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
g:
	if i == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	e = b + 128
	f = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if f != 1 {
		goto j
	}
	l = *(*float64)(unsafe.Add(a, uint32(e)))
	n = float64(0)
	d = base.F64_gt(l, n) | base.F64_lt(l, n)
b:
	if d == 0 {
		goto e
	}
	goto d
j:
	g = *(*float64)(unsafe.Add(a, uint32(e)))
	if f&-129 == 67 {
		v = 0
		w = *(*int32)(unsafe.Add(a, _consts[1]))
		x = *(*int32)(unsafe.Add(a, uint32(w+base.I32_trunc_sat_f64_u(g))))
		d = base.B2i32(x != v)
		goto b
	}
	if f == 4 {
		d = base.F64_ne(g, float64(0))
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(g) != 0)
	goto b
}
func Fn413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, v, w, d, x, y, z, c, A, B, C, D int32
	var E, F, G, H, I, J, g, K, h, L, N, O int32
	var i, P, Q, R, S, T, U, V, W, X, Y, j, Z, aa, e, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, k, l int64
	var n, o, p, q, f, an, ao, ap float64
	_ = E
	r = m.G0
	b = r - 4352
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+256)) < 131073 {
		goto c
	}
	Fn390(m, b+256)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	i = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if i != 5 {
		goto j
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn711(m, b+240, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn511(m, b+2304, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	m.G0 = b + 4352
	return
a:
	return
j:
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Fn404(m, b+2304, b+192, b+176)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 1 < uint64(j+-1) {
		goto k
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto e
	}
f:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	Fn789(m, b+2304, b+80, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	E = base.B2i32(33030144 <= uint32(b+2304))
	if 33030144 <= uint32(b+2304) {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+2304)) < 131073 {
		goto g
	}
	Fn390(m, b+2304)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
g:
	*(*float64)(unsafe.Add(a, _consts[32])) = an
	*(*int64)(unsafe.Add(a, _consts[31])) = 6
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	if 33030144 <= uint32(b+2304) {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+2304)) < 131073 {
		goto h
	}
	Fn390(m, b+2304)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
h:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	g = J + base.I32_trunc_sat_f64_u(ao)
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[35])) = K
	if i == 195 {
		goto l
	}
	h = 5
m:
	*(*int32)(unsafe.Add(a, _consts[36])) = h
	*(*float64)(unsafe.Add(a, _consts[37])) = base.F64_convert_i32_u(g + 4)
	ap = *(*float64)(unsafe.Add(a, _consts[38]))
	if 33030144 <= uint32(b+2304) {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+2304)) < 131073 {
		goto i
	}
	Fn390(m, b+2304)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(ap), int32(2))
	a = m.M
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	Fn398(m, b+2304, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
e:
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	Fn711(m, b+224, b+144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	Fn511(m, b+2304, b+128, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	Fn402(m, b+2304, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
k:
	if j == 0 {
		goto f
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	d = b + 160
	e = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if e != 1 {
		goto n
	}
	p = *(*float64)(unsafe.Add(a, uint32(d)))
	q = float64(0)
	c = base.F64_gt(p, q) | base.F64_lt(p, q)
b:
	if c == 0 {
		goto f
	}
	goto e
n:
	f = *(*float64)(unsafe.Add(a, uint32(d)))
	if e&-129 == 67 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		z = *(*int32)(unsafe.Add(a, uint32(y+base.I32_trunc_sat_f64_u(f))))
		c = base.B2i32(z != x)
		goto b
	}
	if e == 4 {
		c = base.F64_ne(f, float64(0))
		goto b
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(f) != 0)
	goto b
l:
	h = 4
	goto m
}
func Fn427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, S, T, U, k, V, W, X, f, Y, Z, w, aa, x, y int32
	var l, g, ab, ac, ad, ae, h, af, ag, i, z, A, B, C, c, ah int32
	var ai, aj, D, ak, al, d, am, e, n, E, o, an, ao, ap, p, q int32
	var r, aq, ar, F, G, as, at, au int32
	var j, av, aw, ax, ay, H, az, aA, s, aB, aC, aD, aE, aF, t, aG int64
	var aH, aI, u, I, J, aJ, K, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, L int64
	var N, O, P, Q, v, aV, aW, aX float64
	R = m.G0
	b = R - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(S-(b+256)) < 131073 {
		goto d
	}
	Fn390(m, b+256)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	Fn809(m, b+240, b+144, b+128)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(H+-1) {
		goto g
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+240))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto e
	}
b:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	t = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	if t == 0 {
		goto h
	}
	if t != 7 {
		goto f
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(aV) != 0 {
		goto f
	}
h:
	aW = *(*float64)(unsafe.Add(a, uint32(l3)))
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	w = b + 192
	aa = 4
	x = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[3]))))
	l = x * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	if uint32(ab) <= uint32(g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4]))) = g + y
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = 7
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(g)>>4)))) = uint8(ad)
	h = g
j:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(h)
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	i = ag + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(aa)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(af)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	z = h + 16
	A = 2147483647
	if uint32(z) < uint32(A) {
		goto k
	}
	B = A
l:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+192))
	c = C + base.I32_trunc_sat_f64_u(aX)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aI)
	ah = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ah)
	ai = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(ai)
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = u
	aj = 4
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aj)
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[39])))
	if D != 0 {
		goto m
	}
	ak = 0
	al = m.G0
	d = al - 32
	m.G0 = d
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[40])))
	n = Fn1828(m, e, e)
	a = m.M
	E = e << 3
	if E == ak {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*int32)(unsafe.Add(a, uint32(o+n)+4))
	base.MemoryCopy(m, o+an, o+64584, E)
n:
	if e < 1 {
		goto o
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	p = 64584
	q = ao
	r = ap
p:
	I = *(*int64)(unsafe.Add(a, uint32(r+p)))
	if I&-8796093022208 != -1618481116086272 {
		F = r
		goto q
	}
	aq = Fn1837(m, base.I32_wrap_i64(I))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aq)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aJ
	Fn1834(m, n, q, d)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	F = ar
q:
	G = q + 1
	if e != G {
		p = p + 8
		q = G
		r = F
		goto p
	}
o:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(n)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	aK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	Fn721(m, b+160, b+64, 1050304, b+48)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
r:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
f:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn808(m, b+160, b+32, b+16, b)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		L = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
		*(*int64)(unsafe.Add(a, uint32(l0))) = L
		m.G0 = b + 2304
		return
	}
a:
	return
s:
	Fn1758(m, 42, 63776)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Y == 0 {
		goto s
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	Fn529(m, b+224, b+96, 4392, b+80, 1050952, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
g:
	if H == 0 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	k = b + 112
	s = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if s != 1 {
		goto t
	}
	P = *(*float64)(unsafe.Add(a, uint32(k)))
	Q = float64(0)
	f = base.F64_gt(P, Q) | base.F64_lt(P, Q)
c:
	if f == 0 {
		goto b
	}
	goto e
t:
	v = *(*float64)(unsafe.Add(a, uint32(k)))
	if s&-129 == 67 {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[1]))
		X = *(*int32)(unsafe.Add(a, uint32(W+base.I32_trunc_sat_f64_u(v))))
		f = base.B2i32(X != V)
		goto c
	}
	if s == 4 {
		f = base.F64_ne(v, float64(0))
		goto c
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(v) != 0)
	goto c
i:
	ae = Fn1760(m, y, 7)
	a = m.M
	h = ae
	goto j
k:
	B = z
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(D)
	goto r
}
func Fn469(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, ad, w, ae, af, ag, ah, ai, aj, ak, al, x, n, y, z, am int64
	var an, A, ao, ap, aq, ar, as, B, at, au, av, aw, C, o, D, ax int64
	var ay, az, j, E, aA, aB, aC, aD, aE, aF, F, p, G, aG int64
	var aH, b, k, H, aI, aJ, aK, e, aL, I, J, q, K, L, aM, c int32
	var h, aN, aO, N, aP, O, r, P, l, s, aQ, d, i, aR, aS, aT int32
	var aU int32
	var aV, t, Q, R, S, T, U, V, f, W, aW, aX, u, X, Y, Z float64
	var aa, ab, ac, g, aY float64
	_ = aS
	v = 0
	aH = m.G0
	b = aH - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	k = base.I32_wrap_i64(w)
	if 4294967283 < uint32(k+-92) {
		goto a
	}
	H = k + -11
	if 27 < uint32(H) {
		goto i
	}
	if int32(1)<<(uint(H)%32)&134217731 != 0 {
		goto a
	}
i:
	switch k + -67 {
	case 0, 5:
		goto a
	case 1, 2, 3, 4:
		goto j
	default:
	}
	if k == 195 {
		goto a
	}
j:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	Fn789(m, b+224, b+160, b+144)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aJ != 6 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	Fn1170(m, b+208, b+128, b+112)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	n = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	e = base.I32_wrap_i64(n)
	if e&-129 == 67 {
		goto c
	}
	if e < 6 {
		goto c
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aV) == 0) != 0 {
		goto c
	}
	y = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	am = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn807(m, b+208, b+96, b+80, 1083501751)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	if base.B2i32(uint32(e+-92) < 4294967284)&(base.B2i32(e != 72)&base.B2i32(e != 38)&base.B2i32(uint32(e+-13) < 4294967294)) != 0 {
		goto l
	}
	if A&4294967295 != 6 {
		goto a
	}
l:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	I = b + 208
	J = 16
	q = b + J
	K = 1
	L = 0
	B = 0
	aM = m.G0
	c = aM - 96
	m.G0 = c
	h = Fn1828(m, L, 6)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = au
	Fn1834(m, h, L, c+48)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aw
	Fn1834(m, h, K, c+32)
	a = m.M
	C = 2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	Fn1834(m, h, 2, c+J)
	a = m.M
	o = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	t = *(*float64)(unsafe.Add(a, uint32(b)))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	switch aN + -53 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
		f = float64(0)
	}
d:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto f
	}
	N = base.I32_trunc_sat_f64_s(f)
p:
	if N&1 != 0 {
		goto q
	}
	W = base.F64_convert_i32_s(K)
r:
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = W
	D = 1
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	ax = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = ax
	Fn1834(m, h, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_convert_i32_u(h)
	m.G0 = c + 96
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	aW = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aW))
g:
	m.G0 = b + 256
	return
c:
	Fn1758(m, 42, 4176)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1758(m, 42, 4072)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint32(aP+-11) {
		goto s
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	Fn899(m, b+208, b+32, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	aX = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aX))
	goto g
b:
	return
m:
	if base.I32_trunc_sat_f64_u(t) == 58568 {
		goto t
	}
	U = float64(0)
u:
	if o == 6 {
		goto v
	}
	V = float64(0)
w:
	f = V
	goto d
o:
	if base.I32_trunc_sat_f64_u(t) == 58616 {
		goto x
	}
	S = float64(0)
y:
	if o == 6 {
		goto z
	}
	T = float64(0)
A:
	f = T
	goto d
n:
	if base.I32_trunc_sat_f64_u(t) == 58600 {
		goto B
	}
	Q = float64(0)
C:
	if o == 6 {
		goto D
	}
	R = float64(0)
E:
	f = R
	goto d
B:
	Q = float64(1)
	goto C
D:
	R = Q
	goto E
x:
	S = float64(1)
	goto y
z:
	T = S
	goto A
t:
	U = float64(1)
	goto u
v:
	V = U
	goto w
f:
	aO = Fn1747(m, f)
	a = m.M
	N = aO
	goto p
q:
	W = float64(4)
	goto r
s:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	O = b + 208
	r = b + 64
	P = 48
	l = b + P
	s = 0
	aQ = m.G0
	d = aQ - 96
	m.G0 = d
	i = Fn1828(m, s, 6)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aD
	Fn1834(m, i, s, d+P)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aF
	Fn1834(m, i, 1, d+32)
	a = m.M
	F = 2
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = F
	Fn1834(m, i, 2, d+16)
	a = m.M
	p = int64(*(*uint32)(unsafe.Add(a, uint32(l)+8)))
	u = *(*float64)(unsafe.Add(a, uint32(l)))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	switch aR + -53 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
		g = float64(0)
	}
e:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto h
	}
I:
	*(*float64)(unsafe.Add(a, uint32(d)+80)) = base.F64_convert_i32_s(s)
	G = 1
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	aG = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d))) = aG
	Fn1834(m, i, 3, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_convert_i32_u(i)
	m.G0 = d + 96
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	aY = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aY))
	goto g
F:
	if base.I32_trunc_sat_f64_u(u) == 58568 {
		goto J
	}
	ab = float64(0)
K:
	if p == 6 {
		goto L
	}
	ac = float64(0)
M:
	g = ac
	goto e
H:
	if base.I32_trunc_sat_f64_u(u) == 58616 {
		goto N
	}
	Z = float64(0)
O:
	if p == 6 {
		goto P
	}
	aa = float64(0)
Q:
	g = aa
	goto e
G:
	if base.I32_trunc_sat_f64_u(u) == 58600 {
		goto R
	}
	X = float64(0)
S:
	if p == 6 {
		goto T
	}
	Y = float64(0)
U:
	g = Y
	goto e
R:
	X = float64(1)
	goto S
T:
	Y = X
	goto U
N:
	Z = float64(1)
	goto O
P:
	aa = Z
	goto Q
J:
	ab = float64(1)
	goto K
L:
	ac = ab
	goto M
h:
	aS = Fn1747(m, g)
	a = m.M
	goto I
}
func Fn494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, o, p, e, q, L, g, r, N, O, s, P, Q, R, t int32
	var u, S, T, v, h, i, c, w, U, V, x, W, y, X, z, A int32
	var B, Y, Z, C, D, j, E, F, aa, k, ab, ac, ad, ae, af int32
	var ag, ah, l, ai, f float64
	var n, G, H, aj, ak, al, d, am, an, ao, ap, I, J, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA int64
	_, _, _, _, _ = R, T, U, ac, ae
	K = m.G0
	b = K - 256
	m.G0 = b
	o = -1
	p = 0
j:
	if o == 1 {
		B = p
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e&-129 == 67 {
		goto d
	}
	if e < 6 {
		goto d
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = 0
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ag) == q) == q {
		goto k
	}
d:
	Fn1758(m, 42, 38296)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 256
	return
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = af + -1
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = ad + -1
	goto b
a:
	Z = int32(m.ExcTag)
	aA = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Z == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if B != 0 {
		goto n
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	Fn808(m, b+160, b+40, b+24, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto m
k:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g&-129 == 67 {
		goto e
	}
	if g < 6 {
		goto e
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l3)))
	r = 0
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ah) == r) == r {
		goto q
	}
e:
	Fn1758(m, 42, 38328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto l
q:
	if e != 33 {
		goto r
	}
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(n) != 7 {
		f = l
		d = n
		goto f
	}
	if base.I32_trunc_sat_f64_u(l) == 0 {
		f = l
		d = n
		goto f
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn795(m, b+208, b+136, b+120)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+208))
	al = *(*int64)(unsafe.Add(a, uint32(b)+216))
	f = ai
	d = al
f:
	s = base.I32_wrap_i64(d)
	if s != 5 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f
g:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	Fn729(m, l0, b+88, b+72, b+56)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
r:
	R = 0
	t = *(*int32)(unsafe.Add(a, _consts[43]))
	u = t + 1
	*(*int32)(unsafe.Add(a, _consts[43])) = u
	S = *(*int32)(unsafe.Add(a, _consts[44]))
	if t < S {
		y = u
		goto h
	}
	T = 0
	v = *(*int32)(unsafe.Add(a, _consts[43]))
	h = *(*int32)(unsafe.Add(a, _consts[44]))
	if v <= h {
		w = h
		goto t
	}
	i = h
u:
	if i != 0 {
		goto v
	}
	c = 8
w:
	if c < v {
		i = c
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = c
	w = c
t:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[45]))
	x = Fn386(m, V, w*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[45])) = x
	if x != 0 {
		goto x
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = f
	if s&-129 == 67 {
		am = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
		an = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
		goto g
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	Fn694(m, b+176, b+104)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
h:
	X = *(*int32)(unsafe.Add(a, _consts[45]))
	z = X + y*164 + -164
	A = b + 156
	if A == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	B = 0
	goto c
x:
	W = *(*int32)(unsafe.Add(a, _consts[43]))
	y = W
	goto h
v:
	c = i << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	C = int32(aA)
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(C+4)))
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	E = b + 156
	F = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if F == 0 {
		goto i
	}
	if E == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa == E {
		goto z
	}
	k = 0
A:
	if k != 0 {
		goto B
	}
	Fn22(m, j, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	o = k
	p = D
	goto j
i:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	k = F
	goto A
}
func Fn502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, V, W, b, i, d, c, r, X, Y, Z, s, t, u, v, w int32
	var l, aa, ab, ac, x, y, ad, g, z, ae, A, af, ag, B, C, ah int32
	var e, D, j, E, F, G, ai, aj, ak, H, n, I, J, k, K, L int32
	var al, N, am, an, ao, O, P, ap, Q, R, aq, ar, as, S, at, au int32
	var o, av, aw, ax, p, ay, az, T, aA, aB, aC, f int32
	var aD, aE, h float64
	var aF, aG, aH, aI, aJ, aK, aL, aM, U, aN, aO int64
	_ = X
	q = l3
	V = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = base.I32_trunc_sat_f64_u(aD)
	c = i + d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&16 == V {
		s = r
		goto h
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = Y + 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = Z
h:
	if s&2 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t|128 != 195 {
		goto b
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = base.I32_trunc_sat_f64_u(aE)
	v = 2147483647
	if uint32(u) < uint32(v) {
		goto i
	}
	w = v
j:
	l = i + w
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if aa < 1 {
		goto b
	}
	if t == 67 {
		goto k
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	x = ab
l:
	if 9 < uint32(x+-48) {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 1
b:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if y != 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ad
n:
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	C = 1
	ah = Fn523(m, b, B+C)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	D = e + C
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	j = i + ah + e*20
	*(*int32)(unsafe.Add(a, uint32(j))) = l2
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto d
	}
	G = base.I32_trunc_sat_f64_s(h)
o:
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(q)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aj&40 != 8 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = i + ak
	n = int32(*(*uint8)(unsafe.Add(a, uint32(H)+19)))
	I = int32(int64(H) + int64(int32(20)<<(uint(n)%32)))
	J = l2
p:
	k = J & int32(int64(int32(2)<<(uint(n)%32))+int64(int32(-1)))
	if int32(1)<<(uint(n)%32) < 32769 {
		goto q
	}
	K = 2
	L = I + int32(uint32(k)>>(uint(K)%32))*20 + k<<(uint(K)%32)&12
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if al != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = D
e:
	if uint32(base.I32_wrap_i64(U)) < 3 {
		f = e
		goto a
	}
	if d == 0 {
		f = e
		goto a
	}
	ao = 0
	O = *(*int32)(unsafe.Add(a, _consts[13]))
	if O == ao {
		f = e
		goto a
	}
	P = int32(uint32(d) >> 4)
	if uint32(d) < uint32(O) {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, _consts[15]))
	Q = int32(uint32(d) >> 5)
	R = ap + Q&134217472 + Q&224
	aN = *(*int64)(unsafe.Add(a, uint32(R)))
	aO = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if aN&(int64(1)<<(uint(base.I64_extend_i32_u(P))%64))&(aO^-1) == 0 {
		goto s
	}
r:
	aq = *(*int32)(unsafe.Add(a, _consts[14]))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(d)>>9)))) = uint8(ar)
s:
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(as+P))))
	if S == 7 {
		f = e
		goto a
	}
	if S == 246 {
		f = e
		goto a
	}
	at = 7
	au = *(*int32)(unsafe.Add(a, _consts[48]))
	o = int32(uint32(d) >> 13)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+o))))
	switch av + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
c:
	f = e
a:
	m.G0 = b + 80
	return f
i:
	w = u
	goto j
k:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	x = ac
	goto l
m:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 63 < uint32(g) {
		goto v
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	z = Fn819(m, y, b+48, l2, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto w
	}
	if z != 0 {
		aH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
		aI = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
		A = g + 1
		af = Fn523(m, b+32, A)
		a = m.M
		ag = 0
		*(*uint8)(unsafe.Add(a, uint32(i+af+g+g<<3&448))) = uint8(ag)
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(A)
		f = g
		goto a
	}
v:
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	Fn503(m, b+64, b+16)
	a = m.M
	B = g
	goto n
w:
	return 0
d:
	if base.F64_lt(h, float64(0)) != 0 {
		goto x
	}
	E = 2147483647
y:
	if base.F64_ne(h, h) != 0 {
		goto z
	}
	F = E
A:
	G = F
	goto o
x:
	E = -2147483648
	goto y
z:
	F = 0
	goto A
B:
	an = e + 1
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(an)
	goto e
f:
	J = k + 1
	goto p
q:
	N = I + k>>3*20 + k<<1&14
	am = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if am == 0 {
		goto B
	}
	goto f
g:
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(d)>>4)))) = uint8(at)
	goto c
u:
	if d&8191 != 0 {
		goto c
	}
	goto g
t:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[49]))
	p = ax + o*12
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if ay&8 == aw {
		T = o
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)+8))
	T = az
C:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	aB = base.I32_rem_u_s(d-T<<13, aA)
	if aB == 0 {
		goto g
	}
	goto c
	goto c
}
func Fn516(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, q, r, f, K, h, s, c, t, u, v, L, N, w, x, y int64
	var O, P, z, Q, R, i, A, S int64
	var T, b, j, B, k, e, U, V, W, C, X, Y, Z, D, aa, l int32
	var ab, n, ac, ad, ae, g, o, af, ag int32
	var ah, ai, E, F, G, H, I, J, p float64
	d = 0
	T = m.G0
	b = T - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	j = base.I32_trunc_sat_f64_u(ah)
	B = 2
	Fn1834(m, j, B, b+96)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	e = k + j
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(U) < uint32(B) {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(V) < 2 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int64)(unsafe.Add(a, uint32(k+W)+8))
	if uint64(f) < 18444492273895866368 {
		goto a
	}
	if f&4398046511104 == 0 {
		goto g
	}
	C = b + 128
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	K = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+128))
	E = ai
	h = K
h:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	if base.I32_wrap_i64(h) != 6 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Y != 0 {
		goto j
	}
i:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
b:
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn1170(m, b+128, b+80, b+64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+128))
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(l0))) = F
	l = base.I32_wrap_i64(w)
	if l&-129 == 67 {
		goto d
	}
	if l < 6 {
		goto d
	}
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(F) == 0) != 0 {
		goto d
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = 4661542273677262848
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn807(m, b+176, b+48, b+32, 931225541)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(z+-1) {
		goto k
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+176))
	H = float64(0)
	o = base.F64_gt(G, H) | base.F64_lt(G, H)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(o)
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	Fn1834(m, j, 2, b)
	a = m.M
	m.G0 = b + 208
	return
d:
	Fn1758(m, 42, 4344)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn1758(m, 42, 4272)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	E = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	h = int64(uint64(f)>>43) & 255
	goto h
j:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(k+Z)))
	if c == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		D = b + 128
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	return
k:
	if base.B2i32(z == 0) != 0 {
		o = 0
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	n = b + 16
	i = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if i != 1 {
		goto l
	}
	I = *(*float64)(unsafe.Add(a, uint32(n)))
	J = float64(0)
	g = base.F64_gt(I, J) | base.F64_lt(I, J)
e:
	o = g
	goto f
l:
	p = *(*float64)(unsafe.Add(a, uint32(n)))
	if i&-129 == 67 {
		ac = 0
		ad = *(*int32)(unsafe.Add(a, _consts[1]))
		ae = *(*int32)(unsafe.Add(a, uint32(ad+base.I32_trunc_sat_f64_u(p))))
		g = base.B2i32(ae != ac)
		goto e
	}
	if i == 4 {
		g = base.F64_ne(p, float64(0))
		goto e
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(p) != 0)
	goto e
}
func Fn537(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, p, q, r, s, c, t, u, v, w, x, y, z, A, B, C int64
	var D, E, F, G, H, I, h, J, K, L, N, O, e, i, j, P int64
	var Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, b, f, k, ab, l, ac, n, ad, ae, af, ag, ah, ai int32
	var aj, g, ak, al, o float64
	d = 0
	aa = m.G0
	b = aa - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f&-129 == 67 {
		goto b
	}
	if f < 6 {
		goto b
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = 0
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aj) != k) == k {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	r = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	s = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	Fn832(m, b+320, b+240, b+224)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+320))
	c = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if c == 1 {
		goto c
	}
	if base.I32_wrap_i64(c) != 6 {
		goto h
	}
	l = base.I32_trunc_sat_f64_u(g)
	if l != 62512 {
		n = l
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	Fn875(m, l0, b+64, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	m.G0 = b + 336
	return
b:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if C&4294967167 != 67 {
		goto i
	}
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = E
j:
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if h != 0 {
		goto f
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ak) != 0 {
		goto f
	}
	o = float64(0)
	e = 195
k:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	P = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Fn831(m, b+256, b+176, b+160)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	Fn832(m, b+288, b+144, b+128)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	Fn1159(m, l0, b+112, b+96, b+80)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		goto e
	}
a:
	return
c:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn1159(m, l0, b+32, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
d:
	if c != 7 {
		goto c
	}
	if n == 0 {
		goto b
	}
	goto c
h:
	if c == 0 {
		goto b
	}
	n = base.I32_trunc_sat_f64_u(g)
	goto d
i:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	Fn694(m, b+320, b+208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto j
f:
	if h&4294967167 != 67 {
		goto l
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
g:
	O = *(*int64)(unsafe.Add(a, uint32(b)+328))
	al = *(*float64)(unsafe.Add(a, uint32(b)+320))
	o = al
	e = O
	goto k
l:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn694(m, b+320, b+192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn572(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, b, aP, O, P, f, Q, R, aQ, g, k, aR, aS, aT, w, aU int32
	var S, x, p, aV, aW, T, aX, aY, aZ, a0, U, V, y, q, a1, a2 int32
	var a3, W, a4, h, l, a5, a6, a7, z, a8, X, A, r, a9, ba, Y int32
	var bb, bc, bd, be, s, Z, aa, ab, B, ac, bf, ad, ae, C, af, ag int32
	var ah, ai, bg, t, i, bh, c, aj, bi, D, ak, al, E, am, an, bj int32
	var bk, bl, d, bm int32
	var bn, bo, bp, bq, br, ao, bs, bt, bu, ap, F, bv, bw, aq, ar, G int64
	var as, H, at, au, u, av, aw, ax, bx, by, bz, ay, I, bA, bB, az int64
	var aA, J, aB, K, aC, aD, v, aE, aF, aG, bC, aH, bD, bE, bF, bG int64
	var bH, L, bI, aI, n, bJ, bK, bL, aJ, bM, bN int64
	var bO, N, j, e, aK, aL, aM, o, aN, bP float64
	_, _, _, _, _, _, _ = aS, aX, a0, a6, bb, be, bi
	aO = m.G0
	b = aO - 176
	m.G0 = b
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bn&4294967167 != 67 {
		goto n
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
o:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	bs = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	if base.I32_wrap_i64(ao) != 67 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 67
	bO = *(*float64)(unsafe.Add(a, uint32(b)+160))
	O = base.I32_trunc_sat_f64_u(bO)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(O)
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(P+O)))
	Q = f + 4
	if uint32(Q) < 8193 {
		goto p
	}
	R = 195
	aQ = m.G0
	g = aQ - 32
	m.G0 = g
	k = Q
e:
	aR = *(*int32)(unsafe.Add(a, _consts[13]))
	if aR != 0 {
		goto q
	}
	Fn1762(m)
	a = m.M
	goto e
n:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	Fn694(m, b+144, b+80)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		goto o
	}
b:
	return
d:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	Fn578(m, b+96, b+32)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = aK
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	bI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	t = b + 96
	i = b + 16
	bh = m.G0
	c = bh - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(i)+8)))
	if aI == L {
		goto r
	}
	aL = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(t))) = aL
	if aI != 1 {
		goto t
	}
	aM = *(*float64)(unsafe.Add(a, uint32(i)))
	n = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	bJ = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bL
	aj = Fn1863(m, c+16, c)
	a = m.M
	if aj != 2 {
		d = aj
		goto a
	}
	bi = base.B2i32(base.I32_wrap_i64(n) == 2)
	if base.I32_wrap_i64(n) == 2 {
		goto u
	}
	o = aM
v:
	if base.I32_wrap_i64(n) == 2 {
		goto w
	}
	aJ = n
x:
	D = base.I32_wrap_i64(aJ)
	ak = D & -129
	if ak != 67 {
		goto f
	}
	if D != 1 {
		goto f
	}
	if base.F64_eq(o, float64(0)) != 0 {
		goto y
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	if d != 0 {
		goto z
	}
	aN = float64(1)
A:
	*(*float64)(unsafe.Add(a, uint32(t))) = aN
t:
	m.G0 = c + 32
	bP = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_ne(bP, float64(0)) != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = aK
g:
	m.G0 = b + 176
	return
c:
	Z = P + s
	aa = 0
	if aa < f {
		goto C
	}
	ab = aa
D:
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab
	if f < 1 {
		goto E
	}
	B = Z + 4
	ac = f
	N = float64(0)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = N
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	bD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	bF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	Fn577(m, b+128, b+64, b+48)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto h
	}
	C = base.I32_trunc_sat_f64_s(j)
G:
	if 255 < C {
		goto H
	}
	e = base.F64_convert_i32_s(C)
I:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto i
	}
	ah = base.I32_trunc_sat_f64_s(e)
J:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ah)
	ai = ac + -1
	if ai != 0 {
		B = B + 1
		ac = ai
		N = base.F64_add(N, float64(1))
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
E:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(s)
	goto d
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+11)>>3))+uint32(_consts[52]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[3]))))
	y = U * 12
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	if uint32(a1) <= uint32(q) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4]))) = q + V
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
	a3 = 195
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(q)>>4)))) = uint8(a3)
	s = q
	goto c
L:
	s = T
	goto c
M:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aY
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	bx = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bx) >> 20)
	aZ = *(*int32)(unsafe.Add(a, _consts[55]))
	a0 = Fn1732(m, aZ, 33561946, g)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = g + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4]))) = p + S
	aW = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(p)>>4)))) = uint8(R)
	T = p
	goto j
q:
	aS = 0
	bt = *(*int64)(unsafe.Add(a, _consts[56]))
	bu = *(*int64)(unsafe.Add(a, _consts[57]))
	ap = bt + bu
	F = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	bv = *(*int64)(unsafe.Add(a, _consts[59]))
	if bv < 51 {
		H = F
		goto O
	}
	bw = *(*int64)(unsafe.Add(a, _consts[60]))
	aq = bw << 1
	ar = 134217728
	if aq < ar {
		goto P
	}
	G = ar
Q:
	if F < G {
		goto R
	}
	as = F
S:
	H = as
O:
	at = 134217728
	au = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if uint64(au) < uint64(at) {
		goto T
	}
	u = 0
U:
	av = 1048576
	if uint64(av) < uint64(u) {
		goto V
	}
	aw = av
W:
	if uint64(u) < uint64(H) {
		goto X
	}
	ax = H
Y:
	if ap < ax {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[56])) = 0
	Fn1781(m, ap)
	a = m.M
Z:
	if uint32(k) < 8193 {
		goto aa
	}
	aT = Fn1782(m, k, R)
	a = m.M
	T = aT
	goto j
P:
	G = aq
	goto Q
R:
	as = G
	goto S
T:
	u = int64(uint64(at-au) >> 2)
	goto U
V:
	aw = u
	goto W
X:
	ax = aw
	goto Y
aa:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[52]))))
	aU = Fn1780(m, w)
	a = m.M
	if aU == 0 {
		goto M
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[3]))))
	x = w * 12
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	if uint32(aV) <= uint32(p) {
		k = S
		goto e
	}
	goto N
K:
	W = 195
	a4 = m.G0
	h = a4 - 32
	m.G0 = h
	l = V
k:
	a5 = *(*int32)(unsafe.Add(a, _consts[13]))
	if a5 != 0 {
		goto ab
	}
	Fn1762(m)
	a = m.M
	goto k
ac:
	s = Y
	goto c
ad:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bc
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	bC = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bC) >> 20)
	bd = *(*int32)(unsafe.Add(a, _consts[55]))
	be = Fn1732(m, bd, 33561946, h)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = h + 32
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4]))) = r + X
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(r)>>4)))) = uint8(W)
	Y = r
	goto l
ab:
	a6 = 0
	by = *(*int64)(unsafe.Add(a, _consts[56]))
	bz = *(*int64)(unsafe.Add(a, _consts[57]))
	ay = by + bz
	I = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	bA = *(*int64)(unsafe.Add(a, _consts[59]))
	if bA < 51 {
		K = I
		goto af
	}
	bB = *(*int64)(unsafe.Add(a, _consts[60]))
	az = bB << 1
	aA = 134217728
	if az < aA {
		goto ag
	}
	J = aA
ah:
	if I < J {
		goto ai
	}
	aB = I
aj:
	K = aB
af:
	aC = 134217728
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if uint64(aD) < uint64(aC) {
		goto ak
	}
	v = 0
al:
	aE = 1048576
	if uint64(aE) < uint64(v) {
		goto am
	}
	aF = aE
an:
	if uint64(v) < uint64(K) {
		goto ao
	}
	aG = K
ap:
	if ay < aG {
		goto aq
	}
	*(*int64)(unsafe.Add(a, _consts[56])) = 0
	Fn1781(m, ay)
	a = m.M
aq:
	if uint32(l) < 8193 {
		goto ar
	}
	a7 = Fn1782(m, l, W)
	a = m.M
	Y = a7
	goto l
ag:
	J = az
	goto ah
ai:
	aB = J
	goto aj
ak:
	v = int64(uint64(aC-aD) >> 2)
	goto al
am:
	aF = v
	goto an
ao:
	aG = aF
	goto ap
ar:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[52]))))
	a8 = Fn1780(m, z)
	a = m.M
	if a8 == 0 {
		goto ad
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[3]))))
	A = z * 12
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if uint32(a9) <= uint32(r) {
		l = X
		goto k
	}
	goto ae
C:
	ab = f
	goto D
h:
	if base.F64_lt(j, float64(0)) != 0 {
		goto as
	}
	ad = 2147483647
at:
	if base.F64_ne(j, j) != 0 {
		goto au
	}
	ae = ad
av:
	C = ae
	goto G
as:
	ad = -2147483648
	goto at
au:
	ae = 0
	goto av
i:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aw
	}
	af = 2147483647
ax:
	if base.F64_ne(e, e) != 0 {
		goto ay
	}
	ag = af
az:
	ah = ag
	goto J
H:
	e = float64(32)
	goto I
aw:
	af = -2147483648
	goto ax
ay:
	ag = 0
	goto az
r:
	aL = float64(1)
	goto s
u:
	o = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aM))
	goto v
m:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+an)))
	d = base.B2i32(bl == bj)
	goto a
f:
	E = 0
	if D != 1 {
		d = E
		goto a
	}
	if ak != 67 {
		d = E
		goto a
	}
	if base.F64_ne(o, float64(0)) != 0 {
		d = E
		goto a
	}
	am = base.I32_trunc_sat_f64_u(o)
	if am != 0 {
		an = am
		goto m
	}
	d = 1
	goto a
w:
	aJ = 1
	goto x
y:
	al = base.I32_trunc_sat_f64_u(o)
	if al != 0 {
		an = al
		goto m
	}
	d = 1
	goto a
z:
	aN = float64(0)
	goto A
B:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	Fn840(m, l0, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a7, b, a8, a9, D, e, ab, E, ba, bb, ac, ad, f, ae, g, af int32
	var ag, bc, h, k, bd, be, bf, F, bg, ah, G, r, bh, bi, ai, bj int32
	var bk, bl, bm, aj, ak, H, s, bn, bo, bp, al, bq, i, l, br, bs int32
	var bt, I, bu, am, J, t, bv, bw, an, bx, by, bz, bA, n, ao, K int32
	var L, ap, aq, ar, as, at, u, au, bB, av, v, bC, w, x, aw, o int32
	var ax, ay, p, N, bD, O, P, bE, az, y, aA, aB, aC, aD, aE, Q int32
	var R, aF, bF, bG, aG, aH int32
	var aI, bH, bI, bJ, bK, bL, bM, aJ, bN, bO, aK, S, bP, bQ, aL, aM int64
	var T, aN, U, aO, aP, z, aQ, aR, aS, bR, bS, bT, aT, V, bU, bV int64
	var aU, aV, W, aW, X, aX, aY, A, aZ, a0, a1, bW, Y, a2, bX, bY int64
	var bZ int64
	var b0, b1, b2, j, a3, a4, c, a5, Z, a6, aa, B, b3, C, d, q float64
	_, _, _, _, _, _ = be, bj, bm, bs, bx, bA
	a7 = m.G0
	b = a7 - 64
	m.G0 = b
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 != 0 {
		goto q
	}
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(l3))) = aI
q:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	Fn538(m, b+48, b+32)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto f
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bK
	D = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = base.I32_trunc_sat_f64_u(b0)
	E = *(*int32)(unsafe.Add(a, uint32(e+ab)))
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba != 1 {
		goto r
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = b1
s:
	a3 = float64(0)
	if base.F64_gt(j, a3)|base.F64_lt(j, a3) != 1 {
		f = D
		goto a
	}
	if base.F64_eq(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = j
		goto t
	}
	a4 = base.F64_trunc(j)
	if base.F64_eq(a4, float64(0)) != 0 {
		f = D
		goto a
	}
	c = a4
t:
	if base.F64_le(c, float64(0)) != 0 {
		f = D
		goto a
	}
	if base.F64_ge(c, base.F64_convert_i32_s(E)) != 0 {
		f = E
		goto a
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	f = base.I32_trunc_sat_f64_s(c)
a:
	a5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aJ == 195 {
		a6 = a5
		a2 = aJ
		goto h
	}
	ae = e + base.I32_trunc_sat_f64_u(a5)
	g = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = g + 6
	if uint32(af) < 8193 {
		goto u
	}
	ag = 195
	bc = m.G0
	h = bc - 32
	m.G0 = h
	k = af
i:
	bd = *(*int32)(unsafe.Add(a, _consts[13]))
	if bd != 0 {
		goto v
	}
	Fn1762(m)
	a = m.M
	goto i
f:
	return
r:
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	Fn477(m, b+48, b+16)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+48))
	j = b2
	goto s
g:
	if base.F64_lt(c, float64(0)) != 0 {
		goto w
	}
	ac = 2147483647
x:
	if base.F64_ne(c, c) != 0 {
		goto y
	}
	ad = ac
z:
	f = ad
	goto a
w:
	ac = -2147483648
	goto x
y:
	ad = 0
	goto z
h:
	u = base.I32_trunc_sat_f64_u(a6)
	aa = float64(0)
	if base.I32_wrap_i64(a2) != 0 {
		goto A
	}
	if u == 0 {
		q = aa
		goto b
	}
A:
	au = *(*int32)(unsafe.Add(a, uint32(e+u)))
	if au != -1 {
		y = au
		goto B
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	B = float64(0)
	bB = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = *(*float64)(unsafe.Add(a, uint32(b)))
	v = av + base.I32_trunc_sat_f64_u(b3)
	bC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = *(*int32)(unsafe.Add(a, uint32(av+(bC-w)+-4)))
	if x < bB {
		d = B
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if -1 < aw {
		P = aw
		goto j
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	o = base.I32_wrap_i64(bZ)
	if 83 <= o {
		goto C
	}
	p = 1
d:
	N = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if -1 < N {
		goto D
	}
	if x < w {
		d = B
		goto c
	}
	C = base.F64_floor(base.F64_div(base.F64_convert_i32_s(x-w), base.F64_convert_i32_u(p)))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto k
	}
	O = base.I32_trunc_sat_f64_s(C)
E:
	if O < 0 {
		d = B
		goto c
	}
	P = O
j:
	d = base.F64_convert_i32_u(P)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto l
	}
	az = base.I32_trunc_sat_f64_s(d)
F:
	y = az
B:
	if E-f < y {
		q = aa
		goto b
	}
	if 1 <= y {
		goto G
	}
	q = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 64
	return
e:
	if g < 1 {
		goto m
	}
	ao = 4
	K = n + e + ao
	L = ae + ao
	ap = g
H:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if uint32(aq) <= 255 {
		goto I
	}
	Z = float64(0)
	Y = 0
J:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = Y
	*(*float64)(unsafe.Add(a, uint32(l2))) = Z
	a6 = Z
	a2 = Y
	goto h
u:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+13)>>3))+uint32(_consts[52]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[3]))))
	H = aj * 12
	s = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	bn = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	if uint32(bn) <= uint32(s) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4]))) = s + ak
	bo = *(*int32)(unsafe.Add(a, _consts[6]))
	bp = 195
	*(*uint8)(unsafe.Add(a, uint32(bo+int32(uint32(s)>>4)))) = uint8(bp)
	n = s
	goto e
L:
	n = ai
	goto e
M:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bk
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	bR = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bR) >> 20)
	bl = *(*int32)(unsafe.Add(a, _consts[55]))
	bm = Fn1732(m, bl, 33561946, h)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = h + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4]))) = r + ah
	bi = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(r)>>4)))) = uint8(ag)
	ai = r
	goto n
v:
	be = 0
	bN = *(*int64)(unsafe.Add(a, _consts[56]))
	bO = *(*int64)(unsafe.Add(a, _consts[57]))
	aK = bN + bO
	S = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	bP = *(*int64)(unsafe.Add(a, _consts[59]))
	if bP < 51 {
		U = S
		goto O
	}
	bQ = *(*int64)(unsafe.Add(a, _consts[60]))
	aL = bQ << 1
	aM = 134217728
	if aL < aM {
		goto P
	}
	T = aM
Q:
	if S < T {
		goto R
	}
	aN = S
S:
	U = aN
O:
	aO = 134217728
	aP = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if uint64(aP) < uint64(aO) {
		goto T
	}
	z = 0
U:
	aQ = 1048576
	if uint64(aQ) < uint64(z) {
		goto V
	}
	aR = aQ
W:
	if uint64(z) < uint64(U) {
		goto X
	}
	aS = U
Y:
	if aK < aS {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[56])) = 0
	Fn1781(m, aK)
	a = m.M
Z:
	if uint32(k) < 8193 {
		goto aa
	}
	bf = Fn1782(m, k, ag)
	a = m.M
	ai = bf
	goto n
P:
	T = aL
	goto Q
R:
	aN = T
	goto S
T:
	z = int64(uint64(aO-aP) >> 2)
	goto U
V:
	aR = z
	goto W
X:
	aS = aR
	goto Y
aa:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[52]))))
	bg = Fn1780(m, F)
	a = m.M
	if bg == 0 {
		goto M
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[3]))))
	G = F * 12
	r = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	if uint32(bh) <= uint32(r) {
		k = ah
		goto i
	}
	goto N
K:
	al = 195
	bq = m.G0
	i = bq - 32
	m.G0 = i
	l = ak
o:
	br = *(*int32)(unsafe.Add(a, _consts[13]))
	if br != 0 {
		goto ab
	}
	Fn1762(m)
	a = m.M
	goto o
ac:
	n = an
	goto e
ad:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = by
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	bW = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(bW) >> 20)
	bz = *(*int32)(unsafe.Add(a, _consts[55]))
	bA = Fn1732(m, bz, 33561946, i)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = i + 32
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4]))) = t + am
	bw = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bw+int32(uint32(t)>>4)))) = uint8(al)
	an = t
	goto p
ab:
	bs = 0
	bS = *(*int64)(unsafe.Add(a, _consts[56]))
	bT = *(*int64)(unsafe.Add(a, _consts[57]))
	aT = bS + bT
	V = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	bU = *(*int64)(unsafe.Add(a, _consts[59]))
	if bU < 51 {
		X = V
		goto af
	}
	bV = *(*int64)(unsafe.Add(a, _consts[60]))
	aU = bV << 1
	aV = 134217728
	if aU < aV {
		goto ag
	}
	W = aV
ah:
	if V < W {
		goto ai
	}
	aW = V
aj:
	X = aW
af:
	aX = 134217728
	aY = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if uint64(aY) < uint64(aX) {
		goto ak
	}
	A = 0
al:
	aZ = 1048576
	if uint64(aZ) < uint64(A) {
		goto am
	}
	a0 = aZ
an:
	if uint64(A) < uint64(X) {
		goto ao
	}
	a1 = X
ap:
	if aT < a1 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, _consts[56])) = 0
	Fn1781(m, aT)
	a = m.M
aq:
	if uint32(l) < 8193 {
		goto ar
	}
	bt = Fn1782(m, l, al)
	a = m.M
	an = bt
	goto p
ag:
	W = aU
	goto ah
ai:
	aW = W
	goto aj
ak:
	A = int64(uint64(aX-aY) >> 2)
	goto al
am:
	a0 = A
	goto an
ao:
	a1 = a0
	goto ap
ar:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[52]))))
	bu = Fn1780(m, I)
	a = m.M
	if bu == 0 {
		goto ad
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[3]))))
	J = I * 12
	t = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	bv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[5])))
	if uint32(bv) <= uint32(t) {
		l = am
		goto o
	}
	goto ae
m:
	as = 0
	if as < g {
		goto as
	}
	at = as
at:
	*(*int32)(unsafe.Add(a, uint32(e+n))) = at
	Z = base.F64_convert_i32_u(n)
	Y = 195
	goto J
I:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aq)
	ar = ap + -1
	if ar != 0 {
		K = K + 1
		L = L + 2
		ap = ar
		goto H
	}
	goto m
as:
	at = g
	goto at
C:
	if !(85 <= uint32(o)) {
		p = 2
		goto d
	}
	if !(87 <= uint32(o)) {
		p = 4
		goto d
	}
	if o == 90 {
		goto au
	}
	ax = 8
av:
	if o == 89 {
		goto aw
	}
	ay = ax
ax:
	p = ay
	goto d
au:
	ax = 4
	goto av
aw:
	ay = 2
	goto ax
k:
	bD = Fn1747(m, C)
	a = m.M
	O = bD
	goto E
D:
	if N*p+w <= x {
		P = N
		goto j
	}
	d = B
	goto c
l:
	bE = Fn1747(m, d)
	a = m.M
	az = bE
	goto F
G:
	aA = f + ab
	aB = 2147483647
	if uint32(aA) < uint32(aB) {
		goto ay
	}
	aC = aB
az:
	aD = 2147483647
	if uint32(u) < uint32(aD) {
		goto aA
	}
	aE = aD
aB:
	Q = aE + e + 4
	R = aC + e + 4
	aF = y
aC:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bF != bG {
		q = aa
		goto b
	}
	aG = 1
	aH = aF + -1
	if aH != 0 {
		Q = Q + aG
		R = R + aG
		aF = aH
		goto aC
	}
	q = float64(1)
	goto b
ay:
	aC = aA
	goto az
aA:
	aE = u
	goto aB
}
func Fn629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a1, b, ai, a2, a3, a4, a5, H, g, h, aj, ak, a6, al, am, I int32
	var r, a7, a8, a9, ba, i, an, ao, J, K, s, t, u, bb, ap, bc int32
	var aq, bd, be, L, N, ar, O, P, as, bf, at, bg, bh, bi, bj, bk int32
	var Q, j, k, au, av, bl, aw, ax, R, v, bm, bn, bo, bp, l, ay int32
	var az, S, T, w, x, y, bq, aA, br, aB, bs, bt, U, V, aC, W int32
	var X, aD, bu, aE, z, Y, aF, Z, aG, bv, aH, A, bw, B, C, aI int32
	var o, aJ, aK, p, aa, bx, ab, ac, by, aL, q, aM, aN, aO, n, aP int32
	var aQ, aR, aS, ad, D, ae, af, aT, bz, bA, aU, aV, aW int32
	var bB, bC, d, ag, aX, aY, e, bD, bE, bF, E, bG, F, c, ah, aZ float64
	var f, G float64
	var bH, bI, bJ, bK, bL, bM, bN, a0, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, b1 int64
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch ai {
	case 0:
		goto r
	case 1, 2, 3, 4, 5, 6:
		goto f
	case 7:
		goto s
	default:
	}
	if ai == 67 {
		goto g
	}
f:
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bH&4294967167 != 67 {
		goto t
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
u:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bN
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a5 != 195 {
		goto g
	}
	bC = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = base.I32_trunc_sat_f64_u(bC)
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+H)))
	aj = h << 1
	ak = aj + 6
	if uint32(ak) < 8193 {
		goto v
	}
	a6 = Fn1760(m, ak, 67)
	a = m.M
	i = a6
h:
	*(*int32)(unsafe.Add(a, uint32(g+i))) = h
	if h == 0 {
		goto i
	}
	an = h & 3
	if uint32(h) < 4 {
		N = 0
		goto w
	}
	ao = 0
	J = i
	K = H
x:
	s = g + J
	t = 4
	u = g + K
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(u+t))))
	*(*uint16)(unsafe.Add(a, uint32(s+t))) = uint16(bb)
	ap = 6
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(u+5))))
	*(*uint16)(unsafe.Add(a, uint32(s+ap))) = uint16(bc)
	aq = 8
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(u+ap))))
	*(*uint16)(unsafe.Add(a, uint32(s+aq))) = uint16(bd)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(u+7))))
	*(*uint16)(unsafe.Add(a, uint32(s+10))) = uint16(be)
	L = ao + t
	if h&-4 != L {
		ao = L
		J = J + aq
		K = K + t
		goto x
	}
	if an == 0 {
		goto i
	}
	N = L
w:
	ar = 4
	O = N + H + g + ar
	P = i + N<<1 + g + ar
	as = an
y:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(bf)
	at = as + -1
	if at != 0 {
		O = O + 1
		P = P + 2
		as = at
		goto y
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(i)
g:
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bg != 0 {
		goto z
	}
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(l3))) = a0
z:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bO&4294967167 != 67 {
		goto A
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
B:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bU
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi != 1 {
		goto C
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
D:
	d = *(*float64)(unsafe.Add(a, uint32(b)+64))
	if base.F64_eq(d, d) != 0 {
		goto E
	}
	e = math.Float64frombits(uint64(0x7ff0000000000000))
b:
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bk != 195 {
		goto F
	}
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = base.I32_trunc_sat_f64_u(bD)
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(j+Q)))
	au = k << 1
	av = au + 6
	if uint32(av) < 8193 {
		goto G
	}
	bl = Fn1760(m, av, 67)
	a = m.M
	l = bl
j:
	*(*int32)(unsafe.Add(a, uint32(j+l))) = k
	if k == 0 {
		goto k
	}
	ay = k & 3
	if uint32(k) < 4 {
		V = 0
		goto H
	}
	az = 0
	S = l
	T = Q
I:
	w = j + S
	x = 4
	y = j + T
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(y+x))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(bq)
	aA = 6
	br = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	*(*uint16)(unsafe.Add(a, uint32(w+aA))) = uint16(br)
	aB = 8
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(y+aA))))
	*(*uint16)(unsafe.Add(a, uint32(w+aB))) = uint16(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(y+7))))
	*(*uint16)(unsafe.Add(a, uint32(w+10))) = uint16(bt)
	U = az + x
	if k&-4 != U {
		az = U
		S = S + aB
		T = T + x
		goto I
	}
	if ay == 0 {
		goto k
	}
	V = U
H:
	aC = 4
	W = V + Q + j + aC
	X = l + V<<1 + j + aC
	aD = ay
J:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(bu)
	aE = aD + -1
	if aE != 0 {
		W = W + 1
		X = X + 2
		aD = aE
		goto J
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(l)
F:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = base.I32_trunc_sat_f64_u(bE)
	aF = *(*int32)(unsafe.Add(a, uint32(z+Y)))
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	Z = base.I32_trunc_sat_f64_u(bF)
	aG = *(*int32)(unsafe.Add(a, uint32(z+Z)))
	if aG != -1 {
		q = aG
		goto K
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b0
	E = float64(0)
	bv = 0
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	bG = *(*float64)(unsafe.Add(a, uint32(b)))
	A = aH + base.I32_trunc_sat_f64_u(bG)
	bw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	C = *(*int32)(unsafe.Add(a, uint32(aH+(bw-B)+-4)))
	if C < bv {
		c = E
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if -1 < aI {
		ac = aI
		goto l
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	o = base.I32_wrap_i64(b1)
	if 83 <= o {
		goto L
	}
	p = 1
d:
	aa = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if -1 < aa {
		goto M
	}
	if C < B {
		c = E
		goto c
	}
	F = base.F64_floor(base.F64_div(base.F64_convert_i32_s(C-B), base.F64_convert_i32_u(p)))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto m
	}
	ab = base.I32_trunc_sat_f64_s(F)
N:
	if ab < 0 {
		c = E
		goto c
	}
	ac = ab
l:
	c = base.F64_convert_i32_u(ac)
c:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto n
	}
	aL = base.I32_trunc_sat_f64_s(c)
O:
	q = aL
K:
	ah = float64(-1)
	if aF < q {
		G = ah
		goto e
	}
	aM = aF - q
	if base.F64_lt(e, base.F64_convert_i32_s(aM)) == 0 {
		n = aM
		goto o
	}
	aZ = float64(0)
	if base.F64_lt(e, aZ) != 0 {
		goto P
	}
	f = e
Q:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto p
	}
	n = base.I32_trunc_sat_f64_s(f)
o:
	if n < 0 {
		G = ah
		goto e
	}
	aP = 2147483647
	if uint32(Y) < uint32(aP) {
		goto R
	}
	aQ = aP
S:
	aR = 2147483647
	if uint32(Z) < uint32(aR) {
		goto T
	}
	aS = aR
U:
	ad = aQ + n<<1 + z + 4
	D = n
V:
	if q < 1 {
		aW = n
		goto W
	}
	ae = ad
	af = aS + z + 4
	aT = q
X:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if bz != bA {
		goto Y
	}
	aU = 2
	aV = aT + -1
	if aV != 0 {
		ae = ae + aU
		af = af + aU
		aT = aV
		goto X
	}
	aW = D
W:
	G = base.F64_convert_i32_u(aW)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 80
	return
s:
	bB = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bB) != 0 {
		goto f
	}
	Fn1758(m, 42, 39112)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn1758(m, 42, 39112)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
t:
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	Fn694(m, b+64, b+48)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto u
v:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj+13)>>3))+uint32(_consts[52]))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[3]))))
	I = al * 12
	r = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	if !(uint32(a7) <= uint32(r)) {
		*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4]))) = r + am
		a8 = *(*int32)(unsafe.Add(a, _consts[6]))
		a9 = 67
		*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(r)>>4)))) = uint8(a9)
		i = r
		goto h
	}
	ba = Fn1760(m, am, 67)
	a = m.M
	i = ba
	goto h
A:
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bS
	Fn694(m, b+64, b+32)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto B
C:
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bY
	Fn477(m, b+64, b+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto D
E:
	ag = float64(0)
	if base.F64_gt(d, ag)|base.F64_lt(d, ag) != 1 {
		e = ag
		goto b
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		e = d
		goto b
	}
	aX = float64(0)
	aY = base.F64_trunc(d)
	if base.F64_eq(aY, aX) != 0 {
		e = aX
		goto b
	}
	e = aY
	goto b
G:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+13)>>3))+uint32(_consts[52]))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[3]))))
	R = aw * 12
	v = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	bm = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	if !(uint32(bm) <= uint32(v)) {
		*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))) = v + ax
		bn = *(*int32)(unsafe.Add(a, _consts[6]))
		bo = 67
		*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(v)>>4)))) = uint8(bo)
		l = v
		goto j
	}
	bp = Fn1760(m, ax, 67)
	a = m.M
	l = bp
	goto j
L:
	if !(85 <= uint32(o)) {
		p = 2
		goto d
	}
	if !(87 <= uint32(o)) {
		p = 4
		goto d
	}
	if o == 90 {
		goto Z
	}
	aJ = 8
aa:
	if o == 89 {
		goto ab
	}
	aK = aJ
ac:
	p = aK
	goto d
Z:
	aJ = 4
	goto aa
ab:
	aK = 2
	goto ac
m:
	bx = Fn1747(m, F)
	a = m.M
	ab = bx
	goto N
M:
	if aa*p+B <= C {
		ac = aa
		goto l
	}
	c = E
	goto c
n:
	by = Fn1747(m, c)
	a = m.M
	aL = by
	goto O
p:
	if base.F64_lt(f, float64(0)) != 0 {
		goto ad
	}
	aN = 2147483647
ae:
	if base.F64_ne(f, f) != 0 {
		goto af
	}
	aO = aN
ag:
	n = aO
	goto o
P:
	f = aZ
	goto Q
ad:
	aN = -2147483648
	goto ae
af:
	aO = 0
	goto ag
R:
	aQ = Y
	goto S
T:
	aS = Z
	goto U
q:
	G = ah
	goto e
Y:
	if 0 < D {
		ad = ad + -2
		D = D + -1
		goto V
	}
	goto q
	goto q
}
func Fn632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, E, ac, ad, ae, af, t, c, d, F, G, ag, H, I, u int32
	var k, ah, ai, aj, ak, e, J, K, v, w, l, n, o, al, L, am int32
	var N, an, ao, x, y, O, z, A, P, ap, Q, aq, R, ar, as, at int32
	var au, av int32
	var p, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, S, aH, aI, aJ int64
	var T, aK int64
	var aL, aM, aN, aO, aP, f, B, U, V, g, aQ, aR, h, C, W, X float64
	var i, j, Y, q, Z, r, s, D, aa float64
	ab = m.G0
	b = ab - 144
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch E {
	case 0:
		goto j
	case 1, 2, 3, 4, 5, 6:
		goto d
	case 7:
		goto k
	default:
	}
	if E == 67 {
		goto e
	}
d:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aw&4294967167 != 67 {
		goto l
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
m:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aC
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if af != 195 {
		goto e
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = base.I32_trunc_sat_f64_u(aM)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = *(*int32)(unsafe.Add(a, uint32(c+t)))
	F = d << 1
	G = F + 6
	if uint32(G) < 8193 {
		goto n
	}
	ag = Fn1760(m, G, 67)
	a = m.M
	e = ag
f:
	*(*int32)(unsafe.Add(a, uint32(c+e))) = d
	if d == 0 {
		goto g
	}
	J = d & 3
	if uint32(d) < 4 {
		y = 0
		goto o
	}
	K = 0
	v = e
	w = t
p:
	l = c + v
	n = 4
	o = c + w
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o+n))))
	*(*uint16)(unsafe.Add(a, uint32(l+n))) = uint16(al)
	L = 6
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	*(*uint16)(unsafe.Add(a, uint32(l+L))) = uint16(am)
	N = 8
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o+L))))
	*(*uint16)(unsafe.Add(a, uint32(l+N))) = uint16(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(o+7))))
	*(*uint16)(unsafe.Add(a, uint32(l+10))) = uint16(ao)
	x = K + n
	if d&-4 != x {
		K = x
		v = v + N
		w = w + n
		goto p
	}
	if J == 0 {
		goto g
	}
	y = x
o:
	O = 4
	z = y + t + c + O
	A = e + y<<1 + c + O
	P = J
q:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(ap)
	Q = P + -1
	if Q != 0 {
		z = z + 1
		A = A + 2
		P = Q
		goto q
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(e)
e:
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(aq+base.I32_trunc_sat_f64_u(aN))))
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar != 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(R)
r:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as != 1 {
		goto s
	}
	aO = *(*float64)(unsafe.Add(a, uint32(l2)))
	f = aO
t:
	B = float64(0)
	if base.F64_gt(f, B)|base.F64_lt(f, B) != 1 {
		g = B
		goto b
	}
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto u
	}
	g = f
b:
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au != 1 {
		goto v
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = aQ
w:
	C = float64(0)
	if base.F64_gt(h, C)|base.F64_lt(h, C) != 1 {
		i = C
		goto c
	}
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto x
	}
	i = h
c:
	j = base.F64_convert_i32_s(R)
	if base.F64_lt(g, float64(0)) == 0 {
		q = g
		goto h
	}
	Y = base.F64_add(g, j)
	if base.F64_lt(Y, float64(0)) == 0 {
		q = Y
		goto h
	}
	q = float64(0)
h:
	if base.F64_lt(i, float64(0)) == 0 {
		r = i
		goto i
	}
	Z = base.F64_add(i, j)
	if base.F64_lt(Z, float64(0)) == 0 {
		r = Z
		goto i
	}
	r = float64(0)
i:
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	if base.F64_gt(q, j) != 0 {
		goto y
	}
	s = q
z:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = s
	if base.F64_gt(r, j) != 0 {
		goto A
	}
	D = r
B:
	if base.F64_gt(s, D) != 0 {
		goto C
	}
	aa = D
D:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = aa
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	aK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn952(m, l0, b+32, b+16, b)
	a = m.M
	m.G0 = b + 144
	return
k:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aL) != 0 {
		goto d
	}
	Fn1758(m, 42, 33976)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1758(m, 42, 33976)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	Fn694(m, b+128, b+80)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto m
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+13)>>3))+uint32(_consts[52]))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[3]))))
	u = H * 12
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	ah = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if !(uint32(ah) <= uint32(k)) {
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = k + I
		ai = *(*int32)(unsafe.Add(a, _consts[6]))
		aj = 67
		*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(k)>>4)))) = uint8(aj)
		e = k
		goto f
	}
	ak = Fn1760(m, I, 67)
	a = m.M
	e = ak
	goto f
s:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	Fn477(m, b+128, b+64)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+128))
	f = aP
	goto t
u:
	U = float64(0)
	V = base.F64_trunc(f)
	if base.F64_eq(V, U) != 0 {
		g = U
		goto b
	}
	g = V
	goto b
v:
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	Fn477(m, b+128, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+128))
	h = aR
	goto w
x:
	W = float64(0)
	X = base.F64_trunc(h)
	if base.F64_eq(X, W) != 0 {
		i = W
		goto c
	}
	i = X
	goto c
y:
	s = j
	goto z
A:
	D = j
	goto B
C:
	aa = s
	goto D
}
func Fn633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, ad, aW, aX, aY, aZ, F, f, g, ae, af, a0, ag, ah, G int32
	var p, a1, a2, a3, a4, h, ai, aj, H, I, q, r, s, a5, ak, a6 int32
	var al, a7, a8, J, K, am, L, N, an, a9, ao, ba, bb, O, t, ap int32
	var P, bc, bd, aq, ar, e, be, Q, i, j, as, at, bf, au, av, R int32
	var u, bg, bh, bi, bj, k, aw, ax, S, T, v, w, x, bk, ay, bl int32
	var az, bm, bn, U, V, aA, W, X, aB, bo, aC, Y, aD, bp, aE, y int32
	var bq, z, A, aF, n, aG, aH, o, Z, br, aa, ab, bs, aI, ac, aJ int32
	var aK, aL, aM, aN, aO, aP, B, bt, bu, aQ int32
	var bv, bw, bx, by, bz, l, aR, aS, c, bA, bB, C, bC, D, d, aT float64
	var E float64
	var bD, bE, bF, bG, bH, bI, bJ, aU, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS int64
	aV = m.G0
	b = aV - 80
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch ad {
	case 0:
		goto p
	case 1, 2, 3, 4, 5, 6:
		goto f
	case 7:
		goto q
	default:
	}
	if ad == 67 {
		goto g
	}
f:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bD&4294967167 != 67 {
		goto r
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
s:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bJ
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aZ != 195 {
		goto g
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = base.I32_trunc_sat_f64_u(bw)
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = *(*int32)(unsafe.Add(a, uint32(f+F)))
	ae = g << 1
	af = ae + 6
	if uint32(af) < 8193 {
		goto t
	}
	a0 = Fn1760(m, af, 67)
	a = m.M
	h = a0
h:
	*(*int32)(unsafe.Add(a, uint32(f+h))) = g
	if g == 0 {
		goto i
	}
	ai = g & 3
	if uint32(g) < 4 {
		K = 0
		goto u
	}
	aj = 0
	H = h
	I = F
v:
	q = f + H
	r = 4
	s = f + I
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s+r))))
	*(*uint16)(unsafe.Add(a, uint32(q+r))) = uint16(a5)
	ak = 6
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(s+5))))
	*(*uint16)(unsafe.Add(a, uint32(q+ak))) = uint16(a6)
	al = 8
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s+ak))))
	*(*uint16)(unsafe.Add(a, uint32(q+al))) = uint16(a7)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s+7))))
	*(*uint16)(unsafe.Add(a, uint32(q+10))) = uint16(a8)
	J = aj + r
	if g&-4 != J {
		aj = J
		H = H + al
		I = I + r
		goto v
	}
	if ai == 0 {
		goto i
	}
	K = J
u:
	am = 4
	L = K + F + f + am
	N = h + K<<1 + f + am
	an = ai
w:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(a9)
	ao = an + -1
	if ao != 0 {
		L = L + 1
		N = N + 2
		an = ao
		goto w
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(h)
g:
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba != 0 {
		goto x
	}
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(l3))) = aU
x:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	Fn538(m, b+64, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bN
	O = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = base.I32_trunc_sat_f64_u(bx)
	P = *(*int32)(unsafe.Add(a, uint32(t+ap)))
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc != 1 {
		goto y
	}
	by = *(*float64)(unsafe.Add(a, uint32(l3)))
	l = by
z:
	aR = float64(0)
	if base.F64_gt(l, aR)|base.F64_lt(l, aR) != 1 {
		e = O
		goto b
	}
	if base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = l
		goto A
	}
	aS = base.F64_trunc(l)
	if base.F64_eq(aS, float64(0)) != 0 {
		e = O
		goto b
	}
	c = aS
A:
	if base.F64_le(c, float64(0)) != 0 {
		e = O
		goto b
	}
	if base.F64_ge(c, base.F64_convert_i32_s(P)) != 0 {
		e = P
		goto b
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto j
	}
	e = base.I32_trunc_sat_f64_s(c)
b:
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if be != 195 {
		goto B
	}
	bA = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = base.I32_trunc_sat_f64_u(bA)
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(i+Q)))
	as = j << 1
	at = as + 6
	if uint32(at) < 8193 {
		goto C
	}
	bf = Fn1760(m, at, 67)
	a = m.M
	k = bf
k:
	*(*int32)(unsafe.Add(a, uint32(i+k))) = j
	if j == 0 {
		goto l
	}
	aw = j & 3
	if uint32(j) < 4 {
		V = 0
		goto D
	}
	ax = 0
	S = k
	T = Q
E:
	v = i + S
	w = 4
	x = i + T
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(x+w))))
	*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(bk)
	ay = 6
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(x+5))))
	*(*uint16)(unsafe.Add(a, uint32(v+ay))) = uint16(bl)
	az = 8
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(x+ay))))
	*(*uint16)(unsafe.Add(a, uint32(v+az))) = uint16(bm)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(x+7))))
	*(*uint16)(unsafe.Add(a, uint32(v+10))) = uint16(bn)
	U = ax + w
	if j&-4 != U {
		ax = U
		S = S + az
		T = T + w
		goto E
	}
	if aw == 0 {
		goto l
	}
	V = U
D:
	aA = 4
	W = V + Q + i + aA
	X = k + V<<1 + i + aA
	aB = aw
F:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(bo)
	aC = aB + -1
	if aC != 0 {
		W = W + 1
		X = X + 2
		aB = aC
		goto F
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(k)
B:
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = base.I32_trunc_sat_f64_u(bB)
	aD = *(*int32)(unsafe.Add(a, uint32(t+Y)))
	if aD != -1 {
		ac = aD
		goto G
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	C = float64(0)
	bp = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = *(*float64)(unsafe.Add(a, uint32(b)))
	y = aE + base.I32_trunc_sat_f64_u(bC)
	bq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	A = *(*int32)(unsafe.Add(a, uint32(aE+(bq-z)+-4)))
	if A < bp {
		d = C
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if -1 < aF {
		ab = aF
		goto m
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	n = base.I32_wrap_i64(bS)
	if 83 <= n {
		goto H
	}
	o = 1
d:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if -1 < Z {
		goto I
	}
	if A < z {
		d = C
		goto c
	}
	D = base.F64_floor(base.F64_div(base.F64_convert_i32_s(A-z), base.F64_convert_i32_u(o)))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto n
	}
	aa = base.I32_trunc_sat_f64_s(D)
J:
	if aa < 0 {
		d = C
		goto c
	}
	ab = aa
m:
	d = base.F64_convert_i32_u(ab)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aI = base.I32_trunc_sat_f64_s(d)
K:
	ac = aI
G:
	aT = float64(0)
	if P-e < ac {
		E = aT
		goto e
	}
	aJ = 1
	aK = ac << (uint(aJ) % 32)
	if aJ <= aK {
		goto L
	}
	E = float64(1)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 80
	return
q:
	bv = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bv) != 0 {
		goto f
	}
	Fn1758(m, 42, 5344)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1758(m, 42, 5344)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
r:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	Fn694(m, b+64, b+48)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto s
t:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae+13)>>3))+uint32(_consts[52]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[3]))))
	G = ag * 12
	p = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	if !(uint32(a1) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4]))) = p + ah
		a2 = *(*int32)(unsafe.Add(a, _consts[6]))
		a3 = 67
		*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(p)>>4)))) = uint8(a3)
		h = p
		goto h
	}
	a4 = Fn1760(m, ah, 67)
	a = m.M
	h = a4
	goto h
y:
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	Fn477(m, b+64, b+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+64))
	l = bz
	goto z
j:
	if base.F64_lt(c, float64(0)) != 0 {
		goto M
	}
	aq = 2147483647
N:
	if base.F64_ne(c, c) != 0 {
		goto O
	}
	ar = aq
P:
	e = ar
	goto b
M:
	aq = -2147483648
	goto N
O:
	ar = 0
	goto P
C:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as+13)>>3))+uint32(_consts[52]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[3]))))
	R = au * 12
	u = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	bg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	if !(uint32(bg) <= uint32(u)) {
		*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))) = u + av
		bh = *(*int32)(unsafe.Add(a, _consts[6]))
		bi = 67
		*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(u)>>4)))) = uint8(bi)
		k = u
		goto k
	}
	bj = Fn1760(m, av, 67)
	a = m.M
	k = bj
	goto k
H:
	if !(85 <= uint32(n)) {
		o = 2
		goto d
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto d
	}
	if n == 90 {
		goto Q
	}
	aG = 8
R:
	if n == 89 {
		goto S
	}
	aH = aG
T:
	o = aH
	goto d
Q:
	aG = 4
	goto R
S:
	aH = 2
	goto T
n:
	br = Fn1747(m, D)
	a = m.M
	aa = br
	goto J
I:
	if Z*o+z <= A {
		ab = Z
		goto m
	}
	d = C
	goto c
o:
	bs = Fn1747(m, d)
	a = m.M
	aI = bs
	goto K
L:
	aL = e<<1 + ap
	aM = 2147483647
	if uint32(aL) < uint32(aM) {
		goto U
	}
	aN = aM
V:
	aO = 2147483647
	if uint32(Y) < uint32(aO) {
		goto W
	}
	aP = aO
X:
	B = 0
Y:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(aN+t+4+B))))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(aP+t+4+B))))
	if bt != bu {
		E = aT
		goto e
	}
	aQ = B + 2
	if aQ < aK {
		B = aQ
		goto Y
	}
	E = float64(1)
	goto e
U:
	aN = aL
	goto V
W:
	aP = Y
	goto X
}
func Fn634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ae, b, F, af, ag, ah, ai, t, d, e, G, H, aj, I, J, u int32
	var k, ak, al, am, an, f, K, L, v, w, l, n, o, ao, N, ap int32
	var O, aq, ar, x, y, P, z, A, Q, as, R, at, S, au, av, aw int32
	var ax, ay, T, U, V int32
	var p, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, q, aK, aL, aM int64
	var aN int64
	var aO, aP, aQ, aR, aS, g, B, W, X, i, aT, aU, h, C, Y, Z float64
	var j, r, aa, D, s, ab, E, c, ac, ad float64
	ae = m.G0
	b = ae - 144
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch F {
	case 0:
		goto i
	case 1, 2, 3, 4, 5, 6:
		goto d
	case 7:
		goto j
	default:
	}
	if F == 67 {
		goto e
	}
d:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if az&4294967167 != 67 {
		goto k
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
l:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aF
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai != 195 {
		goto e
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = base.I32_trunc_sat_f64_u(aP)
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(d+t)))
	G = e << 1
	H = G + 6
	if uint32(H) < 8193 {
		goto m
	}
	aj = Fn1760(m, H, 67)
	a = m.M
	f = aj
f:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto g
	}
	K = e & 3
	if uint32(e) < 4 {
		y = 0
		goto n
	}
	L = 0
	v = f
	w = t
o:
	l = d + v
	n = 4
	o = d + w
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(o+n))))
	*(*uint16)(unsafe.Add(a, uint32(l+n))) = uint16(ao)
	N = 6
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	*(*uint16)(unsafe.Add(a, uint32(l+N))) = uint16(ap)
	O = 8
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+N))))
	*(*uint16)(unsafe.Add(a, uint32(l+O))) = uint16(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(o+7))))
	*(*uint16)(unsafe.Add(a, uint32(l+10))) = uint16(ar)
	x = L + n
	if e&-4 != x {
		L = x
		v = v + O
		w = w + n
		goto o
	}
	if K == 0 {
		goto g
	}
	y = x
n:
	P = 4
	z = y + t + d + P
	A = f + y<<1 + d + P
	Q = K
p:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(as)
	R = Q + -1
	if R != 0 {
		z = z + 1
		A = A + 2
		Q = R
		goto p
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(f)
e:
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(at+base.I32_trunc_sat_f64_u(aQ))))
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(S)
q:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av != 1 {
		goto r
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = aR
s:
	B = float64(0)
	if base.F64_gt(g, B)|base.F64_lt(g, B) != 1 {
		i = B
		goto b
	}
	if base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto t
	}
	i = g
b:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax != 1 {
		goto u
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = aT
v:
	C = float64(0)
	if base.F64_gt(h, C)|base.F64_lt(h, C) != 1 {
		j = C
		goto c
	}
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto w
	}
	j = h
c:
	r = base.F64_convert_i32_s(S)
	aa = float64(0)
	if base.F64_lt(i, aa) != 0 {
		goto x
	}
	D = i
y:
	if base.F64_gt(D, r) != 0 {
		goto z
	}
	s = D
A:
	ab = float64(0)
	if base.F64_lt(j, ab) != 0 {
		goto B
	}
	E = j
C:
	if base.F64_gt(E, r) != 0 {
		goto D
	}
	c = E
E:
	if base.F64_gt(s, c) != 0 {
		goto F
	}
	ac = c
	ad = s
G:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	aN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn952(m, l0, b+32, b+16, b)
	a = m.M
	m.G0 = b + 144
	return
j:
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aO) != 0 {
		goto d
	}
	Fn1758(m, 42, 28952)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1758(m, 42, 28952)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	Fn694(m, b+128, b+80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto l
m:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+13)>>3))+uint32(_consts[52]))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[3]))))
	u = I * 12
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if !(uint32(ak) <= uint32(k)) {
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = k + J
		al = *(*int32)(unsafe.Add(a, _consts[6]))
		am = 67
		*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(k)>>4)))) = uint8(am)
		f = k
		goto f
	}
	an = Fn1760(m, J, 67)
	a = m.M
	f = an
	goto f
r:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	Fn477(m, b+128, b+64)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+128))
	g = aS
	goto s
t:
	W = float64(0)
	X = base.F64_trunc(g)
	if base.F64_eq(X, W) != 0 {
		i = W
		goto b
	}
	i = X
	goto b
u:
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	Fn477(m, b+128, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+128))
	h = aU
	goto v
w:
	Y = float64(0)
	Z = base.F64_trunc(h)
	if base.F64_eq(Z, Y) != 0 {
		j = Y
		goto c
	}
	j = Z
	goto c
F:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto h
	}
	V = base.I32_trunc_sat_f64_s(c)
H:
	ac = s
	ad = base.F64_convert_i32_s(V)
	goto G
x:
	D = aa
	goto y
z:
	s = r
	goto A
B:
	E = ab
	goto C
D:
	c = r
	goto E
h:
	if base.F64_lt(c, float64(0)) != 0 {
		goto I
	}
	T = 2147483647
J:
	if base.F64_ne(c, c) != 0 {
		goto K
	}
	U = T
L:
	V = U
	goto H
I:
	T = -2147483648
	goto J
K:
	U = 0
	goto L
}
func Fn636(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a0, b, ae, a1, a2, a3, a4, E, g, h, af, ag, a5, ah, ai, F int32
	var q, a6, a7, a8, a9, i, aj, ak, G, H, r, s, t, ba, al, bb int32
	var am, bc, bd, I, J, an, K, L, ao, be, ap, bf, u, v, aq, c int32
	var ar, N, O, f, d, as, P, Q, e, at, j, k, R, w, S, x int32
	var au, av, bg, l, o, bh, bi, bj, T, bk, aw, U, y, bl, bm, ax int32
	var bn, bo, bp, bq, ay, az, V, z, br, bs, bt, aA, bu, n, p, bv int32
	var bw, bx, W, by, aB, X, A, bz, bA, aC, bB, bC, bD, bE, B, aD int32
	var aE, aF, aG, aH int32
	var bF, bG, bH float64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, aI, Y, bR, bS, aJ, aK, Z int64
	var aL, aa, aM, aN, C, aO, aP, aQ, bT, bU, bV, aR, ab, bW, bX, aS int64
	var aT, ac, aU, ad, aV, aW, D, aX, aY, aZ, bY int64
	_, _, _, _, _, _ = bi, bn, bq, bw, bB, bE
	a0 = m.G0
	b = a0 - 32
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch ae {
	case 0:
		goto p
	case 1, 2, 3, 4, 5, 6:
		goto f
	case 7:
		goto q
	default:
	}
	if ae == 67 {
		goto g
	}
f:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bI&4294967167 != 67 {
		goto r
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
s:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bO
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 != 195 {
		goto g
	}
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = base.I32_trunc_sat_f64_u(bG)
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+E)))
	af = h << 1
	ag = af + 6
	if uint32(ag) < 8193 {
		goto t
	}
	a5 = Fn1760(m, ag, 67)
	a = m.M
	i = a5
h:
	*(*int32)(unsafe.Add(a, uint32(g+i))) = h
	if h == 0 {
		goto i
	}
	aj = h & 3
	if uint32(h) < 4 {
		J = 0
		goto u
	}
	ak = 0
	G = i
	H = E
v:
	r = g + G
	s = 4
	t = g + H
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t+s))))
	*(*uint16)(unsafe.Add(a, uint32(r+s))) = uint16(ba)
	al = 6
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	*(*uint16)(unsafe.Add(a, uint32(r+al))) = uint16(bb)
	am = 8
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(t+al))))
	*(*uint16)(unsafe.Add(a, uint32(r+am))) = uint16(bc)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	*(*uint16)(unsafe.Add(a, uint32(r+10))) = uint16(bd)
	I = ak + s
	if h&-4 != I {
		ak = I
		G = G + am
		H = H + s
		goto v
	}
	if aj == 0 {
		goto i
	}
	J = I
u:
	an = 4
	K = J + E + g + an
	L = i + J<<1 + g + an
	ao = aj
w:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(be)
	ap = ao + -1
	if ap != 0 {
		K = K + 1
		L = L + 2
		ao = ap
		goto w
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(i)
g:
	bf = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = base.I32_trunc_sat_f64_u(bH)
	aq = u + v
	c = *(*int32)(unsafe.Add(a, uint32(aq)))
	if c < 1 {
		j = c
		k = bf
		goto c
	}
	ar = 2147483647
	if uint32(v) < uint32(ar) {
		goto x
	}
	N = ar
y:
	O = N + u + 4
	f = 0
z:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if d == 65279 {
		goto a
	}
	if d == 12288 {
		goto a
	}
	if d == 8287 {
		goto a
	}
	if d == 8239 {
		goto a
	}
	if d&65534 == 8232 {
		goto a
	}
	if uint32((d+-8192)&65535) < 11 {
		goto a
	}
	if d == 5760 {
		goto a
	}
	if uint32((d+-9)&65535) < 5 {
		goto a
	}
	if d&65407 == 32 {
		goto a
	}
	if f < c {
		goto A
	}
	j = c
	k = f
c:
	if k != 0 {
		R = j
		w = k
		goto j
	}
	if j == c {
		aH = v
		goto k
	}
	R = j
	w = k
j:
	S = R - w
	x = S << 1
	au = x + 6
	if uint32(au) < 8193 {
		goto B
	}
	av = 67
	bg = m.G0
	l = bg - 32
	m.G0 = l
	o = au
l:
	bh = *(*int32)(unsafe.Add(a, _consts[13]))
	if bh != 0 {
		goto C
	}
	Fn1762(m)
	a = m.M
	goto l
q:
	bF = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bF) != 0 {
		goto f
	}
	Fn1758(m, 42, 34040)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1758(m, 42, 34040)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
r:
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	Fn694(m, b+16, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto d
	}
	goto s
t:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af+13)>>3))+uint32(_consts[52]))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[3]))))
	F = ah * 12
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5])))
	if !(uint32(a6) <= uint32(q)) {
		*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4]))) = q + ai
		a7 = *(*int32)(unsafe.Add(a, _consts[6]))
		a8 = 67
		*(*uint8)(unsafe.Add(a, uint32(a7+int32(uint32(q)>>4)))) = uint8(a8)
		i = q
		goto h
	}
	a9 = Fn1760(m, ai, 67)
	a = m.M
	i = a9
	goto h
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aH)
	m.G0 = b + 32
	return
x:
	N = v
	goto y
A:
	P = c
	Q = N + c<<1 + u + 2
D:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if e == 65279 {
		goto b
	}
	if e == 12288 {
		goto b
	}
	if e == 8287 {
		goto b
	}
	if e == 8239 {
		goto b
	}
	if e&65534 == 8232 {
		goto b
	}
	if uint32((e+-8192)&65535) < 11 {
		goto b
	}
	if e == 5760 {
		goto b
	}
	if uint32((e+-9)&65535) < 5 {
		goto b
	}
	if e&65407 != 32 {
		j = P
		k = f
		goto c
	}
b:
	at = P + -1
	if f < at {
		P = at
		Q = Q + -2
		goto D
	}
	j = f
	k = f
	goto c
E:
	R = c
	w = c
	goto j
a:
	as = f + 1
	if c != as {
		O = O + 2
		f = as
		goto z
	}
	goto E
e:
	aD = u + B
	if x == 0 {
		goto F
	}
	aE = 4
	base.MemoryCopy(m, aD+aE, aq+w<<1+aE, x)
F:
	aF = 0
	if aF < S {
		goto G
	}
	aG = aF
H:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aG
	aH = B
	goto k
B:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+13)>>3))+uint32(_consts[52]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[3]))))
	V = ay * 12
	z = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	br = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	if uint32(br) <= uint32(z) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4]))) = z + az
	bs = *(*int32)(unsafe.Add(a, _consts[6]))
	bt = 67
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(z)>>4)))) = uint8(bt)
	B = z
	goto e
J:
	B = ax
	goto e
K:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = bo
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	bT = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(bT) >> 20)
	bp = *(*int32)(unsafe.Add(a, _consts[55]))
	bq = Fn1732(m, bp, 33561946, l)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = l + 32
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4]))) = y + aw
	bm = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(y)>>4)))) = uint8(av)
	ax = y
	goto m
C:
	bi = 0
	bP = *(*int64)(unsafe.Add(a, _consts[56]))
	bQ = *(*int64)(unsafe.Add(a, _consts[57]))
	aI = bP + bQ
	Y = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	bR = *(*int64)(unsafe.Add(a, _consts[59]))
	if bR < 51 {
		aa = Y
		goto M
	}
	bS = *(*int64)(unsafe.Add(a, _consts[60]))
	aJ = bS << 1
	aK = 134217728
	if aJ < aK {
		goto N
	}
	Z = aK
O:
	if Y < Z {
		goto P
	}
	aL = Y
Q:
	aa = aL
M:
	aM = 134217728
	aN = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if uint64(aN) < uint64(aM) {
		goto R
	}
	C = 0
S:
	aO = 1048576
	if uint64(aO) < uint64(C) {
		goto T
	}
	aP = aO
U:
	if uint64(C) < uint64(aa) {
		goto V
	}
	aQ = aa
W:
	if aI < aQ {
		goto X
	}
	*(*int64)(unsafe.Add(a, _consts[56])) = 0
	Fn1781(m, aI)
	a = m.M
X:
	if uint32(o) < 8193 {
		goto Y
	}
	bj = Fn1782(m, o, av)
	a = m.M
	ax = bj
	goto m
N:
	Z = aJ
	goto O
P:
	aL = Z
	goto Q
R:
	C = int64(uint64(aM-aN) >> 2)
	goto S
T:
	aP = C
	goto U
V:
	aQ = aP
	goto W
Y:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[52]))))
	bk = Fn1780(m, T)
	a = m.M
	if bk == 0 {
		goto K
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[3]))))
	U = T * 12
	y = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4])))
	bl = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[5])))
	if uint32(bl) <= uint32(y) {
		o = aw
		goto l
	}
	goto L
I:
	aA = 67
	bu = m.G0
	n = bu - 32
	m.G0 = n
	p = az
n:
	bv = *(*int32)(unsafe.Add(a, _consts[13]))
	if bv != 0 {
		goto Z
	}
	Fn1762(m)
	a = m.M
	goto n
aa:
	B = aC
	goto e
ab:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = bC
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	bY = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(bY) >> 20)
	bD = *(*int32)(unsafe.Add(a, _consts[55]))
	bE = Fn1732(m, bD, 33561946, n)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = n + 32
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4]))) = A + aB
	bA = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bA+int32(uint32(A)>>4)))) = uint8(aA)
	aC = A
	goto o
Z:
	bw = 0
	bU = *(*int64)(unsafe.Add(a, _consts[56]))
	bV = *(*int64)(unsafe.Add(a, _consts[57]))
	aR = bU + bV
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	bW = *(*int64)(unsafe.Add(a, _consts[59]))
	if bW < 51 {
		ad = ab
		goto ad
	}
	bX = *(*int64)(unsafe.Add(a, _consts[60]))
	aS = bX << 1
	aT = 134217728
	if aS < aT {
		goto ae
	}
	ac = aT
af:
	if ab < ac {
		goto ag
	}
	aU = ab
ah:
	ad = aU
ad:
	aV = 134217728
	aW = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if uint64(aW) < uint64(aV) {
		goto ai
	}
	D = 0
aj:
	aX = 1048576
	if uint64(aX) < uint64(D) {
		goto ak
	}
	aY = aX
al:
	if uint64(D) < uint64(ad) {
		goto am
	}
	aZ = ad
an:
	if aR < aZ {
		goto ao
	}
	*(*int64)(unsafe.Add(a, _consts[56])) = 0
	Fn1781(m, aR)
	a = m.M
ao:
	if uint32(p) < 8193 {
		goto ap
	}
	bx = Fn1782(m, p, aA)
	a = m.M
	aC = bx
	goto o
ae:
	ac = aS
	goto af
ag:
	aU = ac
	goto ah
ai:
	D = int64(uint64(aV-aW) >> 2)
	goto aj
ak:
	aY = D
	goto al
am:
	aZ = aY
	goto an
ap:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[52]))))
	by = Fn1780(m, W)
	a = m.M
	if by == 0 {
		goto ab
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[3]))))
	X = W * 12
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	bz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5])))
	if uint32(bz) <= uint32(A) {
		p = aB
		goto n
	}
	goto ac
G:
	aG = S
	goto H
}
func Fn640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, k, A, B, l, n, C, D, E, F, G, H, o, c, p int64
	var q, r, g, I, J, s, d, t, K, L, N, O int64
	var P, b, Q, R, u, v, S, T, h, e, U, V, W, w, X, Y int32
	var Z, aa, x, f int32
	var y, z, ab float64
	i = 0
	P = m.G0
	b = P - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q != 32 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	k = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	Fn807(m, b+176, b+112, b+96, -1793307432)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = *(*float64)(unsafe.Add(a, uint32(b)+176))
	n = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if n != 1 {
		goto f
	}
	if l != 1 {
		goto a
	}
	if base.F64_ne(z, y) != 0 {
		goto a
	}
	f = l2
e:
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 192
	return
a:
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	Fn641(m, b+144, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+144))
	e = h + base.I32_trunc_sat_f64_u(ab)
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(U) < 2 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(V) {
		goto h
	}
g:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
b:
	q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn1159(m, b+144, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Z != 0 {
		goto j
	}
i:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
c:
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	f = b + 176
	goto e
d:
	return
f:
	u = base.I32_wrap_i64(l)
	v = base.I32_wrap_i64(n)
	if v&-129 != 67 {
		goto k
	}
	if u&-129 == 67 {
		goto l
	}
k:
	if v != u {
		goto a
	}
	if base.I32_trunc_sat_f64_u(z) != base.I32_trunc_sat_f64_u(y) {
		goto a
	}
	f = l2
	goto e
l:
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	S = Fn1850(m, b+80, b+64)
	a = m.M
	if S != 0 {
		f = l2
		goto e
	}
	goto a
h:
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(h+W)+8))
	if c == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		w = b + 144
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
j:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+aa)))
	if d == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		x = b + 144
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
}
func Fn646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aq, ar, c, d, B, n, C, e, o, D, E, F, G, p, f, H int32
	var q, I, J, K, L, i, r, g, N, O, P, s, t, Q, R, S int32
	var T, U, u, V, j, W, as, X, v, k, at, Y, w, Z, aa, h int32
	var ab, ac, x, l, au, b, ad, ae, av, af, ag, ah, aw, ai, aj, ax int32
	var ak, al, ay, az, aA, am, aB, aC, y, aD, aE, aF, z, aG, aH, an int32
	var aI, aJ, aK int32
	var aL, aM, ao float64
	var aN, aO, aP, aQ, A, aR, aS, ap int64
	aq = 0
	ar = m.G0
	c = ar - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 5 {
		x = aq
		goto c
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = base.I32_trunc_sat_f64_u(aL)
	C = 2147483647
	if uint32(n) < uint32(C) {
		goto e
	}
	e = C
f:
	o = *(*int32)(unsafe.Add(a, uint32(d+n)))
	if B != 67 {
		goto g
	}
	D = 1
	E = o << (uint(D) % 32)
	if D <= E {
		goto h
	}
	h = 374761393
b:
	ab = (int32(uint32(h)>>15) ^ h) * -2048144777
	ac = (int32(uint32(ab)>>13) ^ ab) * -1028477379
	x = int32(uint32(ac)>>16) ^ ac
c:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aQ
	l = Fn502(m, c+16, c, x, l4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto i
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(aM)
	ad = d + b
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+6)))
	if av != 0 {
		goto j
	}
	af = d + ae + l*20
	*(*uint8)(unsafe.Add(a, uint32(af)+17)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(af)+8)) = ao
k:
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto a
	}
	if b == 0 {
		goto a
	}
	aw = 0
	ai = *(*int32)(unsafe.Add(a, _consts[13]))
	if ai == aw {
		goto a
	}
	aj = int32(uint32(b) >> 4)
	if uint32(b) < uint32(ai) {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, _consts[15]))
	ak = int32(uint32(b) >> 5)
	al = ax + ak&134217472 + ak&224
	aR = *(*int64)(unsafe.Add(a, uint32(al)))
	aS = *(*int64)(unsafe.Add(a, uint32(al)+16))
	if aR&(int64(1)<<(uint(base.I64_extend_i32_u(aj))%64))&(aS^-1) == 0 {
		goto m
	}
l:
	ay = *(*int32)(unsafe.Add(a, _consts[14]))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(b)>>9)))) = uint8(az)
m:
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aA+aj))))
	if am == 7 {
		goto a
	}
	if am == 246 {
		goto a
	}
	aB = 7
	aC = *(*int32)(unsafe.Add(a, _consts[48]))
	y = int32(uint32(b) >> 13)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+y))))
	switch aD + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	m.G0 = c + 32
	return
e:
	e = n
	goto f
g:
	u = e + o
	if o < 4 {
		v = 374761393
		k = e
		goto p
	}
	V = 374761393
	j = e
q:
	W = j + 4
	as = *(*int32)(unsafe.Add(a, uint32(d+4+j)))
	X = base.I32_rotl(as*-1028477379+V, int32(17)) * 668265263
	if j+8 <= u {
		V = X
		j = W
		goto q
	}
	v = X
	k = W
p:
	if u == k {
		w = v
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+k)+4))
	Y = -1
	w = base.I32_rotl(at&int32(int64(Y<<(uint((u-k)<<3)%32))^int64(Y))*-1028477379+v, int32(17)) * 668265263
r:
	Z = (int32(uint32(w)>>15) ^ w) * -2048144777
	aa = (int32(uint32(Z)>>13) ^ Z) * -1028477379
	x = int32(uint32(aa)>>16) ^ aa
	goto c
h:
	F = E + e
	G = 0
	p = G
	f = e + 2
	H = G
	q = 374761393
s:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d+f+2))))
	J = int32(int64(I&255<<(uint(p)%32)) | int64(H))
	K = p + 8
	if K != 32 {
		i = K
		r = J
		g = q
		goto t
	}
	L = 0
	i = L
	r = L
	g = base.I32_rotl(J*-1028477379+q, int32(17)) * 668265263
t:
	N = int32(uint32(I) >> 8)
	if N == 0 {
		s = i
		t = r
		goto u
	}
	O = int32(int64(N<<(uint(i)%32)) | int64(r))
	P = i + 8
	if P == 32 {
		goto v
	}
	s = P
	t = O
u:
	if F <= f {
		goto w
	}
	S = s
	T = t
	U = g
x:
	p = S
	f = f + 2
	H = T
	q = U
	goto s
w:
	if s == 0 {
		h = g
		goto b
	}
	h = base.I32_rotl(t*-1028477379+g, int32(17)) * 668265263
	goto b
v:
	Q = base.I32_rotl(O*-1028477379+g, int32(17)) * 668265263
	R = 0
	if f < F {
		S = R
		T = R
		U = Q
		goto x
	}
	h = Q
	goto b
i:
	return
j:
	ag = d + ae
	ah = l << 3
	*(*float64)(unsafe.Add(a, uint32(ag+ah+l&-8+8))) = ao
	*(*uint8)(unsafe.Add(a, uint32(ag+l+ah&-64))) = uint8(A)
	goto k
d:
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(b)>>4)))) = uint8(aB)
	goto a
o:
	if b&8191 != 0 {
		goto a
	}
	goto d
n:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[49]))
	z = aF + y*12
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if aG&8 == aE {
		an = y
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	an = aH
y:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	aJ = base.I32_rem_u_s(b-an<<13, aI)
	if aJ == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn647(m *base.Module) int32 {
	b := m.M
	var H, a, j, I, k, l, n, h, d, J, K, L, c, i, o, p int32
	var q, N, O, P, Q, R, S, T, U, V, r int32
	var s, t, u, v, w, W, x, y, z, e, A, X, Y, B, f, C int64
	var Z, aa, D, g, E, ab, ac, F, G, ad, ae, af, ag int64
	_ = S
	H = m.G0
	a = H - 464
	m.G0 = a
	j = *(*int32)(unsafe.Add(b, _consts[61]))
	if j != 0 {
		r = j
		goto b
	}
	I = *(*int32)(unsafe.Add(b, _consts[1]))
	k = int32(*(*uint8)(unsafe.Add(b, _consts[7])))
	l = 7
	n = int32(*(*uint16)(unsafe.Add(b, uint32(k<<1)+uint32(_consts[3]))))
	h = k * 12
	d = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[4])))
	J = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[5])))
	if uint32(J) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[4]))) = d + n
	K = *(*int32)(unsafe.Add(b, _consts[6]))
	*(*uint8)(unsafe.Add(b, uint32(K+int32(uint32(d)>>4)))) = uint8(l)
	c = d
d:
	i = I + c
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(i))) = 281474977103872
	o = c + 16
	p = 2147483647
	if uint32(o) < uint32(p) {
		goto e
	}
	q = p
f:
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(b, _consts[61])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = base.F64_convert_i32_u(c)
	s = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = s
	t = 4678175685582258176
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = t
	u = 7
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = v
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = w
	W = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = t
	Fn646(m, a+400, a+240, a+224, a+208, 10)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = 4676206460256911360
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = y
	z = 4678173486559002624
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = z
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = e
	A = 4678174586070630400
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	X = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Y
	Fn649(m, a+400, a+192, a+176, a+160, a+144, 3)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	B = 4644337115725824000
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = B
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	C = 4674608869861752832
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	Z = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aa
	Fn646(m, a+400, a+128, a+112, a+96, 10)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	D = 4644759328190889984
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = D
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	ab = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ac
	Fn646(m, a+400, a+80, a+64, a+48, 10)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4625196817309499392
	R = *(*int32)(unsafe.Add(b, _consts[62]))
	if R != 0 {
		goto g
	}
	S = Fn645(m)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = F
	G = 4678098719768313856
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = G
	ad = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ag
	*(*int64)(unsafe.Add(b, uint32(a))) = G
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = F
	Fn646(m, a+400, a+32, a+16, a, 10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, _consts[61]))
	r = V
b:
	m.G0 = a + 464
	return r
c:
	L = Fn1760(m, n, l)
	b = m.M
	c = L
	goto d
e:
	q = o
	goto f
a:
	return 0
}
func Fn652(m *base.Module) int32 {
	a := m.M
	var D, b, g, E, h, i, j, e, d, F, G, H, c, f, k, l int32
	var n, I, J, K, L, N, O, P, Q, R, o int32
	var p, q, r, s, t, S, u, v, w, x, T, U, y, z, A, V int64
	var W, X, Y, Z, B, C, aa, ab, ac, ad int64
	D = m.G0
	b = D - 400
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[63]))
	if g != 0 {
		o = g
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[3]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	if uint32(F) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))) = d + j
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = E + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474976907264
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[63])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	p = 4657548847445180416
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	q = 4678143799745052672
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	Fn646(m, b+384, b+192, b+176, b+160, 10)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = 4657584031817269248
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	w = 4678144899256680448
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn646(m, b+384, b+144, b+128, b+112, 10)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4625196817309499392
	K = *(*int32)(unsafe.Add(a, _consts[64]))
	if K != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = 1
	y = 4678096520745058304
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = y
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn797(m, b+384, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 4644477853214179328
	N = Fn652(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(N)
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	V = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	Fn498(m, b+320, b+80, b+64, b+48, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	C = 4678096520745058304
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn646(m, b+384, b+32, b+16, b, 10)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[63]))
	o = R
b:
	m.G0 = b + 400
	return o
c:
	H = Fn1760(m, j, i)
	a = m.M
	c = H
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn684(m *base.Module) int32 {
	a := m.M
	var F, b, g, G, h, i, j, e, d, H, I, J, c, f, k, l int32
	var n, K, L, N, O, P, Q, R, S, T, U, o int32
	var p, q, r, s, t, V, u, v, w, x, W, X, y, z, A, Y int64
	var Z, aa, ab, ac, B, C, ad, ae, af, ag, D, E, ah, ai, aj, ak int64
	F = m.G0
	b = F - 464
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[65]))
	if g != 0 {
		o = g
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[3]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	if uint32(H) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))) = d + j
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = G + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474977038336
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[65])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(c)
	p = 4676260336326672384
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	q = 4678885970093801472
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	V = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	Fn646(m, b+448, b+240, b+224, b+208, 10)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = 4657548847445180416
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	w = 4678887069605429248
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	W = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Fn646(m, b+448, b+192, b+176, b+160, 10)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4625196817309499392
	N = *(*int32)(unsafe.Add(a, _consts[67]))
	if N != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 1
	y = 4678118510977613824
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = y
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn797(m, b+448, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 4644477853214179328
	P = Fn684(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(P)
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	Y = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	Fn498(m, b+384, b+128, b+112, b+96, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	C = 4678118510977613824
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	Fn646(m, b+448, b+80, b+64, b+48, 10)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	D = 4674646253257097216
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn646(m, b+448, b+32, b+16, b, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[65]))
	o = U
b:
	m.G0 = b + 464
	return o
c:
	J = Fn1760(m, j, i)
	a = m.M
	c = J
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, E, F, G, f, d, h, H, I, J, K, L, p, N, O, P int64
	var Q, q, r, R, S, T, U int64
	var V, b, g, i, W, X, Y, Z, aa, s, t, u, e, ab, v, j int32
	var w, x, y, ac, k, ad, ae, af, z int32
	var ag, ah, ai, c, A, l, B, n, C, D float64
	_ = ab
	o = 0
	V = m.G0
	b = V - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*float64)(unsafe.Add(a, uint32(l0)))
	i = g + base.I32_trunc_sat_f64_u(ag)
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(g+Y)+4))
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if E != 1 {
		goto g
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = ah
h:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
j:
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = base.I32_trunc_sat_f64_u(n)
	e = base.I32_wrap_i64(f)
	ab = base.B2i32(e&-129 == 67)
	v = t
k:
	j = v & (W + -1)
	w = *(*int32)(unsafe.Add(a, uint32(g+X+j<<2)))
	switch w + 1 {
	case 0:
		goto b
	case 1:
		z = -1
		goto l
	default:
	}
	d = *(*int64)(unsafe.Add(a, uint32(g+Z+w<<3+-8)))
	if 18444492273895866367 < uint64(d) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
f:
	h = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	C = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if h != 1 {
		goto n
	}
	if f != 1 {
		goto c
	}
	if base.F64_ne(C, n) != 0 {
		goto c
	}
a:
	z = j
l:
	m.G0 = b + 176
	return z
g:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn489(m, b+144, b+128)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		ai = *(*float64)(unsafe.Add(a, uint32(b)+144))
		c = ai
		goto h
	}
	return 0
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		s = 0
		goto o
	}
	A = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), A)), c)
	if base.F64_lt(l, float64(0)) != 0 {
		goto p
	}
	B = l
q:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
o:
	t = s
	goto j
p:
	B = base.F64_add(l, A)
	goto q
b:
	v = j + 1
	goto k
m:
	if d&4398046511104 != 0 {
		x = b + 144
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto f
c:
	D = *(*float64)(unsafe.Add(a, uint32(b)+160))
	p = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if p != 1 {
		goto r
	}
	if f != 1 {
		goto d
	}
	if base.F64_ne(D, n) != 0 {
		goto d
	}
	goto a
n:
	y = base.I32_wrap_i64(h)
	if y&-129 != 67 {
		goto s
	}
	if e&-129 == 67 {
		goto t
	}
s:
	if y != e {
		goto c
	}
	if base.I32_trunc_sat_f64_u(C) != u {
		goto c
	}
	goto a
t:
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	ac = Fn1850(m, b+112, b+96)
	a = m.M
	if ac != 0 {
		goto a
	}
	goto c
d:
	q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	ae = Fn1863(m, b+48, b+32)
	a = m.M
	if ae&-3 != 0 {
		goto b
	}
	if f&4294967295 != 1 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	af = Fn1863(m, b+16, b)
	a = m.M
	if af&-3 != 0 {
		goto b
	}
	goto a
r:
	k = base.I32_wrap_i64(p)
	if k&-129 != 67 {
		goto u
	}
	if e&-129 == 67 {
		goto v
	}
u:
	if k != e {
		goto e
	}
	if base.I32_trunc_sat_f64_u(D) == u {
		goto a
	}
e:
	if k != 1 {
		goto b
	}
	goto d
v:
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	ad = Fn1850(m, b+80, b+64)
	a = m.M
	if ad != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, l, n, c, o, e, p, q, r, s, t, u, v, w, g, x int64
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, h, i int64
	var N, O, P, Q, j int64
	var R, a, S, T, k, U, V, W, X int32
	var Y, Z, f float64
	d = 0
	R = m.G0
	a = R - 304
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	l = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = n
	S = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if S != 5 {
		goto c
	}
	T = *(*int32)(unsafe.Add(b, _consts[1]))
	Y = *(*float64)(unsafe.Add(b, uint32(l2)))
	c = *(*int64)(unsafe.Add(b, uint32(T+base.I32_trunc_sat_f64_u(Y))))
	if 18444492273895866367 < uint64(c) {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = 4664506557025746944
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
e:
	p = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = q
	Fn694(m, a+288, a+176)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = s
f:
	t = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = w
	Fn739(m, a+208, a+160, a+144)
	b = m.M
	g = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	x = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = 4664515353118769152
	if g&4294967167 == 67 {
		goto g
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	Fn694(m, a+272, a+128)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	A = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	Fn739(m, a+224, a+112, a+96)
	b = m.M
h:
	E = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = F
c:
	G = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = H
	Fn797(m, a+224, a+80)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = L
	Fn1860(m, a+208, a+64, a+48)
	b = m.M
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = h
	i = 4644337115725824000
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = h
	N = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Q
	Fn498(m, a+288, a+32, a+16, a, 2)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(b, uint32(l0))) = j
	m.G0 = a + 304
	return
d:
	if c&4398046511104 == 0 {
		goto i
	}
	k = a + 288
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	o = *(*int64)(unsafe.Add(b, uint32(a)+296))
	Z = *(*float64)(unsafe.Add(b, uint32(a)+288))
	e = o
	f = Z
j:
	if base.I32_wrap_i64(e) != 0 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(f) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = 0
	goto h
i:
	e = int64(uint64(c)>>43) & 255
	f = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto j
b:
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = 4664506557025746944
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	if e&4294967167 == 67 {
		goto f
	}
	goto e
a:
	return
}
func Fn782(m *base.Module, l0 int32) {
	a := m.M
	var T, U, e, b, A, c, B, C, D, f, E, k, r, s, F, l int32
	var V, W, t, G, n, H, d, h, X, Y, I, u, J, o, v, K int32
	var i, Z, aa, w, p, L, N, x, O, P, Q, g, j, ab, ac, y int32
	var ad, ae int32
	var q, af, z float64
	var R, S int64
	_, _ = T, ad
	T = 0
	U = m.G0
	e = U - 32
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, _consts[70]))
	A = b + 1
	*(*int32)(unsafe.Add(a, _consts[70])) = A
	c = *(*int32)(unsafe.Add(a, _consts[71]))
	if c <= A {
		goto d
	}
	B = 0
	q = *(*float64)(unsafe.Add(a, _consts[72]))
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*float64)(unsafe.Add(a, _consts[73]))
	D = base.I32_trunc_sat_f64_u(af)
	f = C + D
	E = 1
	k = B
	r = f + b<<(uint(E)%32) + 6
	s = f + 5
	F = -1
	l = B
e:
	if base.F64_eq(q, float64(0)) != 0 {
		goto f
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	t = V
g:
	if uint32(t+-58) < 4294967286 {
		goto h
	}
	G = 2
	*(*int32)(unsafe.Add(a, _consts[70])) = b + l + G
	if k < 214748364 {
		goto i
	}
	n = k
j:
	H = l + 1
	if b-c+E+H != 0 {
		k = n
		r = r + G
		s = s + 1
		F = n
		l = H
		goto e
	}
	d = c
	h = n
k:
	if -1 < h {
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, _consts[70])) = b
	z = float64(0)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = e + 32
	return
m:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = R
	S = 4673749051768832000
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = R
	Fn749(m, y, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if c <= d {
		goto b
	}
	if base.F64_eq(q, float64(0)) != 0 {
		goto o
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(f+d<<1)+4)))
	I = X
p:
	if I != 44 {
		goto b
	}
	u = d + 1
	*(*int32)(unsafe.Add(a, _consts[70])) = u
	if c <= u {
		g = u
		j = -1
		goto c
	}
	J = 0
	o = J
	v = D + d<<1 + C + 6
	K = -1
	i = d + 2
q:
	if base.F64_eq(q, float64(0)) != 0 {
		goto r
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	w = Z
s:
	if uint32(w+-58) < 4294967286 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = i
	if o < 214748364 {
		goto u
	}
	p = o
v:
	L = 1
	N = i + L
	if J-c+N != L {
		o = p
		v = v + 2
		K = p
		i = N
		goto q
	}
	x = p
	O = c
w:
	P = -1
	if P < x {
		goto x
	}
	Q = P
y:
	g = O
	j = Q
c:
	if c <= g {
		goto z
	}
	if base.F64_eq(q, float64(0)) != 0 {
		goto A
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(f+g<<1)+4)))
	y = ab
B:
	if y == 125 {
		goto C
	}
z:
	*(*int32)(unsafe.Add(a, _consts[70])) = b
	z = float64(0)
	goto a
h:
	d = b + l + 1
	h = F
	goto k
f:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s+b))))
	t = W
	goto g
i:
	n = k*10 + t + -48
	goto j
b:
	g = d
	j = h
	goto c
o:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f+d)+4)))
	I = Y
	goto p
t:
	x = K
	O = i + -1
	goto w
r:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f+i+3))))
	w = aa
	goto s
u:
	p = o*10 + w + -48
	goto v
x:
	Q = x
	goto y
C:
	*(*int32)(unsafe.Add(a, _consts[70])) = g + 1
	if j == -1 {
		goto D
	}
	if j < h {
		goto m
	}
D:
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = j
	*(*int32)(unsafe.Add(a, _consts[75])) = h
	z = float64(1)
	goto a
A:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f+g)+4)))
	y = ac
	goto B
n:
	return
}
func Fn786(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, g, h, l, n, o, p, q, r, s, t, u, i, j, v, w int64
	var k, x, y, z, A, B, C, D, d, e, E, F, G, H, I, J int64
	var K, L int64
	var N, a, f, O, P, Q, R, S int32
	var T float64
	c = 0
	N = m.G0
	a = N - 336
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if f&-129 == 67 {
		goto b
	}
	if f < 6 {
		goto b
	}
	T = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(T) == 0) != 0 {
		goto b
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g
	h = 4674750706861735936
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = h
	l = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	Fn832(m, a+304, a+176, a+160)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+312))
	if o&4294967167 != 67 {
		goto d
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = q
e:
	t = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = u
	i = 4674752905884991488
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = j
	v = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	Fn832(m, a+240, a+128, a+112)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = k
	x = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = x
	if k&4294967167 != 67 {
		goto f
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = z
c:
	C = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = D
	d = 4674755104908247040
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	E = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = F
	Fn739(m, a+304, a+80, a+64)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	G = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = H
	Fn739(m, a+272, a+48, a+32)
	b = m.M
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
	Fn739(m, l0, a+16, a)
	b = m.M
	m.G0 = a + 336
	return
b:
	Fn1758(m, 42, 32816)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	r = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = s
	Fn694(m, a+240, a+144)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
f:
	A = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = B
	Fn694(m, a+240, a+96)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn792(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, u, k, d, l, v, w, x, y, z, A, B, C, n, D, o int64
	var E, F, G, H, I, J, K, L, N, O, P, Q, R, S int64
	var T, b, p, i, q, r, h, j, e, U, V, W, s, f, X, Y int32
	var Z, t, aa, ab, ac, ad int32
	var ae, c, af float64
	g = 0
	T = m.G0
	b = T - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch p + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4:
		goto i
	case 5:
		goto j
	default:
	}
	if p == 195 {
		goto e
	}
i:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn789(m, b+176, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
k:
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
b:
	m.G0 = b + 192
	return
e:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn584(m, b+176, b+128, b+112)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto k
j:
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.I32_trunc_sat_f64_u(ae)
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto f
	}
	h = base.I32_trunc_sat_f64_s(c)
l:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	e = j + i
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(U) <= uint32(h) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(V) <= uint32(h) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int64)(unsafe.Add(a, uint32(j+W+h<<3)))
	if u == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(i)
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	f = base.I32_trunc_sat_f64_u(c)
m:
	if 2147483646 < uint32(f) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(X) <= uint32(f) {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(f) < uint32(Y) {
		goto o
	}
n:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
c:
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
p:
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto b
f:
	if base.F64_lt(c, float64(0)) != 0 {
		goto q
	}
	q = 2147483647
r:
	if base.F64_ne(c, c) != 0 {
		goto s
	}
	r = q
t:
	h = r
	goto l
q:
	q = -2147483648
	goto r
s:
	r = 0
	goto t
d:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(i)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	Fn802(m, b+144, b+64)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.F64_eq(af, float64(0)) != 0 {
		goto u
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto b
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto v
	}
	s = 0
w:
	f = s
	goto m
v:
	s = -1
	goto w
h:
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn789(m, b+160, b+96, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto p
o:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(j+Z+f<<3)))
	if d == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		t = b + 144
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
a:
	return
u:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn789(m, l0, b+48, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, i, d, j, k, e, l, h, u, v, w, n, f, x, o int32
	var g, y, z, A int32
	var p, B, C, D, E, F, G, H, I, J, q, K, L, N, O, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var r int64
	var ag, c, s, ah float64
	t = m.G0
	b = t - 288
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 72 {
		goto i
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(ag)
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	e = base.I32_trunc_sat_f64_s(c)
j:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	h = l + d
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(u) <= uint32(e) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(v) <= uint32(e) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = *(*int64)(unsafe.Add(a, uint32(l+w+e<<3)))
	if B == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(d)
	if base.F64_gt(c, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto f
	}
	f = base.I32_trunc_sat_f64_u(c)
k:
	if 2147483646 < uint32(f) {
		goto g
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto g
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	Fn1834(m, d, f, b+128)
	a = m.M
a:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 288
	return
c:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	Fn794(m, b+256, b+96, b+80, b+64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	goto a
i:
	if 11 < uint32(i+-80) {
		goto c
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	Fn794(m, b+272, b+224, b+208, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto a
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto l
	}
	j = 2147483647
m:
	if base.F64_ne(c, c) != 0 {
		goto n
	}
	k = j
o:
	e = k
	goto j
l:
	j = -2147483648
	goto m
n:
	k = 0
	goto o
b:
	s = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = s
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn802(m, b+256, b+112)
	a = m.M
	if base.F64_le(c, float64(2.147483646e+09)) == 0 {
		goto c
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = s
	if base.F64_gt(c, float64(-1)) == 0 {
		goto p
	}
	g = base.I32_trunc_sat_f64_u(c)
q:
	if 2147483646 < uint32(g) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	Fn1834(m, d, g, b)
	a = m.M
	goto a
f:
	if base.F64_gt(c, float64(0)) != 0 {
		goto r
	}
	n = 0
s:
	f = n
	goto k
r:
	n = -1
	goto s
g:
	E = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	Fn794(m, b+256, b+176, b+160, b+144)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto a
	}
d:
	return
p:
	if base.F64_gt(c, float64(0)) != 0 {
		goto t
	}
	o = 0
u:
	g = o
	goto q
t:
	o = -1
	goto u
h:
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	Fn794(m, b+240, b+48, b+32, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn816(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, N, O, P, Q, R, S, T, U, s, V, W, X, Y, t, Z int64
	var aa, ab, ac, ad, u int64
	var ae, b, v, af, ag, ah, ai, i, aj, l, c, e, ak, al, am, an int32
	var ao, ap, aq, ar, as, w, x, g, at, y, z, A, au, av, f, B int32
	var n, aw, ax, ay, h, az, C, j, k, D, E, F, aA, G, H, aB int32
	var I, J, aC, aD, aE, K, aF, aG, o, aH, aI, aJ, p, aK, aL, L int32
	var aM, aN, aO int32
	var aP, aQ, aR, aS, q, d float64
	_ = ar
	r = 0
	ae = m.G0
	b = ae - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 7 {
		goto f
	}
	if v != 33 {
		goto j
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	Fn818(m, b+112, b+96, b+80)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.F64_ne(aP, float64(0)) != 0 {
		goto a
	}
	Fn1758(m, 42, 45832)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 144
	return
f:
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = base.I32_wrap_i64(s)
	if i < 6 {
		goto a
	}
	if i&-129 == 67 {
		goto a
	}
	aj = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(aQ)
	e = l + c
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ak&2 == aj {
		goto d
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	al = Fn663(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = Fn663(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if al == c {
		goto d
	}
	if an == base.I32_trunc_sat_f64_u(aR) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 1
d:
	if i != 36 {
		goto k
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn733(m, b+112, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
k:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aq&16 == 0 {
		goto l
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = as + 1
l:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if w != 0 {
		goto m
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = aS
g:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto h
	}
	F = base.I32_trunc_sat_f64_s(d)
n:
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	if c == 0 {
		goto a
	}
	aA = 0
	G = *(*int32)(unsafe.Add(a, _consts[13]))
	if G == aA {
		goto a
	}
	H = int32(uint32(c) >> 4)
	if uint32(c) < uint32(G) {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, _consts[15]))
	I = int32(uint32(c) >> 5)
	J = aB + I&134217472 + I&224
	ac = *(*int64)(unsafe.Add(a, uint32(J)))
	ad = *(*int64)(unsafe.Add(a, uint32(J)+16))
	if ac&(int64(1)<<(uint(base.I64_extend_i32_u(H))%64))&(ad^-1) == 0 {
		goto p
	}
o:
	aC = *(*int32)(unsafe.Add(a, _consts[14]))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(c)>>9)))) = uint8(aD)
p:
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aE+H))))
	if K == 7 {
		goto a
	}
	if K == 246 {
		goto a
	}
	aF = 7
	aG = *(*int32)(unsafe.Add(a, _consts[48]))
	o = int32(uint32(c) >> 13)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+o))))
	switch aH + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
c:
	goto a
j:
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	Fn797(m, b+112, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = U
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai != 7 {
		goto a
	}
	goto f
b:
	return
m:
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	if i == 7 {
		goto s
	}
	x = 3
t:
	g = Fn819(m, x, b+32, base.I32_trunc_sat_f64_u(q), 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	y = 0
	z = base.B2i32(g == y)
	A = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if A == y {
		j = g
		k = z
		goto e
	}
	if g == 0 {
		j = g
		k = z
		goto e
	}
	au = *(*int32)(unsafe.Add(a, _consts[76]))
	av = *(*int32)(unsafe.Add(a, uint32(l+au+w*24)+8))
	f = l + av + 8
	B = g
	n = 1
u:
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(aw)
	t = int64(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	Z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	h = Fn819(m, B, b+16, ay, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	C = base.B2i32(h == 0)
	if uint32(A) <= uint32(n) {
		j = h
		k = C
		goto e
	}
	if h != 0 {
		f = f + 12
		B = h
		n = n + 1
		goto u
	}
	j = h
	k = C
e:
	if k == 0 {
		goto v
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn503(m, b+112, b)
	a = m.M
	d = q
	goto g
s:
	x = 2
	goto t
v:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(j)
	d = q
	goto g
h:
	if base.F64_lt(d, float64(0)) != 0 {
		goto w
	}
	D = 2147483647
x:
	if base.F64_ne(d, d) != 0 {
		goto y
	}
	E = D
z:
	F = E
	goto n
w:
	D = -2147483648
	goto x
y:
	E = 0
	goto z
i:
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(c)>>4)))) = uint8(aF)
	goto c
r:
	if c&8191 != 0 {
		goto c
	}
	goto i
q:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[49]))
	p = aJ + o*12
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if aK&8 == aI {
		L = o
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	L = aL
A:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	aN = base.I32_rem_u_s(c-L<<13, aM)
	if aN == 0 {
		goto i
	}
	goto c
	goto c
}
func Fn823(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, b, V, k, s, W, l, X, Y, Z, f, aa, t, ab, ac, c int32
	var d, ad, ae, af, n, u, g, o, v, ag, w, ah, ai, x, y, z int32
	var h, A, aj, ak, al, p, B, am, C, an, D, ao, E, F int32
	var ap, aq, i, ar, as, G, at, au, q, av, aw, H, ax, ay, az, I int64
	var aA, aB, J int64
	var K, L, N, O, P, r, aC, j, Q, R, S, T, e float64
	U = m.G0
	b = U - 160
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, _consts[47]))
	if V != 0 {
		e = float64(0)
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	Fn993(m, b+144, b+96)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if i == 0 {
		goto c
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+144))
	k = base.I32_trunc_sat_f64_u(K)
	if i != 7 {
		goto h
	}
	if k == 0 {
		goto c
	}
h:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	s = base.I32_wrap_i64(i)
	if s == 7 {
		t = k
		goto g
	}
	if s != 33 {
		goto i
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	Fn501(m, b+144, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(G+-1) {
		goto j
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+144))
	N = float64(0)
	j = base.F64_convert_i32_u(base.F64_gt(L, N) | base.F64_lt(L, N) ^ 1)
e:
	Q = float64(0)
	if base.F64_ne(j, Q) != 0 {
		e = Q
		goto a
	}
k:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + k
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if ad != 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	n = ae
m:
	if n < 1 {
		goto c
	}
	u = d + 12
	g = 0
	o = c + 8
n:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if v != 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	w = c + ag + g*20
	y = w + 18
	z = w
p:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(h)
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	R = base.F64_convert_i32_s(A)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = R
	if h == 5 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	S = float64(0)
	aj = Fn609(m, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	if aj != -1 {
		e = S
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[76]))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if p != 0 {
		goto q
	}
	B = u
r:
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	if p != 0 {
		goto s
	}
	C = 20
t:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+am+g*C+16))))
	if an&8 != 0 {
		goto b
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	aA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	J = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	D = Fn1863(m, b+16, b)
	a = m.M
	if D != 2 {
		E = D
		goto u
	}
	if 1 < uint32((h+-1)&255) {
		goto b
	}
	if h == 2 {
		goto v
	}
	T = R
w:
	if base.F64_ne(T, float64(0)) != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+304))
	E = base.B2i32(ao == 0)
u:
	if E != 0 {
		e = S
		goto a
	}
b:
	F = g + 1
	if n != F {
		g = F
		o = o + 12
		goto n
	}
c:
	e = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 160
	return
g:
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+t)+4)))
	j = base.F64_convert_i32_u(ac & 1)
	goto e
i:
	av = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	Fn797(m, b+128, b+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	ax = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	if base.I32_wrap_i64(H) != 7 {
		goto k
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+112))
	t = base.I32_trunc_sat_f64_u(aC)
	goto g
d:
	return
j:
	if base.B2i32(G == 0) != 0 {
		j = base.F64_convert_i32_u(int32(1))
		goto e
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	l = b + 64
	q = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if q != 1 {
		goto x
	}
	O = *(*float64)(unsafe.Add(a, uint32(l)))
	P = float64(0)
	f = base.F64_gt(O, P) | base.F64_lt(O, P)
f:
	j = base.F64_convert_i32_u(base.B2i32(f == 0))
	goto e
x:
	r = *(*float64)(unsafe.Add(a, uint32(l)))
	if q&-129 == 67 {
		X = 0
		Y = *(*int32)(unsafe.Add(a, _consts[1]))
		Z = *(*int32)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(r))))
		f = base.B2i32(Z != X)
		goto f
	}
	if q == 4 {
		f = base.F64_ne(r, float64(0))
		goto f
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(r) != 0)
	goto f
l:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	n = af
	goto m
o:
	ah = *(*int32)(unsafe.Add(a, _consts[76]))
	ai = *(*int32)(unsafe.Add(a, uint32(c+ah+v*24)+8))
	x = o + ai
	y = x + 9
	z = x
	goto p
q:
	B = c + al + p*24 + 8
	goto r
s:
	C = 12
	goto t
v:
	T = base.F64_convert_i32_u(A)
	goto w
}
func Fn825(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, af, ag, z, A, ah, ai, B, aj, ak, al, am, an, ao int64
	var ap, b, C, d, c, D, aq, ar, i, E, F, G, H, p, q, I int32
	var as, J, at, au, K, L, N, r, av, O, aw, ax, s, P, ay, Q int32
	var az, aA, R, aB, aC, j, S, t, u, T, U, aD, V, aE, aF, W int32
	var X, Y, aG, aH, aI, aJ, Z, aa, ab, f, ac, k, v, w, x, ad int32
	var ae, aK, aL, y int32
	var l, aM, g, h, n, e, aN float64
	o = 0
	ap = m.G0
	b = ap - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	Fn993(m, b+112, b+64)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if z == o {
		e = l
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+112))
	C = base.I32_trunc_sat_f64_u(aM)
	if z != 7 {
		goto g
	}
	if C == 0 {
		e = l
		goto a
	}
g:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + C
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if D != 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	i = aq
i:
	E = i + -1
	if E < 0 {
		n = l
		R = D
		goto j
	}
	F = 12
	G = c + F
	H = i
	g = l
	p = i*F + d + -4
	q = E
k:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if I != 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	J = d + as + q*20
	L = J
	N = J + 18
m:
	r = H + -1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	av = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_s(av)
	if A == 5 {
		h = g
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	O = Fn609(m, b+48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	if base.F64_le(g, base.F64_convert_i32_s(O)) == 0 {
		h = g
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[76]))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if s != 0 {
		goto n
	}
	P = G
o:
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	if s != 0 {
		goto p
	}
	Q = 20
q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d+ay+Q*r+16))))
	if az&2 != 0 {
		h = g
		goto b
	}
	h = base.F64_convert_i32_s(O + 1)
b:
	if 0 < r {
		H = r
		g = h
		p = p + -12
		q = q + -1
		goto k
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	n = h
	R = aA
j:
	if R&65535 != 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	j = aB
s:
	S = j + -1
	if S < 0 {
		e = n
		goto a
	}
	t = j*12 + d + -4
	u = S
	T = j
t:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if U != 0 {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = d + aD + u*20
	X = V
	Y = V + 18
v:
	B = int64(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	aG = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_s(aG)
	if B == 5 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	aH = Fn609(m, b+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	if base.F64_le(n, base.F64_convert_i32_s(aH)) == 0 {
		goto d
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn803(m, b+80, b+16, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
d:
	Z = -1
	aa = T + Z
	if 0 < aa {
		t = t + -12
		u = u + Z
		T = aa
		goto t
	}
	e = n
a:
	aN = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(e, float64(-1)) == 0 {
		goto e
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto e
	}
	f = base.I32_trunc_sat_f64_u(e)
w:
	ac = base.I32_trunc_sat_f64_u(aN)
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	v = k + ac
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(w) <= uint32(f) {
		y = k
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(x) <= uint32(f) {
		y = k
		goto f
	}
	if uint32(w) < uint32(x) {
		goto x
	}
	ad = x
y:
	ae = (ad - f) << 3
	if ae == 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	base.MemoryFill(m, k+aK+f<<3, int32(0), ae)
z:
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	y = aL
f:
	*(*int32)(unsafe.Add(a, uint32(y+ac))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 128
	return
h:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	i = ar
	goto i
l:
	at = *(*int32)(unsafe.Add(a, _consts[76]))
	au = *(*int32)(unsafe.Add(a, uint32(d+at+I*24)+8))
	K = p + au
	L = K
	N = K + 9
	goto m
c:
	return
n:
	P = d + ax + s*24 + 8
	goto o
p:
	Q = 12
	goto q
r:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	j = aC
	goto s
u:
	aE = *(*int32)(unsafe.Add(a, _consts[76]))
	aF = *(*int32)(unsafe.Add(a, uint32(d+aE+U*24)+8))
	W = t + aF
	X = W
	Y = W + 9
	goto v
e:
	if base.F64_gt(e, float64(0)) != 0 {
		goto A
	}
	ab = 0
B:
	f = ab
	goto w
A:
	ab = -1
	goto B
x:
	ad = w
	goto y
}
func Fn826(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, b, f, R, u, S, T, U, V, W, X, v, w, Y, x, Z int32
	var aa, g, ab, ac, ad, ae, y, af, ag, c, z, A, i, h, j, ah int32
	var ai, k, aj, ak, l, n, o, B, C, al, am, D, an, E, ao, F int32
	var ap, aq, ar, G, as, at, H, au, av, d int32
	var I, aw, ax, J, ay, K, p, az, aA, L, aB, N float64
	var q, aC, aD, aE, aF, aG, aH, aI, r, O, P, e, aJ, aK, aL, aM int64
	var aN, aO, aP, s, aQ, t int64
	_ = Z
	Q = m.G0
	b = Q - 128
	m.G0 = b
	I = *(*float64)(unsafe.Add(a, uint32(l0)))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	f = base.I32_wrap_i64(q)
	if f == 7 {
		goto h
	}
	g = 0
c:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	aC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	if f == 7 {
		goto e
	}
	if f != 33 {
		goto i
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn799(m, b+96, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+96))
	J = aw
	r = aF
j:
	if base.I32_wrap_i64(r) != 0 {
		K = J
		P = r
		goto k
	}
l:
	Fn714(m, b+64, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto f
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+64))
	K = ay
	P = O
k:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	p = K
	e = P
m:
	z = base.I32_trunc_sat_f64_u(p)
	if e != 7 {
		goto n
	}
	if z == 0 {
		goto f
	}
n:
	A = 1
	i = base.I32_wrap_i64(e)
	if i != 7 {
		d = A
		goto b
	}
	h = c + z
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if j != 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	k = ah
p:
	if k < 1 {
		goto q
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[76]))
	l = c + 17
	n = c + 16
	o = aj
	B = k
r:
	if j != 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n+C))))
	if al&4 == 0 {
		goto g
	}
	E = c + C + o*20 + 18
t:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ao != 5 {
		d = A
		goto b
	}
g:
	F = B + -1
	if F != 0 {
		l = l + 12
		n = n + 20
		o = o + 1
		B = F
		goto r
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	if i == 7 {
		goto d
	}
	if i != 33 {
		goto u
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	Fn799(m, b+96, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	az = *(*float64)(unsafe.Add(a, uint32(b)+96))
	L = az
	s = aM
v:
	if base.I32_wrap_i64(s) != 0 {
		N = L
		t = s
		goto w
	}
x:
	Fn714(m, b+112, 7)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	aB = *(*float64)(unsafe.Add(a, uint32(b)+112))
	N = aB
	t = aQ
w:
	if t != 0 {
		p = N
		e = t
		goto m
	}
f:
	H = 0
	if g == H {
		d = H
		goto b
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[77])) = av
	d = au
b:
	m.G0 = b + 128
	return d
h:
	R = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(I))+5)))
	if S != 0 {
		g = R
		goto c
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[77]))
	V = *(*int32)(unsafe.Add(a, _consts[46]))
	if U == V {
		d = T
		goto b
	}
	W = Fn663(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = u + W
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if w&16 != 0 {
		g = 1
		goto c
	}
	Y = w | 16
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(Y)
	x = 1
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = aa + x
	g = x
	goto c
a:
	return 0
e:
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+112))
	y = ae + base.I32_trunc_sat_f64_u(ax)
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	af = *(*int32)(unsafe.Add(a, uint32(y)+8))
	J = base.F64_convert_i32_s(af)
	r = aI
	goto j
i:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	Fn797(m, b+112, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ad != 7 {
		goto l
	}
	goto e
o:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	k = ai
	goto p
s:
	am = *(*int32)(unsafe.Add(a, uint32(c+ak+j*24)+8))
	D = l + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(D+-1))))
	if an&4 == 0 {
		goto g
	}
	E = D
	goto t
d:
	aA = *(*float64)(unsafe.Add(a, uint32(b)+112))
	G = c + base.I32_trunc_sat_f64_u(aA)
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	as = *(*int32)(unsafe.Add(a, uint32(G)+8))
	L = base.F64_convert_i32_s(as)
	s = aP
	goto v
u:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	Fn797(m, b+112, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ar != 7 {
		goto x
	}
	goto d
	goto d
}
func Fn830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, O, P, Q, R, S, T, U, V, W, X, Y, Z, j, t, aa int64
	var ab int64
	var ac, b, u, ad, v, w, ae, af, x, ag, ah, k, l, ai, aj, ak int32
	var c, y, e, d, z, al, am, an, n, f, ao, ap, A, B, C, D int32
	var E, g, aq, o, p, ar, F, G, as, h, H, at, I, J, au, i int32
	var av, q, K, aw, L, N, ax int32
	var ay, az, r float64
	s = 0
	ac = m.G0
	b = ac - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	u = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ad != 7 {
		k = u
		l = u
		goto c
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = base.I32_trunc_sat_f64_u(ay)
	if v != 0 {
		goto e
	}
	w = 1
	k = w
	l = w
c:
	if l6 == 0 {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn810(m, l0, b+112, b+96, b+80, l4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto g
	}
h:
	if k != 0 {
		goto a
	}
	ak = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	az = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = base.I32_trunc_sat_f64_u(az)
	e = c + y
	d = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if d == ak {
		goto a
	}
	if y == 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(j) != 5 {
		goto i
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if z == 0 {
		goto a
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[76]))
	an = *(*int32)(unsafe.Add(a, uint32(c+am+d*24)+8))
	n = al
	f = an + c + 17
j:
	ao = *(*int32)(unsafe.Add(a, uint32(f+-5)))
	if ao != base.I32_trunc_sat_f64_u(r) {
		goto k
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ap&255 == 5 {
		goto l
	}
k:
	A = n + 1
	if z != A {
		n = A
		f = f + 12
		goto j
	}
a:
	m.G0 = b + 160
	return
e:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	x = af + v
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(x)+6)))
	k = base.B2i32(ah == ae)
	l = ag + 1
	goto c
f:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn725(m, l0, b+64, b+48, b+32, l4)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		goto h
	}
g:
	return
b:
	if i == l {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[76]))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if q != 0 {
		goto m
	}
	K = e + 12
n:
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	L = i + -1
	if q != 0 {
		goto o
	}
	N = 20
p:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c+aw+L*N+16))))
	if ax&9 != 8 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+l5+d<<2&28))) = L | d<<16
	goto a
l:
	i = n + 1
	goto b
i:
	if d == 1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[76]))
	C = d * 24
	D = B + C
	E = c + D
	g = int32(*(*uint16)(unsafe.Add(a, uint32(E)+6)))
	if 11 < uint32(g) {
		goto q
	}
	if g == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	o = 0
	p = c + aq + 8
r:
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if ar == l4 {
		goto s
	}
	F = o + 1
	if g != F {
		o = F
		p = p + 12
		goto r
	}
	goto a
d:
	at = *(*int32)(unsafe.Add(a, uint32(c+H+C)+8))
	I = c + at + h*12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == base.I32_trunc_sat_f64_u(r) {
		i = h
		goto b
	}
	t = int64(*(*uint8)(unsafe.Add(a, uint32(I+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(J)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	aa = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	au = Fn1850(m, b+16, b)
	a = m.M
	if au != 0 {
		i = h
		goto b
	}
	goto a
s:
	h = o + 1
	H = B
	goto d
q:
	G = Fn942(m, D, g, l4)
	a = m.M
	if G == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[76]))
	h = G
	H = as
	goto d
m:
	K = c + av + q*24 + 8
	goto n
o:
	N = 12
	goto p
}
func Fn878(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, O, P, d, v, Q, R, S, w, T, U, V, W, X, x, Y int64
	var Z, aa, y, ab, ac, ad, ae, af, ag int64
	var ah, b, h, z, ai, A, B, i, k, l, C, n, o, D, aj, E int32
	var F, r, p, ak, al, am, an, e, G, H, q, I, J, s, c, K int32
	var f, ao, ap, aq, L, ar, as, at, N, t, au int32
	var av, g, u float64
	j = 0
	ah = m.G0
	b = ah - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h&-129 == 67 {
		goto c
	}
	if h < 6 {
		goto c
	}
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = base.I32_trunc_sat_f64_u(av)
	if base.B2i32(h == 7)&base.B2i32(z == 0) != 0 {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Fn790(m, b+208, b+112)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto e
	}
	i = base.I32_trunc_sat_f64_s(g)
k:
	k = 0
	if k < i {
		goto l
	}
	l = k
m:
	C = 4
	if C < l {
		goto n
	}
	n = C
o:
	if 16777217 <= l {
		goto p
	}
	o = n << 3
	D = o + 16
	if uint32(D) < 8193 {
		goto q
	}
	aj = Fn1760(m, D, 72)
	a = m.M
	e = aj
f:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	q = H + e
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	I = e + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	if o == G {
		goto r
	}
	base.MemoryFill(m, H+I, int32(0), o)
r:
	if i < 1 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	s = J + z
	c = k
t:
	switch h + -67 {
	case 0:
		goto g
	case 1, 2, 3, 4:
		goto u
	case 5:
		goto v
	default:
	}
	if h == 195 {
		goto g
	}
u:
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(c)
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	V = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn789(m, b+208, b+32, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
h:
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn1842(m, b+208, e, b)
	a = m.M
	N = c + 1
	if N < c {
		goto w
	}
	t = N
x:
	if t < i {
		c = t
		goto t
	}
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	m.G0 = b + 224
	return
c:
	Fn1758(m, 42, 5296)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	if base.F64_lt(g, float64(0)) != 0 {
		goto y
	}
	A = 2147483647
z:
	if base.F64_ne(g, g) != 0 {
		goto A
	}
	B = A
B:
	i = B
	goto k
y:
	A = -2147483648
	goto z
A:
	B = 0
	goto B
l:
	l = i
	goto m
n:
	n = l
	goto o
p:
	Fn1827(m, base.I64_extend_i32_u(n))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+23)>>3))+uint32(_consts[52]))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[3]))))
	r = E * 12
	p = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	if !(uint32(ak) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = p + F
		al = *(*int32)(unsafe.Add(a, _consts[6]))
		am = 72
		*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(p)>>4)))) = uint8(am)
		e = p
		goto f
	}
	an = Fn1760(m, F, 72)
	a = m.M
	e = an
	goto f
i:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	goto h
b:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	goto i
d:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	goto b
g:
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(c)
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	Fn584(m, b+192, b+96, b+80)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
v:
	u = base.F64_convert_i32_s(c)
	if -1 < c {
		f = c
		goto C
	}
	if base.F64_gt(u, float64(0)) != 0 {
		goto D
	}
	K = 0
E:
	f = K
C:
	if 2147483646 < uint32(f) {
		goto j
	}
	if base.F64_ne(u, base.F64_convert_i32_u(f)) != 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(ao) <= uint32(f) {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(ap) <= uint32(f) {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = *(*int64)(unsafe.Add(a, uint32(J+aq+f<<3)))
	if d == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(d) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	goto b
D:
	K = -1
	goto E
j:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = u
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	Fn789(m, b+176, b+64, b+48)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto i
F:
	if d&4398046511104 != 0 {
		L = b + 208
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
w:
	t = 2147483647
	goto x
}
func Fn894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, b, o, ad, ae, af, i, j, ag, p, ah, ai, aj, k, ak, q int32
	var B, al, am, an, C, D, E, r, l, ao, ap, aq, s, t, ar, as int32
	var at, n, au, u, F, av int32
	var G, aw, ax, v, H, I, ay, az, w, g, J, K, aA, aB, aC, aD int64
	var aE, aF, L, N, aG, aH, x, h, O, P, aI, aJ, aK, aL, aM, aN int64
	var c int64
	var Q, R, S, T, y, e, U, V, W, X, z, aO, aP, f, Y, Z float64
	var aa, ab, A, aQ, aR, d float64
	ac = m.G0
	b = ac - 240
	m.G0 = b
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(G+-1) {
		goto i
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l3)))
	R = float64(0)
	j = base.F64_gt(Q, R) | base.F64_lt(Q, R)
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag != 0 {
		goto j
	}
	e = base.F64_convert_i32_s(j)
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(H+-1) {
		goto k
	}
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto g
	}
	c = 2
	d = e
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 240
	return
i:
	if base.B2i32(G == 0) != 0 {
		j = 0
		goto f
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	o = b + 160
	v = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if v != 1 {
		goto l
	}
	S = *(*float64)(unsafe.Add(a, uint32(o)))
	T = float64(0)
	i = base.F64_gt(S, T) | base.F64_lt(S, T)
c:
	j = i
	goto f
l:
	y = *(*float64)(unsafe.Add(a, uint32(o)))
	if v&-129 == 67 {
		ad = 0
		ae = *(*int32)(unsafe.Add(a, _consts[1]))
		af = *(*int32)(unsafe.Add(a, uint32(ae+base.I32_trunc_sat_f64_u(y))))
		i = base.B2i32(af != ad)
		goto c
	}
	if v == 4 {
		i = base.F64_ne(y, float64(0))
		goto c
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(y) != 0)
	goto c
j:
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	an = 1
	C = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	D = 34
	E = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(an)%32))+uint32(_consts[3]))))
	r = C * 12
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	if uint32(ao) <= uint32(l) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = l + E
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(l)>>4)))) = uint8(D)
	s = l
n:
	*(*int64)(unsafe.Add(a, uint32(am+s))) = base.I64_extend_i32_u(j) | -2234207627640832
	f = base.F64_convert_i32_u(s)
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(L+-1) {
		goto o
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto h
	}
	c = 34
	d = f
	goto a
g:
	g = 2
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aO) == 57216 {
		c = g
		d = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = e
	J = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn807(m, b+224, b+48, b+32, 132808088)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if q&-129 == 67 {
		c = g
		d = e
		goto a
	}
	if q < 6 {
		c = g
		d = e
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+224))
	B = 0
	if base.B2i32(q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aP) != B) == B {
		c = g
		d = e
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	Fn816(m, b+192, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	c = g
	d = e
	goto a
k:
	I = 2
	if H == 0 {
		c = I
		d = e
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	p = b + 64
	w = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if w != 1 {
		goto p
	}
	W = *(*float64)(unsafe.Add(a, uint32(p)))
	X = float64(0)
	k = base.F64_gt(W, X) | base.F64_lt(W, X)
d:
	if k == 0 {
		c = I
		d = e
		goto a
	}
	goto g
p:
	z = *(*float64)(unsafe.Add(a, uint32(p)))
	if w&-129 == 67 {
		ah = 0
		ai = *(*int32)(unsafe.Add(a, _consts[1]))
		aj = *(*int32)(unsafe.Add(a, uint32(ai+base.I32_trunc_sat_f64_u(z))))
		k = base.B2i32(aj != ah)
		goto d
	}
	if w == 4 {
		k = base.F64_ne(z, float64(0))
		goto d
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(z) != 0)
	goto d
b:
	return
m:
	aq = Fn1760(m, E, D)
	a = m.M
	s = aq
	goto n
h:
	h = 34
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aQ) == 57216 {
		c = h
		d = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 34
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f
	O = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Fn807(m, b+224, b+128, b+112, 132808088)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if u&-129 == 67 {
		c = h
		d = f
		goto a
	}
	if u < 6 {
		c = h
		d = f
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+224))
	F = 0
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aR) != F) == F {
		c = h
		d = f
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	Fn816(m, b+192, b+96, b+80)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	c = h
	d = f
	goto a
o:
	N = 34
	if L == 0 {
		c = N
		d = f
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	t = b + 144
	x = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if x != 1 {
		goto q
	}
	aa = *(*float64)(unsafe.Add(a, uint32(t)))
	ab = float64(0)
	n = base.F64_gt(aa, ab) | base.F64_lt(aa, ab)
e:
	if n == 0 {
		c = N
		d = f
		goto a
	}
	goto h
q:
	A = *(*float64)(unsafe.Add(a, uint32(t)))
	if x&-129 == 67 {
		ar = 0
		as = *(*int32)(unsafe.Add(a, _consts[1]))
		at = *(*int32)(unsafe.Add(a, uint32(as+base.I32_trunc_sat_f64_u(A))))
		n = base.B2i32(at != ar)
		goto e
	}
	if x == 4 {
		n = base.F64_ne(A, float64(0))
		goto e
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(A) != 0)
	goto e
}
func Fn938(m *base.Module, l0 int32) {
	a := m.M
	var z, b, d, l, n, o, j, g, A, B, C, h, c, D, p, E int32
	var F, q, r, s, G, t, H, u, I, J int32
	var v, e, f, w, x, K, L, i, y, N int64
	var k float64
	z = m.G0
	b = z - 144
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	n = 7
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[3]))))
	j = l * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	A = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	if uint32(A) <= uint32(g) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4]))) = g + o
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(B+int32(uint32(g)>>4)))) = uint8(n)
	h = g
c:
	c = d + h
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	p = 16
	*(*int32)(unsafe.Add(a, uint32(c)+2)) = p
	e = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = 33686018
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = e
	F = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(F)
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = e
	q = h + p
	r = 2147483647
	if uint32(q) < uint32(r) {
		goto d
	}
	s = r
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 7
	k = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = k
	G = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(G)
	t = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+90)) = 33686018
	*(*uint16)(unsafe.Add(a, uint32(c)+94)) = uint16(t)
	f = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = f
	H = 16
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(H)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	if u != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[81]))) = -536561674311456
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))) = -536561674311264
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))) = -536561674311280
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[84]))) = -536561674311296
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[85]))) = -536561674311304
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))) = -536561674311552
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))) = -536561674311320
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[88]))) = -536561674311328
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[89]))) = -536561674311352
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[90]))) = -536561674311368
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[91]))) = -536561674311384
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[92]))) = -536561674311392
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[93]))) = -536561674311400
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[94]))) = -536561674311416
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[95]))) = -536561674311432
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[96]))) = -536561674311440
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97]))) = 16
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[98]))) = 4507138680422416
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = 4697257881681002496
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	K = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn721(m, b+80, b+48, 1049312, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = k
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	N = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	Fn816(m, b+80, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 144
	return
b:
	C = Fn1760(m, o, n)
	a = m.M
	h = C
	goto c
d:
	s = q
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(u)
	goto g
a:
	return
}
func Fn985(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, az, aA, D, E, F, G, H, j, I, J, aB, aC, aD, aE, aF int64
	var K, L, N, O, P, k, Q, R, aG, aH, aI, aJ, aK, S, T, U int64
	var V, W, l, X, Y, aL, aM, aN, n, Z, aa, aO, aP, aQ, aR int64
	var aS, b, o, f, v, ab, ac, ad, w, p, aT, aU, aV, g, q, ae int32
	var aW, af, aX, x, ag, ah, aY, aZ, ai, a0, a1, aj, ak, al, y, r int32
	var a2, a3, a4, h, s, am, a5, an, a6, z, ao, ap, a7, a8, aq, a9 int32
	var ar, as, at, A, t, ba, bb, bc, i, u, au, bd, av, be, B, aw int32
	var ax, bf, bg, ay, bh, bi int32
	var bj, c, d, e, bk, bl float64
	C = 0
	aS = m.G0
	b = aS - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	f = o + l1
	bj = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bj
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = base.I64_extend_i32_u(v)
	switch v + -67 {
	case 0:
		goto l
	case 1, 2, 3, 4:
		goto m
	case 5:
		goto n
	default:
	}
	if v == 195 {
		goto o
	}
m:
	Fn1758(m, 42, 33544)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bk = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = bk
	bl = *(*float64)(unsafe.Add(a, uint32(f)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = bl
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	aO = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn1703(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.G0 = b + 336
	return
o:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	as = 72
	at = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[3]))))
	A = ar * 12
	t = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	ba = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if uint32(ba) <= uint32(t) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4]))) = t + at
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bb+int32(uint32(t)>>4)))) = uint8(as)
	i = t
q:
	u = o + i
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	au = b + 192
	e = *(*float64)(unsafe.Add(a, uint32(au)))
	S = *(*int64)(unsafe.Add(a, uint32(au)+8))
	T = S + -1
	if 3 < uint64(T) {
		goto c
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	U = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(U) {
		goto s
	}
	V = U
t:
	l = V
f:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = bg + i
	*(*int32)(unsafe.Add(a, uint32(ay))) = 1
	if l == 0 {
		goto u
	}
	X = l
v:
	*(*int64)(unsafe.Add(a, uint32(ay+bf)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(i)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	aL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	Fn738(m, b+304, b+176, b+160)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
l:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ak = 72
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[3]))))
	y = aj * 12
	r = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	if uint32(a2) <= uint32(r) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4]))) = r + al
	a3 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(r)>>4)))) = uint8(ak)
	h = r
x:
	s = o + h
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	am = b + 96
	d = *(*float64)(unsafe.Add(a, uint32(am)))
	K = *(*int64)(unsafe.Add(a, uint32(am)+8))
	L = K + -1
	if 3 < uint64(L) {
		goto d
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto y
	}
	N = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(N) {
		goto z
	}
	O = N
A:
	k = O
g:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = a8 + h
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	if k == 0 {
		goto B
	}
	Q = k
C:
	*(*int64)(unsafe.Add(a, uint32(aq+a7)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(h)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	aG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn626(m, b+304, b+80, b+64)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
n:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ac = 72
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[3]))))
	w = ab * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	aT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	if uint32(aT) <= uint32(p) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4]))) = p + ad
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(p)>>4)))) = uint8(ac)
	g = p
E:
	q = o + g
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	ae = b + 144
	c = *(*float64)(unsafe.Add(a, uint32(ae)))
	D = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	E = D + -1
	if 3 < uint64(E) {
		goto e
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto F
	}
	F = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(F) {
		goto G
	}
	G = F
H:
	j = G
h:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = aZ + g
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
	if j == 0 {
		goto I
	}
	I = j
J:
	*(*int64)(unsafe.Add(a, uint32(ai+aY)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(g)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	Fn788(m, b+304, b+128, b+112)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
D:
	aV = Fn1760(m, ad, ac)
	a = m.M
	g = aV
	goto E
e:
	j = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto h
F:
	if base.F64_ge(c, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto e
	}
K:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	ah = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
L:
	j = base.I64_extend_i32_u(ah) | -2212217395085312
	goto h
G:
	G = 9221120237041090560
	goto H
i:
	aW = 0
	af = Fn1738(m, aW, 4)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	x = af + aX
	H = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(c, float64(0))
	if uint64(H) < 4294967296 {
		goto M
	}
	ag = 2
N:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ag
	ah = af
	goto L
M:
	ag = 1
	goto N
I:
	I = -2243003720663040
	goto J
a:
	return
w:
	a4 = Fn1760(m, al, ak)
	a = m.M
	h = a4
	goto x
d:
	k = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
y:
	if base.F64_ge(d, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
O:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	ap = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
P:
	k = base.I64_extend_i32_u(ap) | -2212217395085312
	goto g
z:
	O = 9221120237041090560
	goto A
j:
	a5 = 0
	an = Fn1738(m, a5, 4)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	z = an + a6
	P = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(d, float64(0))
	if uint64(P) < 4294967296 {
		goto Q
	}
	ao = 2
R:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ao
	ap = an
	goto P
Q:
	ao = 1
	goto R
B:
	Q = -2243003720663040
	goto C
p:
	bc = Fn1760(m, at, as)
	a = m.M
	i = bc
	goto q
c:
	l = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
r:
	if base.F64_ge(e, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
S:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	ax = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
T:
	l = base.I64_extend_i32_u(ax) | -2212217395085312
	goto f
s:
	V = 9221120237041090560
	goto t
k:
	bd = 0
	av = Fn1738(m, bd, 4)
	a = m.M
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	B = av + be
	W = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(e, float64(0))
	if uint64(W) < 4294967296 {
		goto U
	}
	aw = 2
V:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aw
	ax = av
	goto T
U:
	aw = 1
	goto V
u:
	X = -2243003720663040
	goto v
}
func Fn1000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aI, b, P, Q, y, R, aJ, aK, aL, aM, aN, S, T, p, U, V int32
	var z, aO, e, W, X, aP, f, n, aQ, aR, aS, A, aT, Y, B, q int32
	var aU, aV, Z, aW, aX, aY, aZ, aa, ab, C, r, a0, a1, a2, ac, a3 int32
	var g, o, a4, a5, a6, D, a7, ad, E, s, a8, a9, ae, ba, bb, bc int32
	var bd, t, af, ag, ah, ai, aj int32
	var be, bf, bg, h, F, ak, al, i, bh, bi, j, G, am, an, k, l float64
	var ao, u, c, ap, v, H, d float64
	var bj, bk, bl, bm, bn, bo, aq, I, bp, bq, ar, as, J, at, K, au int64
	var av, w, aw, ax, ay, br, bs, bt, az, L, bu, bv, aA, aB, N, aC int64
	var O, aD, aE, x, aF, aG, aH, bw int64
	_, _, _, _, _, _ = aR, aW, aZ, a5, ba, bd
	aI = m.G0
	b = aI - 48
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	be = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = base.I32_trunc_sat_f64_u(be)
	y = P + Q
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(R)
m:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aK != 1 {
		goto n
	}
	bf = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = bf
o:
	F = float64(0)
	if base.F64_gt(h, F)|base.F64_lt(h, F) != 1 {
		i = F
		goto a
	}
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto p
	}
	i = h
a:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM != 1 {
		goto q
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = bh
r:
	G = float64(0)
	if base.F64_gt(j, G)|base.F64_lt(j, G) != 1 {
		k = G
		goto b
	}
	if base.F64_ne(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto s
	}
	k = j
b:
	l = base.F64_convert_i32_s(R)
	if base.F64_lt(i, float64(0)) == 0 {
		u = i
		goto d
	}
	ao = base.F64_add(i, l)
	if base.F64_lt(ao, float64(0)) == 0 {
		u = ao
		goto d
	}
	u = float64(0)
d:
	if base.F64_gt(u, l) != 0 {
		goto t
	}
	c = u
u:
	if base.F64_lt(k, float64(0)) == 0 {
		v = k
		goto e
	}
	ap = base.F64_add(k, l)
	if base.F64_lt(ap, float64(0)) == 0 {
		v = ap
		goto e
	}
	v = float64(0)
e:
	if base.F64_gt(v, l) != 0 {
		goto v
	}
	H = v
w:
	if base.F64_gt(c, H) != 0 {
		goto x
	}
	d = H
y:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto f
	}
	p = base.I32_trunc_sat_f64_s(c)
z:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto g
	}
	z = base.I32_trunc_sat_f64_s(d)
A:
	if p != 0 {
		goto B
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == aO {
		aj = Q
		goto h
	}
B:
	e = z - p
	W = e + 6
	if uint32(W) < 8193 {
		goto C
	}
	X = 195
	aP = m.G0
	f = aP - 32
	m.G0 = f
	n = W
i:
	aQ = *(*int32)(unsafe.Add(a, _consts[13]))
	if aQ != 0 {
		goto D
	}
	Fn1762(m)
	a = m.M
	goto i
n:
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	Fn477(m, b+32, b+16)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		bg = *(*float64)(unsafe.Add(a, uint32(b)+32))
		h = bg
		goto o
	}
E:
	return
p:
	ak = float64(0)
	al = base.F64_trunc(h)
	if base.F64_eq(al, ak) != 0 {
		i = ak
		goto a
	}
	i = al
	goto a
q:
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	Fn477(m, b+32, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto E
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+32))
	j = bi
	goto r
s:
	am = float64(0)
	an = base.F64_trunc(j)
	if base.F64_eq(an, am) != 0 {
		k = am
		goto b
	}
	k = an
	goto b
t:
	c = l
	goto u
v:
	H = l
	goto w
x:
	d = c
	goto y
f:
	if base.F64_lt(c, float64(0)) != 0 {
		goto F
	}
	S = 2147483647
G:
	if base.F64_ne(c, c) != 0 {
		goto H
	}
	T = S
I:
	p = T
	goto z
F:
	S = -2147483648
	goto G
H:
	T = 0
	goto I
g:
	if base.F64_lt(d, float64(0)) != 0 {
		goto J
	}
	U = 2147483647
K:
	if base.F64_ne(d, d) != 0 {
		goto L
	}
	V = U
M:
	z = V
	goto A
J:
	U = -2147483648
	goto K
L:
	V = 0
	goto M
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aj)
	m.G0 = b + 48
	return
c:
	af = P + t
	if e == 0 {
		goto N
	}
	ag = 4
	base.MemoryCopy(m, af+ag, y+p+ag, e)
N:
	ah = 0
	if ah < e {
		goto O
	}
	ai = ah
P:
	*(*int32)(unsafe.Add(a, uint32(af))) = ai
	aj = t
	goto h
C:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+13)>>3))+uint32(_consts[52]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[3]))))
	C = aa * 12
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	if uint32(a0) <= uint32(r) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4]))) = r + ab
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	a2 = 195
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(r)>>4)))) = uint8(a2)
	t = r
	goto c
R:
	t = Z
	goto c
S:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aX
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	br = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(br) >> 20)
	aY = *(*int32)(unsafe.Add(a, _consts[55]))
	aZ = Fn1732(m, aY, 33561946, f)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = f + 32
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4]))) = q + Y
	aV = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(q)>>4)))) = uint8(X)
	Z = q
	goto j
D:
	aR = 0
	bn = *(*int64)(unsafe.Add(a, _consts[56]))
	bo = *(*int64)(unsafe.Add(a, _consts[57]))
	aq = bn + bo
	I = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	bp = *(*int64)(unsafe.Add(a, _consts[59]))
	if bp < 51 {
		K = I
		goto U
	}
	bq = *(*int64)(unsafe.Add(a, _consts[60]))
	ar = bq << 1
	as = 134217728
	if ar < as {
		goto V
	}
	J = as
W:
	if I < J {
		goto X
	}
	at = I
Y:
	K = at
U:
	au = 134217728
	av = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if uint64(av) < uint64(au) {
		goto Z
	}
	w = 0
aa:
	aw = 1048576
	if uint64(aw) < uint64(w) {
		goto ab
	}
	ax = aw
ac:
	if uint64(w) < uint64(K) {
		goto ad
	}
	ay = K
ae:
	if aq < ay {
		goto af
	}
	*(*int64)(unsafe.Add(a, _consts[56])) = 0
	Fn1781(m, aq)
	a = m.M
af:
	if uint32(n) < 8193 {
		goto ag
	}
	aS = Fn1782(m, n, X)
	a = m.M
	Z = aS
	goto j
V:
	J = ar
	goto W
X:
	at = J
	goto Y
Z:
	w = int64(uint64(au-av) >> 2)
	goto aa
ab:
	ax = w
	goto ac
ad:
	ay = ax
	goto ae
ag:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[52]))))
	aT = Fn1780(m, A)
	a = m.M
	if aT == 0 {
		goto S
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[3]))))
	B = A * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	aU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	if uint32(aU) <= uint32(q) {
		n = Y
		goto i
	}
	goto T
Q:
	ac = 195
	a3 = m.G0
	g = a3 - 32
	m.G0 = g
	o = ab
k:
	a4 = *(*int32)(unsafe.Add(a, _consts[13]))
	if a4 != 0 {
		goto ah
	}
	Fn1762(m)
	a = m.M
	goto k
ai:
	t = ae
	goto c
aj:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bb
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	bw = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bw) >> 20)
	bc = *(*int32)(unsafe.Add(a, _consts[55]))
	bd = Fn1732(m, bc, 33561946, g)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = g + 32
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4]))) = s + ad
	a9 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(s)>>4)))) = uint8(ac)
	ae = s
	goto l
ah:
	a5 = 0
	bs = *(*int64)(unsafe.Add(a, _consts[56]))
	bt = *(*int64)(unsafe.Add(a, _consts[57]))
	az = bs + bt
	L = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	bu = *(*int64)(unsafe.Add(a, _consts[59]))
	if bu < 51 {
		O = L
		goto al
	}
	bv = *(*int64)(unsafe.Add(a, _consts[60]))
	aA = bv << 1
	aB = 134217728
	if aA < aB {
		goto am
	}
	N = aB
an:
	if L < N {
		goto ao
	}
	aC = L
ap:
	O = aC
al:
	aD = 134217728
	aE = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if uint64(aE) < uint64(aD) {
		goto aq
	}
	x = 0
ar:
	aF = 1048576
	if uint64(aF) < uint64(x) {
		goto as
	}
	aG = aF
at:
	if uint64(x) < uint64(O) {
		goto au
	}
	aH = O
av:
	if az < aH {
		goto aw
	}
	*(*int64)(unsafe.Add(a, _consts[56])) = 0
	Fn1781(m, az)
	a = m.M
aw:
	if uint32(o) < 8193 {
		goto ax
	}
	a6 = Fn1782(m, o, ac)
	a = m.M
	ae = a6
	goto l
am:
	N = aA
	goto an
ao:
	aC = N
	goto ap
aq:
	x = int64(uint64(aD-aE) >> 2)
	goto ar
as:
	aG = x
	goto at
au:
	aH = aG
	goto av
ax:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[52]))))
	a7 = Fn1780(m, D)
	a = m.M
	if a7 == 0 {
		goto aj
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[3]))))
	E = D * 12
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	if uint32(a8) <= uint32(s) {
		o = ad
		goto k
	}
	goto ak
O:
	ai = e
	goto P
}
func Fn1001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, Q, R, y, S, aN, aO, aP, aQ, aR, T, U, V, W, X int32
	var p, Y, Z, z, aS, f, aa, ab, aT, g, k, aU, aV, aW, A, aX int32
	var ac, B, q, aY, aZ, ad, a0, a1, a2, a3, ae, af, C, r, a4, a5 int32
	var a6, ag, a7, h, l, a8, a9, ba, D, bb, ah, E, s, bc, bd, ai int32
	var be, bf, bg, bh, t, aj, ak, al, am, an int32
	var bi, bj, bk, i, F, ao, ap, n, bl, bm, j, G, aq, ar, o, u float64
	var as, H, v, at, I, c, d, e float64
	var bn, bo, bp, bq, br, bs, au, J, bt, bu, av, aw, K, ax, L, ay int64
	var az, w, aA, aB, aC, bv, bw, bx, aD, N, by, bz, aE, aF, O, aG int64
	var P, aH, aI, x, aJ, aK, aL, bA int64
	_, _, _, _, _, _ = aV, a0, a3, a9, be, bh
	aM = m.G0
	b = aM - 48
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = base.I32_trunc_sat_f64_u(bi)
	y = Q + R
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(S)
l:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aO != 1 {
		goto m
	}
	bj = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = bj
n:
	F = float64(0)
	if base.F64_gt(i, F)|base.F64_lt(i, F) != 1 {
		n = F
		goto a
	}
	if base.F64_ne(base.F64_abs(i), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto o
	}
	n = i
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ != 1 {
		goto p
	}
	bl = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = bl
q:
	G = float64(0)
	if base.F64_gt(j, G)|base.F64_lt(j, G) != 1 {
		o = G
		goto b
	}
	if base.F64_ne(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto r
	}
	o = j
b:
	u = base.F64_convert_i32_s(S)
	as = float64(0)
	if base.F64_lt(n, as) != 0 {
		goto s
	}
	H = n
t:
	if base.F64_gt(H, u) != 0 {
		goto u
	}
	v = H
v:
	at = float64(0)
	if base.F64_lt(o, at) != 0 {
		goto w
	}
	I = o
x:
	if base.F64_gt(I, u) != 0 {
		goto y
	}
	c = I
z:
	if base.F64_gt(v, c) != 0 {
		goto A
	}
	d = c
	e = v
B:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto d
	}
	p = base.I32_trunc_sat_f64_s(e)
C:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto e
	}
	z = base.I32_trunc_sat_f64_s(d)
D:
	if p != 0 {
		goto E
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == aS {
		an = R
		goto f
	}
E:
	f = z - p
	aa = f + 6
	if uint32(aa) < 8193 {
		goto F
	}
	ab = 195
	aT = m.G0
	g = aT - 32
	m.G0 = g
	k = aa
g:
	aU = *(*int32)(unsafe.Add(a, _consts[13]))
	if aU != 0 {
		goto G
	}
	Fn1762(m)
	a = m.M
	goto g
m:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	Fn477(m, b+32, b+16)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		bk = *(*float64)(unsafe.Add(a, uint32(b)+32))
		i = bk
		goto n
	}
H:
	return
o:
	ao = float64(0)
	ap = base.F64_trunc(i)
	if base.F64_eq(ap, ao) != 0 {
		n = ao
		goto a
	}
	n = ap
	goto a
p:
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	Fn477(m, b+32, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto H
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+32))
	j = bm
	goto q
r:
	aq = float64(0)
	ar = base.F64_trunc(j)
	if base.F64_eq(ar, aq) != 0 {
		o = aq
		goto b
	}
	o = ar
	goto b
A:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto h
	}
	V = base.I32_trunc_sat_f64_s(c)
I:
	d = v
	e = base.F64_convert_i32_s(V)
	goto B
s:
	H = as
	goto t
u:
	v = u
	goto v
w:
	I = at
	goto x
y:
	c = u
	goto z
h:
	if base.F64_lt(c, float64(0)) != 0 {
		goto J
	}
	T = 2147483647
K:
	if base.F64_ne(c, c) != 0 {
		goto L
	}
	U = T
M:
	V = U
	goto I
J:
	T = -2147483648
	goto K
L:
	U = 0
	goto M
d:
	if base.F64_lt(e, float64(0)) != 0 {
		goto N
	}
	W = 2147483647
O:
	if base.F64_ne(e, e) != 0 {
		goto P
	}
	X = W
Q:
	p = X
	goto C
N:
	W = -2147483648
	goto O
P:
	X = 0
	goto Q
e:
	if base.F64_lt(d, float64(0)) != 0 {
		goto R
	}
	Y = 2147483647
S:
	if base.F64_ne(d, d) != 0 {
		goto T
	}
	Z = Y
U:
	z = Z
	goto D
R:
	Y = -2147483648
	goto S
T:
	Z = 0
	goto U
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(an)
	m.G0 = b + 48
	return
c:
	aj = Q + t
	if f == 0 {
		goto V
	}
	ak = 4
	base.MemoryCopy(m, aj+ak, y+p+ak, f)
V:
	al = 0
	if al < f {
		goto W
	}
	am = al
X:
	*(*int32)(unsafe.Add(a, uint32(aj))) = am
	an = t
	goto f
F:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[52]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[3]))))
	C = ae * 12
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	if uint32(a4) <= uint32(r) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4]))) = r + af
	a5 = *(*int32)(unsafe.Add(a, _consts[6]))
	a6 = 195
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(r)>>4)))) = uint8(a6)
	t = r
	goto c
Z:
	t = ad
	goto c
aa:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = a1
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	bv = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bv) >> 20)
	a2 = *(*int32)(unsafe.Add(a, _consts[55]))
	a3 = Fn1732(m, a2, 33561946, g)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = g + 32
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4]))) = q + ac
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aZ+int32(uint32(q)>>4)))) = uint8(ab)
	ad = q
	goto i
G:
	aV = 0
	br = *(*int64)(unsafe.Add(a, _consts[56]))
	bs = *(*int64)(unsafe.Add(a, _consts[57]))
	au = br + bs
	J = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	bt = *(*int64)(unsafe.Add(a, _consts[59]))
	if bt < 51 {
		L = J
		goto ac
	}
	bu = *(*int64)(unsafe.Add(a, _consts[60]))
	av = bu << 1
	aw = 134217728
	if av < aw {
		goto ad
	}
	K = aw
ae:
	if J < K {
		goto af
	}
	ax = J
ag:
	L = ax
ac:
	ay = 134217728
	az = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if uint64(az) < uint64(ay) {
		goto ah
	}
	w = 0
ai:
	aA = 1048576
	if uint64(aA) < uint64(w) {
		goto aj
	}
	aB = aA
ak:
	if uint64(w) < uint64(L) {
		goto al
	}
	aC = L
am:
	if au < aC {
		goto an
	}
	*(*int64)(unsafe.Add(a, _consts[56])) = 0
	Fn1781(m, au)
	a = m.M
an:
	if uint32(k) < 8193 {
		goto ao
	}
	aW = Fn1782(m, k, ab)
	a = m.M
	ad = aW
	goto i
ad:
	K = av
	goto ae
af:
	ax = K
	goto ag
ah:
	w = int64(uint64(ay-az) >> 2)
	goto ai
aj:
	aB = w
	goto ak
al:
	aC = aB
	goto am
ao:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[52]))))
	aX = Fn1780(m, A)
	a = m.M
	if aX == 0 {
		goto aa
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[3]))))
	B = A * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	aY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	if uint32(aY) <= uint32(q) {
		k = ac
		goto g
	}
	goto ab
Y:
	ag = 195
	a7 = m.G0
	h = a7 - 32
	m.G0 = h
	l = af
j:
	a8 = *(*int32)(unsafe.Add(a, _consts[13]))
	if a8 != 0 {
		goto ap
	}
	Fn1762(m)
	a = m.M
	goto j
aq:
	t = ai
	goto c
ar:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bf
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	bA = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bA) >> 20)
	bg = *(*int32)(unsafe.Add(a, _consts[55]))
	bh = Fn1732(m, bg, 33561946, h)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = h + 32
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4]))) = s + ah
	bd = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(s)>>4)))) = uint8(ag)
	ai = s
	goto k
ap:
	a9 = 0
	bw = *(*int64)(unsafe.Add(a, _consts[56]))
	bx = *(*int64)(unsafe.Add(a, _consts[57]))
	aD = bw + bx
	N = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	by = *(*int64)(unsafe.Add(a, _consts[59]))
	if by < 51 {
		P = N
		goto at
	}
	bz = *(*int64)(unsafe.Add(a, _consts[60]))
	aE = bz << 1
	aF = 134217728
	if aE < aF {
		goto au
	}
	O = aF
av:
	if N < O {
		goto aw
	}
	aG = N
ax:
	P = aG
at:
	aH = 134217728
	aI = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if uint64(aI) < uint64(aH) {
		goto ay
	}
	x = 0
az:
	aJ = 1048576
	if uint64(aJ) < uint64(x) {
		goto aA
	}
	aK = aJ
aB:
	if uint64(x) < uint64(P) {
		goto aC
	}
	aL = P
aD:
	if aD < aL {
		goto aE
	}
	*(*int64)(unsafe.Add(a, _consts[56])) = 0
	Fn1781(m, aD)
	a = m.M
aE:
	if uint32(l) < 8193 {
		goto aF
	}
	ba = Fn1782(m, l, ag)
	a = m.M
	ai = ba
	goto k
au:
	O = aE
	goto av
aw:
	aG = O
	goto ax
ay:
	x = int64(uint64(aH-aI) >> 2)
	goto az
aA:
	aK = x
	goto aB
aC:
	aL = aK
	goto aD
aF:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[52]))))
	bb = Fn1780(m, D)
	a = m.M
	if bb == 0 {
		goto ar
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[3]))))
	E = D * 12
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	bc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	if uint32(bc) <= uint32(s) {
		l = ah
		goto j
	}
	goto as
W:
	am = f
	goto X
}
func Fn1008(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, v, w, x, Y, Z, aa, ab, ac, ad, y, ae, af, ag, ah, z int64
	var j, A, ai, aj, ak, d, B, k, al, am, an, l, C, ao, ap, aq int64
	var ar, as, at, au, av, aw, D int64
	var ax, b, n, ay, o, az, E, p, F, h, G, H, aA, c, f, aB int32
	var aC, I, J, K, q, aD, aE, aF, aG, L, r, aH, aI, aJ, i, aK int32
	var aL, aM, aN, aO int32
	var aP, aQ, s, N, O, P, Q, R, S, e, T, aR, t, U, V, W float64
	var X, u float64
	g = 0
	ax = m.G0
	b = ax - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n&-129 == 67 {
		goto b
	}
	if n < 6 {
		goto b
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aP) == 0) != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay != 6 {
		goto j
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	if o&-129 == 67 {
		goto c
	}
	if o < 6 {
		goto c
	}
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aQ) == 0) != 0 {
		goto c
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	x = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	Fn807(m, b+256, b+144, b+128, 1083501751)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	E = b + 224
	p = b + 112
	F = 96
	h = b + F
	G = 1
	H = 0
	y = 0
	aA = m.G0
	c = aA - F
	m.G0 = c
	f = Fn1828(m, H, 6)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = af
	Fn1834(m, f, H, c+48)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ah
	Fn1834(m, f, G, c+32)
	a = m.M
	z = 2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	Fn1834(m, f, 2, c+16)
	a = m.M
	j = int64(*(*uint32)(unsafe.Add(a, uint32(h)+8)))
	s = *(*float64)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	switch aB + -53 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
		e = float64(0)
	}
d:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto i
	}
	I = base.I32_trunc_sat_f64_s(e)
n:
	if I&1 != 0 {
		goto o
	}
	T = base.F64_convert_i32_s(G)
p:
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = T
	A = 1
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	ai = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = ai
	Fn1834(m, f, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_convert_i32_u(f)
	m.G0 = c + 96
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	aR = *(*float64)(unsafe.Add(a, uint32(b)+224))
	J = base.I32_trunc_sat_f64_u(aR)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(J)
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	q = K + J
	t = float64(0)
q:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	Fn613(m, b+192, b+80)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aE) < 3 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aF) <= 2 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = *(*int64)(unsafe.Add(a, uint32(K+aG)+16))
	if d == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(d) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
f:
	k = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	al = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	if 1 < uint64(k+-1) {
		goto s
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+176))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto g
	}
t:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 272
	return
b:
	Fn1758(m, 42, 41000)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	Fn1011(m, b+256, b+160)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn1758(m, 42, 41040)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1758(m, 42, 41088)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	if base.I32_trunc_sat_f64_u(s) == 58568 {
		goto u
	}
	R = float64(0)
v:
	if j == 6 {
		goto w
	}
	S = float64(0)
x:
	e = S
	goto d
m:
	if base.I32_trunc_sat_f64_u(s) == 58616 {
		goto y
	}
	P = float64(0)
z:
	if j == 6 {
		goto A
	}
	Q = float64(0)
B:
	e = Q
	goto d
l:
	if base.I32_trunc_sat_f64_u(s) == 58600 {
		goto C
	}
	N = float64(0)
D:
	if j == 6 {
		goto E
	}
	O = float64(0)
F:
	e = O
	goto d
C:
	N = float64(1)
	goto D
E:
	O = N
	goto F
y:
	P = float64(1)
	goto z
A:
	Q = P
	goto B
u:
	R = float64(1)
	goto v
w:
	S = R
	goto x
i:
	aC = Fn1747(m, e)
	a = m.M
	I = aC
	goto n
o:
	T = float64(4)
	goto p
e:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	goto f
r:
	if d&4398046511104 != 0 {
		L = b + 256
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto f
g:
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = t
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	Fn1010(m, b+256, b+48, b+32, b+16, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	t = base.F64_add(t, float64(1))
	goto q
s:
	if k == 0 {
		goto g
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	r = b + 64
	l = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if l != 1 {
		goto G
	}
	W = *(*float64)(unsafe.Add(a, uint32(r)))
	X = float64(0)
	i = base.F64_gt(W, X) | base.F64_lt(W, X)
h:
	if i != 0 {
		goto t
	}
	goto g
G:
	u = *(*float64)(unsafe.Add(a, uint32(r)))
	if l&-129 == 67 {
		aH = 0
		aI = *(*int32)(unsafe.Add(a, _consts[1]))
		aJ = *(*int32)(unsafe.Add(a, uint32(aI+base.I32_trunc_sat_f64_u(u))))
		i = base.B2i32(aJ != aH)
		goto h
	}
	if l == 4 {
		i = base.F64_ne(u, float64(0))
		goto h
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(u) != 0)
	goto h
}
func Fn1043(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, aF, b, g, d, h, x, R, aG, j, aH, S, k, T, l, n int32
	var U, aI, V, W, y, o, aJ, aK, aL, aM, f, X, Y, p, Z, aa int32
	var c, aN, ab, aO, ac, ad, z, A, q, ae, r, af, ag, ah, ai, e int32
	var s, B, C, D, aj, ak, aP, aQ, E, al, F, am, t, aR, an, ao int32
	var ap, aS, aq, u, aT, ar, as, aU, aV, aW, at, aX, G, aY, aZ, a0 int32
	var H, a1, a2, au, a3, a4, a5, v, I, J, K, av, aw, a6, a7, L int32
	var a8, ax, ay, a9, az, aA, ba, bb, bc, aB, bd, be, N, bf, bg, bh int32
	var O, bi, bj, aC, bk, bl, bm int32
	var bn, w, P float64
	var aD, bo, bp, bq, aE, br, bs, bt, bu, bv, bw, bx, by, bz, bA, Q int64
	i = 0
	aF = m.G0
	b = aF - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 72
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(bn)
	h = g + d
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(x)
	R = g + x
	aG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	S = (j - aH) << 1
	if i < S {
		goto i
	}
	k = i
j:
	T = 4
	if T < k {
		goto k
	}
	l = T
l:
	if 16777217 <= k {
		goto m
	}
	n = l << 3
	U = n + 16
	if uint32(U) < 8193 {
		goto n
	}
	aI = Fn1760(m, U, 72)
	a = m.M
	f = aI
c:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Y + f
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l
	Z = f + 16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	if n == X {
		goto o
	}
	base.MemoryFill(m, Y+Z, int32(0), n)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 72
	w = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = w
	aa = 0
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if c == aa {
		ab = aa
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g+c)+4))
	ab = aN
p:
	if j < 1 {
		e = i
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+f)+4))
	ac = g + ab
	ad = j
	z = ac
	A = g + aG
	q = 0
r:
	aD = *(*int64)(unsafe.Add(a, uint32(A)))
	if aD == -1 {
		r = q
		goto s
	}
	ae = q << 3
	*(*int64)(unsafe.Add(a, uint32(g+aO+ae))) = aD
	if c == 0 {
		goto t
	}
	bo = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(ac+ae))) = bo
t:
	r = q + 1
s:
	af = 8
	ag = ad + -1
	if ag != 0 {
		ad = ag
		z = z + af
		A = A + af
		q = r
		goto r
	}
	ah = 0
	if ah < r {
		goto u
	}
	ai = ah
v:
	e = ai
q:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	B = s + f
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(C) <= uint32(e) {
		E = s
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(D) <= uint32(e) {
		E = s
		goto d
	}
	if uint32(C) < uint32(D) {
		goto w
	}
	aj = D
x:
	ak = (aj - e) << 3
	if ak == 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	base.MemoryFill(m, s+aP+e<<3, int32(0), ak)
y:
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aQ
d:
	*(*int32)(unsafe.Add(a, uint32(E+f))) = e
	al = -1
	F = j + al
	P = base.F64_convert_i32_s(F)
	if al < F {
		t = F
		goto z
	}
	if base.F64_gt(P, float64(0)) != 0 {
		goto A
	}
	am = 0
B:
	t = am
z:
	if 2147483646 < uint32(t) {
		goto e
	}
	if base.F64_ne(P, base.F64_convert_i32_u(t)) != 0 {
		goto e
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	Fn1834(m, x, t, b)
	a = m.M
C:
	if -1 < f {
		ap = f
		goto D
	}
	if base.F64_lt(w, float64(0)) != 0 {
		goto E
	}
	an = 2147483647
F:
	if base.F64_ne(w, w) != 0 {
		goto G
	}
	ao = an
H:
	ap = ao
D:
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if d == 0 {
		goto a
	}
	aS = 0
	aq = *(*int32)(unsafe.Add(a, _consts[13]))
	if aq == aS {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	u = base.I32_wrap_i64(bw)
	if uint32(d) < uint32(aq) {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, _consts[15]))
	ar = int32(uint32(d) >> 5)
	as = aT + ar&134217472 + ar&224
	bx = *(*int64)(unsafe.Add(a, uint32(as)))
	by = *(*int64)(unsafe.Add(a, uint32(as)+16))
	if bx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(by^-1) == 0 {
		goto J
	}
I:
	aU = *(*int32)(unsafe.Add(a, _consts[14]))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(d)>>9)))) = uint8(aV)
J:
	if u < 1 {
		goto a
	}
	if uint32(u+-196) < 52 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[6]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(d)>>4)))))
	if at == u&255 {
		goto a
	}
	if at == 246 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[48]))
	G = int32(uint32(d) >> 13)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+G))))
	switch aY + -1 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
a:
	if c == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	I = v + c
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(J) <= uint32(e) {
		L = v
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(K) <= uint32(e) {
		L = v
		goto f
	}
	if uint32(J) < uint32(K) {
		goto M
	}
	av = K
N:
	aw = (av - e) << 3
	if aw == 0 {
		goto O
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	base.MemoryFill(m, v+a6+e<<3, int32(0), aw)
O:
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	L = a7
f:
	*(*int32)(unsafe.Add(a, uint32(L+c))) = e
	a8 = 0
	ax = *(*int32)(unsafe.Add(a, _consts[13]))
	if ax == a8 {
		goto b
	}
	ay = int32(uint32(c) >> 4)
	if uint32(c) < uint32(ax) {
		goto P
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[15]))
	az = int32(uint32(c) >> 5)
	aA = a9 + az&134217472 + az&224
	bz = *(*int64)(unsafe.Add(a, uint32(aA)))
	bA = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	if bz&(int64(1)<<(uint(base.I64_extend_i32_u(ay))%64))&(bA^-1) == 0 {
		goto Q
	}
P:
	ba = *(*int32)(unsafe.Add(a, _consts[14]))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(c)>>9)))) = uint8(bb)
Q:
	bc = *(*int32)(unsafe.Add(a, _consts[6]))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bc+ay))))
	if aB == 72 {
		goto b
	}
	if aB == 246 {
		goto b
	}
	bd = 72
	be = *(*int32)(unsafe.Add(a, _consts[48]))
	N = int32(uint32(c) >> 13)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+N))))
	switch bf + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
b:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	m.G0 = b + 128
	return
i:
	k = S
	goto j
k:
	l = k
	goto l
m:
	Fn1827(m, base.I64_extend_i32_u(l))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+23)>>3))+uint32(_consts[52]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[3]))))
	y = V * 12
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	if !(uint32(aJ) <= uint32(o)) {
		*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4]))) = o + W
		aK = *(*int32)(unsafe.Add(a, _consts[6]))
		aL = 72
		*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(o)>>4)))) = uint8(aL)
		f = o
		goto c
	}
	aM = Fn1760(m, W, 72)
	a = m.M
	f = aM
	goto c
u:
	ai = r
	goto v
w:
	aj = C
	goto x
A:
	am = -1
	goto B
e:
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = P
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	br = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	bt = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	Fn794(m, b+80, b+48, b+32, b+16)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		goto C
	}
	return
E:
	an = -2147483648
	goto F
G:
	ao = 0
	goto H
g:
	a5 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(d)>>4)))) = uint8(u)
	goto a
L:
	if d&8191 != 0 {
		goto a
	}
	goto g
K:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[49]))
	H = a0 + G*12
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	if a1&8 == aZ {
		au = G
		goto T
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	au = a2
T:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	a4 = base.I32_rem_u_s(d-au<<13, a3)
	if a4 == 0 {
		goto g
	}
	goto a
M:
	av = J
	goto N
h:
	bm = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(c)>>4)))) = uint8(bd)
	goto b
S:
	if c&8191 != 0 {
		goto b
	}
	goto h
R:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[49]))
	O = bh + N*12
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if bi&8 == bg {
		aC = N
		goto U
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aC = bj
U:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	bl = base.I32_rem_u_s(c-aC<<13, bk)
	if bl == 0 {
		goto h
	}
	goto b
	goto b
}
func Fn1173(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, i, p, q, r, s, t, u, j, k, v, w, x int32
	var d, y, z, A int32
	var e, f, B, C, D, E, g, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, c, S, T, U, V, W, X, h, Y, Z, aa, ab int64
	var ac float64
	_ = z
	l = m.G0
	b = l - 2464
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+368)) < 131073 {
		goto c
	}
	Fn390(m, b+368)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch i + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto g
	default:
	}
	if i == 195 {
		goto h
	}
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	Fn1867(m, b+352, b+128, 103704, 1287552)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if s == 6 {
		goto i
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn1158(m, b+288, b+112, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	W = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
b:
	m.G0 = b + 2464
	return
a:
	return
h:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	Fn597(m, l0, b+272, b+256, b+240)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn586(m, l0, b+224, b+208, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn628(m, l0, b+176, b+160, b+144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
j:
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	y = *(*int32)(unsafe.Add(a, _consts[55]))
	z = Fn1732(m, y, 33561788, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = base.I32_trunc_sat_f64_u(ac)
	k = *(*int32)(unsafe.Add(a, uint32(u+j)))
	if 1274 <= uint32(k) {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	v = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[99])))
	m.T0[v].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+288, base.I64_extend_i32_u(j)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, f, l, n, o, p, q, r, g, h, s, t, u int32
	var d, v, w, x int32
	var e, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int64
	var O, P, Q, R, S, T, U, c, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai int64
	var aj float64
	_ = w
	i = m.G0
	b = i - 2416
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+336)) < 131073 {
		goto c
	}
	Fn390(m, b+336)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch f + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto g
	default:
	}
	if f == 195 {
		goto h
	}
f:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	Fn1867(m, b+320, b+144, 103744, 1287768)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if p == 6 {
		goto i
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	Fn1165(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
b:
	m.G0 = b + 2416
	return
a:
	return
h:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	Fn1000(m, l0, b+288, b+272, b+256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	Fn990(m, l0, b+240, b+224, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	Fn632(m, l0, b+192, b+176, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
j:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	v = *(*int32)(unsafe.Add(a, _consts[55]))
	w = Fn1732(m, v, 33561788, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+320))
	g = base.I32_trunc_sat_f64_u(aj)
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	if 1274 <= uint32(h) {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[99])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+304, base.I64_extend_i32_u(g)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1187(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, i, p, q, r, s, t, u, j, k, v, w, x int32
	var d, y, z, A int32
	var e, f, B, C, D, E, g, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, c, S, T, U, V, W, X, h, Y, Z, aa, ab int64
	var ac float64
	_ = z
	l = m.G0
	b = l - 2464
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+368)) < 131073 {
		goto c
	}
	Fn390(m, b+368)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch i + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto g
	default:
	}
	if i == 195 {
		goto h
	}
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	Fn1867(m, b+352, b+128, 103864, 1288560)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if s == 6 {
		goto i
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn1158(m, b+288, b+112, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	W = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
b:
	m.G0 = b + 2464
	return
a:
	return
h:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	Fn596(m, l0, b+272, b+256, b+240)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn585(m, l0, b+224, b+208, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn627(m, l0, b+176, b+160, b+144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
j:
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	y = *(*int32)(unsafe.Add(a, _consts[55]))
	z = Fn1732(m, y, 33561788, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = base.I32_trunc_sat_f64_u(ac)
	k = *(*int32)(unsafe.Add(a, uint32(u+j)))
	if 1274 <= uint32(k) {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	v = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[99])))
	m.T0[v].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+288, base.I64_extend_i32_u(j)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1188(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, i, p, q, r, s, t, u, j, k, v, w, x int32
	var d, y, z, A int32
	var e, f, B, C, D, E, g, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, c, S, T, U, V, W, X, h, Y, Z, aa, ab int64
	var ac float64
	_ = z
	l = m.G0
	b = l - 2464
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+368)) < 131073 {
		goto c
	}
	Fn390(m, b+368)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch i + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto g
	default:
	}
	if i == 195 {
		goto h
	}
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	Fn1867(m, b+352, b+128, 103744, 1288632)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if s == 6 {
		goto i
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn1158(m, b+288, b+112, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	W = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
b:
	m.G0 = b + 2464
	return
a:
	return
h:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	Fn1000(m, l0, b+272, b+256, b+240)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn990(m, l0, b+224, b+208, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn632(m, l0, b+176, b+160, b+144)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
j:
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	y = *(*int32)(unsafe.Add(a, _consts[55]))
	z = Fn1732(m, y, 33561788, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = base.I32_trunc_sat_f64_u(ac)
	k = *(*int32)(unsafe.Add(a, uint32(u+j)))
	if 1274 <= uint32(k) {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	v = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[99])))
	m.T0[v].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+288, base.I64_extend_i32_u(j)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var K, b, n, f, L, o, N, i, p, q, O, r, P, j, s, t int32
	var u, Q, R, S, v, g, w, x, y, T, U, V, h, W, X, Y int32
	var z, A, B, C, D, E, k, F, G, H, I, J, l, c, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var am, d, e, an, ao float64
	_ = X
	K = m.G0
	b = K - 192
	m.G0 = b
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	n = base.I32_wrap_i64(z)
	if n == 6 {
		goto j
	}
	if n != 33 {
		goto k
	}
	f = b - (l4<<3+39)&-16
	m.G0 = f
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f))) = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(am)) | -2251799813685248
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = A + -1
	if 3 < uint64(B) {
		goto b
	}
	switch base.I32_wrap_i64(B) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto l
	}
	C = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(C) {
		goto m
	}
	D = C
n:
	k = D
e:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	G = F + -1
	if 3 < uint64(G) {
		goto c
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto o
	}
	H = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(H) {
		goto p
	}
	I = H
q:
	l = I
f:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = l
	if l4 < 1 {
		goto g
	}
	u = l4 << 3
	if u == 0 {
		goto g
	}
	base.MemoryCopy(m, f+24, l5, u)
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	Fn1196(m, l0, 489, b+128, 0, b+112, b+96, l4+3, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	m.G0 = b + 192
	return
r:
	Fn1758(m, 42, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	V = m.G0
	h = V - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(h))) = 33561770
	W = *(*int32)(unsafe.Add(a, _consts[55]))
	X = Fn1732(m, W, 33561788, h)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = S + base.I32_trunc_sat_f64_u(an)
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1274 <= uint32(g) {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[100]))))
	y = x & 7
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(Z != 0)|base.B2i32(base.I32_trunc_sat_f64_u(ao) != 0) != 1 {
		goto t
	}
	if y != 0 {
		goto r
	}
t:
	if y == 0 {
		goto u
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn1197(m, l0, x&39, g, b+32, w, b+16, b, l4, l5)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
k:
	Fn1758(m, 42, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
l:
	if base.F64_ge(d, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	q = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
w:
	k = base.I64_extend_i32_u(q) | -2212217395085312
	goto e
m:
	D = 9221120237041090560
	goto n
h:
	L = 0
	o = Fn1738(m, L, 4)
	a = m.M
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	i = o + N
	E = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(d, float64(0))
	if uint64(E) < 4294967296 {
		goto x
	}
	p = 2
y:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	q = o
	goto w
x:
	p = 1
	goto y
c:
	l = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
o:
	if base.F64_ge(e, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
z:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	t = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
A:
	l = base.I64_extend_i32_u(t) | -2212217395085312
	goto f
p:
	I = 9221120237041090560
	goto q
i:
	O = 0
	r = Fn1738(m, O, 4)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	j = r + P
	J = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(e, float64(0))
	if uint64(J) < 4294967296 {
		goto B
	}
	s = 2
C:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	t = r
	goto A
B:
	s = 1
	goto C
a:
	return
u:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	Fn1196(m, l0, g, b+80, w, b+64, b+48, l4, l5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1702(m *base.Module, l0 int32) {
	a := m.M
	var l, U, b, v, w, x, n, o, y, p, V, q, z, A, B, W int32
	var h, X, Y, C, r, s, i, D, Z, aa, E, ab, F, G, c, H int32
	var e, d, I, ac, j, ad, J, ae, K, L, af, ag, ah, ai, aj, ak int32
	var al, am, k, an, N, ao, O, P, ap, aq, ar, Q, R, t, S, T int32
	var as, u, at, au, av, aw int32
	var f, g, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	_, _, _ = W, Y, Z
	l = 0
	U = m.G0
	b = U - 208
	m.G0 = b
	v = -1
	w = l
	x = l
	n = l
	o = l
i:
	if v == 1 {
		c = w
		H = x
		e = n
		d = o
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	p = y + l0
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	q = y + V
	f = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if 18444492273895866367 < uint64(f) {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
e:
	g = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if 18444492273895866367 < uint64(g) {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
f:
	B = *(*int32)(unsafe.Add(a, uint32(p)+28))
	W = 0
	h = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = h + 1
	X = *(*int32)(unsafe.Add(a, _consts[44]))
	if h < X {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
	Y = 0
	C = *(*int32)(unsafe.Add(a, _consts[43]))
	r = *(*int32)(unsafe.Add(a, _consts[44]))
	if C <= r {
		D = r
		goto l
	}
	s = r
m:
	if s != 0 {
		goto n
	}
	i = 8
o:
	if i < C {
		s = i
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = i
	D = i
l:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[45]))
	E = Fn386(m, aa, D*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[45])) = E
	if E != 0 {
		goto g
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = b + 208
	return
b:
	goto p
q:
	ar = int32(m.ExcTag)
	aV = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ar == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
d:
	if H != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	ax = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	I = b + 72
	ac = *(*int32)(unsafe.Add(a, uint32(c)+136))
	switch ac {
	case 0:
		goto a
	default:
	case 2:
		goto u
	}
	Fn1761(m, 33561643)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if f&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
		z = b + 176
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
k:
	if g&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
		A = b + 160
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
g:
	ab = *(*int32)(unsafe.Add(a, _consts[45]))
	F = ab + h*164
	G = b + 124
	if G == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	c = q
	H = 0
	e = B
	d = h
	goto d
n:
	i = s << 1
	goto o
v:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	al = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, _consts[101])) = al
	aL = *(*int64)(unsafe.Add(a, _consts[102]))
	aM = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, _consts[102])) = aM
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = aL
	aN = *(*int64)(unsafe.Add(a, _consts[103]))
	aO = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, _consts[103])) = aO
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = aN
	am = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, _consts[104])) = am
	k = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if k == ak {
		goto c
	}
	an = 0
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	if N == an {
		goto c
	}
	if uint32(k) < uint32(N) {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, _consts[15]))
	O = int32(uint32(k) >> 5)
	P = ao + O&134217472 + O&224
	aP = *(*int64)(unsafe.Add(a, uint32(P)))
	aQ = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if aP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(aQ^-1) == 0 {
		goto c
	}
w:
	ap = *(*int32)(unsafe.Add(a, _consts[14]))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(k)>>9)))) = uint8(aq)
c:
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	aR = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	Fn881(m, b+128, b+104, b+88)
	a = m.M
	goto b
x:
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = d
	if ah == ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	aD = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	Fn530(m, b+144, b+56, b+40)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto q
	}
	goto b
a:
	ah = Fn1877(m, c)
	a = m.M
	goto x
u:
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = e
	az = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aA
	j = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if j == 0 {
		goto a
	}
	ad = 0
	J = *(*int32)(unsafe.Add(a, _consts[13]))
	if J == ad {
		goto a
	}
	if uint32(j) < uint32(J) {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, _consts[15]))
	K = int32(uint32(j) >> 5)
	L = ae + K&134217472 + K&224
	aB = *(*int64)(unsafe.Add(a, uint32(L)))
	aC = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if aB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&(aC^-1) == 0 {
		goto a
	}
z:
	af = *(*int32)(unsafe.Add(a, _consts[14]))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(j)>>9)))) = uint8(ag)
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	aH = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	Fn1872(m, b+24, c, b+8)
	a = m.M
	goto b
r:
	Q = int32(aV)
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	t = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = b + 124
	T = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if T == 0 {
		goto h
	}
	if S == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if as == S {
		goto A
	}
	u = 0
B:
	if u != 0 {
		at = *(*int32)(unsafe.Add(a, uint32(b)+204))
		au = *(*int32)(unsafe.Add(a, uint32(b)+200))
		av = *(*int32)(unsafe.Add(a, uint32(b)+196))
		v = u
		w = at
		x = R
		n = au
		o = av
		goto i
	}
	Fn22(m, t, R)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	u = T
	goto B
}
func Fn1766(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, C, ak, al, g, am, D, E, h, q, an, F, G, H, I, J int32
	var ao, ap, K, L, r, aq, d, N, ar, s, e, O, b, i, j, P int32
	var t, Q, u, v, w, R, k, S, l, c, x, T, y, U, V, W int32
	var X, Y, Z, z, aa, n, f, ab, ac, ad, ae, af, ag, A, ah, ai int32
	var o int32
	var p, as, at, au, av, aw, aj, ax, ay int64
	_, _ = ak, an
	if l0 != 1 {
		goto j
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[107]))
	if C == B {
		o = B
		goto a
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[108]))
	g = int32(uint32(al) >> 6)
	am = *(*int32)(unsafe.Add(a, _consts[53]))
	D = int32(uint32(am) >> 19)
	if uint32(D) < uint32(g) {
		goto b
	}
	E = D - g + 1
	h = g<<3 + 33732496
	q = 0 - g<<6
k:
	p = *(*int64)(unsafe.Add(a, uint32(h)))
	if p == 0 {
		goto l
	}
	an = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = C + -1
	*(*int64)(unsafe.Add(a, uint32(h))) = (p + -1) & p
	F = base.I32_wrap_i64(base.I64_ctz(p)) - q
	*(*int32)(unsafe.Add(a, _consts[108])) = F + 1
	return F
a:
	return o
j:
	if 16 < uint32(l0) {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[109]))))
	if I == 0 {
		goto c
	}
	J = I + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[109]))) = uint8(J)
	ao = *(*int32)(unsafe.Add(a, uint32(l0<<5+J&255<<2)+uint32(_consts[110])))
	o = ao
	goto a
b:
	H = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = H
	return H
l:
	G = E + -1
	if G != 0 {
		E = G
		h = h + 8
		q = q + -64
		goto k
	}
	goto b
c:
	ap = 0
	K = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(K) < uint32(l0) {
		o = ap
		goto a
	}
	L = 0
	r = *(*int32)(unsafe.Add(a, _consts[111]))
	aq = *(*int32)(unsafe.Add(a, _consts[13]))
	d = int32(uint32(aq) >> 13)
	if uint32(d) < uint32(r) {
		goto m
	}
	N = d
n:
	ar = *(*int32)(unsafe.Add(a, _consts[53]))
	s = int32(uint32(ar) >> 13)
	if uint32(r) < uint32(s) {
		goto o
	}
	e = d
p:
	if uint32(s) <= uint32(e) {
		k = L
		goto d
	}
	O = 0
	b = e
	i = O
	j = O
q:
	P = b & 63
	if P|i != 0 {
		goto e
	}
	as = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3))+uint32(_consts[112])))
	if as != 0 {
		goto e
	}
	u = b | 63
	v = 0
	w = j
f:
	R = u + 1
	if uint32(R) < uint32(s) {
		b = R
		i = v
		j = w
		goto q
	}
	k = 0
d:
	if k != 0 {
		aa = L
		n = k
		goto r
	}
	if uint32(e) <= uint32(d) {
		goto g
	}
	S = 0
	l = S
	c = d
	x = S
s:
	T = c & 63
	if T|l != 0 {
		goto t
	}
	au = *(*int64)(unsafe.Add(a, uint32(int32(uint32(c)>>3))+uint32(_consts[112])))
	if au == 0 {
		goto u
	}
t:
	av = *(*int64)(unsafe.Add(a, uint32(int32(uint32(c)>>3)&536870904)+uint32(_consts[112])))
	if int64(uint64(av)>>(uint(base.I64_extend_i32_u(T))%64))&1 == 0 {
		V = c
		goto h
	}
	if l != 0 {
		goto v
	}
	y = c
w:
	U = l + 1
	if U != l0 {
		W = U
		X = c
		Y = y
		goto i
	}
	z = y
x:
	aa = base.B2i32(z == 0)
	n = z
r:
	if aa != 0 {
		o = 0
		goto a
	}
	if l0 == 0 {
		goto y
	}
	f = n
	ab = l0 & -2
z:
	ac = 3
	ad = 536870904
	ae = int32(uint32(f)>>(uint(ac)%32)) & ad
	aw = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[112])))
	aj = -2
	*(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[112]))) = aw & base.I64_rotl(aj, base.I64_extend_i32_u(f))
	af = f + 1
	ag = int32(uint32(af)>>(uint(ac)%32)) & ad
	ax = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[112]))) = ax & base.I64_rotl(aj, base.I64_extend_i32_u(af))
	A = f + 2
	ah = ab + -2
	if ah != 0 {
		f = A
		ab = ah
		goto z
	}
	if l0&1 == 0 {
		goto A
	}
	ai = int32(uint32(A)>>3) & 536870904
	ay = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[112]))) = ay & base.I64_rotl(int64(-2), base.I64_extend_i32_u(A))
A:
	*(*int32)(unsafe.Add(a, _consts[107])) = K - l0
y:
	*(*int32)(unsafe.Add(a, _consts[111])) = n + l0
	return n
m:
	N = r
	goto n
o:
	e = N
	goto p
e:
	at = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3)&536870904)+uint32(_consts[112])))
	if base.B2i32(int64(uint64(at)>>(uint(base.I64_extend_i32_u(P))%64))&1 == 0) != 0 {
		u = b
		v = 0
		w = j
		goto f
	}
	if i != 0 {
		goto B
	}
	t = b
C:
	Q = i + 1
	if Q == l0 {
		k = t
		goto d
	}
	u = b
	v = Q
	w = t
	goto f
B:
	t = j
	goto C
g:
	z = 0
	goto x
i:
	Z = X + 1
	if uint32(Z) < uint32(e) {
		l = W
		c = Z
		x = Y
		goto s
	}
	goto g
h:
	W = 0
	X = V
	Y = x
	goto i
u:
	V = c | 63
	goto h
v:
	y = x
	goto w
}
func Fn1771(m *base.Module) {
	a := m.M
	var w, c, x, h, i, y, b, j, z, A, f, B, C, D, E, F int32
	var k, G, H, l, I, e, g, J, n, o, p, K, q, L, r, N int32
	var O, P, s, Q, t, u, R int32
	var d, S, v int64
	var T, U float64
	_, _, _ = B, K, Q
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	x = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(x) <= uint32(c+8) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = c + 8
d:
	h = *(*int32)(unsafe.Add(a, _consts[43]))
	if h < 1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn1824(m, i, i+h*164)
	a = m.M
e:
	y = m.G0
	b = y - 16
	m.G0 = b
	d = *(*int64)(unsafe.Add(a, _consts[114]))
	if uint64(d) < 18444492273895866368 {
		goto b
	}
	if d&4398046511104 == 0 {
		goto f
	}
	Fn1739(m, b, d)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+8))
	v = S
g:
	j = base.I32_wrap_i64(v)
	if uint32(j) < 3 {
		goto b
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)))
	Fn1770(m, T, j)
	a = m.M
b:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[115]))
	if A == z {
		goto h
	}
	f = 0
i:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[116]))
	D = *(*int32)(unsafe.Add(a, _consts[117]))
	E = *(*int32)(unsafe.Add(a, _consts[118]))
	F = *(*int32)(unsafe.Add(a, uint32(C+(D+-1)&(f+E)<<2)))
	Fn1799(m, F)
	a = m.M
	k = f + 1
	G = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(k) < uint32(G) {
		f = k
		goto i
	}
h:
	m.G0 = b + 16
	H = 0
	l = *(*int32)(unsafe.Add(a, _consts[101]))
	if l == H {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	e = l
j:
	g = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if g == 0 {
		n = e
		goto k
	}
	J = Fn1792(m, g)
	a = m.M
	if J == 0 {
		goto l
	}
	n = I + g
k:
	Fn1876(m, n)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if o != 0 {
		e = o
		goto j
	}
a:
	p = *(*int32)(unsafe.Add(a, _consts[119]))
	if p < 1 {
		goto m
	}
	K = 0
	q = p + -1
	*(*int32)(unsafe.Add(a, _consts[119])) = q
	L = *(*int32)(unsafe.Add(a, _consts[120]))
	r = L + q<<3
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	O = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn1772(m, N, O)
	a = m.M
	goto a
f:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	v = int64(uint64(d)>>43) & 255
	goto g
c:
	m.G0 = c + 16
	return
m:
	P = 0
	s = *(*int32)(unsafe.Add(a, _consts[121]))
	if s == P {
		goto c
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = s + -1
	t = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = (t + 1) & 15
	u = t << 4
	U = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[123])))
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[124])))
	Fn1773(m, U, R)
	a = m.M
	goto a
	goto c
}
func Fn1776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, o, b, g, c, p, q, r, X, s, e, t, u, v, h, w int32
	var Y, x, y, z, A, B, C, D, E, Z, j, F, G, f, i, aa int32
	var ab, ac, ad, k, H, I, l, ae, af, J, n, ag, d, K, ah, ai int32
	var L, aj, ak, N, al, am, O, P, an, ao int32
	var Q, ap, R, S, aq, T, U, V, ar, as int64
	W = 0
	o = *(*int32)(unsafe.Add(a, _consts[49]))
	b = o + l0*12
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[125]))))
	p = c << 3
	q = 1
	if uint32(q) < uint32(p) {
		goto d
	}
	r = q
e:
	X = *(*int32)(unsafe.Add(a, _consts[15]))
	Q = int64(*(*uint16)(unsafe.Add(a, uint32(b))))
	s = W
	e = X + l0<<8
	t = r
f:
	ap = *(*int64)(unsafe.Add(a, uint32(e)))
	u = e + 16
	R = *(*int64)(unsafe.Add(a, uint32(u)))
	v = e + 8
	S = *(*int64)(unsafe.Add(a, uint32(v)))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_popcnt(R&S)*Q + aq
	T = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = T
	if l1 != 0 {
		goto g
	}
	U = T
h:
	V = ap & (S | U)
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	h = s + base.I32_wrap_i64(base.I64_popcnt(V))
	w = t + -1
	if w != 0 {
		s = h
		e = e + 32
		t = w
		goto f
	}
	if h != 0 {
		goto i
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Y&4 == 0 {
		goto b
	}
	x = g << 2
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[126])))
	if y == 0 {
		goto b
	}
	z = y + -1
	if z != l0 {
		goto j
	}
	E = x + 33799296
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
b:
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(j)
	F = 3
	G = c & F
	if uint32((c+-1)&255) < uint32(F) {
		H = j
		goto l
	}
	f = 0
m:
	i = 0
	aa = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(aa+l0+f))) = uint8(i)
	ab = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(ab+l0+f+1))) = uint8(i)
	ac = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(ac+l0+f+2))) = uint8(i)
	ad = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(ad+l0+f+3))) = uint8(i)
	k = f + 4
	if c&252 != k {
		f = k
		goto m
	}
	if G == 0 {
		goto n
	}
	H = k
l:
	I = G
	l = H + l0
o:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(af+l))) = uint8(ae)
	J = I + -1
	if J != 0 {
		I = J
		l = l + 1
		goto o
	}
n:
	if 15 <= uint32((c+-2)&255) {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))))
	if 7 < uint32(n) {
		goto c
	}
	ag = n + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(c<<5+n<<2)+uint32(_consts[110]))) = l0
	return
d:
	r = p
	goto e
g:
	U = R ^ -1
	goto h
a:
	return
i:
	al = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(al)
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = as + base.I64_extend_i32_u(h)*Q
	am = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[127]))))
	if uint32(am) <= uint32(h) {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if O&4 != 0 {
		goto a
	}
	P = g << 2
	an = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	ao = O | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[126]))) = l0 + 1
	goto a
j:
	A = z
p:
	B = o + A*12
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C == 0 {
		goto b
	}
	D = C + -1
	if D != l0 {
		A = D
		goto p
	}
	E = B + 8
	goto k
c:
	d = l0
	K = c
q:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*uint8)(unsafe.Add(a, uint32(ai+d))) = uint8(ah)
	L = int32(uint32(d)>>3) & 536870904
	ar = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[112]))) = int64(1)<<(uint(base.I64_extend_i32_u(d))%64) | ar
	aj = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = aj + 1
	ak = *(*int32)(unsafe.Add(a, _consts[108]))
	if uint32(ak) <= uint32(d) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = d
r:
	N = K + -1
	if N != 0 {
		d = d + 1
		K = N
		goto q
	}
	goto a
	goto a
}
func Fn1821(m *base.Module) {
	a := m.M
	var af, b, ag, ah, ai, aj, e, k, s, t, D, u, E, v, F, G int32
	var f, c, ak, l, al, am, d, g, an, ao, w, x, H, y, h, I int32
	var J, K, L, N, O, ap, aq, P, Q, R, S, T, ar, as, U, V int32
	var W, at, X, n, au, z, av, A, aw, ax, ay, az, Y, Z, aa, B int32
	var o, C, ab, aA int32
	var aB, p, aC, ac, aD, i, aE, aF, j, aG, aH int64
	var q, ad, r, ae float64
	_, _ = at, aw
	af = m.G0
	b = af - 64
	m.G0 = b
	ag = *(*int32)(unsafe.Add(a, _consts[128]))
	if ag < 1 {
		goto h
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, _consts[129]))
	e = ai
	k = aj
	s = ah
i:
	t = *(*int32)(unsafe.Add(a, uint32(k+s<<2)))
	D = e + t
	u = *(*int32)(unsafe.Add(a, uint32(D)))
	if u != 0 {
		goto j
	}
	E = 0
	d = E
	g = E
a:
	an = *(*int32)(unsafe.Add(a, _consts[130]))
	if an != 0 {
		goto k
	}
	w = 1
l:
	if uint32(d) <= uint32(w) {
		o = e
		C = k
		goto b
	}
	x = w
	H = 1
m:
	y = x
	h = e + g + x<<3
n:
	aD = *(*int64)(unsafe.Add(a, uint32(h)))
	if aD == -1 {
		goto o
	}
	I = h + 16
	i = *(*int64)(unsafe.Add(a, uint32(I)))
	if 18444492273895866367 < uint64(i) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
c:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	K = b + 16
	q = *(*float64)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if L != 4 {
		ad = q
		goto q
	}
	if base.F64_lt(q, float64(2.251799813685248e+15)) != 0 {
		goto d
	}
	ad = base.F64_add(q, float64(-2.251799813685248e+15))
q:
	N = 1
	O = base.I32_trunc_sat_f64_s(ad)
	if O < N {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(O) < uint32(ap) {
		P = N
		goto r
	}
d:
	aq = Fn1796(m, q, L)
	a = m.M
	P = aq
r:
	if P != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(I))) = -2251799813685248
s:
	j = *(*int64)(unsafe.Add(a, uint32(h)))
	if 18444492273895866367 < uint64(j) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
e:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	r = *(*float64)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R != 4 {
		ae = r
		goto u
	}
	if base.F64_lt(r, float64(2.251799813685248e+15)) != 0 {
		goto f
	}
	ae = base.F64_add(r, float64(-2.251799813685248e+15))
u:
	S = 1
	T = base.I32_trunc_sat_f64_s(ae)
	if T < S {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(T) < uint32(ar) {
		U = S
		goto v
	}
f:
	as = Fn1796(m, r, R)
	a = m.M
	U = as
v:
	if U == 0 {
		goto w
	}
o:
	V = y + 3
	if uint32(V) < uint32(d) {
		y = V
		h = h + 24
		goto n
	}
	if H&1 == 0 {
		goto g
	}
	o = e
	C = k
b:
	*(*int32)(unsafe.Add(a, uint32(o+t)+4)) = d
	ab = s + 1
	aA = *(*int32)(unsafe.Add(a, _consts[128]))
	if ab < aA {
		e = o
		k = C
		s = ab
		goto i
	}
h:
	m.G0 = b + 64
	return
x:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	v = e + u
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	G = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(F) < uint32(G) {
		goto y
	}
	f = G
z:
	c = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if c == u+16 {
		d = f
		g = c
		goto a
	}
	if c < 1 {
		d = f
		g = c
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[15]))
	l = ak + int32(uint32(c)>>5)&67108832
	aB = *(*int64)(unsafe.Add(a, uint32(l)))
	p = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(c)>>4))) % 64)
	if aB&p == 0 {
		d = f
		g = c
		goto a
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[130]))
	if am == al {
		goto A
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if aC&p == 0 {
		d = f
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = 1
A:
	ac = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if ac&p != 0 {
		d = f
		g = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ac | p
	d = f
	g = c
	goto a
y:
	f = F
	goto z
k:
	ao = *(*int32)(unsafe.Add(a, uint32(D)+4))
	w = ao
	goto l
B:
	at = 0
	X = *(*int32)(unsafe.Add(a, _consts[132]))
	n = *(*int32)(unsafe.Add(a, _consts[133]))
	au = *(*int32)(unsafe.Add(a, _consts[134]))
	if n != au {
		Y = e
		Z = k
		aa = X
		B = n
		goto C
	}
	if n != 0 {
		goto D
	}
	z = 64
E:
	*(*int32)(unsafe.Add(a, _consts[134])) = z
	av = 0
	A = Fn386(m, X, z<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[132])) = A
	if A == av {
		goto x
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*int32)(unsafe.Add(a, _consts[133]))
	az = *(*int32)(unsafe.Add(a, _consts[129]))
	Y = ax
	Z = az
	aa = A
	B = ay
C:
	*(*int32)(unsafe.Add(a, _consts[133])) = B + 1
	*(*int32)(unsafe.Add(a, uint32(aa+B<<2))) = t
	o = Y
	C = Z
	goto b
g:
	goto B
w:
	*(*int64)(unsafe.Add(a, uint32(h))) = -1
	W = y + 3
	if uint32(W) < uint32(d) {
		x = W
		H = 0
		goto m
	}
	goto g
p:
	if i&4398046511104 != 0 {
		J = b + 48
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
t:
	if j&4398046511104 != 0 {
		Q = b + 32
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
D:
	z = n << 1
	goto E
}
func Fn1856(m *base.Module, l0 int32, l1 float64, l2 int32) {
	a := m.M
	var bV, b, bW, y, T, bX, z, U, ay, az, aA, bY, aB, A, aC, V int32
	var bZ, aD, B, aE, C, W, aF, aG, aH, D, aI, aJ, aK, aL, X, E int32
	var F, aM, aN, Y, aO, aP, G, b0, Z, b1, aa, p, aQ, aR, b2, j int32
	var q, b3, b4, b5, ab, b6, aS, ac, H, b7, b8, aT, b9, ca, cb, cc int32
	var aU, aV, ad, I, cd, ce, cf, aW, cg, k, r, ch, ci, cj, ae, ck int32
	var aX, af, J, cl, cm, aY, cn, co, cp, cq, K, cr, cs, aZ int32
	var e, s, a0, g, a1, a2, L, h, N, i, a3, a4, c, a5, a6, a7 float64
	var O, t, a8, a9, ba, P, l, d, u, bb, ag, bc, bd, f, be, bf float64
	var n, bg float64
	var v, ah, bh, bi, bj, w, ai, bk, bl, bm, bn, x, aj, o, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, ak, al, am, an, bz, bA, ao int64
	var ap, Q, aq, bB, ar, bC, ct, cu, bD, as, cv, cw, bE, bF, at, bG int64
	var au, bH, bI, R, bJ, bK, bL, cx, cy, cz, bM, av, cA, cB, bN, bO int64
	var aw, bP, ax, bQ, bR, S, bS, bT, bU, cC int64
	_, _, _, _, _, _ = b4, b9, cc, ci, cn, cq
	bV = m.G0
	b = bV - 2208
	m.G0 = b
	if l2 == 10 {
		goto v
	}
	if base.I64_reinterpret_f64(l1)&9223372036854775807 <= 9218868437227405311 {
		goto w
	}
v:
	Fn1855(m, l0, l1)
	a = m.M
x:
	m.G0 = b + 2208
	return
w:
	if base.F64_lt(l1, float64(0)) != 0 {
		goto y
	}
	e = l1
z:
	s = base.F64_floor(e)
	a0 = base.F64_sub(e, s)
	g = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(e, e)&base.F64_eq(g, g) != 0 {
		goto A
	}
	L = base.F64_add(e, g)
b:
	h = base.F64_mul(base.F64_sub(L, e), float64(0.5))
	N = float64(0)
	i = float64(1)
	if base.F64_eq(N, N)&base.F64_eq(i, i) != 0 {
		goto B
	}
	c = base.F64_add(N, i)
c:
	if base.F64_ne(h, h) != 0 {
		a7 = c
		goto g
	}
	if base.F64_eq(c, c) != 0 {
		goto C
	}
	O = h
h:
	if base.F64_ge(a0, O) != 0 {
		goto D
	}
	d = base.F64_convert_i32_s(l2)
	u = s
	A = 1100
d:
	bb = base.F64_div(u, d)
	if base.F64_ge(bb, float64(9.007199254740992e+15)) == 0 {
		bd = u
		aD = 1100
		goto E
	}
	ag = bb
	aC = 1100
F:
	V = aC + -1
	bZ = 48
	*(*uint8)(unsafe.Add(a, uint32(V+b))) = uint8(bZ)
	bc = base.F64_div(ag, d)
	if base.F64_ge(bc, float64(9.007199254740992e+15)) != 0 {
		ag = bc
		aC = V
		goto F
	}
	bd = ag
	aD = V
E:
	f = bd
	B = aD + -1
G:
	x = base.I64_reinterpret_f64(d)
	aj = x << 1
	if aj == 0 {
		goto i
	}
	if base.F64_ne(d, d) != 0 {
		goto i
	}
	o = base.I64_reinterpret_f64(f)
	aE = 2047
	C = base.I32_wrap_i64(int64(uint64(o)>>52)) & aE
	if C != aE {
		goto H
	}
i:
	be = base.F64_mul(f, d)
	n = base.F64_div(be, be)
a:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_trunc_sat_f64_s(n))+uint32(_consts[135]))))
	*(*uint8)(unsafe.Add(a, uint32(b+B))) = uint8(b0)
	Z = B + -1
	bg = base.F64_div(base.F64_sub(f, n), d)
	if base.F64_gt(bg, float64(0)) != 0 {
		f = bg
		B = Z
		goto G
	}
	if base.F64_lt(l1, float64(0)) != 0 {
		goto I
	}
	aa = B + 0
J:
	p = A - aa
	aQ = p + 4
	if uint32(aQ) < 8193 {
		goto K
	}
	aR = 195
	b2 = m.G0
	j = b2 - 32
	m.G0 = j
	q = aQ
j:
	b3 = *(*int32)(unsafe.Add(a, _consts[13]))
	if b3 != 0 {
		goto L
	}
	Fn1762(m)
	a = m.M
	goto j
D:
	bW = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+1100)) = uint8(bW)
	t = base.F64_convert_i32_s(l2)
	a8 = a0
	a9 = O
	y = 1101
M:
	ba = base.F64_mul(a8, t)
	T = base.I32_trunc_sat_f64_s(ba)
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[135]))))
	*(*uint8)(unsafe.Add(a, uint32(b+y))) = uint8(bX)
	P = base.F64_mul(a9, t)
	l = base.F64_sub(ba, base.F64_convert_i32_s(T))
	if base.F64_gt(l, float64(0.5)) != 0 {
		goto N
	}
	if T&1 == 0 {
		goto e
	}
	if base.F64_ne(l, float64(0.5)) != 0 {
		goto e
	}
	if base.F64_gt(base.F64_add(P, l), float64(1)) != 0 {
		goto k
	}
e:
	aB = y + 1
	if base.F64_ge(l, P) != 0 {
		a8 = l
		a9 = P
		y = aB
		goto M
	}
	d = t
	u = s
	A = aB
	goto d
y:
	e = base.F64_neg(l1)
	goto z
A:
	v = base.I64_reinterpret_f64(e)
	ah = base.I64_reinterpret_f64(g)
	if v == ah {
		a2 = g
		goto l
	}
	bh = 9223372036854775807
	bi = ah & bh
	bj = v & bh
	if bj != 0 {
		goto O
	}
	if bi == 0 {
		goto P
	}
	a1 = base.F64_copysign(float64(5e-324), g)
Q:
	L = a1
	goto b
l:
	L = a2
	goto b
O:
	if uint64(bi) < uint64(bj) {
		goto R
	}
	if -1 < ah^v {
		goto S
	}
R:
	L = base.F64_reinterpret_i64(v + -1)
	goto b
P:
	a1 = g
	goto Q
S:
	a2 = base.F64_reinterpret_i64(v + 1)
	goto l
B:
	w = base.I64_reinterpret_f64(N)
	ai = base.I64_reinterpret_f64(i)
	if w == ai {
		a4 = i
		goto m
	}
	bk = 9223372036854775807
	bl = ai & bk
	bm = w & bk
	if bm != 0 {
		goto T
	}
	if bl == 0 {
		goto U
	}
	a3 = base.F64_copysign(float64(5e-324), i)
V:
	c = a3
	goto c
m:
	c = a4
	goto c
T:
	if uint64(bl) < uint64(bm) {
		goto W
	}
	if -1 < ai^w {
		goto X
	}
W:
	c = base.F64_reinterpret_i64(w + -1)
	goto c
U:
	a3 = i
	goto V
X:
	a4 = base.F64_reinterpret_i64(w + 1)
	goto m
g:
	O = a7
	goto h
C:
	bn = base.I64_reinterpret_f64(h)
	if -1 < base.I64_reinterpret_f64(c)^bn {
		goto Y
	}
	if bn < 0 {
		goto Z
	}
	a5 = h
aa:
	O = a5
	goto h
Y:
	if base.F64_lt(h, c) != 0 {
		goto ab
	}
	a6 = h
ac:
	a7 = a6
	goto g
Z:
	a5 = c
	goto aa
ab:
	a6 = c
	goto ac
k:
	z = y + 2
ad:
	if z != 1102 {
		goto ae
	}
	d = t
	u = base.F64_add(s, float64(1))
	A = 1100
	goto d
N:
	if base.F64_gt(base.F64_add(P, l), float64(1)) == 0 {
		goto e
	}
	goto k
af:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[136]))))
	*(*uint8)(unsafe.Add(a, uint32(b+U+-1))) = uint8(bY)
	d = t
	u = s
	A = U
	goto d
ae:
	U = z + -1
	ay = int32(*(*int8)(unsafe.Add(a, uint32(b+z+-2))))
	if 57 < ay {
		goto ag
	}
	az = -48
ah:
	aA = ay + az
	if l2 <= aA+1 {
		z = U
		goto ad
	}
	goto af
ag:
	az = -87
	goto ah
H:
	bo = o << 1
	if uint64(aj) < uint64(bo) {
		goto ai
	}
	if bo == aj {
		goto aj
	}
	bf = f
ak:
	n = bf
	goto a
ai:
	W = base.I32_wrap_i64(int64(uint64(x)>>52)) & 2047
	if C != 0 {
		goto al
	}
	aF = 0
	bp = o << 12
	if bp < 0 {
		D = aF
		goto am
	}
	bq = bp
	aG = aF
an:
	aH = aG + -1
	br = bq << 1
	if -1 < br {
		bq = br
		aG = aH
		goto an
	}
	D = aH
am:
	bs = o << (uint(base.I64_extend_i32_u(1-D)) % 64)
	if W != 0 {
		bu = bs
		aI = D
		goto n
	}
	bv = bs
	aJ = D
ao:
	bw = x << 12
	if 0 <= bw {
		goto ap
	}
	X = 0
aq:
	ak = x << (uint(base.I64_extend_i32_u(1-X)) % 64)
	al = bv
	E = aJ
	F = X
ar:
	if E <= F {
		ao = al
		Y = E
		goto o
	}
	am = al
	aM = E
as:
	an = am - ak
	if an <= -1 {
		bz = am
		goto p
	}
	if an != 0 {
		bz = an
		goto p
	}
	n = base.F64_mul(f, float64(0))
	goto a
aj:
	bf = base.F64_mul(f, float64(0))
	goto ak
n:
	ak = x&4503599627370495 | 4503599627370496
	al = bu
	E = aI
	F = W
	goto ar
al:
	bt = o&4503599627370495 | 4503599627370496
	if W == 0 {
		bv = bt
		aJ = C
		goto ao
	}
	bu = bt
	aI = C
	goto n
ap:
	bx = bw
	aK = 0
at:
	aL = aK + -1
	by = bx << 1
	if -1 < by {
		bx = by
		aK = aL
		goto at
	}
	X = aL
	goto aq
o:
	ap = ao - ak
	if ap <= -1 {
		Q = ao
		goto q
	}
	if ap != 0 {
		Q = ap
		goto q
	}
	n = base.F64_mul(f, float64(0))
	goto a
au:
	ao = bA
	Y = F
	goto o
p:
	bA = bz << 1
	aN = aM + -1
	if F < aN {
		am = bA
		aM = aN
		goto as
	}
	goto au
q:
	if 4503599627370495 < uint64(Q) {
		ar = Q
		G = Y
		goto av
	}
	aq = Q
	aO = Y
aw:
	aP = aO + -1
	bB = aq << 1
	if uint64(aq) < 2251799813685248 {
		aq = bB
		aO = aP
		goto aw
	}
	ar = bB
	G = aP
av:
	if G <= 0 {
		goto ax
	}
	bC = ar + -4503599627370496 | base.I64_extend_i32_u(G)<<52
ay:
	n = base.F64_reinterpret_i64(bC | o&int64(-9223372036854775807-1))
	goto a
ax:
	bC = int64(uint64(ar) >> (uint(base.I64_extend_i32_u(1-G)) % 64))
	goto ay
I:
	b1 = 45
	*(*uint8)(unsafe.Add(a, uint32(b+Z))) = uint8(b1)
	aa = Z
	goto J
f:
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = cs + K
	*(*int32)(unsafe.Add(a, uint32(aZ))) = p
	if p == cr {
		goto az
	}
	base.MemoryCopy(m, aZ+4, b+aa, p)
az:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(K)
	goto x
K:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+11)>>3))+uint32(_consts[52]))))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[3]))))
	ad = aU * 12
	I = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[4])))
	cd = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[5])))
	if uint32(cd) <= uint32(I) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[4]))) = I + aV
	ce = *(*int32)(unsafe.Add(a, _consts[6]))
	cf = 195
	*(*uint8)(unsafe.Add(a, uint32(ce+int32(uint32(I)>>4)))) = uint8(cf)
	K = I
	goto f
aB:
	K = aT
	goto f
aC:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = ca
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	cx = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(cx) >> 20)
	cb = *(*int32)(unsafe.Add(a, _consts[55]))
	cc = Fn1732(m, cb, 33561946, j)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = j + 32
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4]))) = H + aS
	b8 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(H)>>4)))) = uint8(aR)
	aT = H
	goto r
L:
	b4 = 0
	ct = *(*int64)(unsafe.Add(a, _consts[56]))
	cu = *(*int64)(unsafe.Add(a, _consts[57]))
	bD = ct + cu
	as = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	cv = *(*int64)(unsafe.Add(a, _consts[59]))
	if cv < 51 {
		au = as
		goto aE
	}
	cw = *(*int64)(unsafe.Add(a, _consts[60]))
	bE = cw << 1
	bF = 134217728
	if bE < bF {
		goto aF
	}
	at = bF
aG:
	if as < at {
		goto aH
	}
	bG = as
aI:
	au = bG
aE:
	bH = 134217728
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if uint64(bI) < uint64(bH) {
		goto aJ
	}
	R = 0
aK:
	bJ = 1048576
	if uint64(bJ) < uint64(R) {
		goto aL
	}
	bK = bJ
aM:
	if uint64(R) < uint64(au) {
		goto aN
	}
	bL = au
aO:
	if bD < bL {
		goto aP
	}
	*(*int64)(unsafe.Add(a, _consts[56])) = 0
	Fn1781(m, bD)
	a = m.M
aP:
	if uint32(q) < 8193 {
		goto aQ
	}
	b5 = Fn1782(m, q, aR)
	a = m.M
	aT = b5
	goto r
aF:
	at = bE
	goto aG
aH:
	bG = at
	goto aI
aJ:
	R = int64(uint64(bH-bI) >> 2)
	goto aK
aL:
	bK = R
	goto aM
aN:
	bL = bK
	goto aO
aQ:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[52]))))
	b6 = Fn1780(m, ab)
	a = m.M
	if b6 == 0 {
		goto aC
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[3]))))
	ac = ab * 12
	H = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[5])))
	if uint32(b7) <= uint32(H) {
		q = aS
		goto j
	}
	goto aD
aA:
	aW = 195
	cg = m.G0
	k = cg - 32
	m.G0 = k
	r = aV
s:
	ch = *(*int32)(unsafe.Add(a, _consts[13]))
	if ch != 0 {
		goto aR
	}
	Fn1762(m)
	a = m.M
	goto s
aS:
	K = aY
	goto f
aT:
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = co
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	cC = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(cC) >> 20)
	cp = *(*int32)(unsafe.Add(a, _consts[55]))
	cq = Fn1732(m, cp, 33561946, k)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = k + 32
	goto aS
u:
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4]))) = J + aX
	cm = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cm+int32(uint32(J)>>4)))) = uint8(aW)
	aY = J
	goto t
aR:
	ci = 0
	cy = *(*int64)(unsafe.Add(a, _consts[56]))
	cz = *(*int64)(unsafe.Add(a, _consts[57]))
	bM = cy + cz
	av = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	cA = *(*int64)(unsafe.Add(a, _consts[59]))
	if cA < 51 {
		ax = av
		goto aU
	}
	cB = *(*int64)(unsafe.Add(a, _consts[60]))
	bN = cB << 1
	bO = 134217728
	if bN < bO {
		goto aV
	}
	aw = bO
aW:
	if av < aw {
		goto aX
	}
	bP = av
aY:
	ax = bP
aU:
	bQ = 134217728
	bR = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if uint64(bR) < uint64(bQ) {
		goto aZ
	}
	S = 0
a0:
	bS = 1048576
	if uint64(bS) < uint64(S) {
		goto a1
	}
	bT = bS
a2:
	if uint64(S) < uint64(ax) {
		goto a3
	}
	bU = ax
a4:
	if bM < bU {
		goto a5
	}
	*(*int64)(unsafe.Add(a, _consts[56])) = 0
	Fn1781(m, bM)
	a = m.M
a5:
	if uint32(r) < 8193 {
		goto a6
	}
	cj = Fn1782(m, r, aW)
	a = m.M
	aY = cj
	goto t
aV:
	aw = bN
	goto aW
aX:
	bP = aw
	goto aY
aZ:
	S = int64(uint64(bQ-bR) >> 2)
	goto a0
a1:
	bT = S
	goto a2
a3:
	bU = bT
	goto a4
a6:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[52]))))
	ck = Fn1780(m, ae)
	a = m.M
	if ck == 0 {
		goto aT
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[3]))))
	af = ae * 12
	J = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4])))
	cl = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[5])))
	if uint32(cl) <= uint32(J) {
		r = aX
		goto s
	}
	goto u
	goto u
}
func Fn1857(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var aG, d, aH, J, g, e, v, aI, K, L, h, N, i, n, aJ, aK int32
	var w, O, P, Q, aL, aM, x, R, S, y, o, T, aN, aO, z, U int32
	var V, b, aP, W, j, k, f, X, Y, aQ, A, Z, aa, ab, ac, ad int32
	var B, C, p, ae, af, D, ag, aR, aS, ah, E, ai, l, aj, ak, F int32
	var al, am, an, ao, ap, aq, q, ar, as, at, aT, c, au, av, aU, aV int32
	var aW, aX, r, aY, aZ, aw, ax, s, G, ay, az, a0, aA, aB, aC, a1 int32
	var H, a2, a3, aD int64
	var a4, I, aE, a5, t, aF, u float64
	aG = m.G0
	d = aG - 272
	m.G0 = d
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = *(*float64)(unsafe.Add(a, uint32(l0)))
	J = base.I32_trunc_sat_f64_u(a4)
	g = aH + J
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(e) < 256 {
		goto j
	}
	v = Fn384(m, e+17, 4)
	a = m.M
	if v == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(e+1)<<5 | 4
	K = v + 16
l:
	h = K
m:
	if e == 1 {
		o = 0
		goto n
	}
	N = 0
	i = N
	n = N
o:
	if H != 67 {
		goto p
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(g+n+4))))
	w = aJ
q:
	O = h + i
	P = 127
	if uint32(w) < uint32(P) {
		goto r
	}
	Q = P
s:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(Q)
	if H == 67 {
		goto t
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g+i+5))))
	x = aL
u:
	R = 127
	if uint32(x) < uint32(R) {
		goto v
	}
	S = R
w:
	*(*uint8)(unsafe.Add(a, uint32(O+1))) = uint8(S)
	y = i + 2
	if e&-2 != y {
		i = y
		n = n + 4
		goto o
	}
	if e&1 == 0 {
		b = h
		goto f
	}
	o = y
n:
	T = g + 4
	if H == 67 {
		goto x
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(T+o))))
	z = aN
y:
	U = 127
	if uint32(z) < uint32(U) {
		goto z
	}
	V = U
A:
	*(*uint8)(unsafe.Add(a, uint32(h+o))) = uint8(V)
	b = h
f:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(aP)
	W = b + 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = base.B2i32(j == 43) | base.B2i32(j == 45)
	if k != 0 {
		goto B
	}
	f = b
C:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if X != 48 {
		goto D
	}
	if k != 0 {
		goto E
	}
	Y = 1
F:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+Y))))
	A = aQ | 32
	Z = A + -98
	if 22 < uint32(Z) {
		goto c
	}
	if int32(1)<<(uint(Z)%32)&4202497 == 0 {
		goto c
	}
	if l1 == 0 {
		goto G
	}
	switch j + -43 {
	case 0, 2:
		goto a
	default:
	}
	if k != 0 {
		goto H
	}
	aa = 2
I:
	ab = b + aa
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac == 0 {
		goto a
	}
	if A == 111 {
		goto J
	}
	ad = 2
K:
	if A == 120 {
		goto L
	}
	B = ad
M:
	C = ac
	p = ab
	I = float64(0)
N:
	ae = (C + -48) & 255
	if uint32(ae) <= 9 {
		D = ae
		goto O
	}
	af = C | 32
	if 25 < uint32((af+-97)&255) {
		goto g
	}
	D = af&255 + -87
O:
	if uint32(B) <= uint32(D) {
		goto g
	}
	ag = p + 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	C = aR
	p = ag
	I = base.F64_add(base.F64_mul(I, base.F64_convert_i32_u(B)), base.F64_convert_i32_u(D))
	goto N
j:
	L = d + 16
	if e == 0 {
		b = L
		goto f
	}
	h = L
	goto m
k:
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = 48
	K = aI
	goto l
p:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g+i+4))))
	w = aK
	goto q
r:
	Q = w
	goto s
t:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(g+n+6))))
	x = aM
	goto u
v:
	S = x
	goto w
x:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(T+o<<1))))
	z = aO
	goto y
z:
	V = z
	goto A
B:
	f = W
	goto C
b:
	if b == d+16 {
		goto h
	}
	if b == 0 {
		goto i
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	ax = int32(1) << (uint(base.I32_wrap_i64(aD)) % 32)
	s = b - ax
	G = int32(int64(base.I32_wrap_i64(int64(uint64(aD)>>5))) + int64(ax))
	if 32768 < uint32(G+4) {
		goto P
	}
	ay = 32 - base.I32_clz(G+3)
	az = ay & 65535 << 2
	a0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ay)&65535)%64))+-4))) = a0
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[138]))) = s
h:
	m.G0 = d + 272
	return u
G:
	if k != 0 {
		goto Q
	}
	aw = W
R:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aw
	if j == 45 {
		goto S
	}
	aF = float64(0)
T:
	u = aF
	goto b
a:
	u = math.Float64frombits(uint64(0x7ff8000000000000))
	goto b
d:
	if uint32(r) <= uint32(f) {
		goto a
	}
	if l1 == 0 {
		u = t
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+J)))
	if r == b+aZ {
		u = t
		goto b
	}
	goto a
c:
	at = d + 12
	aT = m.G0
	c = aT - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	au = c + 16
	Fn1135(m, au, 0)
	a = m.M
	av = 1
	Fn1138(m, c, au, av, av)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	a3 = *(*int64)(unsafe.Add(a, uint32(c)))
	if at == 0 {
		goto U
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(at))) = b + (aU - aV) + aW
U:
	a5 = Fn1919(m, a3, a2)
	a = m.M
	m.G0 = c + 128
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = aX
	t = a5
	goto d
D:
	switch X | 32 + -105 {
	case 0, 5:
		goto V
	default:
		goto c
	}
E:
	Y = 2
	goto F
H:
	aa = 3
	goto I
J:
	ad = 8
	goto K
L:
	B = 16
	goto M
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	r = p
	t = I
	goto d
V:
	aS = 33561399
	ah = 8
	if f != aS {
		goto W
	}
	q = 0
e:
	if q != 0 {
		goto a
	}
	if k != 0 {
		goto X
	}
	ar = 8
Y:
	as = b + ar
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	if j == 45 {
		goto Z
	}
	aE = math.Float64frombits(uint64(0x7ff0000000000000))
aa:
	r = as
	t = aE
	goto d
W:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if E == ai {
		goto ab
	}
	am = 0
	an = E
	ao = ai
ac:
	if uint32(ah) <= uint32(am) {
		aq = 0
		goto ad
	}
	if uint32(an) < uint32(ao) {
		goto ae
	}
	ap = 1
af:
	aq = ap
ad:
	q = aq
	goto e
ab:
	l = 0
	aj = E
ag:
	if aj&255 != 0 {
		goto ah
	}
	q = 0
	goto e
ai:
	am = ak
	an = F
	ao = al
	goto ac
ah:
	if !(uint32(l) < uint32(ah)) {
		q = 0
		goto e
	}
	ak = l + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+1+l))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[140]))))
	if F == al {
		l = ak
		aj = F
		goto ag
	}
	goto ai
ae:
	ap = -1
	goto af
X:
	ar = 9
	goto Y
Z:
	aE = math.Float64frombits(uint64(0xfff0000000000000))
	goto aa
Q:
	aw = b + 2
	goto R
S:
	aF = math.Float64frombits(uint64(0x8000000000000000))
	goto T
i:
	goto h
P:
	aA = 16
	aB = 32 - base.I32_clz(int32(uint32(G+65543)>>(uint(aA)%32))+-1)
	aC = aB & 65535 << 2
	a1 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aB)&65535)%64))<<(uint(aA)%32)+-4))) = a1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[141]))) = s
	goto i
}
func Fn1895(m *base.Module, l0 float64) float64 {
	u := m.M
	var P, f, Q, R, v, w int32
	var l, n, x, j, y int64
	var z, g, h, A, a, B, C, k, D, E, F, G, o, p, H, q float64
	var c, i, I, b, r, e, s, J, K, L, N, O, t, d float64
	P = m.G0
	f = P - 16
	m.G0 = f
	l = base.I64_reinterpret_f64(l0)
	n = int64(uint64(l)>>32) & 2147483647
	if 1072243195 < uint64(n) {
		if 2146435071 < uint64(n) {
			d = base.F64_sub(l0, l0)
		} else {
			Q = Fn1896(m, l0, f)
			u = m.M
			o = *(*float64)(unsafe.Add(u, uint32(f)+8))
			p = *(*float64)(unsafe.Add(u, uint32(f)))
			j = base.I64_reinterpret_f64(p)
			R = base.B2i32(4604249089280835584 < uint64(j&9223372002495037440))
			if 4604249089280835584 < uint64(j&9223372002495037440) {
				if j < 0 {
					H = base.F64_neg(o)
				} else {
					H = o
				}
				q = float64(0)
				c = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(p)), base.F64_sub(float64(3.061616997868383e-17), H))
				v = base.I32_wrap_i64(int64(uint64(j) >> 63))
			} else {
				q = o
				c = p
				v = 0
			}
			w = Q & 1
			i = base.F64_mul(c, c)
			I = base.F64_mul(c, i)
			b = base.F64_mul(i, i)
			r = base.F64_add(base.F64_mul(I, float64(0.3333333333333341)), base.F64_add(q, base.F64_mul(i, base.F64_add(q, base.F64_mul(I, base.F64_add(base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(i, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605)))))))))
			e = base.F64_add(c, r)
			if R == 0 {
				if w == 0 {
					d = e
				} else {
					N = base.F64_div(float64(-1), e)
					y = -4294967296
					O = base.F64_reinterpret_i64(base.I64_reinterpret_f64(e) & y)
					t = base.F64_reinterpret_i64(base.I64_reinterpret_f64(N) & y)
					d = base.F64_add(base.F64_mul(N, base.F64_add(base.F64_add(base.F64_mul(O, t), float64(1)), base.F64_mul(base.F64_sub(r, base.F64_sub(O, c)), t))), t)
				}
			} else {
				if w != 0 {
					s = float64(-1)
				} else {
					s = float64(1)
				}
				J = base.F64_add(c, base.F64_sub(r, base.F64_div(base.F64_mul(e, e), base.F64_add(s, e))))
				K = base.F64_sub(s, base.F64_add(J, J))
				if v&1 != 0 {
					L = base.F64_neg(K)
				} else {
					L = K
				}
				d = L
			}
		}
	} else {
		if uint64(n) < 1044381696 {
			d = l0
		} else {
			z = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), float64(3.061616997868383e-17))
			x = l & 9223372002495037440
			if 4604249089280835584 < uint64(x) {
				g = z
			} else {
				g = l0
			}
			h = base.F64_mul(g, g)
			A = base.F64_mul(g, h)
			a = base.F64_mul(h, h)
			B = float64(0)
			C = base.F64_add(base.F64_mul(A, float64(0.3333333333333341)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(A, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(h, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), B)), B))
			k = base.F64_add(g, C)
			if uint64(x) < 4604249089280835585 {
				d = k
			} else {
				D = float64(1)
				E = base.F64_add(z, base.F64_sub(C, base.F64_div(base.F64_mul(k, k), base.F64_add(k, D))))
				F = base.F64_sub(D, base.F64_add(E, E))
				if l < 0 {
					G = base.F64_neg(F)
				} else {
					G = F
				}
				d = G
			}
		}
	}
	m.G0 = f + 16
	return d
}
func Fn1902(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var e, s, N, O, P, Q, R, S, T, U, aY, aZ, t, c, d, u int64
	var V, v, W, X, w, Y, x, Z, aa, ab, a0, a1, ac, a2, y, ad int64
	var ae, a3, k, af, ag, ah, ai, aj, l, z, A, B, ak, a4, a5, al int64
	var C, am, n, D, E, an, ao, a6, a7, F, o, G, ap, aq, ar, H int64
	var I, J, a8, a9, f, g int64
	var ba, b, as, at, au, av, aw, j, ax, ay, az, aA, aB, K, aC, aD int32
	var aE, aF, aG, aH, aI, h, aJ, aK, aL, aM, aN, aO, aP, aQ, i, aR int32
	var aS, p, q, aT, aU, L, aV, aW, r, aX int32
	e = 0
	ba = m.G0
	b = ba - 128
	m.G0 = b
	s = l4 & 9223372036854775807
	N = 9223090561878065152
	if s == N {
		goto i
	}
	as = base.B2i32(uint64(N) < uint64(s))
j:
	if as != 0 {
		j = 33729488
		goto d
	}
	if base.B2i32(e|l3|(0|s) == 0) == 0 {
		goto k
	}
	j = 33729496
d:
	O = *(*int64)(unsafe.Add(a, uint32(j)))
	if O&4294967296 == 0 {
		goto l
	}
	ax = base.I32_wrap_i64(O)
m:
	if ax == 0 {
		goto e
	}
	P = l4 & 9223372036854775807
	Q = 9223090561878065152
	if P == Q {
		goto n
	}
	ay = base.B2i32(uint64(Q) < uint64(P))
o:
	R = l4 & 9223372036854775807
	S = 9223090561878065152
	if R == S {
		goto p
	}
	az = base.B2i32(uint64(S) < uint64(R))
q:
	if ay|az != 0 {
		goto e
	}
	aA = base.I32_wrap_i64(int64(uint64(l2) >> 48))
	aB = 32767
	K = aA & aB
	if K != aB {
		goto r
	}
e:
	Fn1908(m, b+16, l1, l2, l3, l4)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	U = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Fn1907(m, b, T, U, T, U)
	a = m.M
	aY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)))
	f = aY
	g = aZ
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	m.G0 = b + 128
	return
r:
	t = 9223372036854775807
	c = l2 & t
	d = l4 & t
	aC = 33729488
	u = c & t
	V = 9223090561878065152
	if u == V {
		goto s
	}
	aD = base.B2i32(uint64(V) < uint64(u))
t:
	if aD != 0 {
		h = aC
		goto b
	}
	v = d & 9223372036854775807
	W = 9223090561878065152
	if v == W {
		goto u
	}
	aE = base.B2i32(uint64(W) < uint64(v))
v:
	if aE != 0 {
		h = aC
		goto b
	}
	if base.B2i32(l3|l1|(v|u) == 0) == 0 {
		goto w
	}
	h = 33729496
b:
	X = *(*int64)(unsafe.Add(a, uint32(h)))
	if X&4294967296 == 0 {
		goto x
	}
	aJ = base.I32_wrap_i64(X)
y:
	if 0 < aJ {
		goto z
	}
	aK = 33729488
	w = c & 9223372036854775807
	Y = 9223090561878065152
	if w == Y {
		goto A
	}
	aL = base.B2i32(uint64(Y) < uint64(w))
B:
	if aL != 0 {
		i = aK
		goto c
	}
	x = d & 9223372036854775807
	Z = 9223090561878065152
	if x == Z {
		goto C
	}
	aM = base.B2i32(uint64(Z) < uint64(x))
D:
	if aM != 0 {
		i = aK
		goto c
	}
	if base.B2i32(l3|l1|(x|w) == 0) == 0 {
		goto E
	}
	i = 33729496
c:
	aa = *(*int64)(unsafe.Add(a, uint32(i)))
	if aa&4294967296 == 0 {
		goto F
	}
	aR = base.I32_wrap_i64(aa)
G:
	if aR == 0 {
		goto H
	}
	f = l2
	g = l1
	goto a
i:
	as = base.B2i32(l3 != e)
	goto j
k:
	if e&l4 < 0 {
		goto I
	}
	if l4 == e {
		goto J
	}
	at = base.B2i32(l4 < e)
K:
	if at == 0 {
		goto L
	}
	j = 33729504
	goto d
M:
	if l3^e|(l4^e) == 0 {
		goto N
	}
	aw = 33729512
O:
	j = aw
	goto d
L:
	if l3^e|(l4^e) == 0 {
		goto P
	}
	av = 33729512
Q:
	j = av
	goto d
I:
	if l4 == e {
		goto R
	}
	au = base.B2i32(e < l4)
S:
	if au == 0 {
		goto M
	}
	j = 33729504
	goto d
J:
	at = base.B2i32(uint64(l3) < uint64(e))
	goto K
R:
	au = base.B2i32(uint64(e) < uint64(l3))
	goto S
P:
	av = 33729496
	goto Q
N:
	aw = 33729496
	goto O
l:
	ax = 1
	goto m
n:
	ay = base.B2i32(l3 != 0)
	goto o
p:
	az = base.B2i32(l3 != 0)
	goto q
f:
	if aS != 0 {
		k = l3
		af = d
		q = aS
		goto T
	}
	Fn1908(m, b+80, l3, d, 0, 4645181540655955968)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+88))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	k = a3
	af = ae
	q = base.I32_wrap_i64(int64(uint64(ae)>>48)) + -120
T:
	ag = 281474976710655
	ah = 281474976710656
	ai = af&ag | ah
	aj = ad&ag | ah
	if p <= q {
		n = y
		L = p
		D = aj
		goto g
	}
	l = y
	aT = p
	z = aj
U:
	A = z - ai - base.I64_extend_i32_u(base.B2i32(uint64(l) < uint64(k)))
	if A <= -1 {
		goto V
	}
	B = l - k
	if base.B2i32(A|B == 0) == 0 {
		goto W
	}
	ak = 0
	Fn1908(m, b+32, l1, l2, ak, ak)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	f = a4
	g = a5
	goto a
X:
	Fn1908(m, b+96, l1, c, 0, 4645181540655955968)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(b)+104))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	y = a2
	p = base.I32_wrap_i64(int64(uint64(ac)>>48)) + -120
	ad = ac
	goto f
H:
	ab = 0
	Fn1908(m, b+112, l1, l2, ab, ab)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	f = a0
	g = a1
	goto a
z:
	aS = base.I32_wrap_i64(int64(uint64(l4)>>48)) & 32767
	if K == 0 {
		goto X
	}
	y = l1
	p = K
	ad = c
	goto f
s:
	aD = base.B2i32(l1 != 0)
	goto t
u:
	aE = base.B2i32(l3 != 0)
	goto v
w:
	if d&c < 0 {
		goto Y
	}
	if c == d {
		goto Z
	}
	aF = base.B2i32(c < d)
aa:
	if aF == 0 {
		goto ab
	}
	h = 33729504
	goto b
ac:
	if l1^l3|(c^d) == 0 {
		goto ad
	}
	aI = 33729512
ae:
	h = aI
	goto b
ab:
	if l1^l3|(c^d) == 0 {
		goto af
	}
	aH = 33729512
ag:
	h = aH
	goto b
Y:
	if c == d {
		goto ah
	}
	aG = base.B2i32(d < c)
ai:
	if aG == 0 {
		goto ac
	}
	h = 33729504
	goto b
Z:
	aF = base.B2i32(uint64(l1) < uint64(l3))
	goto aa
ah:
	aG = base.B2i32(uint64(l3) < uint64(l1))
	goto ai
af:
	aH = 33729496
	goto ag
ad:
	aI = 33729496
	goto ae
x:
	aJ = 1
	goto y
A:
	aL = base.B2i32(l1 != 0)
	goto B
C:
	aM = base.B2i32(l3 != 0)
	goto D
E:
	if d&c < 0 {
		goto aj
	}
	if c == d {
		goto ak
	}
	aN = base.B2i32(c < d)
al:
	if aN == 0 {
		goto am
	}
	i = 33729504
	goto c
an:
	if l1^l3|(c^d) == 0 {
		goto ao
	}
	aQ = 33729512
ap:
	i = aQ
	goto c
am:
	if l1^l3|(c^d) == 0 {
		goto aq
	}
	aP = 33729512
ar:
	i = aP
	goto c
aj:
	if c == d {
		goto as
	}
	aO = base.B2i32(d < c)
at:
	if aO == 0 {
		goto an
	}
	i = 33729504
	goto c
ak:
	aN = base.B2i32(uint64(l1) < uint64(l3))
	goto al
as:
	aO = base.B2i32(uint64(l3) < uint64(l1))
	goto at
aq:
	aP = 33729496
	goto ar
ao:
	aQ = 33729496
	goto ap
F:
	aR = 1
	goto G
g:
	E = D - ai - base.I64_extend_i32_u(base.B2i32(uint64(n) < uint64(k)))
	if -1 < E {
		goto au
	}
	F = n
	o = D
av:
	if 281474976710655 < uint64(o) {
		I = F
		r = L
		J = o
		goto aw
	}
	G = F
	aV = L
	ap = o
ax:
	aW = aV + -1
	aq = 1
	ar = G << (uint(aq) % 64)
	H = int64(uint64(G)>>63) | ap<<(uint(aq)%64)
	if uint64(H) < 281474976710656 {
		G = ar
		aV = aW
		ap = H
		goto ax
	}
	I = ar
	r = aW
	J = H
aw:
	aX = aA & 32768
	if 0 < r {
		goto ay
	}
	Fn1908(m, b+64, I, J&281474976710655|base.I64_extend_i32_u(r+120|aX)<<48, 0, 4577627546245398528)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	f = a8
	g = a9
	goto a
az:
	n = am
	L = q
	D = C
	goto g
h:
	am = al << 1
	aU = aT + -1
	if q < aU {
		l = am
		aT = aU
		z = C
		goto U
	}
	goto az
W:
	al = B
	C = A<<1 | int64(uint64(B)>>63)
	goto h
V:
	al = l
	C = z<<1 | int64(uint64(l)>>63)
	goto h
au:
	an = n - k
	if E|an != 0 {
		F = an
		o = E
		goto av
	}
	ao = 0
	Fn1908(m, b+48, l1, l2, ao, ao)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	f = a6
	g = a7
	goto a
ay:
	f = J&281474976710655 | base.I64_extend_i32_u(aX|r)<<48
	g = I
	goto a
}
func Fn1906(m *base.Module, l0 float64) float64 {
	i := m.M
	var w, g, x int32
	var h int64
	var j, b, k, l, n, c, a, e, f, o, p, q, r, s, t, u float64
	var v, d float64
	w = m.G0
	g = w - 16
	m.G0 = g
	h = int64(uint64(base.I64_reinterpret_f64(l0))>>32) & 2147483647
	if 1072243195 < uint64(h) {
		if 2146435071 < uint64(h) {
			d = base.F64_sub(l0, l0)
		} else {
			x = Fn1896(m, l0, g)
			i = m.M
			c = *(*float64)(unsafe.Add(i, uint32(g)))
			a = base.F64_mul(c, c)
			e = base.F64_mul(a, a)
			f = *(*float64)(unsafe.Add(i, uint32(g)+8))
			switch x & 3 {
			default:
				o = float64(1)
				p = base.F64_mul(a, float64(0.5))
				q = base.F64_sub(o, p)
				d = base.F64_add(q, base.F64_add(base.F64_sub(base.F64_sub(o, q), p), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(c, f))))
			case 1:
				r = base.F64_mul(c, a)
				d = base.F64_neg(base.F64_sub(c, base.F64_add(base.F64_mul(r, float64(0.16666666666666632)), base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(f, float64(0.5)), base.F64_mul(r, base.F64_add(base.F64_mul(base.F64_mul(a, e), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), f))))
			case 2:
				s = float64(1)
				t = base.F64_mul(a, float64(0.5))
				u = base.F64_sub(s, t)
				d = base.F64_neg(base.F64_add(u, base.F64_add(base.F64_sub(base.F64_sub(s, u), t), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(c, f)))))
			case 3:
				v = base.F64_mul(c, a)
				d = base.F64_sub(c, base.F64_add(base.F64_mul(v, float64(0.16666666666666632)), base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(f, float64(0.5)), base.F64_mul(v, base.F64_add(base.F64_mul(base.F64_mul(a, e), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), f)))
			}
		}
	} else {
		if uint64(h) < 1044816030 {
			d = float64(1)
		} else {
			j = float64(1)
			b = base.F64_mul(l0, l0)
			k = base.F64_mul(b, float64(0.5))
			l = base.F64_sub(j, k)
			n = base.F64_mul(b, b)
			d = base.F64_add(l, base.F64_add(base.F64_sub(base.F64_sub(j, l), k), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(n, n), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, math.Float64frombits(uint64(0x8000000000000000))))))
		}
	}
	m.G0 = g + 16
	return d
}
