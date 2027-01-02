package p276

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p275"
	"unsafe"
)

func Fn80(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, n, c, d, K, e, j, L, o, p, q, N, O int32
	var r, f, P, g, k, Q, s, t, u, R, S, T, v, h, U, i int32
	var l, V, w, x, y, W, X, Y int32
	var z, Z, aa, ab, ac, A, B, C, D, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, E, F, ax int64
	var ay, az, aA, aB, aC, G int64
	var aD, aE, aF, aG, aH, aI float64
	H = m.G0
	b = H - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Z == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = K
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[2])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + L
	p = j & 65535
	q = p << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	aE = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aE
i:
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	C = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	Fn9870(m, b+224, b+176, b+160, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if af == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = P
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[3])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + Q
	t = k & 65535
	u = t << 3
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	aG = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aG
m:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	Fn10157(m, b+240, b+112, 133880, 3973704)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	Fn9870(m, b+224, b+96, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 0
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if at == 7 {
		goto n
	}
	h = v
o:
	if h == 0 {
		i = v
		goto p
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = U
p:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[4])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + V
	x = l & 65535
	y = x << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	aI = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aI
q:
	E = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn9870(m, b+224, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == 0 {
		goto r
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
s:
	m.G0 = b + 2320
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aD)
	goto g
c:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	Fn9162(m, b+224, b+192, 444056, 3973560)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aF)
	goto k
d:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	Fn9162(m, b+224, b+128, 443768, 3973632)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aH)
	goto o
e:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	Fn9162(m, b+224, b+48, 444336, 3973776)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto q
r:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto s
}
func Fn315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, b, af, ag, ah, ai, c, aj, t, ak, al, am, u, v, an, w int32
	var x, y, ao, z, A, B, d, C, h, i, ap, j, n, aq, D, E int32
	var F, ar, G, as int32
	var k, at, au, H, av, aw, l, ax, ay, I, J, az, aA, K, L, aB int64
	var aC, N, O, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var o, P, aQ, aR, aS, aT, aU, aV int64
	var Q, R, S, e, T, U, V, W, aW, X, p, Y, f, Z, q, aa float64
	var g, ab, r, ac, s, ad, aX, aY float64
	ae = m.G0
	b = ae - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(af-(b+368)) < 131073 {
		goto d
	}
	Fn8678(m, b+368)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	Fn9907(m, b+320, b+240)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(H+-1) {
		goto f
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l3)))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) != 1 {
		goto c
	}
g:
	S = float64(8)
	c = 9
h:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = S
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(l) == 4 {
		goto i
	}
	if l == 1 {
		t = l4
		goto j
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	Fn9067(m, b+320, b+208)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	t = b + 320
j:
	e = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
l:
	if v&2 != 0 {
		d = c
		goto b
	}
	if l == 1 {
		w = l4
		goto m
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	Fn9067(m, b+320, b+192)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	w = b + 320
m:
	f = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
o:
	if y&4 == 0 {
		d = c
		goto b
	}
	if l == 1 {
		z = l4
		goto p
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	Fn9067(m, b+320, b+176)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	z = b + 320
p:
	g = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
r:
	s = base.F64_convert_i32_u(B & 8)
s:
	ad = float64(0)
	if base.F64_gt(s, ad)|base.F64_lt(s, ad) == 0 {
		goto t
	}
	d = c | 16
b:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aK
	C = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aL == 7 {
		goto u
	}
	i = C
v:
	if i == 0 {
		j = C
		goto w
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(h+i)+6)))
	j = ap
w:
	if j == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(h+j<<2&28)+uint32(_consts[5])))
	if int32(uint32(n)>>16) != j {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h+i)+12))
	D = h + aq
	E = n & 65535
	F = E << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	G = D + F + n&65528 + 8
	o = aM
x:
	aY = *(*float64)(unsafe.Add(a, uint32(G)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aY
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(d)
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		m.G0 = b + 2416
		return
	}
a:
	return
c:
	S = float64(0)
	c = 1
	goto h
f:
	if H == 0 {
		goto c
	}
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	ai = Fn10003(m, b+224)
	a = m.M
	if ai != 0 {
		goto g
	}
	goto c
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		u = 0
		goto y
	}
	X = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), X)), e)
	if base.F64_lt(p, float64(0)) != 0 {
		goto z
	}
	Y = p
A:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
y:
	v = u
	goto l
i:
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	J = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	Fn9070(m, b+352, 6, b+160, b+144)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+352))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		d = c
		goto b
	}
	K = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	Fn9070(m, b+320, 6, b+128, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+320))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) != 1 {
		d = c
		goto b
	}
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	O = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9070(m, b+320, 6, b+96, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+320))
	s = aW
	goto s
z:
	Y = base.F64_add(p, X)
	goto A
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		x = 0
		goto B
	}
	Z = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), Z)), f)
	if base.F64_lt(q, float64(0)) != 0 {
		goto C
	}
	aa = q
D:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
B:
	y = x
	goto o
C:
	aa = base.F64_add(q, Z)
	goto D
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		A = 0
		goto E
	}
	ab = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ab)), g)
	if base.F64_lt(r, float64(0)) != 0 {
		goto F
	}
	ac = r
G:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
E:
	B = A
	goto r
F:
	ac = base.F64_add(r, ab)
	goto G
t:
	d = c | 18
	goto b
u:
	i = base.I32_trunc_sat_f64_u(aX)
	goto v
e:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	Fn9162(m, b+320, b+64, 291720, 3403176)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+328))
	G = b + 320
	o = aP
	goto x
}
func Fn675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aF, b, aG, aH, z, g, j, O, n, e, aI, aJ, aK, P, Q, aL int32
	var R, o, A, S, T, U, p, V, W, X, Y, B, q, r, Z, aa int32
	var C, ab, ac, s, aM, aN, aO, aP, aQ, t, u, ad, aR, aS, ae, v int32
	var aT, w, aU, aV, aW, x, aX, af, aY, aZ, a0, a1, a2 int32
	var f, k, D, i, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, E int64
	var F, G, H, ar, as, I, J, y, K, at, L, au, av, a3, aw, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, ax, bf, bg, bh, bi, bj int64
	var bk, bl, ay, bm, bn, bo, bp, bq, br, bs, az int64
	var aA, c, d, aB, aC, l, aD, N, h, aE, bt float64
	aF = m.G0
	b = aF - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aG-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	z = 0
	g = Fn10114(m, z, 4)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	O = Fn10106(m, z, 2)
	a = m.M
	n = j + O
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	e = j + g
	aA = base.F64_convert_i32_u(O)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = aA
	aI = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(aI)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aA
	Fn10056(m, g)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 63 < uint32(aJ) {
		goto l
	}
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	c = float64(2)
m:
	if base.F64_ge(c, float64(4)) == 0 {
		goto n
	}
	P = base.I32_trunc_sat_f64_s(c)
	d = float64(2)
o:
	if base.F64_le(d, float64(2.147483647e+09)) == 0 {
		goto b
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto b
	}
	if base.F64_ge(d, float64(1)) == 0 {
		goto b
	}
	if base.F64_ne(c, base.F64_convert_i32_s(P)) != 0 {
		goto b
	}
	Q = base.I32_trunc_sat_f64_s(d)
	if base.F64_ne(d, base.F64_convert_i32_s(Q)) != 0 {
		goto b
	}
	aL = base.I32_rem_s(P, Q)
	aD = base.F64_convert_i32_s(aL)
p:
	if base.F64_eq(aD, float64(0)) != 0 {
		goto e
	}
	N = base.F64_add(d, float64(1))
	if base.F64_le(base.F64_mul(N, N), c) != 0 {
		d = N
		goto o
	}
n:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = c
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a3
	Fn8895(m, b+240, b+192)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_gt(h, float64(0)) == 0 {
		goto f
	}
	if base.F64_le(h, float64(2.147483647e+09)) == 0 {
		goto f
	}
	if base.F64_eq(h, base.F64_trunc(h)) != 0 {
		aE = float64(0)
		goto q
	}
f:
	aE = base.F64_mul(base.F64_copysign(base.F64_sub(h, base.F64_trunc(h)), h), float64(4.294967296e+09))
q:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aE
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a4
	Fn9075(m, b+272, b+176)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aO == 0 {
		goto r
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	Fn10157(m, b+256, b+160, 111680, 4476840)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	Fn9870(m, b+240, b+144, b+128, b+112)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aS) < 64 {
		c = base.F64_add(c, float64(1))
		goto m
	}
l:
	ae = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	aT = Fn10113(m, v+4817, ae)
	a = m.M
	w = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(aT)
	Fn10056(m, g)
	a = m.M
	aU = Fn10113(m, v+4819, ae)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_convert_i32_u(aU)
	Fn10056(m, g)
	a = m.M
	aV = Fn10113(m, v+4820, g)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = base.F64_convert_i32_u(aV)
	Fn10056(m, g)
	a = m.M
	aW = Fn10113(m, v+4821, g)
	a = m.M
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bj
	Fn9120(m, b+240, 2)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bl
	bt = *(*float64)(unsafe.Add(a, uint32(b)+272))
	x = j + base.I32_trunc_sat_f64_u(bt)
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(x)+24)) = base.F64_convert_i32_u(aW)
	aX = 1
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(aX)
	af = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	if af != 0 {
		goto s
	}
	aY = Fn10115(m, 539952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(aY)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	bm = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	Fn9394(m, b+240, b+48, 2330520, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if a0 != 0 {
		goto u
	}
	Fn10017(m, 42, 96824)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	k = base.I64_reinterpret_f64(d)
	D = k << 1
	if D == 0 {
		goto g
	}
	if base.F64_ne(d, d) != 0 {
		goto g
	}
	i = base.I64_reinterpret_f64(c)
	R = 2047
	o = base.I32_wrap_i64(int64(uint64(i)>>52)) & R
	if o != R {
		goto v
	}
g:
	aB = base.F64_mul(c, d)
	l = base.F64_div(aB, aB)
c:
	aD = l
	goto p
v:
	ag = i << 1
	if uint64(D) < uint64(ag) {
		goto w
	}
	if ag == D {
		goto x
	}
	aC = c
y:
	l = aC
	goto c
w:
	A = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	if o != 0 {
		goto z
	}
	S = 0
	ah = i << 12
	if ah < 0 {
		p = S
		goto A
	}
	ai = ah
	T = S
B:
	U = T + -1
	aj = ai << 1
	if -1 < aj {
		ai = aj
		T = U
		goto B
	}
	p = U
A:
	ak = i << (uint(base.I64_extend_i32_u(1-p)) % 64)
	if A != 0 {
		am = ak
		V = p
		goto h
	}
	an = ak
	W = p
C:
	ao = k << 12
	if 0 <= ao {
		goto D
	}
	B = 0
E:
	E = k << (uint(base.I64_extend_i32_u(1-B)) % 64)
	F = an
	q = W
	r = B
F:
	if q <= r {
		I = F
		C = q
		goto i
	}
	G = F
	Z = q
G:
	H = G - E
	if H <= -1 {
		ar = G
		goto j
	}
	if H != 0 {
		ar = H
		goto j
	}
	l = base.F64_mul(c, float64(0))
	goto c
x:
	aC = base.F64_mul(c, float64(0))
	goto y
h:
	E = k&4503599627370495 | 4503599627370496
	F = am
	q = V
	r = A
	goto F
z:
	al = i&4503599627370495 | 4503599627370496
	if A == 0 {
		an = al
		W = o
		goto C
	}
	am = al
	V = o
	goto h
D:
	ap = ao
	X = 0
H:
	Y = X + -1
	aq = ap << 1
	if -1 < aq {
		ap = aq
		X = Y
		goto H
	}
	B = Y
	goto E
i:
	J = I - E
	if J <= -1 {
		y = I
		goto k
	}
	if J != 0 {
		y = J
		goto k
	}
	l = base.F64_mul(c, float64(0))
	goto c
I:
	I = as
	C = r
	goto i
j:
	as = ar << 1
	aa = Z + -1
	if r < aa {
		G = as
		Z = aa
		goto G
	}
	goto I
k:
	if 4503599627370495 < uint64(y) {
		L = y
		s = C
		goto J
	}
	K = y
	ab = C
K:
	ac = ab + -1
	at = K << 1
	if uint64(K) < 2251799813685248 {
		K = at
		ab = ac
		goto K
	}
	L = at
	s = ac
J:
	if s <= 0 {
		goto L
	}
	au = L + -4503599627370496 | base.I64_extend_i32_u(s)<<52
M:
	l = base.F64_reinterpret_i64(au | i&int64(-9223372036854775807-1))
	goto c
L:
	au = int64(uint64(L) >> (uint(base.I64_extend_i32_u(1-s)) % 64))
	goto M
r:
	t = Fn10049(m, aK, 72)
	a = m.M
	u = j + t
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + 16
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	bd = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	Fn10109(m, t, ad, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(t)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	bf = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	Fn9301(m, b+240, b+80, b+64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto e
s:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(af)
	goto t
u:
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	Fn9166(m, b+240, b+16, 96504, b, 4477776, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	m.G0 = b + 2384
	return
}
func Fn677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var G, a, H, I, J, K, L, N, O, i, P, Q, R, j, S, T int32
	var U, k, V, l, n, g, e, W, X, Y, Z, d, o, aa, f, p int32
	var ab int32
	var c, q, ac, ad, r, s, ae, af, t, u, ag, ah, v, w, ai, aj int64
	var x, ak, al, y, am, an, ao, z, ap, aq, ar, as, at, au, av, A int64
	var aw, ax, ay, az, aA, aB, B, aC, aD, aE, aF, aG, C, aH, aI, D int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, h, aX, aY, aZ, E, a0, a1, a2, F float64
	G = m.G0
	a = G - 2608
	m.G0 = a
	if 33030144 <= uint32(a+560) {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(H-(a+560)) < 131073 {
		goto b
	}
	Fn8678(m, a+560)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	q = 1
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	ac = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	Fn9878(m, a+544, a+336, a+320)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 1
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = r
	s = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = s
	ae = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = r
	Fn9878(m, a+528, a+304, a+288)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = 1
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = t
	u = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = u
	ag = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = t
	Fn9878(m, a+512, a+272, a+256)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+520))
	if base.I32_wrap_i64(v) != 4 {
		goto c
	}
	w = 1
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = w
	ai = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aj
	x = 4645040803167600640
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = w
	Fn9070(m, a+448, 3, a+224, a+208)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(b, uint32(a)+448))
	h = aV
d:
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = base.F64_mul(base.F64_add(h, h), float64(3.141592653589793))
	y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = y
	am = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = y
	ao = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ao
	Fn9540(m, a+432, a+192)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+456))
	if base.I32_wrap_i64(z) != 4 {
		goto e
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = as
	Fn9070(m, a+352, 2, a+160, a+144)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+360))
	aX = *(*float64)(unsafe.Add(b, uint32(a)+352))
	A = at
	E = aX
f:
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = A
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = E
	aw = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = az
	Fn9420(m, a+352, a+128)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aB
	B = *(*int64)(unsafe.Add(b, uint32(a)+456))
	if base.I32_wrap_i64(B) != 4 {
		goto g
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aF
	Fn9070(m, a+352, 2, a+96, a+80)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+360))
	a0 = *(*float64)(unsafe.Add(b, uint32(a)+352))
	D = aG
	F = a0
h:
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = D
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = F
	V = 3
	l = int32(*(*uint8)(unsafe.Add(b, _consts[9])))
	n = int32(*(*uint16)(unsafe.Add(b, uint32(l<<1)+uint32(_consts[10]))))
	g = l * 12
	e = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[11])))
	W = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[12])))
	if uint32(W) <= uint32(e) {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[11]))) = e + n
	X = *(*int32)(unsafe.Add(b, _consts[13]))
	Y = 72
	*(*uint8)(unsafe.Add(b, uint32(X+int32(uint32(e)>>4)))) = uint8(Y)
	d = e
j:
	o = 0
	aa = *(*int32)(unsafe.Add(b, _consts[0]))
	f = aa + d
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = V
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(b, uint32(f))) = o
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aK
	p = 0
	Fn10109(m, d, p, a+64)
	b = m.M
	aL = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aM
	Fn10109(m, d, 1, a+48)
	b = m.M
	aN = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aO
	Fn10109(m, d, 2, a+32)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = base.F64_convert_i32_u(d)
	ab = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if ab == p {
		goto k
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aS
	Fn10004(m, l0, a+16, a)
	b = m.M
l:
	m.G0 = a + 2608
	return
a:
	return
c:
	if v == 1 {
		i = a + 512
		goto m
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = al
	Fn9067(m, a+352, a+240)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = a + 352
m:
	aW = *(*float64)(unsafe.Add(b, uint32(i)))
	h = base.F64_div(aW, float64(360))
	goto d
e:
	if z == 1 {
		j = a + 448
		goto n
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = av
	Fn9067(m, a+352, a+176)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = a + 352
n:
	aY = *(*float64)(unsafe.Add(b, uint32(j)))
	aZ = *(*float64)(unsafe.Add(b, uint32(a)+432))
	A = 1
	E = base.F64_mul(aY, aZ)
	goto f
g:
	C = 1
	if B == C {
		k = a + 448
		goto o
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aI
	Fn9067(m, a+352, a+112)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = a + 352
o:
	a1 = *(*float64)(unsafe.Add(b, uint32(k)))
	a2 = *(*float64)(unsafe.Add(b, uint32(a)+432))
	D = C
	F = base.F64_mul(a1, a2)
	goto h
i:
	Z = Fn10019(m, n, 72)
	b = m.M
	d = Z
	goto j
k:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aU
	goto l
}
func Fn912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, f, d, e, j, k, z, A, B, C, l, n, D int32
	var E, F, G, H, g, h, o, I, J, K, L, N, O, P, Q, R int32
	var c, p, q, r, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, i, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, s, aq, ar int64
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, t, u, aD, aE, aF int64
	var aG, v int64
	var aH, aI, aJ, aK float64
	w = m.G0
	b = w - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	e = f + d
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = aH
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	aI = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = aI
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(j)
	k = f + j
	r = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[14]))))
	aJ = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	S = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = S
	Fn10157(m, b+416, b+320, 127168, 5527608)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	Fn9876(m, b+352, b+304, b+288, b+272, b+256)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	Fn10157(m, b+448, b+240, 721928, 5527680)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	Fn10157(m, b+432, b+224, 747752, 5527752)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	af = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = af
	if i == 0 {
		goto d
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+416))
	l = base.I32_trunc_sat_f64_u(aK)
	if i != 7 {
		goto g
	}
	if l == 0 {
		goto d
	}
g:
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	D = Fn10113(m, n+6089, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(D)
	if base.I32_wrap_i64(i) != 72 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(f+l)+12))
	if E == 0 {
		goto i
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	Fn10157(m, b+384, b+144, 111680, 5528184)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	Fn9870(m, b+352, b+128, b+112, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	Fn10157(m, b+352, b+32, 721928, 5528256)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	N = Fn10113(m, n+6090, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(N)
	O = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if O == 0 {
		goto j
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn9166(m, b+400, b+16, 721656, b, 5529624, 1)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2512
		return
	}
a:
	return
j:
	Fn10017(m, 42, 96824)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 97192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	at = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	Fn10157(m, b+368, b+208, 111680, 6294912)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	Fn9870(m, b+352, b+192, b+176, b+160)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	g = Fn10049(m, H, 72)
	a = m.M
	h = f + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	o = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	Fn10109(m, g, o, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(g)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	Fn9301(m, b+352, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, f, d, c, j, k, H, I, J, K, l, n, L int32
	var i, N, O, o, p, P, Q, R, S, T, U, V int32
	var e, q, r, s, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, t, aj, ak, al, u, v, w, g, x, y, am, an, ao, ap, aq int64
	var ar, z, h, as, at, au, A, av, aw, B, C, ax, ay, az, aA, D int64
	var aB, aC, aD, aE, aF, aG, aH float64
	E = m.G0
	b = E - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 4)
	a = m.M
	c = f + d
	aB = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aB
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	aC = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aC
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(j)
	k = f + j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[16]))))
	aD = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	W = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	Fn10157(m, b+400, b+288, 127168, 5600400)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	Fn9876(m, b+352, b+272, b+256, b+240, b+224)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	Fn10157(m, b+432, b+208, 721928, 5600472)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	Fn10157(m, b+416, b+192, 244040, 5600544)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+416))
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aE
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l)
	n = f + l
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[18]))))
	aF = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn10157(m, b+352, b+176, 721928, 5600616)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	N = Fn10113(m, i+6279, d)
	a = m.M
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	x = 4694723747897147392
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(N)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	am = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	Fn9933(m, b+352, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(o)
	p = f + o
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[20]))))
	aG = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ar
	P = Fn10113(m, i+6280, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(P)
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	Fn9870(m, b+352, b+80, b+64, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+352))
	A = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aH
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	Fn10157(m, b+352, b+32, 721928, 5601408)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	S = Fn10113(m, i+6281, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(S)
	T = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if T != 0 {
		goto g
	}
	Fn10017(m, 42, 96824)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn9166(m, b+384, b+16, 244040, b, 5602632, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 2496
	return
}
func Fn1622(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, b, V, W, X, Y, c, o, u, p, v, g, Z, h, q, aa int32
	var w, x, y, ab, ac, z, d, ad, i, r, ae, A, B, C, af, ag int32
	var ah, j, s, ai, D, E, F, aj, ak, al, am, an, ao, ap, k, t int32
	var aq, G, H, I, J, ar, as, at, au int32
	var l, K, av, aw, e, ax, ay, az, aA, aB, L, aC, aD, aE, aF, N int64
	var aG, aH, aI, aJ, n, O, P, Q, aK, R, aL, aM, aN, aO, aP, aQ int64
	var S, T, f, aR, aS float64
	U = m.G0
	b = U - 2352
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(K+-1) {
		goto j
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 486848)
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
d:
	Y = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	o = Fn10114(m, Y, 1)
	a = m.M
	u = c + o
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = f
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(e)
	p = base.I32_wrap_i64(e)
	if uint32(p) < 3 {
		goto k
	}
	Fn10056(m, o)
	a = m.M
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 0
	v = 0
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ax == 7 {
		goto m
	}
	g = v
n:
	if g == 0 {
		h = v
		goto o
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = Z
o:
	if h == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[22])))
	if int32(uint32(q)>>16) != h {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + aa
	x = q & 65535
	y = x << 3
	*(*int64)(unsafe.Add(a, uint32(w+y+q&65528)+8)) = 0
	ab = 2
	*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))) = uint8(ab)
p:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = f
	z = 0
	if e == 7 {
		goto q
	}
	d = z
r:
	if d == 0 {
		i = z
		goto s
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	i = ad
s:
	if i == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[23])))
	if int32(uint32(r)>>16) != i {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	A = c + ae
	B = r & 65535
	C = B << 3
	*(*int64)(unsafe.Add(a, uint32(A+C+r&65528)+8)) = 0
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))) = uint8(af)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = f
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = N
	if d != 0 {
		goto u
	}
	j = 0
v:
	if j == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[24])))
	if int32(uint32(s)>>16) != j {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	D = c + ai
	E = s & 65535
	F = E << 3
	*(*int64)(unsafe.Add(a, uint32(D+F+s&65528)+8)) = 0
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))) = uint8(aj)
w:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	an = Fn10113(m, am+4185, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(an)
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	O = 4680772182291251200
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	aK = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	Fn8718(m, b+224, b+64, b+48, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if p == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = f
	if d == 0 {
		k = al
		goto y
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = ap
y:
	if k == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[25])))
	if int32(uint32(t)>>16) != k {
		goto i
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+232))
	aq = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	G = c + aq
	H = t & 65535
	I = 3
	J = H << (uint(I) % 32)
	aS = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(G+J+t&65528)+8)) = aS
	*(*uint8)(unsafe.Add(a, uint32(G+H+J&524224))) = uint8(R)
	if uint32(base.I32_wrap_i64(R)) < uint32(I) {
		goto b
	}
	Fn10056(m, d)
	a = m.M
b:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	m.G0 = b + 2352
	return
j:
	if K == 0 {
		goto e
	}
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	X = Fn10003(m, b+176)
	a = m.M
	if X == 0 {
		goto e
	}
	goto d
x:
	Fn10017(m, 42, 96824)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 96824)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if p == 0 {
		goto z
	}
	goto l
m:
	g = base.I32_trunc_sat_f64_u(aR)
	goto n
f:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	Fn9166(m, b+2336, b+160, 486832, b+144, 4346592, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto p
q:
	d = base.I32_trunc_sat_f64_u(f)
	goto r
g:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	Fn9166(m, b+2336, b+128, 485920, b+112, 4346664, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto t
u:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	j = ah
	goto v
h:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	Fn9166(m, b+2336, b+96, 461784, b+80, 4346736, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto w
i:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	Fn9166(m, b+2336, b+16, 485920, b, 4346880, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1835(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, w, e, x, f, y, z, A, B, C, D, E int32
	var F, G, H, I, J, K int32
	var c, L, N, O, P, Q, R, g, S, T, h, U, V, i, j, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, au, av, aw, d, ax, ay, az, aA, aB int64
	var aC, k, l int64
	var aD, n, o, aE, p, q, r float64
	s = m.G0
	b = s - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+544)) < 131073 {
		goto d
	}
	Fn8678(m, b+544)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	Fn10157(m, b+528, b+336, 296896, 6151128)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = P
	Fn10157(m, b+512, b+320, 139696, 6151200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = R
	e = Fn10129(m, b+304, 174056, 7)
	a = m.M
	if e != 0 {
		goto g
	}
	p = base.F64_convert_i32_u(e)
	d = 2
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	if 1 < uint64(d+-1) {
		goto i
	}
	q = *(*float64)(unsafe.Add(a, uint32(l0)))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto b
	}
c:
	m.G0 = b + 2592
	return
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	f = x + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))))
	aD = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	if g != 9 {
		goto j
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	Fn8778(m, b+368, b+208)
	a = m.M
	h = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(h+-1) {
		goto k
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+368))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto e
	}
f:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	Fn10157(m, b+448, b+96, 638096, 6151416)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	Fn8800(m, b+464, b+80, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
l:
	au = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = av
m:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	aE = *(*float64)(unsafe.Add(a, uint32(b)+480))
	p = aE
	d = aw
	goto h
j:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = af
	Fn10157(m, b+400, b+288, 97168, 6327672)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	Fn10157(m, b+384, b+272, 638096, 6327744)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	Fn9870(m, b+480, b+256, b+240, b+224)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto m
e:
	i = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	Fn10157(m, b+432, b+176, 97168, 6151272)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Fn10157(m, b+416, b+160, 638096, 6151344)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	Fn9870(m, b+464, b+144, b+128, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto l
k:
	if h == 0 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	y = Fn10003(m, b+192)
	a = m.M
	if y == 0 {
		goto f
	}
	goto e
b:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	Fn10157(m, b+496, b+32, 296896, 6151488)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	Fn10157(m, b+352, b+16, 3152, 6151560)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	K = Fn10129(m, b, 266856, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(K)
	goto c
i:
	if d == 0 {
		goto c
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	H = Fn10003(m, b+48)
	a = m.M
	if H == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn1880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, n, c, e, B, f, i, C, o, p, q, D, E int32
	var F, G, H, I, r, g, J, h, j, K, s, t, u, L, N, O int32
	var P, Q, R, S, T, U int32
	var d, V, W, X, Y, Z, aa, k, l, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, v int64
	var w, aN, aO, aP, aQ, aR, aS, aT, aU, x int64
	var aV, aW, aX, aY float64
	y = m.G0
	b = y - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+480)) < 131073 {
		goto b
	}
	Fn8678(m, b+480)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X == 7 {
		goto g
	}
	e = n
h:
	if e == 0 {
		f = n
		goto i
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = B
i:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[28])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	o = c + C
	p = i & 65535
	q = p << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Y
	aW = *(*float64)(unsafe.Add(a, uint32(o+q+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aW
j:
	k = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	Fn9933(m, b+368, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ak
	Fn10157(m, b+464, b+256, 139696, 6099864)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	G = Fn10129(m, b+240, 98552, 18)
	a = m.M
	if G != 0 {
		goto k
	}
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	Fn10157(m, b+448, b+224, 139696, 6099936)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	I = Fn10129(m, b+208, 98512, 12)
	a = m.M
	if I == 0 {
		goto l
	}
k:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	r = 0
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if at == 7 {
		goto m
	}
	g = r
n:
	if g == 0 {
		h = r
		goto o
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = J
o:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[29])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	s = c + K
	t = j & 65535
	u = t << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = au
	aY = *(*float64)(unsafe.Add(a, uint32(s+u+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aY
e:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	Fn10157(m, b+400, b+176, 597000, 6100080)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	Fn10157(m, b+384, b+160, 596928, 6100152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	Fn9876(m, b+368, b+144, b+128, b+112, b+96)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2528
	return
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(aV)
	goto h
c:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aa
	Fn9162(m, b+368, b+352, 872040, 6099792)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto j
l:
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	Fn10157(m, b+368, b+80, 139696, 6100224)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	R = Fn10129(m, b+64, 595816, 10)
	a = m.M
	if R == 0 {
		goto f
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	Fn10157(m, b+432, b+48, 430200, 6100296)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	Fn10157(m, b+416, b+32, 368, 6100368)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn9887(m, b+368, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto f
m:
	g = base.I32_trunc_sat_f64_u(aX)
	goto n
d:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	Fn9162(m, b+368, b+192, 872248, 6100008)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var A, a, B, C, D, g, E, F, G, H, I, J, K, o, p, j int32
	var q, L, r, N, O, P, Q, R int32
	var c, S, T, U, h, V, W, X, Y, s, Z, aa, ab, ac, ad, ae int64
	var af, i, ag, ah, ai, aj, ak, al, t, u, k, am, an, ao, ap, aq int64
	var ar, as, at, au, av, d, aw, ax, ay, az, aA, e, aB, aC, aD, aE int64
	var aF, aG int64
	var aH, v, w, aI, l, n, x, y, z, aJ, f float64
	_ = P
	A = m.G0
	a = A - 2640
	m.G0 = a
	if 33030144 <= uint32(a+592) {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(B-(a+592)) < 131073 {
		goto e
	}
	Fn8678(m, a+592)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	D = *(*int32)(unsafe.Add(b, _consts[0]))
	g = D + l2
	aH = *(*float64)(unsafe.Add(b, uint32(g)+136))
	S = int64(*(*uint8)(unsafe.Add(b, uint32(g)+144)))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = S
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = aH
	T = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = U
	Fn10157(m, a+560, a+336, 317016, 4073640)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = h
	V = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = Y
	Fn9870(m, a+544, a+320, a+304, a+288)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+552))
	if 1 < uint64(s+-1) {
		goto g
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+544))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto f
	}
d:
	R = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if R == 0 {
		goto h
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aE
	Fn10004(m, l0, a+16, a)
	b = m.M
i:
	m.G0 = a + 2640
	return
a:
	return
f:
	ab = int64(*(*uint8)(unsafe.Add(b, uint32(g)+160)))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ab
	aI = *(*float64)(unsafe.Add(b, uint32(g)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = aI
	ac = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ad
	Fn10157(m, a+512, a+256, 317016, 4073712)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = af
	Fn10157(m, a+496, a+240, 127112, 4073784)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = i
	ag = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aj
	Fn9870(m, a+480, a+224, a+208, a+192)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = al
	Fn10157(m, a+464, a+176, 214592, 4073856)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(b, uint32(a)+480))
	t = *(*int64)(unsafe.Add(b, uint32(a)+472))
	n = *(*float64)(unsafe.Add(b, uint32(a)+464))
	u = *(*int64)(unsafe.Add(b, uint32(a)+488))
	if u != 1 {
		goto j
	}
	o = base.B2i32(t != 1) | base.F64_ne(l, n)
	if o == 0 {
		goto c
	}
	f = base.F64_convert_i32_u(o)
	e = 2
b:
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = e
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = f
	goto d
g:
	if s == 0 {
		goto d
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aa
	G = Fn10003(m, a+272)
	b = m.M
	if G == 0 {
		goto d
	}
	goto f
c:
	au = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = au
	av = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = av
	Fn10157(m, a+448, a+96, 428544, 4073928)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, _consts[7]))
	P = Fn10113(m, O+3522, l2)
	b = m.M
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	aw = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = az
	Fn2085(m, a+384, a+80, l2, a+64, a+48, a+32)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+392))
	aJ = *(*float64)(unsafe.Add(b, uint32(a)+384))
	f = aJ
	e = aA
	goto b
j:
	p = base.I32_wrap_i64(t)
	j = base.I32_wrap_i64(u)
	if j&-129 != 67 {
		goto k
	}
	if p&-129 == 67 {
		goto l
	}
k:
	k = 2
	if j == p {
		goto m
	}
	f = float64(1)
	e = k
	goto b
l:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = at
	r = Fn10130(m, a+128, a+112)
	b = m.M
	if r != 0 {
		goto c
	}
	if r != 0 {
		goto n
	}
	z = float64(1)
o:
	f = z
	e = 2
	goto b
m:
	if j != 4 {
		goto p
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ap
	q = Fn10146(m, a+160, a+144)
	b = m.M
	if q == 0 {
		goto c
	}
	if q != 0 {
		goto q
	}
	x = float64(0)
r:
	f = x
	e = k
	goto b
p:
	L = base.B2i32(base.I32_trunc_sat_f64_u(l) != base.I32_trunc_sat_f64_u(n))
	if L == 0 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(l) != base.I32_trunc_sat_f64_u(n) {
		goto s
	}
	y = float64(0)
t:
	f = y
	e = k
	goto b
q:
	x = float64(1)
	goto r
s:
	y = float64(1)
	goto t
n:
	z = float64(0)
	goto o
h:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aG
	goto i
}
func Fn3686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, K, L, N, O, P, Q, R, S, T, U, i, V int32
	var W, X, j, k, g, e, Y, Z, aa, ab, d, l, ac, f, n, ad int32
	var c, o, ae, af, p, q, ag, ah, r, s, ai, aj, ak, al, am, an int64
	var t, u, v, ao, ap, aq, ar, as, w, x, y, at, au, av, aw, ax int64
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK, aL, aM int64
	var aN, aO int64
	var aP, h, A, aQ, aR, B, C, aS, D, aT, aU, E, F, G, aV float64
	H = m.G0
	b = H - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+592)) < 131073 {
		goto b
	}
	Fn8678(m, b+592)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	Fn9878(m, b+576, b+368, b+352)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = q
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	Fn9878(m, b+560, b+336, b+320)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	s = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = s
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	Fn9878(m, b+544, b+304, b+288)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	Fn9415(m, b+416, b+272, b+256)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+416))
	h = base.F64_div(base.F64_mul(base.F64_mul(aP, float64(360)), float64(0.5)), float64(3.141592653589793))
	t = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if base.I32_wrap_i64(t) != 4 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	Fn9070(m, b+512, 2, b+208, b+192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	as = *(*int64)(unsafe.Add(a, uint32(b)+520))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+512))
	w = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if base.I32_wrap_i64(w) != 4 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn9070(m, b+496, 2, b+144, b+128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	i = base.B2i32(at == 1)
g:
	if base.F64_lt(h, float64(0)) != 0 {
		goto h
	}
	G = h
i:
	if as != 1 {
		goto c
	}
	if i == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	aV = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_add(aS, aV)
j:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	Fn9421(m, b+528, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 3
	j = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[10]))))
	g = j * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	if uint32(Y) <= uint32(e) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))) = e + k
	Z = *(*int32)(unsafe.Add(a, _consts[13]))
	aa = 72
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(e)>>4)))) = uint8(aa)
	d = e
l:
	l = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	f = ac + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	aE = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	n = 0
	Fn10109(m, d, n, b+64)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	Fn10109(m, d, 1, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = G
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	aI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn10112(m, d, 2, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(d)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ad == n {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn10004(m, l0, b+16, b)
	a = m.M
n:
	m.G0 = b + 2640
	return
a:
	return
d:
	if t != 1 {
		goto o
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+560))
	B = A
	C = A
p:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_mul(C, B)
	goto e
o:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ap
	Fn9067(m, b+416, b+240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	Fn9067(m, b+400, b+224)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+400))
	B = aR
	C = aQ
	goto p
f:
	if w != 1 {
		goto q
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+544))
	E = D
	F = D
r:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_mul(F, E)
	i = 1
	goto g
q:
	au = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	Fn9067(m, b+416, b+176)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	aT = *(*float64)(unsafe.Add(a, uint32(b)+416))
	Fn9067(m, b+400, b+160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = aU
	F = aT
	goto r
h:
	G = base.F64_add(h, float64(360))
	goto i
c:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	Fn9558(m, b+480, b+112, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto j
k:
	ab = Fn10019(m, k, 72)
	a = m.M
	d = ab
	goto l
m:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	goto n
}
func Fn3952(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, b, S, T, k, x, h, i, U, V, W, X, Y, y, Z, p int32
	var q, z, r, d, A, aa, ab, B, ac, ad, ae, af, ag, C, ah, n int32
	var ai, aj int32
	var e, D, E, j, F, G, H, ak, al, I, J, am, an, ao, ap, f int64
	var aq, s, K, ar, as, t, at, au, u, g, L, N, av, aw, l, c int64
	var ax, ay, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, O, aI, v, w, P, Q, o float64
	R = m.G0
	b = R - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(S-(b+448)) < 131073 {
		goto g
	}
	Fn8678(m, b+448)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	x = 3
	h = Fn10114(m, l1, x)
	a = m.M
	i = k + h
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = aD
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < uint32(x) {
		goto i
	}
	Fn10056(m, h)
	a = m.M
i:
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	V = Fn10113(m, U+8052, h)
	a = m.M
	W = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = base.F64_convert_i32_u(V)
	Fn10056(m, h)
	a = m.M
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	G = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	Fn8869(m, l0, b+224, b+208, b+192)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = aE
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto j
	}
	Fn10056(m, h)
	a = m.M
j:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	Fn10157(m, b+416, b+176, 692784, 5267976)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	y = 0
	aF = *(*float64)(unsafe.Add(a, uint32(b)+416))
	J = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	if J == 72 {
		p = y
		goto k
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	Fn9115(m, b+400, b+160)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	Fn10116(m, b+144)
	a = m.M
	aG = *(*float64)(unsafe.Add(a, uint32(b)+400))
	p = base.I32_trunc_sat_f64_u(aG)
k:
	q = k + p
	z = base.I32_trunc_sat_f64_u(aF)
	r = k + z
	d = y
l:
	if J != 72 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if A <= d {
		goto c
	}
	if uint32(A) <= uint32(d) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aa) <= uint32(d) {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = *(*int64)(unsafe.Add(a, uint32(k+ab+d<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto n
	}
	t = 1
	v = base.F64_reinterpret_i64(f)
h:
	n = d + 1
	l = t
	o = v
d:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = o
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn3953(m, b+320, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		d = n
		goto l
	}
a:
	return
c:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if aA != 0 {
		goto o
	}
	if p == 0 {
		goto p
	}
o:
	Fn10117(m)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	Fn9116(m, b+320, b+96)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
p:
	m.G0 = b + 2496
	return
m:
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	Fn9207(m, b+320, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	w = *(*float64)(unsafe.Add(a, uint32(b)+320))
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(ae) < 3 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(af) <= 2 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = *(*int64)(unsafe.Add(a, uint32(k+ag)+16))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
f:
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(N+-1) {
		goto r
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+288))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) != 1 {
		n = d
		l = u
		o = w
		goto d
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(z)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	Fn9424(m, b+320, b+80, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+328))
	aI = *(*float64)(unsafe.Add(a, uint32(b)+320))
	t = as
	v = aI
	goto h
n:
	if f&4398046511104 == 0 {
		goto s
	}
	B = b + 320
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	aH = *(*float64)(unsafe.Add(a, uint32(b)+320))
	s = aq
	O = aH
t:
	if base.I32_wrap_i64(s) != 0 {
		t = s
		v = O
		goto h
	}
	goto b
s:
	s = int64(uint64(f)>>43) & 255
	O = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto t
e:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	goto f
q:
	if g&4398046511104 != 0 {
		C = b + 288
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
r:
	if N == 0 {
		n = d
		l = u
		o = w
		goto d
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ah = Fn10003(m, b+112)
	a = m.M
	if ah != 0 {
		goto c
	}
	n = d
	l = u
	o = w
	goto d
}
func Fn4324(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, T, U, r, c, e, V, f, n, W, s, t, u, X, Y int32
	var v, g, Z, h, o, aa, w, x, y, ab, ac, z, i, ad, j, p int32
	var ae, A, B, C, af, ag, ah, D, k, ai, l, q, aj, E, F, G int32
	var ak, al int32
	var d, am, an, ao, ap, H, I, aq, ar, as, at, au, av, J, K, aw int64
	var ax, ay, az, aA, aB, L, N, O, P, aC, aD, aE, aF, aG, aH, Q int64
	var R, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ float64
	S = m.G0
	b = S - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(T-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if am == 7 {
		goto h
	}
	e = r
i:
	if e == 0 {
		f = r
		goto j
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = V
j:
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[30])))
	if int32(uint32(n)>>16) != f {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	s = c + W
	t = n & 65535
	u = t << 3
	an = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	aT = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aT
k:
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	Fn9881(m, b+320, b+208, b+192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = 0
	aU = *(*float64)(unsafe.Add(a, uint32(l1)))
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if as == 7 {
		goto l
	}
	g = v
m:
	if g == 0 {
		h = v
		goto n
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = Z
n:
	if h == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[31])))
	if int32(uint32(o)>>16) != h {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + aa
	x = o & 65535
	y = x << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	aV = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aV
o:
	J = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	Fn10157(m, b+272, b+160, 262944, 3318936)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	z = 0
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ay == 7 {
		goto p
	}
	i = z
q:
	if i == 0 {
		j = z
		goto r
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ad
r:
	if j == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[32])))
	if int32(uint32(p)>>16) != j {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + ae
	B = p & 65535
	C = B << 3
	az = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	aX = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aX
s:
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	Fn10157(m, b+240, b+128, 97528, 3319080)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	Fn9907(m, b+240, b+112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = 0
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aE == 7 {
		goto t
	}
	k = D
u:
	if k == 0 {
		l = D
		goto v
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ai
v:
	if l == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[33])))
	if int32(uint32(q)>>16) != l {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	E = c + aj
	F = q & 65535
	G = F << 3
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	aZ = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aZ
g:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aM = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn9924(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		m.G0 = b + 2384
		return
	}
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aS)
	goto i
c:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	Fn9162(m, b+240, b+224, 244960, 3318792)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto k
l:
	g = base.I32_trunc_sat_f64_u(aU)
	goto m
d:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	Fn9162(m, b+240, b+176, 245536, 3318864)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto o
p:
	i = base.I32_trunc_sat_f64_u(aW)
	goto q
e:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	Fn9162(m, b+240, b+144, 245536, 3319008)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto s
t:
	k = base.I32_trunc_sat_f64_u(aY)
	goto u
f:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	Fn9162(m, b+240, b+96, 291424, 3319152)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ac, b, ad, ae, af, c, ag, x, ah, i, ai, j, o, aj, y, z int32
	var A, ak, B, C, k, al, l, p, am, D, E, F, an, G, ao int32
	var ap, aq, ar, d, e, f, g, h float64
	var H, as, at, au, av, aw, ax, q, ay, I, az, aA, aB, aC, r, n int64
	var J, K, L, aD, s, N, O, P, aE, t, Q, R, S, aF, u, T int64
	var U, V, W, aG, v, X, Y, Z, aa, aH, w, aI, aJ, aK, aL, aM int64
	var aN, ab int64
	ac = m.G0
	b = ac - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ad-(b+224)) < 131073 {
		goto g
	}
	Fn8678(m, b+224)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	af = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	x = c + ag
	ap = *(*float64)(unsafe.Add(a, uint32(x)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ap
	H = int64(*(*uint8)(unsafe.Add(a, uint32(x)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	as = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	Fn10157(m, b+192, b+88, 6328, 4171488)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if at == 7 {
		goto o
	}
	i = 0
p:
	if i == 0 {
		j = af
		goto q
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ai
q:
	if j == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[34])))
	if int32(uint32(o)>>16) != j {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	y = c + aj
	z = o & 65535
	A = z << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	q = au
	B = y + A + o&65528 + 8
r:
	C = 0
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ay == 7 {
		goto s
	}
	k = C
t:
	if k == 0 {
		l = C
		goto u
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = al
u:
	d = *(*float64)(unsafe.Add(a, uint32(B)))
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	if l == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[35])))
	if int32(uint32(p)>>16) != l {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	D = c + am
	E = p & 65535
	F = E << 3
	az = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	G = D + F + p&65528 + 8
	r = az
v:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	f = *(*float64)(unsafe.Add(a, uint32(G)))
	J = q + -1
	if 3 < uint64(J) {
		goto b
	}
	switch base.I32_wrap_i64(J) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto w
	}
	K = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(K) {
		goto x
	}
	L = K
y:
	s = L
j:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	N = I + -1
	if 3 < uint64(N) {
		goto c
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto z
	}
	O = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(O) {
		goto A
	}
	P = O
B:
	t = P
k:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	Q = r + -1
	if 3 < uint64(Q) {
		goto d
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto C
	}
	R = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(R) {
		goto D
	}
	S = R
E:
	u = S
l:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	U = T + -1
	if 3 < uint64(U) {
		goto e
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto F
	}
	V = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(V) {
		goto G
	}
	W = V
H:
	v = W
m:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Y = X + -1
	if 3 < uint64(Y) {
		goto f
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto I
	}
	Z = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(Z) {
		goto J
	}
	aa = Z
K:
	w = aa
n:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	aI = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	Fn9895(m, b+176, b+40, b+24, b+8, 5, b+104)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		ab = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
		*(*int64)(unsafe.Add(a, uint32(l0))) = ab
		m.G0 = b + 2272
		return
	}
a:
	return
o:
	i = base.I32_trunc_sat_f64_u(aq)
	goto p
h:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	Fn9162(m, b+176, b+72, 214592, 4171560)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+184))
	q = ax
	B = b + 176
	goto r
s:
	k = base.I32_trunc_sat_f64_u(ar)
	goto t
i:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn9162(m, b+176, b+56, 268120, 4171632)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+184))
	G = b + 176
	r = aC
	goto v
b:
	s = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
w:
	if base.F64_ge(d, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	aD = Fn9997(m, d)
	a = m.M
	s = aD
	goto j
x:
	L = 9221120237041090560
	goto y
c:
	t = I<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
z:
	if base.F64_ge(e, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	aE = Fn9997(m, e)
	a = m.M
	t = aE
	goto k
A:
	P = 9221120237041090560
	goto B
d:
	u = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto l
C:
	if base.F64_ge(f, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
N:
	aF = Fn9997(m, f)
	a = m.M
	u = aF
	goto l
D:
	S = 9221120237041090560
	goto E
e:
	v = T<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto m
F:
	if base.F64_ge(g, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	aG = Fn9997(m, g)
	a = m.M
	v = aG
	goto m
G:
	W = 9221120237041090560
	goto H
f:
	w = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto n
I:
	if base.F64_ge(h, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto f
	}
P:
	aH = Fn9997(m, h)
	a = m.M
	w = aH
	goto n
J:
	aa = 9221120237041090560
	goto K
}
func Fn4770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, R, c, q, S, T, U, r, s, V, W, d, X int32
	var e, j, Y, t, u, v, Z, aa, ab, w, f, ac, g, k, ad, x int32
	var y, z, ae, af int32
	var ag, A, ah, ai, B, C, aj, ak float64
	var D, al, am, an, E, F, ao, ap, aq, ar, G, as, at, au, h, H int64
	var av, aw, ax, ay, az, aA, aB, aC, aD, l, n, I, i, J, aE, aF int64
	var K, aG, aH, aI, aJ, aK, aL, o, p, L, N, aM, aN, aO, aP int64
	O = m.G0
	b = O - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(P-(b+560)) < 131073 {
		goto c
	}
	Fn8678(m, b+560)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	R = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	q = c + l1
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ag
	D = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	al = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn10157(m, b+528, b+336, 376, 2967072)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	Fn8763(m, b+496, b+320)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	F = 4687660622639267840
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	ao = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	Fn9218(m, b+512, b+304, b+288, b+272)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = 0
	s = Fn10106(m, r, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+s))) = r
	A = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = A
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	Fn9212(m, b+448, b+256, b+240)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = A
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	av = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	Fn9894(m, l0, b+224, b+208, b+192, b+176)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l2)))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aA == 7 {
		goto h
	}
	d = 0
i:
	if d == 0 {
		e = R
		goto j
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = X
j:
	if e == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[36])))
	if int32(uint32(j)>>16) != e {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	t = c + Y
	u = j & 65535
	v = u << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	ai = *(*float64)(unsafe.Add(a, uint32(t+v+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ai
k:
	l = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	I = 4687650727034617856
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = I
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	J = 4687651276790431744
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	Fn9876(m, b+400, b+144, b+128, b+112, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(K+-1) {
		goto l
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+400))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto e
	}
b:
	m.G0 = b + 2608
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(ah)
	goto i
d:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	Fn9162(m, b+448, b+160, 244760, 2967144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto k
e:
	w = 0
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aI == 7 {
		goto m
	}
	f = w
n:
	if f == 0 {
		g = w
		goto o
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ac
o:
	if g == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[37])))
	if int32(uint32(k)>>16) != g {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	x = c + ad
	y = k & 65535
	z = y << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aJ
	ak = *(*float64)(unsafe.Add(a, uint32(x+z+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ak
g:
	o = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = o
	L = 4687661447272988672
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn9876(m, b+448, b+48, b+32, b+16, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
l:
	if K == 0 {
		goto b
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	ab = Fn10003(m, b+80)
	a = m.M
	if ab == 0 {
		goto b
	}
	goto e
m:
	f = base.I32_trunc_sat_f64_u(aj)
	goto n
f:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	Fn9162(m, b+448, b+64, 244464, 2967216)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5067(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, L, N, j, s, k, c, t, O, P, u, Q, R int32
	var l, S, T, U, v, V, g, W, X, Y, Z, aa, ab, ac, w, ad int32
	var d, x, ae, af, ag, ah, e, ai, n, y, aj, ak, o, al, am, p int64
	var f, z, A, an, ao, h, ap, aq, ar, as, B, at, au, av, aw, ax int64
	var ay, az, C, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, D, aL, q, r, aM, E, F, i, aN, G, H, aO float64
	I = m.G0
	b = I - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+384)) < 131073 {
		goto h
	}
	Fn8678(m, b+384)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	if x == 72 {
		goto k
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	Fn9115(m, b+368, b+208)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	Fn10116(m, b+192)
	a = m.M
k:
	N = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	s = base.I32_trunc_sat_f64_u(aJ)
	k = j + s
	c = N
c:
	if x != 72 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if t <= c {
		goto d
	}
	if uint32(t) <= uint32(c) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(O) <= uint32(c) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+P+c<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto m
	}
	q = base.F64_reinterpret_i64(e)
	o = 1
i:
	g = c + 1
	i = q
	h = o
e:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	if h == 0 {
		goto j
	}
	if h != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(i) == 0 {
		goto j
	}
n:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	Fn10157(m, b+272, b+128, 667232, 5456040)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	B = *(*int64)(unsafe.Add(a, uint32(b)+280))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+272))
	Fn10157(m, b+320, b+112, 268376, 5456112)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn10157(m, b+288, b+96, 453424, 5456184)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	Fn9870(m, b+224, b+80, b+64, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(C+-1) {
		goto o
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+224))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) != 1 {
		c = g
		goto c
	}
p:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	Fn9896(m, b+352, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = 1
q:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if aE != 0 {
		goto r
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.I32_trunc_sat_f64_u(aO) == 0 {
		goto s
	}
r:
	Fn10117(m)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn9116(m, b+272, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
s:
	if w == 0 {
		goto t
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
u:
	m.G0 = b + 2432
	return
a:
	return
d:
	w = 0
	goto q
j:
	Fn10017(m, 42, 96968)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	Fn9207(m, b+272, b+176)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+280))
	r = *(*float64)(unsafe.Add(a, uint32(b)+272))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+368))
	l = j + base.I32_trunc_sat_f64_u(aM)
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(S) < 3 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(T) <= 2 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+U)+16))
	if f == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
g:
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(A+-1) {
		goto w
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+240))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto d
	}
	g = c
	i = r
	h = p
	goto e
b:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(s)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	aj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	Fn9424(m, b+272, b+144, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+280))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+272))
	q = aL
	o = ak
	goto i
m:
	if e&4398046511104 == 0 {
		goto x
	}
	u = b + 272
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	aK = *(*float64)(unsafe.Add(a, uint32(b)+272))
	D = aK
	n = ai
y:
	if base.I32_wrap_i64(n) != 0 {
		q = D
		o = n
		goto i
	}
	goto b
x:
	D = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	n = int64(uint64(e)>>43) & 255
	goto y
f:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	goto g
v:
	if f&4398046511104 != 0 {
		v = b + 240
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
w:
	if A == 0 {
		g = c
		i = r
		h = p
		goto e
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	V = Fn10003(m, b+160)
	a = m.M
	if V != 0 {
		goto d
	}
	g = c
	i = r
	h = p
	goto e
o:
	if C == 0 {
		c = g
		goto c
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aa = Fn10003(m, b+32)
	a = m.M
	if aa == 0 {
		c = g
		goto c
	}
	goto p
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto u
}
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, F, G, c, H, I, J, K, L, N, O, P, j int32
	var Q, R, k, S, T, f int32
	var U, V, W, X, Y, l, n, o, p float64
	var q, Z, aa, ab, ac, ad, ae, af, r, s, ag, ah, t, ai, aj, ak int64
	var al, am, u, v, an, ao, w, g, x, y, ap, aq, ar, z, h, A int64
	var d, as, at, au, av, aw, ax, ay, i, az, aA, aB, e, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, B, aK, aL, aM, aN int64
	C = m.G0
	b = C - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+560)) < 131073 {
		goto c
	}
	Fn8678(m, b+560)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	c = G + l1
	U = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = U
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	Z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	Fn10157(m, l0, b+368, 449600, 3983856)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	Fn10157(m, b+496, b+352, 97528, 3983928)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	Fn9900(m, b+480, b+336, b+320)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	s = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	ag = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	Fn9878(m, b+528, b+304, b+288)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = V
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	Fn10157(m, b+544, b+272, 449600, 3984000)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	Fn10157(m, b+544, b+256, 97528, 3984072)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = v
	an = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	Fn9900(m, b+544, b+240, b+224)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if w == 0 {
		goto h
	}
	if w != 7 {
		goto d
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(W) != 0 {
		goto d
	}
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	j = F
	h = g
i:
	Y = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = Y
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	Fn9933(m, b+448, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	if 1 < uint64(i+-1) {
		goto j
	}
	l = *(*float64)(unsafe.Add(a, uint32(l0)))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) != 1 {
		goto b
	}
e:
	m.G0 = b + 2608
	return
a:
	return
d:
	x = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	ap = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	Fn9878(m, b+448, b+208, b+192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ar
	z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	X = *(*float64)(unsafe.Add(a, uint32(b)+480))
	j = base.B2i32(base.I32_trunc_sat_f64_u(X) != 0)
	h = z
	goto i
b:
	if h != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 0
f:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto e
j:
	if i == 0 {
		goto b
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	R = Fn10003(m, b+96)
	a = m.M
	if R != 0 {
		goto e
	}
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 2
	k = (base.B2i32(h != 7) | j) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(k)
	if k == 0 {
		goto f
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	Fn9933(m, b+400, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(B+-1) {
		goto l
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+400))
	p = float64(0)
	f = base.F64_gt(o, p) | base.F64_lt(o, p)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(f)
	goto f
l:
	if base.B2i32(B == 0) != 0 {
		f = 0
		goto g
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	T = Fn10003(m, b)
	a = m.M
	f = T
	goto g
}
func Fn5435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, N, O, k, e, c, h, P, l, Q, R, S, n, T, o int32
	var f, U, p, V, W, X, Y, q, g, Z, r, aa, ab, ac, d, ad int32
	var s, ae, af, t, ag int32
	var u, v, ah, ai, aj, w, x, ak, al, am, an, y, ao, ap, aq, z int64
	var A, ar, as, at, au, av, aw, B, ax, ay, az, C, D, aA, aB, aC int64
	var aD, E, i, aE, F, G, j, aF, H, I int64
	var aG, J, aH, K, aI, aJ, aK, aL, aM float64
	L = m.G0
	b = L - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+480)) < 131073 {
		goto b
	}
	Fn8678(m, b+480)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	k = 2
	e = Fn10114(m, l1, k)
	a = m.M
	Fn9120(m, b+464, k)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+464))
	h = c + base.I32_trunc_sat_f64_u(aG)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(P)
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if l != 0 {
		goto c
	}
	Q = Fn10115(m, 487712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(Q)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	ah = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aj
	Fn9394(m, b+416, b+288, 2298264, b+272)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	x = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = x
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	am = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	Fn9304(m, b+416, b+256, b+240, b+224)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	T = Fn10113(m, n+4203, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 6
	J = base.F64_convert_i32_u(T)
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = J
	o = 2
	Fn9120(m, b+448, o)
	a = m.M
	aH = *(*float64)(unsafe.Add(a, uint32(b)+448))
	f = c + base.I32_trunc_sat_f64_u(aH)
	U = 1538
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(U)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if p != 0 {
		goto e
	}
	V = Fn10115(m, 487736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(V)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	ao = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	Fn9394(m, b+416, b+208, 2298336, b+192)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
f:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	A = 4692114881682341888
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = A
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	at = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	Fn9304(m, b+416, b+176, b+160, b+144)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn10113(m, n+4204, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 6
	K = base.F64_convert_i32_u(Y)
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = K
	q = 2
	Fn9120(m, b+416, q)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aw
	aI = *(*float64)(unsafe.Add(a, uint32(b)+448))
	g = c + base.I32_trunc_sat_f64_u(aI)
	Z = 1538
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(Z)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if r != 0 {
		goto g
	}
	aa = Fn10115(m, 487768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(aa)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	Fn9394(m, b+416, b+128, 2298408, b+112)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	D = 4692112407781179392
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	aC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	Fn9304(m, b+416, b+96, b+80, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = c + e
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	s = c + ad
	E = int64(*(*uint8)(unsafe.Add(a, uint32(s)+3040)))
	aJ = *(*float64)(unsafe.Add(a, uint32(s)+3032))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn9881(m, b+416, b+48, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+416))
	F = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aK
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	t = c + af
	G = int64(*(*uint8)(unsafe.Add(a, uint32(t)+3024)))
	aL = *(*float64)(unsafe.Add(a, uint32(t)+3016))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	aF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	Fn9881(m, b+416, b+16, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+416))
	H = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aM
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2528
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(l)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(p)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(r)
	goto h
}
func Fn5604(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, p, I, J, j, q, k, r, s, l, t, i, n int32
	var u, K, L, v, N, w, d, O, P, Q, x, R, S, T, U, V int32
	var W, X, y, z int32
	var g, Y, Z, aa, e, ab, o, A, ac, ad, h, f, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, B, C, au, D int64
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN int64
	var aO, aP, aQ, aR, E, aS, c float64
	F = m.G0
	b = F - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+352)) < 131073 {
		goto g
	}
	Fn8678(m, b+352)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	p = b + 288
	Fn9120(m, p, 2)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+288))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*float64)(unsafe.Add(a, uint32(l0))) = aO
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	Fn9551(m, p, b+240)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+288))
	q = base.I32_trunc_sat_f64_u(aP)
	k = j + q
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if r < 1 {
		goto l
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = base.I32_trunc_sat_f64_u(aQ)
	l = j + s
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = J
	n = j
	u = r
m:
	if uint32(u) <= uint32(i) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(K) <= uint32(i) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int64)(unsafe.Add(a, uint32(n+L)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto n
	}
	c = base.F64_reinterpret_i64(e)
	h = 1
h:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = c
	if t != 72 {
		goto o
	}
	if h != 1 {
		goto c
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto i
	}
	d = base.I32_trunc_sat_f64_u(c)
p:
	if 2147483646 < uint32(d) {
		goto j
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(O) <= uint32(d) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(P) <= uint32(d) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+Q+d<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
e:
	C = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	au = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	if base.I32_wrap_i64(C) != 0 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(s)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	av = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	Fn9424(m, b+304, b+112, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
r:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
f:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	Fn5581(m, b+288, l1, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	if base.I32_wrap_i64(h) != 1 {
		goto s
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn9292(m, b+288, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
k:
	y = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if y < z {
		i = y
		n = n + 8
		u = z
		goto m
	}
l:
	m.G0 = b + 2400
	return
a:
	return
b:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(q)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	Fn9424(m, b+288, b+224, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c = aS
	h = ad
	goto h
n:
	if e&4398046511104 == 0 {
		goto t
	}
	v = b + 288
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+288))
	E = aR
	o = ab
u:
	if base.I32_wrap_i64(o) != 0 {
		c = E
		h = o
		goto h
	}
	goto b
t:
	E = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	o = int64(uint64(e)>>43) & 255
	goto u
d:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	goto e
c:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	Fn9878(m, b+288, b+176, b+160)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	goto f
o:
	if t&-129 != 67 {
		goto c
	}
	if h != 1 {
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	Fn9060(m, b+288, b+208, b+192)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	goto f
i:
	if base.F64_gt(c, float64(0)) != 0 {
		goto v
	}
	w = 0
w:
	d = w
	goto p
v:
	w = -1
	goto w
j:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	Fn9878(m, b+320, b+144, b+128)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto f
q:
	if f&4398046511104 != 0 {
		x = b + 288
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
s:
	aI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	Fn9292(m, b+288, b+80, b+64, b+48)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn5899(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var C, a, D, E, j, e, F, G, f, H, k, I, J, K, L, N int32
	var O, P, Q, R, S int32
	var c, l, T, g, n, o, U, V, W, p, X, Y, Z, q, r, s int64
	var aa, h, t, d, u, v, w, ab, ac, ad, ae, af, ag, ah, ai, x int64
	var y, z, aj, i, A, B, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, av, aw float64
	C = m.G0
	a = C - 2816
	m.G0 = a
	if 33030144 <= uint32(a+768) {
		goto b
	}
	D = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(D-(a+768)) < 131073 {
		goto b
	}
	Fn8678(m, a+768)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	c = 0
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
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	e = j + l1
	l = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	as = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = l
	T = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = T
	Fn10157(m, a+736, a+384, 129968, 2750352)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = g
	n = 4682324692709670912
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = o
	U = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = V
	Fn9870(m, a+624, a+368, a+352, a+336)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(b, uint32(a)+624))
	W = *(*int64)(unsafe.Add(b, uint32(a)+632))
	Fn9120(m, l0, 3)
	b = m.M
	au = *(*float64)(unsafe.Add(b, uint32(l0)))
	f = j + base.I32_trunc_sat_f64_u(au)
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(W)
	*(*float64)(unsafe.Add(b, uint32(f)+24)) = at
	H = 1
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(H)
	k = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[41])))
	if k != 0 {
		goto c
	}
	I = Fn10115(m, 170320)
	b = m.M
	p = 72
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = base.F64_convert_i32_u(I)
	X = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = p
	Fn9394(m, a+624, a+320, 2154336, a+304)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = q
	r = 4685090239331434496
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = q
	Fn9074(m, a+720, a+288)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = av
	s = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = s
	aa = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aa
	Fn10157(m, a+688, a+272, 129888, 2750424)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = h
	t = 4681453329744658432
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = t
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = d
	u = 4681760093488807936
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = d
	v = 4681885987570188288
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = d
	w = 4681883788546932736
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	ab = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = w
	Fn9924(m, a+544, a+256, a+240, a+224, a+208, a+192, a+176)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ai
	Fn9432(m, a+624, a+160, a+144, a+128)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	x = 4683526458918830080
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = y
	Fn9074(m, a+672, a+112)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = aw
	z = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = z
	aj = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aj
	Fn10157(m, a+640, a+96, 129968, 2750496)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = i
	A = 4682310948814323712
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	ak = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = al
	Fn9870(m, a+432, a+80, a+64, a+48)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = am
	an = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a))) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ar
	Fn9432(m, a+624, a+32, a+16, a)
	b = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = a + 2816
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(k)
	goto d
}
func Fn5964(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, h, c, i, e, D, E, F, j, f, G, H, I int32
	var J, K, L, N, O, P, g, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa int32
	var d, k, l, ab, ac, n, o, ad, p, q, ae, af, ag, ah, r, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, s, t, u, au, av int64
	var aw, ax, v, w, ay, az int64
	var aA, aB, aC, aD, aE, x, y, z, aF, aG float64
	A = m.G0
	b = A - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+400)) < 131073 {
		goto e
	}
	Fn8678(m, b+400)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	if i|128 != 195 {
		goto c
	}
	aA = *(*float64)(unsafe.Add(a, uint32(c)+472))
	e = h + base.I32_trunc_sat_f64_u(aA)
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if D != 1 {
		goto c
	}
	if i != 195 {
		goto j
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	j = E
k:
	f = j & 65535
	switch f + -34 {
	case 0, 5:
		goto l
	case 1, 3, 4:
		goto c
	case 2:
		goto f
	default:
	}
	switch f + -92 {
	case 0:
		goto m
	case 1, 2:
		goto c
	case 3:
		goto f
	default:
	}
	if f == 125 {
		goto n
	}
c:
	aC = *(*float64)(unsafe.Add(a, uint32(c)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(l1)
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	Fn10157(m, b+336, b+160, 569624, 4490232)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aD
	p = *(*int64)(unsafe.Add(a, uint32(b)+344))
	aE = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	af = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	ah = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	Fn9870(m, b+256, b+144, b+128, b+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(r+-1) {
		goto o
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+256))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto g
	}
h:
	Fn5927(m, b+384, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	Fn5930(m, b+224, l1, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	Fn10015(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 2448
	return
n:
	Fn5927(m, b+368, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	w = 4689163929912344576
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	Fn5928(m, l0, l1, b+192, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
m:
	Fn5927(m, b+384, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4693149728282509312
	Fn10056(m, l1)
	a = m.M
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto b
j:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	j = F
	goto k
l:
	Fn5927(m, b+272, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	J = Fn10129(m, b+208, 136408, 1)
	a = m.M
	K = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+448)) = uint8(K)
	L = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4658498825491578880
	*(*float64)(unsafe.Add(a, uint32(c)+440)) = base.F64_convert_i32_s(J)
	Fn10056(m, l1)
	a = m.M
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto b
f:
	Fn5927(m, b+384, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+384))
	k = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = aB
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto p
	}
	Fn10056(m, l1)
	a = m.M
p:
	H = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4686878869871919104
	Fn10056(m, l1)
	a = m.M
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto b
g:
	z = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = z
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = base.I64_extend_i32_u(g)
	Fn5927(m, b+304, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if g&127 != 67 {
		goto q
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if ak&4294967167 != 67 {
		goto d
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	Fn10122(m, b+240, b+48, b+32)
	a = m.M
r:
	aG = *(*float64)(unsafe.Add(a, uint32(b)+240))
	s = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = aG
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto i
	}
	Fn10056(m, l1)
	a = m.M
i:
	T = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4686878869871919104
	Fn10056(m, l1)
	a = m.M
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto b
o:
	if r == 0 {
		goto h
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	P = Fn10003(m, b+96)
	a = m.M
	if P == 0 {
		goto h
	}
	goto g
d:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	Fn9559(m, b+240, b+80, b+64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto r
q:
	if g != 1 {
		goto d
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if ap != 1 {
		goto d
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(R)
	aF = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_add(z, aF)
	goto i
}
func Fn6173(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, Q, R, S, t, T, k, h, u, l, n, c, v, U, V int32
	var w, W, X, Y, Z, aa, x, ab, g, ac, ad, ae, af, ag int32
	var f, y, z, A, ah, ai, B, C, aj, ak, al, am, d, an, o, D int64
	var ao, ap, p, aq, ar, q, e, E, F, as, at, i, au, av, G, aw int64
	var ax, H, I, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM int64
	var aN, aO, aP, J, aQ, r, s, K, L, j, N, O float64
	P = m.G0
	b = P - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Q-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	A = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	Fn8869(m, l0, b+272, b+256, b+240)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	aN = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = 0
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if C == 72 {
		k = t
		goto l
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	Fn9115(m, b+432, b+224)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	Fn10116(m, b+208)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+432))
	k = base.I32_trunc_sat_f64_u(aO)
l:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	u = base.I32_trunc_sat_f64_u(aN)
	l = h + u
	n = h + k
	c = t
i:
	if C != 72 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v <= c {
		goto c
	}
	if uint32(v) <= uint32(c) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(U) <= uint32(c) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+V+c<<3)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto n
	}
	r = base.F64_reinterpret_i64(d)
	p = 1
j:
	g = c + 1
	j = r
	i = p
d:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = j
	au = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	Fn8778(m, b+304, b+128)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(G+-1) {
		goto o
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+304))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto e
	}
k:
	aG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn8871(m, b+352, b+16, b)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		c = g
		goto i
	}
a:
	return
c:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if aK != 0 {
		goto p
	}
	if k == 0 {
		goto q
	}
p:
	Fn10117(m)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	Fn9116(m, b+352, b+160)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
q:
	m.G0 = b + 2496
	return
m:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	Fn9207(m, b+352, b+192)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	s = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(Y) < 3 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(Z) <= 2 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = *(*int64)(unsafe.Add(a, uint32(h+aa)+16))
	if e == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(e) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
g:
	F = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(F+-1) {
		goto s
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+320))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		g = c
		j = s
		i = q
		goto d
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(u)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	ao = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	Fn9424(m, b+352, b+144, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+352))
	r = aQ
	p = ap
	goto j
n:
	if d&4398046511104 == 0 {
		goto t
	}
	w = b + 352
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	an = *(*int64)(unsafe.Add(a, uint32(b)+360))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+352))
	J = aP
	o = an
u:
	if base.I32_wrap_i64(o) != 0 {
		r = J
		p = o
		goto j
	}
	goto b
t:
	J = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	o = int64(uint64(d)>>43) & 255
	goto u
f:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = E
	goto g
r:
	if e&4398046511104 != 0 {
		x = b + 320
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto g
s:
	if F == 0 {
		g = c
		j = s
		i = q
		goto d
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	ab = Fn10003(m, b+176)
	a = m.M
	if ab != 0 {
		goto c
	}
	g = c
	j = s
	i = q
	goto d
e:
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	I = 4676515423024316416
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	ay = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	Fn9303(m, b+400, b+96, b+80, -130334799)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l0)))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	Fn9870(m, b+352, b+64, b+48, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = g
	goto i
o:
	if G == 0 {
		goto k
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ac = Fn10003(m, b+112)
	a = m.M
	if ac == 0 {
		goto k
	}
	goto e
	goto e
}
func Fn6315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, b, H, I, J, K, L, e, h, c, N, O, P, i, j, Q int32
	var R, S, k, T, U, V, l, W, X, n, Y, Z, aa, ab int32
	var d, o, ac, ad, p, q, ae, af, ag, ah, r, ai, aj, s, t, ak int64
	var al, u, v, am, an, w, x, ao, ap, y, z, A, aq, f, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, B, C, aF, aG int64
	var D, E, aH, aI, g, F, aJ float64
	G = m.G0
	b = G - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(o+-1) {
		goto g
	}
	D = *(*float64)(unsafe.Add(a, uint32(l4)))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) != 1 {
		goto e
	}
h:
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	Fn10157(m, b+496, b+304, 97528, 2630112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if e|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*float64)(unsafe.Add(a, uint32(b)+496))
	c = h + base.I32_trunc_sat_f64_u(aH)
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	switch N + -14 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	case 3:
		goto k
	}
a:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto l
	}
	B = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	Fn10004(m, l0, b+48, b+32)
	a = m.M
b:
	m.G0 = b + 2560
	return
c:
	return
e:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto m
	}
	p = 2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
g:
	if o == 0 {
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	J = Fn10003(m, b+320)
	a = m.M
	if J != 0 {
		goto h
	}
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d:
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(z == 0) == 0 {
		goto n
	}
	g = float64(1)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = g
	F = float64(0)
	if base.F64_gt(g, F)|base.F64_lt(g, F) != 0 {
		goto p
	}
	n = h + l1
	aJ = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aJ
	A = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	aq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	Fn10157(m, b+464, b+160, 6328, 2630184)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	ar = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	Fn9876(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ay
p:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aa == 0 {
		goto q
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
r:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	ao = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	y = 4681564380419063808
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	X = Fn10130(m, b+224, b+208)
	a = m.M
	if X == 0 {
		goto a
	}
	goto d
j:
	if e != 195 {
		goto s
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = U
t:
	if l != 82 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	am = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	w = 4681567678953947136
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	W = Fn10130(m, b+288, b+272)
	a = m.M
	if W != 0 {
		goto d
	}
	goto a
k:
	if e != 195 {
		goto u
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = R
v:
	if k != 67 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	u = 4681566029686505472
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	T = Fn10130(m, b+256, b+240)
	a = m.M
	if T == 0 {
		goto a
	}
	goto d
i:
	if e != 195 {
		goto w
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = O
x:
	j = i & 65535
	if j == 84 {
		goto r
	}
	if j != 66 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	ai = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	s = 4681529745802788864
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	Q = Fn10130(m, b+192, b+176)
	a = m.M
	if Q == 0 {
		goto a
	}
	goto d
w:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = P
	goto x
u:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = S
	goto v
s:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = V
	goto t
n:
	aI = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(z == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aI) == 0))
	goto o
q:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn6719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, P, Q, R, k, p, q, S, T, U, g, r, l, V int32
	var W, X, Y, Z, aa, ab, ac, ad, s, h, t, u, ae, af, f, v int32
	var w, ag, ah, ai, x, y, z, A, B, aj, C, D, ak int32
	var i, al, am, j, E, F, an, ao, ap, aq, ar, as, G, d, H, I int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, n, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, c, aX, aY, aZ, J, a0, e, a1, K, o, L float64
	N = m.G0
	b = N - 2544
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(O-(b+480)) < 131073 {
		goto c
	}
	Fn8678(m, b+480)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	al = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
	am = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	Fn10157(m, b+448, b+288, 521448, 5509896)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	E = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	Fn9870(m, b+464, b+272, b+256, b+240)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if k != 72 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*float64)(unsafe.Add(a, uint32(b)+464))
	q = base.I32_trunc_sat_f64_u(aV)
	S = *(*int32)(unsafe.Add(a, uint32(p+q)))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(S)
	g = p
	r = q
j:
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	I = 4680778779361017856
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	at = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	l = g + r
	Fn9513(m, b+416, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = float64(0)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = c
	if k != 72 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(W)
m:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if ax != 1 {
		goto d
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if ay != 1 {
		goto d
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aY = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_lt(aX, aY) != 0 {
		goto e
	}
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ak == 0 {
		goto o
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	Fn10004(m, l0, b+80, b+64)
	a = m.M
p:
	m.G0 = b + 2544
	return
a:
	return
i:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	Fn9872(m, b+2528, b+224)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+464))
	g = U
	r = base.I32_trunc_sat_f64_u(aW)
	goto j
l:
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	Fn9872(m, b+432, b+128)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto m
e:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = c
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if k != 195 {
		goto b
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(c, base.F64_convert_i32_s(aa)) == 0 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(c))+4)))
	e = base.F64_convert_i32_u(ab)
f:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	h = base.I32_trunc_sat_f64_u(c)
q:
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto h
	}
	t = g + base.I32_trunc_sat_f64_u(aZ)
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != -1 {
		B = u
		goto r
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	ae = 0
	af = m.G0
	f = af - 16
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)))
	w = v + base.I32_trunc_sat_f64_u(a1)
	ag = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(ag-ah+v)))
	if ai&2147483647 == 2147483646 {
		A = ae
		goto s
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aO
	x = Fn9061(m, f)
	a = m.M
	y = 0
	if y < x {
		goto t
	}
	z = y
u:
	A = z
s:
	m.G0 = f + 16
	B = A
r:
	if uint32(B) <= uint32(h) {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
w:
	*(*uint8)(unsafe.Add(a, uint32(g+aj+h)+4)) = uint8(D)
h:
	c = base.F64_add(c, float64(1))
	goto k
d:
	az = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	Y = Fn10149(m, b+112, b+96)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != -1 {
		goto n
	}
	goto e
b:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	Fn9869(m, b+2528, b+48, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	n = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if n == 1 {
		e = J
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = n
	if base.I32_wrap_i64(n) != 1 {
		goto x
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
y:
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = a0
	goto f
x:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	Fn9062(m, b+304, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto y
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto z
	}
	s = 0
A:
	h = s
	goto q
z:
	s = -1
	goto A
t:
	z = x
	goto u
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		C = 0
		goto B
	}
	K = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), K)), e)
	if base.F64_lt(o, float64(0)) != 0 {
		goto C
	}
	L = o
D:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
B:
	D = C
	goto w
C:
	L = base.F64_add(o, K)
	goto D
o:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto p
}
func Fn6740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, A, c, B, C, D, E, F, G, H, I, J, K int32
	var d, h, i, L, N, O, P, j, e, k, l, Q, R, S, T, U int64
	var V, W, X, Y, Z, n, aa, ab, f, o, p, ac, ad, ae, af, ag int64
	var ah, ai, aj, ak, al, am, an, q, r, g, ao, ap, aq, ar, s, t int64
	var as, at, au, av, u int64
	var aw, ax, ay, az, aA, v, w, aB, aC, aD, aE float64
	x = m.G0
	b = x - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+672)) < 131073 {
		goto c
	}
	Fn8678(m, b+672)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	d = 0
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
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	c = A + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	aw = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	ax = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	L = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	P = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	Fn9876(m, b+528, b+416, b+400, b+384, b+368)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if j == 0 {
		goto f
	}
	if j != 7 {
		goto d
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.I32_trunc_sat_f64_u(ay) != 0 {
		goto d
	}
f:
	az = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = az
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	aA = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aA
	Q = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	T = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	Fn9876(m, b+624, b+352, b+336, b+320, b+304)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	Fn10157(m, b+608, b+288, 593888, 6129384)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	Fn9886(m, b+480, b+272, b+256)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(n+-1) {
		goto g
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) != 1 {
		goto b
	}
e:
	aD = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aD
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = q
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	aE = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aE
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	ao = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	ar = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	Fn9876(m, b+448, b+96, b+80, b+64, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn9901(m, b+448, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2720
	return
a:
	return
b:
	aB = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aB
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	aC = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aC
	ac = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	af = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	Fn9876(m, b+560, b+224, b+208, b+192, b+176)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	Fn10157(m, b+544, b+160, 593888, 6129456)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	Fn9901(m, b+448, b+144, b+128, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto e
g:
	if n == 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	F = Fn10003(m, b+240)
	a = m.M
	if F != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn6849(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, h, f, i, j, w, x, k, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K int32
	var c, l, g, L, N, O, P, Q, R, S, T, U, V, d, W, X int64
	var Y, Z, aa, ab, ac, ad, n, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, e, ay, az, aA, aB int64
	var aC, aD, o, p, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, q, r, aM float64
	s = m.G0
	b = s - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+496)) < 131073 {
		goto c
	}
	Fn8678(m, b+496)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	v = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, v, 1)
	a = m.M
	i = h + f
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = aK
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto i
	}
	Fn10056(m, f)
	a = m.M
i:
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto d
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(aL)
	if g != 7 {
		goto j
	}
	if j == 0 {
		goto d
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = Fn10113(m, w+3565, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(x)
	k = base.I32_wrap_i64(g)
	if k == 81 {
		goto k
	}
	if k != 72 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(h+j)+12))
	if y == 0 {
		goto m
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Fn10157(m, b+416, b+192, 296120, 4111080)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	Fn9870(m, b+448, b+176, b+160, b+144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
n:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ab
e:
	o = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if o == 0 {
		goto o
	}
	if o != 7 {
		goto f
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.I32_trunc_sat_f64_u(aM) != 0 {
		goto f
	}
o:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
p:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	K = Fn10129(m, b, 135176, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(K)
	m.G0 = b + 2544
	return
a:
	return
g:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aD
	goto e
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	Fn9626(m, b+448, b+240, b+224, b+208)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto g
d:
	Fn10017(m, 42, 97192)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	Fn10157(m, b+400, b+80, 296120, 6233208)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	Fn9870(m, b+464, b+64, b+48, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
k:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ad
	Fn8778(m, b+368, b+336)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(n+-1) {
		goto q
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+368))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto h
	}
	goto b
m:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	Fn8725(m, b+448, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto n
h:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	Fn10157(m, b+416, b+304, 296120, 4111152)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	Fn9870(m, b+448, b+288, b+272, b+256)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
q:
	if n == 0 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	C = Fn10003(m, b+320)
	a = m.M
	if C == 0 {
		goto b
	}
	goto h
f:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	Fn10157(m, b+432, b+16, 430920, 4111224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aH
	goto p
}
func Fn6876(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, E, d, e, F, G, n, H, o, p, I, q, r, J int32
	var s, K, L, N, O, P, Q, R, f, S, T, t, U, V, W, X int32
	var c, u, Y, Z, aa, v, ab, ac, w, ad, g, h, x, ae, af, ag int64
	var ah, y, z, ai, aj, ak, al, i, am, an, ao, ap, A, aq, ar, as int64
	var at, au, B, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL int64
	var aM, aN, aO, aP, j, k, l, aQ, aR float64
	C = m.G0
	b = C - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+640)) < 131073 {
		goto b
	}
	Fn8678(m, b+640)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	c = 0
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aM = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	Y = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Y
	Fn10157(m, b+608, b+352, 216864, 5807976)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	n = d + G
	aN = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aN
	Z = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aa
	v = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	ab = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ab
	Fn10157(m, b+560, b+336, 741328, 5808048)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ac
	aO = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aO
	o = 0
	p = Fn10106(m, o, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+p))) = o
	aP = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aP
	w = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	ad = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	Fn10157(m, b+432, b+320, 248688, 5808120)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if g == 0 {
		goto d
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if g != 7 {
		h = g
		k = j
		goto c
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		h = g
		k = j
		goto c
	}
d:
	q = 0
	r = Fn10106(m, q, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+r))) = q
	h = 72
	k = base.F64_convert_i32_u(r)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = k
	l = base.F64_convert_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	ae = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	Fn9212(m, b+432, b+304, b+288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = 0
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	L = Fn10113(m, K+6875, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(L)
	N = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aQ))+12))
	if N == s {
		goto e
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	Fn10157(m, b+464, b+272, 97256, 5808192)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	Fn9870(m, b+480, b+256, b+240, b+224)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = l
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	aq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn9212(m, b+432, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn9120(m, b+432, 2)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	aR = *(*float64)(unsafe.Add(a, uint32(b)+464))
	f = d + base.I32_trunc_sat_f64_u(aR)
	S = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = l
	T = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(T)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if t != 0 {
		goto g
	}
	U = Fn10115(m, 838608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(U)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	Fn9394(m, b+432, b+128, 2535288, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
h:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	Fn9876(m, b+448, b+96, b+80, b+64, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		m.G0 = b + 2688
		return
	}
a:
	return
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	Fn8733(m, b+480, b+208, b+192, b+176)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(t)
	goto h
}
func Fn6944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, n, c, e, J, f, i, K, o, p, q, L, N int32
	var O, P, r, g, Q, h, j, R, s, t, u, S, T, v, U, V int32
	var w, W, X, Y, Z int32
	var d, aa, ab, ac, ad, ae, af, k, l, ag, ah, ai, aj, ak, al, x int64
	var am, an, ao, ap, aq, ar, as, at, y, z, A, au, av, aw, ax, ay int64
	var az, aA, aB, aC, B, aD, aE, aF, C, D, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP int64
	var aQ, aR, E, F, aS, aT, aU, aV float64
	G = m.G0
	b = G - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ac == 7 {
		goto h
	}
	e = n
i:
	if e == 0 {
		f = n
		goto j
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = J
j:
	if f == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[53])))
	if int32(uint32(i)>>16) != f {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	o = c + K
	p = i & 65535
	q = p << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ad
	aR = *(*float64)(unsafe.Add(a, uint32(o+q+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aR
k:
	k = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	Fn9870(m, b+352, b+288, b+272, b+256)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	Fn10157(m, b+448, b+240, 128088, 3589800)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(x+-1) {
		goto l
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+448))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto e
	}
b:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	w = c + l1
	aV = *(*float64)(unsafe.Add(a, uint32(w)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aV
	B = int64(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	Fn10157(m, b+416, b+112, 376, 3590016)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	Fn8763(m, b+336, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	D = 4687663371418337280
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	aG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	Fn9218(m, b+400, b+80, b+64, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		m.G0 = b + 2512
		return
	}
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aQ)
	goto i
d:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	Fn9162(m, b+352, b+304, 309440, 3589728)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto k
e:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ap
	r = 0
	aS = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aq == 7 {
		goto m
	}
	g = r
n:
	if g == 0 {
		h = r
		goto o
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = Q
o:
	if h == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[54])))
	if int32(uint32(j)>>16) != h {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	s = c + R
	t = j & 65535
	u = t << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ar
	aT = *(*float64)(unsafe.Add(a, uint32(s+u+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aT
g:
	y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	T = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	v = c + T
	aU = *(*float64)(unsafe.Add(a, uint32(v)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aU
	A = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	au = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	Fn10157(m, b+368, b+192, 301344, 3589944)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	Fn9876(m, b+352, b+176, b+160, b+144, b+128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
l:
	if x == 0 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	P = Fn10003(m, b+224)
	a = m.M
	if P == 0 {
		goto b
	}
	goto e
m:
	g = base.I32_trunc_sat_f64_u(aS)
	goto n
f:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	Fn9162(m, b+352, b+208, 245448, 3589872)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn7059(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, K, L, i, N, O, o, P, g, Q, R, S, T, U, V int64
	var p, W, X, Y, Z, aa, ab, ac, q, d, r, s, ad, ae, af, ag int64
	var t, ah, ai, u, aj, ak, al, am, an, ao, ap, aq, v int64
	var ar, b, w, as, at, au, x, av, h, aw, ax, ay, az, y, aA, aB int32
	var aC, aD, j, z, aE, A, B, C, aF, k, aG, aH, l, aI, D, n int32
	var aJ, aK, aL, E, aM, aN, f, aO, F, aP, G, H, aQ, aR int32
	var aS, aT, aU, I, J, aV, aW float64
	_ = ax
	c = 0
	ar = m.G0
	b = ar - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	w = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if w != 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= at {
		goto k
	}
	i = -2251799813685248
l:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
e:
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	y = az + as
	o = int64(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	aS = *(*float64)(unsafe.Add(a, uint32(y)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Fn10157(m, b+240, b+128, 6328, 4441776)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn9870(m, b+176, b+112, b+96, b+80)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn9115(m, b+224, b+64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aD != 1 {
		l = ay
		goto m
	}
n:
	j = l1 + 64
o:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = z
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if aE == z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	W = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if W == 38 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = 1
r:
	k = j
s:
	X = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	aG = *(*int32)(unsafe.Add(a, _consts[55]))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aH == 1 {
		goto o
	}
	l = aG
m:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn9150(m, b+192, b+48, b+32, l)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*float64)(unsafe.Add(a, uint32(b)+224))
	n = D + base.I32_trunc_sat_f64_u(aU)
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aJ) < 3 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 2 < uint32(aK) {
		goto u
	}
t:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
b:
	s = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(s+-1) {
		goto v
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+144))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto f
	}
g:
	al = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = am
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	an = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = ao
	f = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if f == 0 {
		goto c
	}
	aO = 0
	F = *(*int32)(unsafe.Add(a, _consts[56]))
	if F == aO {
		goto c
	}
	if uint32(f) < uint32(F) {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, _consts[57]))
	G = int32(uint32(f) >> 5)
	H = aP + G&134217472 + G&224
	ap = *(*int64)(unsafe.Add(a, uint32(H)))
	aq = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if ap&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(aq^-1) == 0 {
		goto c
	}
w:
	aQ = *(*int32)(unsafe.Add(a, _consts[58]))
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(f)>>9)))) = uint8(aR)
c:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
h:
	m.G0 = b + 288
	return
j:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	if w == 1 {
		goto n
	}
	av = m.G0
	h = av - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(h))) = 33554836
	aw = *(*int32)(unsafe.Add(a, _consts[59]))
	ax = Fn9991(m, aw, 33554854, h)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	e = *(*int64)(unsafe.Add(a, uint32(l1+au)+168))
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
		goto e
	}
	if e&4398046511104 == 0 {
		i = e
		goto l
	}
	x = b + 208
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	goto e
a:
	return
p:
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = aF
	goto r
q:
	aT = *(*float64)(unsafe.Add(a, uint32(j)))
	A = base.I32_trunc_sat_f64_u(aT)
	if A != 0 {
		goto x
	}
	B = 2
y:
	*(*int32)(unsafe.Add(a, _consts[55])) = B
	if A != 0 {
		goto z
	}
	C = l1 + 48
A:
	k = C
	goto s
x:
	B = 1
	goto y
z:
	C = j
	goto A
u:
	aL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = *(*int64)(unsafe.Add(a, uint32(D+aL)+16))
	if d == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		E = b + 144
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
f:
	if l != 2 {
		goto B
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto h
v:
	if s == 0 {
		goto g
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	aM = Fn10003(m, b+16)
	a = m.M
	if aM == 0 {
		goto g
	}
	goto f
B:
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if t == 0 {
		goto d
	}
	if t != 7 {
		goto C
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(aV) == 0 {
		goto d
	}
C:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	Fn10157(m, b+256, b, 149184, 4441848)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if u == 0 {
		goto d
	}
	if u != 7 {
		goto i
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(aW) != 0 {
		goto i
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
i:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto h
}
func Fn7203(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, Z, aa, ab, ac, ad, ae, r, s, t, g, h, af, i, l int32
	var ag, u, v, w, ah, ai, x, y, aj, ak, al, am, z, A, B, an int32
	var n int32
	var c, C, ao, ap, aq, ar, as, at, D, E, F, au, av, aw, ax, ay int64
	var G, az, aA, aB, aC, H, I, J, aD, aE, aF, aG, aH, aI, K, L int64
	var N, aJ, aK, aL, j, aM, aN, aO, aP int64
	var aQ, aR, aS, d, O, o, P, k, Q, aT, aU, R, S, T, U, aV float64
	var p, e, V, q, W, f, X float64
	Y = m.G0
	b = Y - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+320)) < 131073 {
		goto d
	}
	Fn8678(m, b+320)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if C != 9 {
		goto h
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	Fn8798(m, b+304, b+192)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
i:
	D = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if base.I32_wrap_i64(D) != 4 {
		goto j
	}
	E = 4638777984935788544
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	Fn9070(m, b+2368, 6, b+160, b+144)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	G = aw
	k = aQ
k:
	Q = float64(0)
	if base.F64_gt(k, Q)|base.F64_lt(k, Q) != 0 {
		j = G
		p = k
		goto e
	}
	t = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*float64)(unsafe.Add(a, uint32(l1)))
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if az == 7 {
		goto l
	}
	h = t
m:
	if h == 0 {
		i = t
		goto n
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(g+h)+6)))
	i = af
n:
	if i == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(g+i<<2&28)+uint32(_consts[60])))
	if int32(uint32(l)>>16) != i {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g+h)+12))
	u = g + ag
	v = l & 65535
	w = v << 3
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aA
	aU = *(*float64)(unsafe.Add(a, uint32(u+w+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = aU
o:
	H = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	Fn10157(m, b+272, b+112, 261352, 2983848)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(J+-1) {
		goto p
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+272))
	S = float64(0)
	x = base.F64_gt(R, S) | base.F64_lt(R, S)
	if x == 0 {
		goto b
	}
	if x != 0 {
		goto q
	}
	T = float64(1)
r:
	f = T
c:
	X = float64(0)
	n = base.F64_gt(f, X) | base.F64_lt(f, X)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(n)
	m.G0 = b + 2384
	return
a:
	return
h:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	Fn10157(m, b+2368, b+208, 46304, 2983704)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	goto i
j:
	if D != 1 {
		goto s
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+304))
	d = aR
t:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
v:
	G = 1
	k = base.F64_convert_i32_u(s & 130)
	goto k
s:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	Fn9067(m, b+2368, b+176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	d = aS
	goto t
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		r = 0
		goto w
	}
	O = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), O)), d)
	if base.F64_lt(o, float64(0)) != 0 {
		goto x
	}
	P = o
y:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
w:
	s = r
	goto v
x:
	P = base.F64_add(o, O)
	goto y
z:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	an = Fn10003(m, b)
	a = m.M
	n = an
	goto g
A:
	if K == 1 {
		z = b + 256
		goto B
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	Fn9067(m, b+2368, b+48)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	z = b + 2368
B:
	e = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
D:
	f = base.F64_convert_i32_u(B & 1)
	goto c
e:
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = j
	if uint64(j+-1) <= 1 {
		f = p
		goto c
	}
	if base.B2i32(j == 0) == 0 {
		goto z
	}
	n = 0
	goto g
l:
	h = base.I32_trunc_sat_f64_u(aT)
	goto m
f:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	Fn9162(m, b+2368, b+128, 221424, 2983776)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto o
b:
	if C != 9 {
		goto E
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	Fn8798(m, b+256, b+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
F:
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if base.I32_wrap_i64(K) != 4 {
		goto A
	}
	L = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	Fn9070(m, b+2368, 6, b+32, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aV = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	j = aL
	p = aV
	goto e
p:
	if J == 0 {
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	y = Fn10003(m, b+96)
	a = m.M
	if y == 0 {
		goto b
	}
	if y != 0 {
		goto G
	}
	U = float64(1)
H:
	f = U
	goto c
q:
	T = float64(0)
	goto r
G:
	U = float64(0)
	goto H
E:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	Fn10157(m, b+256, b+80, 46304, 2983920)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto F
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		A = 0
		goto I
	}
	V = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), V)), e)
	if base.F64_lt(q, float64(0)) != 0 {
		goto J
	}
	W = q
K:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
I:
	B = A
	goto D
J:
	W = base.F64_add(q, V)
	goto K
}
func Fn7362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, h, i, f, g, w, c, j, x, y, z, A, B int32
	var C, k, D, E, l, F, G, H, I, J, K, L, N, O, P, Q int32
	var d, n, R, S, T, U, V, o, W, X, Y, Z, aa, ab, ac, ad int64
	var p, q, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, av, e, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, r, s, aX, aY, aZ float64
	_ = K
	t = m.G0
	b = t - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+576)) < 131073 {
		goto b
	}
	Fn8678(m, b+576)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(l1)
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = h + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(i)+336)))
	aV = *(*float64)(unsafe.Add(a, uint32(i)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	f = b + 432
	g = b + 360
	w = m.G0
	c = w - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if j == 6 {
		goto h
	}
	if j != 33 {
		goto i
	}
	S = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = T
	Fn8721(m, c+32, c+16)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = V
	Fn8779(m, f, c)
	a = m.M
c:
	m.G0 = c + 48
	o = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(o+-1) {
		goto j
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+432))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 243456)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(x+base.I32_trunc_sat_f64_u(aW))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[61]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(z)>>4) & 1)
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
d:
	Fn9120(m, b+512, 4)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	Fn10157(m, b+496, b+328, 376, 3748056)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ad
	Fn9306(m, b+480, b+312, b+296)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = -2251799813685248
	p = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	ae = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	k = 0
	Fn9895(m, b+560, b+280, b+264, b+248, k, b+424)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 0
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	aX = *(*float64)(unsafe.Add(a, uint32(l4)))
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	l = k
k:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ai
	if ag != 72 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	F = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(aX))))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(F)
m:
	al = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if al != 1 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if am != 1 {
		goto f
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_lt(aY, aZ) != 0 {
		goto g
	}
n:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	Fn10157(m, b+544, b+184, 436000, 3748344)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	Fn9881(m, b+408, b+168, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aO
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto o
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	Fn10004(m, l0, b+136, b+120)
	a = m.M
p:
	m.G0 = b + 2624
	return
j:
	if o == 0 {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	A = Fn10003(m, b+344)
	a = m.M
	if A == 0 {
		goto e
	}
	goto d
l:
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	Fn9872(m, b+528, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
g:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = au
	J = Fn10115(m, 436088)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(J)
	if l&1 != 0 {
		goto q
	}
	K = Fn10113(m, E+2763, l1)
	a = m.M
q:
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	aw = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn7363(m, b+408, b+104, l1, b+88, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aG
	l = 1
	goto k
f:
	an = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	H = Fn10149(m, b+216, b+200)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != -1 {
		goto n
	}
	goto g
o:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto p
}
func Fn7551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var L, b, N, O, o, P, Q, j, p, k, e, R, q, S, T, r int32
	var U, s, V, f, i, W, c, t, X, Y, Z, aa, ab, ac, ad, ae int32
	var af int32
	var d, ag, ah, u, ai, aj, v, ak, al, am, an, ao, ap, aq, ar, as int64
	var w, at, au, av, aw, ax, x, ay, az, aA, aB, y, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, aK, aL, z, A, B, aM, l, C, D, E, aN, n int64
	var F, G, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var H, I, aW, g, aX, h, aY, J, K float64
	L = m.G0
	b = L - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+400)) < 131073 {
		goto d
	}
	Fn8678(m, b+400)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if uint32(o&-5) < 3 {
		goto e
	}
	if o&-129 == 67 {
		goto e
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	r = P
l:
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	w = *(*int64)(unsafe.Add(a, uint32(b)+392))
	g = *(*float64)(unsafe.Add(a, uint32(b)+384))
	Fn7548(m, b+352, l1, b+192, b+176)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = r + l1
	at = int64(*(*uint8)(unsafe.Add(a, uint32(s)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = at
	aX = *(*float64)(unsafe.Add(a, uint32(s)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aX
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	Fn7545(m, b+288, l1, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	x = *(*int64)(unsafe.Add(a, uint32(b)+296))
	h = *(*float64)(unsafe.Add(a, uint32(b)+288))
	f = b + 272
	i = b + 144
	W = m.G0
	c = W - 48
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if t == 6 {
		goto m
	}
	if t != 33 {
		goto n
	}
	ay = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = az
	Fn8721(m, c+32, c+16)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aB
	Fn8779(m, f, c)
	a = m.M
f:
	m.G0 = c + 48
	y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(y+-1) {
		goto o
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+272))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 243456)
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
e:
	u = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(u+-1) {
		goto p
	}
	H = *(*float64)(unsafe.Add(a, uint32(l6)))
	I = float64(0)
	j = base.F64_gt(H, I) | base.F64_lt(H, I)
i:
	p = 2
	Fn9120(m, b+368, p)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+368))
	e = k + base.I32_trunc_sat_f64_u(aW)
	R = 514
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(R)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_convert_i32_s(j)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	if q != 0 {
		goto q
	}
	S = Fn10115(m, 536304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(S)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	Fn9394(m, b+384, b+224, 2326128, b+208)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
r:
	an = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ao
	r = k
	goto l
p:
	if base.B2i32(u == 0) != 0 {
		j = 0
		goto i
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	Q = Fn10003(m, b+240)
	a = m.M
	j = Q
	goto i
q:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(q)
	goto r
m:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*float64)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+base.I32_trunc_sat_f64_u(aY))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[61]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(Z)>>4) & 1)
	goto f
n:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto f
g:
	Fn9120(m, b+288, 4)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	Fn10157(m, b+336, b+112, 376, 4462440)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	Fn9306(m, b+288, b+96, b+80)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = x + -1
	if 3 < uint64(z) {
		goto b
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto s
	}
	A = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(A) {
		goto t
	}
	B = A
u:
	l = B
j:
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	C = w + -1
	if 3 < uint64(C) {
		goto c
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto v
	}
	D = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(D) {
		goto w
	}
	E = D
x:
	n = E
k:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	aO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn9895(m, b+320, b+64, b+48, b+32, 2, b+256)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto y
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	Fn10004(m, l0, b+16, b)
	a = m.M
z:
	m.G0 = b + 2448
	return
o:
	if y == 0 {
		goto h
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	aa = Fn10003(m, b+128)
	a = m.M
	if aa == 0 {
		goto h
	}
	goto g
b:
	l = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto j
s:
	if base.F64_ge(h, float64(0)) == 0 {
		goto A
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
A:
	aM = Fn9997(m, h)
	a = m.M
	l = aM
	goto j
t:
	B = 9221120237041090560
	goto u
c:
	n = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
v:
	if base.F64_ge(g, float64(0)) == 0 {
		goto B
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
B:
	aN = Fn9997(m, g)
	a = m.M
	n = aN
	goto k
w:
	E = 9221120237041090560
	goto x
y:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	goto z
}
func Fn7741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, q, c, e, O, f, k, P, r, s, t, Q, R int32
	var S, T, U, u, g, V, h, l, W, v, w, x, X, Y, y, i int32
	var Z, j, n, aa, z, A, B, ab, ac, ad, ae int32
	var d, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, av, aw, C, ax, ay, az, aA, aB, aC, o, p, D, E, aD, aE int64
	var aF, aG, aH, aI, F, G, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var H int64
	var aT, aU, I, J, aV, aW, aX, aY float64
	K = m.G0
	b = K - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(L-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*float64)(unsafe.Add(a, uint32(l2)))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ah == 7 {
		goto h
	}
	e = q
i:
	if e == 0 {
		f = q
		goto j
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = O
j:
	if f == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[63])))
	if int32(uint32(k)>>16) != f {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	r = c + P
	s = k & 65535
	t = s << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	aU = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aU
k:
	al = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	Fn10157(m, b+304, b+224, 368, 3971328)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	Fn9870(m, b+272, b+208, b+192, b+176)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	Fn10157(m, b+352, b+160, 3152, 3971400)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(C+-1) {
		goto l
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+352))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto e
	}
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae == 0 {
		goto m
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
n:
	m.G0 = b + 2416
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aT)
	goto i
d:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	Fn9162(m, b+272, b+240, 443768, 3971256)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto k
e:
	u = 0
	aV = *(*float64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if az == 7 {
		goto o
	}
	g = u
p:
	if g == 0 {
		h = u
		goto q
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = V
q:
	if h == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[64])))
	if int32(uint32(l)>>16) != h {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	v = c + W
	w = l & 65535
	x = w << 3
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aA
	aW = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aW
r:
	o = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	D = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	Fn9870(m, b+272, b+112, b+96, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 0
	aX = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aF == 7 {
		goto s
	}
	i = y
t:
	if i == 0 {
		j = y
		goto u
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = Z
u:
	if j == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[65])))
	if int32(uint32(n)>>16) != j {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	z = c + aa
	A = n & 65535
	B = A << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	aY = *(*float64)(unsafe.Add(a, uint32(z+B+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aY
v:
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	Fn10157(m, b+288, b+48, 3152, 3971616)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	Fn9870(m, b+272, b+32, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
l:
	if C == 0 {
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	U = Fn10003(m, b+144)
	a = m.M
	if U == 0 {
		goto b
	}
	goto e
o:
	g = base.I32_trunc_sat_f64_u(aV)
	goto p
f:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	Fn9162(m, b+272, b+128, 444056, 3971472)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto r
s:
	i = base.I32_trunc_sat_f64_u(aX)
	goto t
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn9162(m, b+272, b+64, 443768, 3971544)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto v
m:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto n
}
func Fn7828(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var ai, a, aj, ak, al, n, x, y, am, o, z, e, A, p, an, ao int32
	var ap, B, aq, ar, as, at, au, C, av, D, E, F, G, H, I, J int32
	var K, L, aw, ax, N, O, P int32
	var k, ay, az, aA, c, aB, q, Q, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, l, R, S, aR, aS, aT, aU, T, U int64
	var aV, aW, aX, aY int64
	var d, V, i, aZ, W, a0, j, a1, r, a2, X, f, Y, s, Z, aa float64
	var g, ab, t, ac, ad, u, ae, a3, a4, h, af, v, ag, w, ah float64
	ai = m.G0
	a = ai - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto e
	}
	aj = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aj-(a+336)) < 131073 {
		goto e
	}
	Fn8678(m, a+336)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = k
	al = 0
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	x = n + l1
	y = al
	d = float64(0)
i:
	ay = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = az
	Fn9907(m, a+304, a+208)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(b, uint32(x)+216))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = V
	o = int32(*(*uint8)(unsafe.Add(b, uint32(x)+224)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = base.I64_extend_i32_u(o)
	if o != 72 {
		goto j
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+312))
	if aA != 1 {
		goto d
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+304))
	if base.F64_gt(i, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto f
	}
	e = base.I32_trunc_sat_f64_u(i)
k:
	if 2147483646 < uint32(e) {
		goto g
	}
	if base.F64_ne(i, base.F64_convert_i32_u(e)) != 0 {
		goto g
	}
	A = base.I32_trunc_sat_f64_u(V)
	p = n + A
	an = *(*int32)(unsafe.Add(b, uint32(p)))
	if uint32(an) <= uint32(e) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(ao) <= uint32(e) {
		goto b
	}
	ap = *(*int32)(unsafe.Add(b, uint32(p)+4))
	c = *(*int64)(unsafe.Add(b, uint32(n+ap+e<<3)))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	r = base.F64_reinterpret_i64(c)
	C = 1
m:
	X = r
	f = r
	D = C
n:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
p:
	G = 0
	aa = X
	g = base.F64_convert_i32_u(F & 31)
	H = D
q:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
s:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
u:
	if G == 0 {
		goto v
	}
	T = 4629700416936869888
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = T
	U = 1
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = U
	aV = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aW
	*(*int64)(unsafe.Add(b, uint32(a))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = U
	Fn9070(m, a+272, 6, a+16, a)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(b, uint32(a)+272))
	w = a3
w:
	P = int32(int64(J<<(uint(L)%32)) | int64(y))
	ah = float64(0)
	if base.F64_gt(w, ah)|base.F64_lt(w, ah) != 0 {
		y = P
		d = base.F64_add(d, float64(5))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(P)
	m.G0 = a + 2384
	return
a:
	return
x:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aU
	Fn9067(m, a+272, a+80)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(b, uint32(a)+272))
	X = j
	f = a2
	D = 0
	goto n
h:
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = l
	if base.I32_wrap_i64(l) != 4 {
		goto y
	}
	R = 4629418941960159232
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = R
	S = 1
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = S
	aR = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = S
	Fn9070(m, a+272, 6, a+64, a+48)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(b, uint32(a)+272))
	G = 1
	aa = j
	g = a1
	H = 0
	goto q
c:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+280))
	a0 = *(*float64)(unsafe.Add(b, uint32(a)+272))
	j = a0
	l = aQ
	goto h
d:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aP
	Fn9878(m, a+272, a+160, a+144)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
j:
	if o&127 != 67 {
		goto d
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+312))
	if aH != 1 {
		goto d
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aL
	Fn9060(m, a+272, a+192, a+176)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
f:
	if base.F64_gt(i, float64(0)) != 0 {
		goto z
	}
	z = 0
A:
	e = z
	goto k
z:
	z = -1
	goto A
g:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aG
	Fn9878(m, a+272, a+128, a+112)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = base.F64_convert_i32_u(A)
	Q = 72
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Q
	aC = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aC
	Fn9424(m, a+272, a+96, e)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
l:
	if c&4398046511104 == 0 {
		goto B
	}
	B = a + 272
	*(*int64)(unsafe.Add(b, uint32(B)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	aB = *(*int64)(unsafe.Add(b, uint32(a)+280))
	aZ = *(*float64)(unsafe.Add(b, uint32(a)+272))
	W = aZ
	q = aB
C:
	if base.I32_wrap_i64(q) != 0 {
		j = W
		l = q
		goto h
	}
	goto b
B:
	W = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	q = int64(uint64(c)>>43) & 255
	goto C
y:
	if l != 1 {
		goto x
	}
	r = j
	C = 1
	goto m
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		E = 0
		goto D
	}
	Y = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), Y)), f)
	if base.F64_lt(s, float64(0)) != 0 {
		goto E
	}
	Z = s
F:
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
D:
	F = E
	goto p
E:
	Z = base.F64_add(s, Y)
	goto F
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		I = 0
		goto G
	}
	ab = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ab)), g)
	if base.F64_lt(t, float64(0)) != 0 {
		goto H
	}
	ac = t
I:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
G:
	J = I
	goto s
H:
	ac = base.F64_add(t, ab)
	goto I
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		K = 0
		goto J
	}
	ad = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ad)), d)
	if base.F64_lt(u, float64(0)) != 0 {
		goto K
	}
	ae = u
L:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
J:
	L = K
	goto u
K:
	ae = base.F64_add(u, ad)
	goto L
v:
	if H != 0 {
		h = aa
		goto M
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aY
	Fn9067(m, a+272, a+32)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(b, uint32(a)+272))
	h = a4
M:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
O:
	w = base.F64_convert_i32_u(O & 32)
	goto w
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		N = 0
		goto P
	}
	af = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), af)), h)
	if base.F64_lt(v, float64(0)) != 0 {
		goto Q
	}
	ag = v
R:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ag))
P:
	O = N
	goto O
Q:
	ag = base.F64_add(v, af)
	goto R
}
func Fn8010(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, J, K, L, N, O, h, i, P int32
	var j, Q, R, S, T, U int32
	var c, V, W, X, Y, Z, aa, k, ab, ac, ad, ae, af, ag, ah, ai int64
	var g, aj, ak, l, n, al, am, an, ao, ap, aq, ar, as, o, p, at int64
	var au, q, av, r, s, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, d int64
	var t, u, e, v, w, x, y, z, aI, A, B, f float64
	C = m.G0
	b = C - 2608
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+544)) < 131073 {
		goto d
	}
	Fn8678(m, b+544)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = W
	Fn10157(m, b+528, b+336, 106976, 4600248)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	Fn9881(m, l0, b+320, b+304)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(k+-1) {
		goto h
	}
	t = *(*float64)(unsafe.Add(a, uint32(l0)))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) != 1 {
		goto c
	}
e:
	m.G0 = b + 2608
	return
a:
	return
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	Fn10157(m, b+512, b+272, 106240, 4600320)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	Fn9881(m, b+2592, b+256, b+240)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = e
	if 1 < uint64(g+-1) {
		goto i
	}
	v = float64(0)
	if base.F64_gt(e, v)|base.F64_lt(e, v) == 1 {
		goto f
	}
	d = g
	f = e
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	goto e
h:
	if k == 0 {
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	H = Fn10003(m, b+288)
	a = m.M
	if H != 0 {
		goto e
	}
	goto c
f:
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	n = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	Fn9900(m, b+496, b+208, b+192)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	Fn10157(m, b+480, b+176, 104176, 4600392)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	Fn9881(m, b+368, b+160, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(o+-1) {
		goto j
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+368))
	x = float64(0)
	h = base.F64_gt(w, x) | base.F64_lt(w, x)
	if h != 0 {
		goto g
	}
	if h != 0 {
		goto k
	}
	y = float64(1)
l:
	B = y
m:
	d = 2
	f = B
	goto b
i:
	if g == 0 {
		d = 0
		f = e
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	K = Fn10003(m, b+224)
	a = m.M
	if K == 0 {
		d = g
		f = e
		goto b
	}
	goto f
g:
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	j = P + l1
	aI = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aI
	q = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	Fn10157(m, b+448, b+112, 593288, 4600464)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	s = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	Fn9900(m, b+432, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	Fn9870(m, b+416, b+64, b+48, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	Fn10157(m, b+400, b+16, 139696, 4600536)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	U = Fn10129(m, b, 102208, 10)
	a = m.M
	if U != 0 {
		goto n
	}
	A = float64(1)
o:
	B = A
	goto m
j:
	p = 2
	if base.B2i32(o == 0) == 0 {
		goto p
	}
	d = p
	f = float64(1)
	goto b
k:
	y = float64(0)
	goto l
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	i = Fn10003(m, b+128)
	a = m.M
	if i != 0 {
		goto g
	}
	if i != 0 {
		goto q
	}
	z = float64(1)
r:
	d = p
	f = z
	goto b
q:
	z = float64(0)
	goto r
n:
	A = float64(0)
	goto o
}
func Fn8466(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, b, V, W, X, Y, s, d, c, Z, i, n, aa, t, u, v int32
	var w, ab, ac, ad, j, o, ae, x, y, z, A, af, ag, ah, k, p int32
	var ai, B, C, D, E, aj, ak, al int32
	var F, G, am, an, H, I, e, J, h, K, ao, ap, aq, ar, L, N int64
	var f, O, q, as, at, au, av, aw, P, Q, g, R, r, ax, ay, az int64
	var aA, aB, aC, aD int64
	var S, T, l, aE, aF, aG float64
	U = m.G0
	b = U - 2496
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(G+-1) {
		goto k
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 266808)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	H = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = H
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = I
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	Fn8869(m, b+400, b+224, b+208, b+192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if base.I32_wrap_i64(h) == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = l
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if h == 7 {
		goto m
	}
	c = s
n:
	if c == 0 {
		i = s
		goto o
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	i = Z
o:
	if i == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[66])))
	if int32(uint32(n)>>16) != i {
		goto f
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+408))
	aa = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	t = d + aa
	u = n & 65535
	v = 3
	w = u << (uint(v) % 32)
	aE = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(t+w+n&65528)+8)) = aE
	*(*uint8)(unsafe.Add(a, uint32(t+u+w&524224))) = uint8(K)
	if uint32(base.I32_wrap_i64(K)) < uint32(v) {
		goto g
	}
	Fn10056(m, c)
	a = m.M
g:
	L = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = N
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	O = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	Fn9121(m, b+2480, b+144, b+128, b+112)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	as = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = l
	if c != 0 {
		goto p
	}
	j = 0
q:
	if j == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[67])))
	if int32(uint32(o)>>16) != j {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	x = d + ae
	y = o & 65535
	z = 3
	A = y << (uint(z) % 32)
	aF = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(x+A+o&65528)+8)) = aF
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < uint32(z) {
		goto i
	}
	Fn10056(m, c)
	a = m.M
i:
	P = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn9121(m, b+2480, b+64, b+48, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = l
	if c != 0 {
		goto r
	}
	k = 0
s:
	if k == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[68])))
	if int32(uint32(p)>>16) != k {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	B = d + ai
	C = p & 65535
	D = 3
	E = C << (uint(D) % 32)
	aG = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(B+E+p&65528)+8)) = aG
	*(*uint8)(unsafe.Add(a, uint32(B+C+E&524224))) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < uint32(D) {
		goto b
	}
	Fn10056(m, c)
	a = m.M
b:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	m.G0 = b + 2496
	return
k:
	if G == 0 {
		goto e
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	X = Fn10003(m, b+240)
	a = m.M
	if X == 0 {
		goto e
	}
	goto d
l:
	Fn10017(m, 42, 96824)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c = base.I32_trunc_sat_f64_u(l)
	goto n
f:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	Fn9166(m, b+2480, b+176, 266736, b+160, 3071904, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
p:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	j = ad
	goto q
h:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Fn9166(m, b+2480, b+96, 266752, b+80, 3071976, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto i
r:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	k = ah
	goto s
j:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	Fn9166(m, b+2480, b+16, 266776, b, 3072048, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8564(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, b, V, W, u, c, h, X, i, o, Y, v, w, x, Z, aa int32
	var y, j, ab, k, p, ac, z, A, B, ad, ae, C, l, af, n, q int32
	var ag, D, E, F, ah, ai, aj, r, ak, s int32
	var d, al, am, an, ao, G, H, ap, aq, ar, as, at, au, I, J, av int64
	var aw, ax, ay, az, aA, aB, aC, K, L, aD, aE, aF, aG, aH, aI, e int64
	var aJ, aK, N, f, aL, aM, O int64
	var aN, aO, aP, aQ, aR, aS, g, P, Q, t, R, S, T float64
	U = m.G0
	b = U - 2352
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+288)) < 131073 {
		goto d
	}
	Fn8678(m, b+288)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if al == 7 {
		goto l
	}
	h = u
m:
	if h == 0 {
		i = u
		goto n
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = X
n:
	if i == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[69])))
	if int32(uint32(o)>>16) != i {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	v = c + Y
	w = o & 65535
	x = w << 3
	am = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = am
	aO = *(*float64)(unsafe.Add(a, uint32(v+x+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = aO
o:
	G = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	Fn9881(m, b+272, b+192, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = 0
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ar == 7 {
		goto p
	}
	j = y
q:
	if j == 0 {
		k = y
		goto r
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = ab
r:
	if k == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[70])))
	if int32(uint32(p)>>16) != k {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	z = c + ac
	A = p & 65535
	B = A << 3
	as = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = as
	aQ = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = aQ
s:
	I = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	Fn9870(m, b+240, b+144, b+128, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = 0
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if az == 7 {
		goto t
	}
	l = C
u:
	if l == 0 {
		n = C
		goto v
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = af
v:
	if n == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[71])))
	if int32(uint32(q)>>16) != n {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	D = c + ag
	E = q & 65535
	F = E << 3
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aA
	aS = *(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = aS
w:
	K = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	Fn9876(m, b+2336, b+80, b+64, b+48, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = g
	if 1 < uint64(e+-1) {
		goto x
	}
	P = float64(0)
	if base.F64_gt(g, P)|base.F64_lt(g, P) != 1 {
		goto b
	}
	f = e
	t = g
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = t
	if 1 < uint64(f+-1) {
		goto y
	}
	R = *(*float64)(unsafe.Add(a, uint32(l0)))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto c
	}
i:
	m.G0 = b + 2352
	return
a:
	return
l:
	h = base.I32_trunc_sat_f64_u(aN)
	goto m
e:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	Fn9162(m, b+2336, b+208, 264848, 3634584)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto o
p:
	j = base.I32_trunc_sat_f64_u(aP)
	goto q
f:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn9162(m, b+2336, b+160, 264936, 3634656)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto s
t:
	l = base.I32_trunc_sat_f64_u(aR)
	goto u
g:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	Fn9162(m, b+2336, b+96, 293528, 3634728)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto w
b:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+240))
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if N != 1 {
		goto z
	}
	r = base.F64_eq(Q, float64(34))
j:
	f = 2
	t = base.F64_convert_i32_u(r)
	goto h
x:
	if e == 0 {
		goto b
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aj = Fn10003(m, b+16)
	a = m.M
	if aj != 0 {
		f = e
		t = g
		goto h
	}
	goto b
z:
	if base.I32_wrap_i64(N) != 1 {
		r = 0
		goto j
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(Q) == 34)
	goto j
c:
	T = *(*float64)(unsafe.Add(a, uint32(b)+240))
	O = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if O != 1 {
		goto A
	}
	s = base.F64_eq(T, float64(39))
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(s)
	goto i
y:
	if f == 0 {
		goto c
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	ak = Fn10003(m, b)
	a = m.M
	if ak != 0 {
		goto i
	}
	goto c
A:
	if base.I32_wrap_i64(O) != 1 {
		s = 0
		goto k
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(T) == 39)
	goto k
}
func Fn8776(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, ab, x, ac, ad, c, y, l, ae, af, ag, ah, e, z, ai int32
	var aj, n, ak, A, al, am, an, ao, o, f, B, ap, aq, p, ar, C int32
	var as, at, au, av, aw int32
	var ax, ay, az, aA, D, d, E, aB, aC, F, G, aD, aE, q, H, I int64
	var aF, aG, J, aH, aI, aJ, aK, K, aL, aM, aN, aO, aP, aQ, r, aR int64
	var aS, L, aT, aU, N, aV, aW, aX, aY, O, aZ, h, a0, a1 int64
	var a2, P, s, Q, R, S, a3, i, t, T, u, U, V, v, W, X float64
	var Y, a4, j, w, Z, k, g float64
	aa = m.G0
	b = aa - 352
	m.G0 = b
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	Fn8720(m, b+304, b+240)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	x = b + 288
	ac = 0
	ad = m.G0
	c = ad - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*float64)(unsafe.Add(a, uint32(b+224)))
	l = y + base.I32_trunc_sat_f64_u(a2)
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if ae == ac {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if af != 0 {
		goto n
	}
m:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(c))) = D
b:
	aB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(x))) = aC
	m.G0 = c + 16
	F = 4679247709419339776
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	Fn9224(m, b+336, b+208, b+192)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+336))
	q = *(*int64)(unsafe.Add(a, uint32(b)+344))
	H = q & 4294967295
	if H != 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(P) != 0 {
		goto e
	}
	s = float64(0)
	I = *(*int64)(unsafe.Add(a, uint32(b)+296))
	e = base.I32_wrap_i64(I)
	if e&-129 == 67 {
		g = s
		goto c
	}
	if e < 6 {
		g = s
		goto c
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+288))
	z = base.I32_trunc_sat_f64_u(Q)
	if base.B2i32(e == 7)&base.B2i32(z == 0) != 0 {
		g = s
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = Q
	if e == 7 {
		A = z
		goto f
	}
	if e != 33 {
		goto o
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	Fn8776(m, b+336, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(J+-1) {
		goto p
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+336))
	S = float64(0)
	n = base.F64_gt(R, S) | base.F64_lt(R, S) ^ 1
g:
	i = base.F64_convert_i32_u(n)
h:
	t = float64(0)
	if base.F64_gt(i, t)|base.F64_lt(i, t) != 0 {
		goto q
	}
	T = float64(1)
r:
	g = T
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 352
	return
a:
	return
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = *(*int64)(unsafe.Add(a, uint32(y+ag)))
	if d == 0 {
		E = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
		*(*int64)(unsafe.Add(a, uint32(c))) = E
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn9998(m, c, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
e:
	if H != 6 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	aM = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	Fn9870(m, b+336, b+176, b+160, b+144)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+336))
	r = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = u
	if 1 < uint64(r+-1) {
		goto t
	}
	U = float64(0)
	o = base.F64_gt(u, U) | base.F64_lt(u, U)
i:
	V = base.F64_convert_i32_s(o)
	v = float64(0)
	L = *(*int64)(unsafe.Add(a, uint32(b)+296))
	f = base.I32_wrap_i64(L)
	if f&-129 == 67 {
		k = v
		goto d
	}
	if f < 6 {
		k = v
		goto d
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+288))
	B = base.I32_trunc_sat_f64_u(W)
	if base.B2i32(f == 7)&base.B2i32(B == 0) != 0 {
		k = v
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = W
	if f == 7 {
		C = B
		goto j
	}
	if f != 33 {
		goto u
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	Fn8776(m, b+336, b+112)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(N+-1) {
		goto v
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+336))
	Y = float64(0)
	p = base.F64_gt(X, Y) | base.F64_lt(X, Y) ^ 1
k:
	j = base.F64_convert_i32_u(p)
l:
	w = float64(0)
	if base.F64_gt(j, w)|base.F64_lt(j, w) != 0 {
		goto w
	}
	Z = float64(1)
x:
	k = Z
d:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = k
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	au = Fn10151(m, b+64, b+48)
	a = m.M
	switch au {
	case 0, 2:
		goto y
	default:
		g = V
		goto c
	}
f:
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+A)+4)))
	i = base.F64_convert_i32_u(am & 1)
	goto h
o:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn9295(m, b+336, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = K
	aL = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aL
	if base.I32_wrap_i64(K) != 7 {
		i = float64(0)
		goto h
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+320))
	A = base.I32_trunc_sat_f64_u(a3)
	goto f
p:
	if base.B2i32(J == 0) != 0 {
		n = 1
		goto g
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aj = Fn10003(m, b+16)
	a = m.M
	n = base.B2i32(aj == 0)
	goto g
q:
	T = t
	goto r
y:
	Fn10017(m, 42, 72336)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 72264)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if base.B2i32(r == 0) != 0 {
		o = 0
		goto i
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	ao = Fn10003(m, b+128)
	a = m.M
	o = ao
	goto i
j:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+C)+4)))
	j = base.F64_convert_i32_u(at & 1)
	goto l
u:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	Fn9295(m, b+336, b+80)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aZ
	if base.I32_wrap_i64(O) != 7 {
		j = float64(0)
		goto l
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+320))
	C = base.I32_trunc_sat_f64_u(a4)
	goto j
v:
	if base.B2i32(N == 0) != 0 {
		p = 1
		goto k
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	aq = Fn10003(m, b+96)
	a = m.M
	p = base.B2i32(aq == 0)
	goto k
w:
	Z = w
	goto x
}
func Fn9110(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, R, A, S, aZ, a0, T, U, a1, a2, B, a3, a4, a5, a6, a7 int64
	var a8, V, a9, ba, bb, bc, W, bd, be int64
	var bf, b, bg, bh, bi, X, o, Y, bj, bk, k, Z, bl, c, aa, ab int32
	var ac, C, ad, ae, p, af, bm, g, l, bn, bo, bp, D, bq, ag, E int32
	var q, br, bs, ah, bt, bu, bv, bw, ai, aj, F, r, bx, by, bz, ak int32
	var bA, h, n, bB, bC, bD, G, bE, al, H, s, bF, bG, am, bH, bI int32
	var bJ, bK, f, an, ao, I, J, K, t, u, e, ap, aq, v, ar, as int32
	var at, bL, au, av, aw, bM, ax, ay, bN, az, aA, bO, aB, L, aC, w int32
	var x, d, aD, aE, bP, aF, aG, bQ, aH, N, bR, aI, aJ, aK, aL, O int32
	var aM, bS, aN, aO, aP, bT, aQ, aR, bU, aS, P, aT, bV, aU, aV, y int32
	var bW int32
	var bX, Q, aW, bY, aX, aY, i, j float64
	_, _, _, _, _, _ = bo, bt, bw, bC, bH, bK
	z = 0
	bf = m.G0
	b = bf - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	R = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if R != z {
		S = R
		goto l
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l2))) = A
	S = A
l:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bg != 81 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bh != 0 {
		goto n
	}
	o = 57240
o:
	Y = 0
	if base.I32_wrap_i64(S) == Y {
		k = Y
		goto b
	}
	T = 4678087724652036096
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Fn9303(m, b+96, b+48, b+32, -1923144744)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+96))
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = Q
	if 1 < uint64(B+-1) {
		goto p
	}
	aW = float64(0)
	k = base.F64_gt(Q, aW) | base.F64_lt(Q, aW)
b:
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	Z = Fn9097(m, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aa = base.I32_trunc_sat_f64_u(bY)
	ab = 2147483647
	if uint32(aa) < uint32(ab) {
		goto q
	}
	ac = ab
r:
	C = *(*int32)(unsafe.Add(a, uint32(c+ac)+4))
	aX = base.F64_div(base.F64_convert_i32_u(Z), float64(3))
	aY = float64(4)
	i = base.F64_add(base.F64_mul(base.F64_ceil(aX), aY), aY)
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto e
	}
	p = base.I32_trunc_sat_f64_s(i)
s:
	if uint32(p) < 8193 {
		goto t
	}
	af = 195
	bm = m.G0
	g = bm - 32
	m.G0 = g
	l = p
f:
	bn = *(*int32)(unsafe.Add(a, _consts[56]))
	if bn != 0 {
		goto u
	}
	Fn10023(m)
	a = m.M
	goto f
m:
	Fn10017(m, 42, 57000)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	Fn9323(m, b+96, b+64)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_ne(bX, float64(0)) != 0 {
		goto v
	}
	X = 57240
w:
	o = X
	goto o
a:
	return
v:
	X = 57168
	goto w
p:
	if base.B2i32(B == 0) != 0 {
		k = 0
		goto b
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	bk = Fn10003(m, b+16)
	a = m.M
	k = base.B2i32(bk != 0)
	goto b
q:
	ac = aa
	goto r
e:
	if base.F64_lt(i, float64(0)) != 0 {
		goto x
	}
	ad = 2147483647
y:
	if base.F64_ne(i, i) != 0 {
		goto z
	}
	ae = ad
A:
	p = ae
	goto s
x:
	ad = -2147483648
	goto y
z:
	ae = 0
	goto A
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	j = base.F64_mul(base.F64_floor(aX), float64(3))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto g
	}
	I = base.I32_trunc_sat_f64_s(j)
B:
	if uint32(f) < 2147483647 {
		goto C
	}
	J = 2147483647
D:
	if 1 <= I {
		goto E
	}
	x = 0
	d = J
F:
	switch x ^ -1 + Z {
	case 0:
		goto G
	case 1:
		goto H
	default:
		y = d
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c+f))) = y - f
	m.G0 = b + 112
	return
t:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[72]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[10]))))
	F = ai * 12
	r = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[11])))
	bx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[12])))
	if uint32(bx) <= uint32(r) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[11]))) = r + aj
	by = *(*int32)(unsafe.Add(a, _consts[13]))
	bz = 195
	*(*uint8)(unsafe.Add(a, uint32(by+int32(uint32(r)>>4)))) = uint8(bz)
	f = r
	goto c
J:
	f = ah
	goto c
K:
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bu
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	ba = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(ba) >> 20)
	bv = *(*int32)(unsafe.Add(a, _consts[59]))
	bw = Fn9991(m, bv, 33555012, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = g + 32
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[11]))) = q + ag
	bs = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(q)>>4)))) = uint8(af)
	ah = q
	goto h
u:
	bo = 0
	a7 = *(*int64)(unsafe.Add(a, _consts[75]))
	a8 = *(*int64)(unsafe.Add(a, _consts[76]))
	V = a7 + a8
	a9 = Fn10050(m)
	a = m.M
	if V < a9 {
		goto M
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn10051(m, V)
	a = m.M
M:
	if !(uint32(l) < 8193) {
		bp = Fn10052(m, l, af)
		a = m.M
		ah = bp
		goto h
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[72]))))
	bq = Fn10048(m, D)
	a = m.M
	if bq == 0 {
		goto K
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[10]))))
	E = D * 12
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[11])))
	br = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[12])))
	if uint32(br) <= uint32(q) {
		l = ag
		goto f
	}
	goto L
I:
	ak = 195
	bA = m.G0
	h = bA - 32
	m.G0 = h
	n = aj
i:
	bB = *(*int32)(unsafe.Add(a, _consts[56]))
	if bB != 0 {
		goto N
	}
	Fn10023(m)
	a = m.M
	goto i
O:
	f = am
	goto c
P:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bI
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	be = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(be) >> 20)
	bJ = *(*int32)(unsafe.Add(a, _consts[59]))
	bK = Fn9991(m, bJ, 33555012, h)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = h + 32
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[11]))) = s + al
	bG = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(bG+int32(uint32(s)>>4)))) = uint8(ak)
	am = s
	goto j
N:
	bC = 0
	bb = *(*int64)(unsafe.Add(a, _consts[75]))
	bc = *(*int64)(unsafe.Add(a, _consts[76]))
	W = bb + bc
	bd = Fn10050(m)
	a = m.M
	if W < bd {
		goto R
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn10051(m, W)
	a = m.M
R:
	if !(uint32(n) < 8193) {
		bD = Fn10052(m, n, ak)
		a = m.M
		am = bD
		goto j
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[72]))))
	bE = Fn10048(m, G)
	a = m.M
	if bE == 0 {
		goto P
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[10]))))
	H = G * 12
	s = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[11])))
	bF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[12])))
	if uint32(bF) <= uint32(s) {
		n = al
		goto i
	}
	goto Q
g:
	if base.F64_lt(j, float64(0)) != 0 {
		goto S
	}
	an = 2147483647
T:
	if base.F64_ne(j, j) != 0 {
		goto U
	}
	ao = an
V:
	I = ao
	goto B
S:
	an = -2147483648
	goto T
U:
	ao = 0
	goto V
C:
	J = f
	goto D
E:
	K = c + C
	t = c + o
	u = 0
	e = J
W:
	ap = 2147483647
	aq = u + 1
	if aq == ap {
		goto X
	}
	v = u + 2
Y:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(K+v)+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(K+aq)+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(K+u)+4)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(t+int32(uint32(at)>>2))+4)))
	*(*uint8)(unsafe.Add(a, uint32(c+e)+4)) = uint8(bL)
	au = e + 1
	if au < e {
		goto Z
	}
	av = au
aa:
	aw = 4
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(t+at<<(uint(aw)%32)&48+int32(uint32(as)>>(uint(aw)%32)))+4)))
	*(*uint8)(unsafe.Add(a, uint32(c+av)+4)) = uint8(bM)
	ax = e + 2
	if ax < e {
		goto ab
	}
	ay = ax
ac:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(t+as<<2&60+int32(uint32(ar)>>6))+4)))
	*(*uint8)(unsafe.Add(a, uint32(c+ay)+4)) = uint8(bN)
	az = e + 3
	if az < e {
		goto ad
	}
	aA = az
ae:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(t+ar&63)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c+aA)+4)) = uint8(bO)
	aB = e + 4
	if aB < e {
		goto af
	}
	L = aB
ag:
	aC = v + 1
	if aC < v {
		goto ah
	}
	w = aC
ai:
	if w < I {
		u = w
		e = L
		goto W
	}
	x = w
	d = L
	goto F
X:
	v = ap
	goto Y
Z:
	av = 2147483647
	goto aa
ab:
	ay = 2147483647
	goto ac
ad:
	aA = 2147483647
	goto ae
af:
	L = 2147483647
	goto ag
ah:
	w = 2147483647
	goto ai
k:
	bV = 61
	*(*uint8)(unsafe.Add(a, uint32(c+aT)+4)) = uint8(bV)
	aU = d + 4
	if aU < d {
		goto aj
	}
	aV = aU
ak:
	y = aV
	goto d
H:
	aK = c + C + x
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+5)))
	O = c + o
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+4)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(aM)>>2))+4)))
	*(*uint8)(unsafe.Add(a, uint32(c+d)+4)) = uint8(bS)
	aN = d + 1
	if aN < d {
		goto al
	}
	aO = aN
am:
	aP = 4
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(O+aM<<(uint(aP)%32)&48+int32(uint32(aL)>>(uint(aP)%32)))+4)))
	*(*uint8)(unsafe.Add(a, uint32(c+aO)+4)) = uint8(bT)
	aQ = d + 2
	if aQ < d {
		goto an
	}
	aR = aQ
ao:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(O+aL<<2&60)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c+aR)+4)) = uint8(bU)
	aS = d + 3
	if aS < d {
		goto ap
	}
	P = aS
aq:
	if k != 0 {
		y = P
		goto d
	}
	aT = P
	goto k
G:
	aD = c + o
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c+C+x)+4)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(aE)>>2))+4)))
	*(*uint8)(unsafe.Add(a, uint32(c+d)+4)) = uint8(bP)
	aF = d + 1
	if aF < d {
		goto ar
	}
	aG = aF
as:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aD+aE<<4&48)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c+aG)+4)) = uint8(bQ)
	aH = d + 2
	if aH < d {
		goto at
	}
	N = aH
au:
	if k != 0 {
		y = N
		goto d
	}
	bR = 61
	*(*uint8)(unsafe.Add(a, uint32(c+N)+4)) = uint8(bR)
	aI = d + 3
	if aI < d {
		goto av
	}
	aJ = aI
aw:
	aT = aJ
	goto k
ar:
	aG = 2147483647
	goto as
at:
	N = 2147483647
	goto au
av:
	aJ = 2147483647
	goto aw
al:
	aO = 2147483647
	goto am
an:
	aR = 2147483647
	goto ao
ap:
	P = 2147483647
	goto aq
aj:
	aV = 2147483647
	goto ak
}
func Fn9271(m *base.Module) int32 {
	a := m.M
	var ap, aq, b, h, u, E, ar, F, as, at, au, av, aw, ax, ay, G int32
	var g, H, v, s, az, aA, aB, aC, aD, aE, aF, I, w, J, n, o int32
	var j, aG, aH, aI, aJ, aK, aL, aM, K, c, aN, aO, aP, aQ, e, L int32
	var k, f, N, O, P, aR, Q, R, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, S, t, p, a1, x, y, a2, a3, a4, a5, a6, a7, a8, a9, T int32
	var U, V, ba, bb, bc, l, q, W, bd, be, bf, bg, bh, bi, bj, X int32
	var z, A, bk, B, Y, bl, Z, bm, aa, bn, bo, bp, bq, br, bs, i int32
	var bt, bu, C, bv, bw, bx, by, bz, bA, D, r, bB, bC, bD, d, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU float64
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3 float64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ap, ar, at, aw, aA, aD, aH, aK, aV, aY, a4, a7, be, bh, bm, bn
	_, _, _, _ = bq, bv, by, bB
	ap = 0
	aq = m.G0
	b = aq - 240
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[77]))
	u = *(*int32)(unsafe.Add(a, _consts[78]))
	if h < u {
		goto r
	}
	E = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = E
	n = -1
	o = E
d:
	*(*int32)(unsafe.Add(a, _consts[77])) = o + h
	d = n
a:
	m.G0 = b + 240
	return d
s:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	ao = 4676340600675500032
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	Fn9243(m, x, b+32)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	j = h + 1
	*(*int32)(unsafe.Add(a, _consts[77])) = j
	if u <= j {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, _consts[78]))
	if aG <= j {
		K = -1
		goto h
	}
	bL = *(*float64)(unsafe.Add(a, _consts[80]))
	if base.F64_eq(bL, float64(0)) != 0 {
		goto v
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	bM = *(*float64)(unsafe.Add(a, _consts[81]))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI+base.I32_trunc_sat_f64_u(bM)+j<<1)+4)))
	c = aJ
w:
	if 99 < c {
		goto x
	}
	switch c + -83 {
	case 0, 4:
		goto c
	case 1, 2, 3:
		goto e
	default:
	}
	if c == 68 {
		goto c
	}
	if c != -1 {
		goto e
	}
u:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	ac = 4673003582885199872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	Fn9243(m, g, b+96)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ar = 0
	F = *(*int32)(unsafe.Add(a, _consts[82]))
	as = *(*int32)(unsafe.Add(a, _consts[78]))
	if as <= h {
		G = -1
		goto i
	}
	bF = *(*float64)(unsafe.Add(a, _consts[80]))
	if base.F64_eq(bF, float64(0)) != 0 {
		goto y
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, _consts[81]))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au+base.I32_trunc_sat_f64_u(bG)+h<<1)+4)))
	g = av
z:
	*(*int32)(unsafe.Add(a, _consts[79])) = 1
	H = F & 144
	if g&-1024 != 55296 {
		goto j
	}
	if H == 0 {
		goto j
	}
	v = 1
	s = h + v
	if u <= s {
		n = g
		o = v
		goto d
	}
	az = *(*int32)(unsafe.Add(a, _consts[78]))
	if az <= s {
		I = -1
		goto k
	}
	bI = *(*float64)(unsafe.Add(a, _consts[80]))
	if base.F64_eq(bI, float64(0)) != 0 {
		goto A
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*float64)(unsafe.Add(a, _consts[81]))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(bJ)+s<<1)+4)))
	w = aC
B:
	if w&-1024 != 56320 {
		n = g
		o = v
		goto d
	}
	J = 2
	*(*int32)(unsafe.Add(a, _consts[79])) = J
	n = g<<10 + w + -56613888
	o = J
	goto d
i:
	g = G
	goto z
y:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = *(*float64)(unsafe.Add(a, _consts[81]))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+base.I32_trunc_sat_f64_u(bH)+h)+4)))
	G = ay
	goto i
j:
	if g == 92 {
		goto t
	}
	n = g
	o = 1
	goto d
k:
	w = I
	goto B
A:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = *(*float64)(unsafe.Add(a, _consts[81]))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(bK)+s)+4)))
	I = aF
	goto k
g:
	L = 1
	k = int32(uint32(F)>>4) & L
	f = e + L
	*(*int32)(unsafe.Add(a, _consts[77])) = f
	switch c + -110 {
	case 0:
		goto C
	case 1, 2, 3, 5, 9:
		x = g
		goto D
	case 4:
		goto E
	case 6:
		goto F
	case 7:
		goto G
	case 8:
		goto H
	case 10:
		goto I
	default:
	}
	N = 8
	switch c + -98 {
	case 0:
		d = N
		goto a
	case 1:
		goto J
	default:
		x = N
	case 4:
		goto K
	}
D:
	if c&-8 != 48 {
		goto L
	}
	if k == 0 {
		goto M
	}
	if c != 48 {
		V = x
		goto N
	}
	y = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[78]))
	if a2 <= f {
		d = y
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[78]))
	if a3 <= f {
		T = -1
		goto l
	}
	bR = *(*float64)(unsafe.Add(a, _consts[80]))
	if base.F64_eq(bR, float64(0)) != 0 {
		goto O
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = *(*float64)(unsafe.Add(a, _consts[81]))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5+base.I32_trunc_sat_f64_u(bS)+f<<1)+4)))
	U = a6
P:
	if uint32(U+-58) < 4294967286 {
		d = y
		goto a
	}
	V = y
N:
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = 4676391178210377728
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn9243(m, V, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[77])) = h + 2
	aO = Fn9251(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO <= -1 {
		goto Q
	}
	d = -2
	goto a
e:
	if c&-33 != 80 {
		e = j
		goto g
	}
	if H == 0 {
		e = j
		goto g
	}
	goto c
x:
	switch c + -115 {
	case 0, 4:
		goto c
	case 1, 2, 3:
		goto e
	default:
	}
	if c == 100 {
		goto c
	}
	goto e
h:
	c = K
	goto w
v:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = *(*float64)(unsafe.Add(a, _consts[81]))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+base.I32_trunc_sat_f64_u(bN)+j)+4)))
	K = aM
	goto h
b:
	return 0
Q:
	aQ = *(*int32)(unsafe.Add(a, _consts[77]))
	e = aQ
	goto g
J:
	aT = *(*int32)(unsafe.Add(a, _consts[78]))
	if aT <= f {
		p = -1
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, _consts[78]))
	if aU <= f {
		S = -1
		goto n
	}
	bO = *(*float64)(unsafe.Add(a, _consts[80]))
	if base.F64_eq(bO, float64(0)) != 0 {
		goto R
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = *(*float64)(unsafe.Add(a, _consts[81]))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW+base.I32_trunc_sat_f64_u(bP)+f<<1)+4)))
	t = aX
S:
	if uint32(t&-33+-91) < 4294967270 {
		p = t
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = e + 2
	d = t & 31
	goto a
G:
	Q = Fn8928(m, 117)
	a = m.M
	if -1 < Q {
		d = Q
		goto a
	}
	R = 117
	if k == 0 {
		d = R
		goto a
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	ag = 4676329605559222272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	Fn9243(m, R, b+64)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	O = Fn8928(m, 120)
	a = m.M
	if -1 < O {
		d = O
		goto a
	}
	P = 120
	if k == 0 {
		d = P
		goto a
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	ae = 4676324108001083392
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	Fn9243(m, P, b+48)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	d = 12
	goto a
H:
	d = 11
	goto a
F:
	d = 9
	goto a
E:
	d = 13
	goto a
C:
	d = 10
	goto a
m:
	if k != 0 {
		goto T
	}
	if p == 95 {
		goto U
	}
	if uint32(p+-58) < 4294967286 {
		goto V
	}
U:
	*(*int32)(unsafe.Add(a, _consts[77])) = e + 2
	d = p & 31
	goto a
n:
	t = S
	goto S
R:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = *(*float64)(unsafe.Add(a, _consts[81]))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+base.I32_trunc_sat_f64_u(bQ)+f)+4)))
	S = a0
	goto n
V:
	*(*int32)(unsafe.Add(a, _consts[77])) = e
	d = 92
	goto a
T:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	ai = 4676335103117361152
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn9243(m, p, b+80)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if c&-2 != 56 {
		goto W
	}
	if k == 0 {
		d = c
		goto a
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = 4676391178210377728
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	Fn9243(m, c, b+16)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[78]))
	l = f
	q = c + -48
	W = bb
X:
	if bc <= l {
		d = q
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[78]))
	if bd <= l {
		X = -1
		goto o
	}
	bU = *(*float64)(unsafe.Add(a, _consts[80]))
	if base.F64_eq(bU, float64(0)) != 0 {
		goto Y
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = *(*float64)(unsafe.Add(a, _consts[81]))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf+base.I32_trunc_sat_f64_u(bV)+l<<1)+4)))
	z = bg
Z:
	if uint32(z+-56) < 4294967288 {
		d = q
		goto a
	}
	A = z + q<<3 + -48
	if 255 < A {
		d = q
		goto a
	}
	bk = 0
	B = 1
	Y = l + B
	*(*int32)(unsafe.Add(a, _consts[77])) = Y
	if W&B == bk {
		l = Y
		q = A
		W = B
		goto X
	}
	d = A
	goto a
l:
	U = T
	goto P
O:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = *(*float64)(unsafe.Add(a, _consts[81]))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+base.I32_trunc_sat_f64_u(bT)+f)+4)))
	T = a9
	goto l
o:
	z = X
	goto Z
Y:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = *(*float64)(unsafe.Add(a, _consts[81]))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+base.I32_trunc_sat_f64_u(bW)+l)+4)))
	X = bj
	goto o
W:
	if k == 0 {
		goto p
	}
	Z = b + 128
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_convert_i32_u((base.B2i32(uint32(c+-123) < 3) | (base.B2i32(c == 93) | (base.B2i32(c == 91) | (base.B2i32(c&-2 == 40) | (base.B2i32(c == 63) | (base.B2i32(c == 43) | (base.B2i32(c&-5 == 42) | (base.B2i32(c == 36) | base.B2i32(c&-3 == 92))))))))) & 1)
	if c&-3 == 45 {
		goto p
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_eq(bX, float64(0)) != 0 {
		goto s
	}
p:
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = e
	aa = *(*int32)(unsafe.Add(a, _consts[78]))
	if aa <= e {
		i = -1
		goto q
	}
	bY = *(*float64)(unsafe.Add(a, _consts[80]))
	if base.F64_eq(bY, float64(0)) != 0 {
		goto aa
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = *(*float64)(unsafe.Add(a, _consts[81]))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bo+base.I32_trunc_sat_f64_u(bZ)+e<<1)+4)))
	i = bp
q:
	*(*int32)(unsafe.Add(a, _consts[79])) = 1
	if i&-1024 != 55296 {
		r = i
		goto f
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[82]))
	if bu&144 == bt {
		r = i
		goto f
	}
	C = e + 1
	if aa <= C {
		r = i
		goto f
	}
	b1 = *(*float64)(unsafe.Add(a, _consts[80]))
	if base.F64_eq(b1, float64(0)) != 0 {
		goto ab
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*float64)(unsafe.Add(a, _consts[81]))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bw+base.I32_trunc_sat_f64_u(b2)+C<<1)+4)))
	D = bx
ac:
	if D&64512 != 56320 {
		r = i
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 2
	r = i<<10 + D + -56613888
f:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[79]))
	bD = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = bC + bD
	d = r
	goto a
aa:
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*float64)(unsafe.Add(a, _consts[81]))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br+base.I32_trunc_sat_f64_u(b0)+e)+4)))
	i = bs
	goto q
ab:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = *(*float64)(unsafe.Add(a, _consts[81]))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz+base.I32_trunc_sat_f64_u(b3)+C)+4)))
	D = bA
	goto ac
}
func Fn9757(m *base.Module) {
	a := m.M
	var u, b, v, w, e, x, y, z, A, B, C, g, D, c, E, F int32
	var G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae int32
	var h, i, af, ag, j, ah, d, k, ai, aj, l, n, ak, al, o, am int64
	var an, ao, ap, aq, p, ar, as, at, q, au, av, aw, r, ax, ay, az int64
	var s, aA, aB, aC, f, t, aD, aE, aF int64
	var aG, aH, aI float64
	_, _, _, _, _, _ = z, A, C, L, R, Y
	u = m.G0
	b = u - 288
	m.G0 = b
	h = 4698056676878581760
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	Fn9734(m, b+256, b+176)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, _consts[83])) = af
	w = 0
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, _consts[84])) = ag
	e = *(*int32)(unsafe.Add(a, _consts[85]))
	x = Fn10113(m, e+52, w)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(x)
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	ah = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	Fn9734(m, b+256, b+160)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 8
	d = 195
	*(*int64)(unsafe.Add(a, _consts[86])) = d
	A = 0
	*(*int64)(unsafe.Add(a, _consts[87])) = 4697522760904081408
	*(*int64)(unsafe.Add(a, _consts[88])) = d
	*(*int64)(unsafe.Add(a, _consts[89])) = 4697522863983296512
	k = 4697522932702773248
	*(*int64)(unsafe.Add(a, _consts[90])) = k
	*(*int64)(unsafe.Add(a, _consts[91])) = d
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, _consts[92])) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, _consts[93])) = aj
	l = 4697525818920796160
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	n = 4697525853280534528
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	Fn8972(m, b+272, b+144, b+128, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, _consts[91]))
	C = 0
	aG = *(*float64)(unsafe.Add(a, _consts[90]))
	g = 9
	Fn9120(m, b+256, g)
	a = m.M
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*float64)(unsafe.Add(a, uint32(b)+256))
	c = D + base.I32_trunc_sat_f64_u(aH)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4697524891207860224
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4697524100933877760
	E = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(E)
	aI = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aI
	al = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4697525922000011264
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4697525990719488000
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4697526299957133312
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4697526368676610048
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4697526471755825152
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1010580541
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(ak)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	G = Fn10115(m, 1112144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	am = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	Fn9394(m, b+192, b+96, 6347328, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 0
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, _consts[94])) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, _consts[95])) = aq
	J = Fn10113(m, e+54, I)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(J)
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	Fn9734(m, b+192, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 8
	as = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, _consts[96])) = as
	N = 0
	at = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, _consts[97])) = at
	O = Fn10115(m, 1112448)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[98])) = 72
	*(*float64)(unsafe.Add(a, _consts[99])) = base.F64_convert_i32_u(O)
	P = Fn10113(m, e+59, N)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(P)
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	au = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	Fn9734(m, b+192, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 8
	av = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, _consts[100])) = av
	S = 0
	aw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, _consts[101])) = aw
	*(*int64)(unsafe.Add(a, _consts[102])) = 195
	*(*int64)(unsafe.Add(a, _consts[103])) = 4697529667211493376
	T = Fn10113(m, e+64, S)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(T)
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	ax = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	Fn9733(m, b+192, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, _consts[104])) = ay
	V = 0
	az = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, _consts[105])) = az
	W = Fn10113(m, e+65, V)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(W)
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	aA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	Fn9733(m, b+192, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 8
	aB = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, _consts[106])) = aB
	Z = 0
	aC = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, _consts[107])) = aC
	aa = Fn10115(m, 1113792)
	a = m.M
	f = 72
	*(*int64)(unsafe.Add(a, _consts[108])) = f
	*(*float64)(unsafe.Add(a, _consts[109])) = base.F64_convert_i32_u(aa)
	ab = Fn10115(m, 1113976)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[110])) = f
	*(*float64)(unsafe.Add(a, _consts[111])) = base.F64_convert_i32_u(ab)
	ac = Fn10115(m, 1114648)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[112])) = f
	*(*float64)(unsafe.Add(a, _consts[113])) = base.F64_convert_i32_u(ac)
	ad = Fn10113(m, e+66, Z)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(ad)
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	aD = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	Fn9733(m, b+192, b)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		aE = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, _consts[114])) = aE
		aF = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, _consts[115])) = aF
		m.G0 = b + 288
		return
	}
a:
	return
}
func Fn9784(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var r, a, s, t, u, v, w, x, d, y, z, A, B, C, D, E int32
	var F, G, H, I int32
	var c, J, K, L, N, O, P, Q, R, f, S, T, g, U, V, h int64
	var W, X, i, Y, Z, e, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, j, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var k, az, aA, l int64
	var aB, n, o, aC, aD, p, q float64
	_, _ = u, v
	r = m.G0
	a = r - 2624
	m.G0 = a
	if 33030144 <= uint32(a+576) {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(s-(a+576)) < 131073 {
		goto e
	}
	Fn8678(m, a+576)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	u = 8
	J = *(*int64)(unsafe.Add(b, _consts[83]))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = J
	v = 0
	K = *(*int64)(unsafe.Add(b, _consts[84]))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	L = *(*int64)(unsafe.Add(b, _consts[83]))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = L
	N = *(*int64)(unsafe.Add(b, _consts[84]))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	O = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = P
	Fn9870(m, a+560, a+320, a+304, a+288)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = R
	Fn10157(m, a+544, a+272, 1110288, 6348920)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+552))
	if d < 6 {
		goto c
	}
	aB = *(*float64)(unsafe.Add(b, uint32(a)+544))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aB) == 0) != 0 {
		goto c
	}
	if d|128 == 195 {
		goto c
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = f
	S = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = T
	g = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	Fn9293(m, a+528, a+256, a+240)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
i:
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = h
	W = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = X
	i = 4697520458801610752
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = h
	Fn9233(m, a+512, a+224, a+208)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Z
	Fn10157(m, a+496, a+192, 1110312, 6348992)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = e
	aa = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aa
	if 1 < uint64(e+-1) {
		goto j
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+496))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto d
	}
f:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ae
	Fn9769(m, a+464, a+160)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+520))
	if af != 1 {
		goto g
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+472))
	if ag != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = 1
	aC = *(*float64)(unsafe.Add(b, uint32(a)+512))
	aD = *(*float64)(unsafe.Add(b, uint32(a)+464))
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = base.F64_add(aC, aD)
k:
	al = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = am
	an = *(*int64)(unsafe.Add(b, _consts[116]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = an
	ao = *(*int64)(unsafe.Add(b, _consts[117]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ao
	Fn9878(m, a+432, a+112, a+96)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+440))
	if 1 < uint64(j+-1) {
		goto l
	}
	p = *(*float64)(unsafe.Add(b, uint32(a)+432))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
h:
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	az = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aA
	l = 4697488263726759936
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = l
	*(*int64)(unsafe.Add(b, uint32(a))) = l
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = k
	Fn9644(m, l0, a+16, a)
	b = m.M
	I = m.ExcPending
	if I == 0 {
		m.G0 = a + 2624
		return
	}
a:
	return
c:
	U = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = V
	goto i
d:
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = 0
	goto f
j:
	if e == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ac
	B = Fn10003(m, a+176)
	b = m.M
	if B != 0 {
		goto f
	}
	goto d
g:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ak
	Fn9558(m, a+448, a+144, a+128)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto k
b:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = as
	Fn10157(m, a+416, a+64, 1110288, 6349064)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, _consts[117]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = at
	au = *(*int64)(unsafe.Add(b, _consts[116]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aw
	Fn9878(m, a+352, a+48, a+32)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ay
	goto h
l:
	if j == 0 {
		goto b
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aq
	F = Fn10003(m, a+80)
	b = m.M
	if F != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn9810(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, D, E, F, G, H, I, J, K, L, g, d int32
	var N, e, f, O, P, Q, R, S, T, h, i, U, V int32
	var c, j, W, X, Y, Z, aa, k, ab, ac, ad, ae, af, l, ag, ah int64
	var ai, aj, ak, n, al, am, an, ao, ap, o, p, aq, ar, as, at, au int64
	var av, aw, ax, ay, q, az, aA, aB, aC, aD, r, s, aE, aF, t, aG int64
	var aH, aI, aJ, aK, u, v, aL, aM int64
	var aN, aO, aP, aQ, w, aR, aS, aT, x, aU, y, aV float64
	z = m.G0
	b = z - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+384)) < 131073 {
		goto f
	}
	Fn8678(m, b+384)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4634274385308418048
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = j
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if W != j {
		goto n
	}
	aN = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aN, float64(65)) != 0 {
		goto g
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4640959416005296128
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = l
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ag != l {
		goto o
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aP, float64(192)) != 0 {
		goto h
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4638707616191610880
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = p
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aq != p {
		goto p
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_lt(aR, float64(128)) != 0 {
		goto i
	}
q:
	g = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	e = Fn10049(m, N, 72)
	a = m.M
	f = d + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	Fn10109(m, e, g, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(e)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	az = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	Fn9100(m, b+368, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	Fn9499(m, b+352, b+48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if Q != 72 {
		goto r
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+368))
	R = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aS))))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+352))
	S = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aT))))
	y = base.F64_convert_i32_u(S)
	i = R
s:
	if base.F64_eq(y, base.F64_convert_i32_s(i)) != 0 {
		goto j
	}
k:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aH
t:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
d:
	m.G0 = b + 2448
	return
a:
	return
e:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	v = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	Fn9558(m, l0, b+144, b+128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	aV = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(aV, float64(32))
	goto d
m:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aK != 1 {
		goto e
	}
	goto l
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4636033603912859648
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = k
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ab != k {
		goto u
	}
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aO, float64(90)) == 0 {
		goto c
	}
	goto m
n:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	C = Fn10149(m, b+272, b+256)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 1 < uint32(C) {
		goto c
	}
	goto g
u:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	E = Fn10149(m, b+240, b+224)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 1 {
		goto m
	}
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4642014947167961088
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = n
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if al != n {
		goto v
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aQ, float64(222)) == 0 {
		goto b
	}
w:
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if o != 1 {
		goto x
	}
	if base.F64_ne(w, float64(215)) != 0 {
		goto l
	}
	goto b
o:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	G = Fn10149(m, b+208, b+192)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 1 < uint32(G) {
		goto b
	}
	goto h
v:
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	I = Fn10149(m, b+176, b+160)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 < I {
		goto b
	}
	goto w
x:
	if base.I32_wrap_i64(o) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(w) != 215 {
		goto e
	}
	goto b
i:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto d
p:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	K = Fn10149(m, b+112, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != -1 {
		goto q
	}
	goto i
j:
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	aE = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn9885(m, b+336, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto t
y:
	if base.I32_wrap_i64(r) != 1 {
		goto k
	}
	if h != base.I32_trunc_sat_f64_u(x) {
		goto k
	}
	goto j
r:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	Fn9872(m, b+2432, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	aU = *(*float64)(unsafe.Add(a, uint32(b)+368))
	h = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aU))))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if r != 1 {
		goto y
	}
	y = x
	i = h
	goto s
}
func Fn9880(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, j, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G int32
	var c, d, H, I, e, J, K, f, L, N, O, P, Q, R, S, T int64
	var g, U, V, W, X, Y, Z, k, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, h, ao, ap, aq, ar, i, as, at int64
	var au, l, n float64
	o = m.G0
	b = o - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+736)) < 131073 {
		goto e
	}
	Fn8678(m, b+736)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 71 < j {
		goto g
	}
	switch j + -13 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	if j == 67 {
		goto j
	}
k:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	Fn10157(m, b+688, b+32, 1236488, 6358064)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn9881(m, l0, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 2784
	return
a:
	return
j:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	Fn9617(m, l0, b+176, b+160, b+144)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
f:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto b
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	Fn9180(m, b+688, b+368, b+352, b+336)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
l:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Z
	Fn8778(m, b+496, b+448)
	a = m.M
	k = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(k+-1) {
		goto m
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+496))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto d
	}
	goto c
n:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(au))+12))
	if w == u {
		goto o
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Fn10157(m, b+704, b+272, 1236488, 6352664)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	Fn9881(m, b+720, b+256, b+240)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
p:
	W = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto b
i:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	Fn8952(m, l0, b+128, b+112, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
h:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	Fn9069(m, l0, b+80, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	if j == 72 {
		goto n
	}
	if j == 81 {
		goto l
	}
	if j != 195 {
		goto k
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	Fn9528(m, l0, b+320, b+304, b+288)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
o:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn8738(m, b+720, b+224, b+208, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto p
d:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ad
	Fn10157(m, b+672, b+416, 1236488, 6357992)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	Fn9881(m, b+688, b+400, b+384)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
m:
	if k == 0 {
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ab
	A = Fn10003(m, b+432)
	a = m.M
	if A == 0 {
		goto c
	}
	goto d
	goto d
}
