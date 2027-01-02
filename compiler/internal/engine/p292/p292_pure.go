package p292

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p291"
	"math"
	"unsafe"
)

func Fn45(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var u, a, v, w, x, y, z, f, A, B, C, D, d, E, F, g int32
	var h, G int32
	var c, i, H, I, j, k, J, K, L, N, O, P, Q, R, S, l int64
	var n, T, U, V, W, X, Y, Z, o, p, q, aa, ab, ac, ad, r int64
	var e, s, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, t float64
	u = m.G0
	a = u - 2448
	m.G0 = a
	if 33030144 <= uint32(a+400) {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(v-(a+400)) < 131073 {
		goto b
	}
	Fn8678(m, a+400)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	H = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	Fn9878(m, a+384, a+224, a+208)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 1
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = j
	k = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = k
	J = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	Fn9878(m, a+368, a+192, a+176)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+392))
	if L != 1 {
		goto c
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+376))
	if N != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = 1
	ak = *(*float64)(unsafe.Add(b, uint32(a)+384))
	al = *(*float64)(unsafe.Add(b, uint32(a)+368))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = base.F64_add(ak, al)
	f = 1
f:
	l = 1
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = l
	n = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = n
	T = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = l
	Fn9878(m, a+336, a+128, a+112)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if V != 1 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = 1
	am = *(*float64)(unsafe.Add(b, uint32(a)+352))
	an = *(*float64)(unsafe.Add(b, uint32(a)+336))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = base.F64_add(am, an)
	d = a + 320
e:
	ap = *(*float64)(unsafe.Add(b, uint32(d)))
	t = base.F64_div(ap, float64(3))
g:
	E = 0
	F = *(*int32)(unsafe.Add(b, _consts[1]))
	g = Fn10106(m, E, 2)
	b = m.M
	h = F + g
	r = base.I64_reinterpret_f64(base.F64_mul(base.F64_div(t, float64(255)), float64(100)))
	if 18444492273895866367 < uint64(r) {
		goto h
	}
	e = r
i:
	if e == 0 {
		goto j
	}
	s = e
k:
	*(*int64)(unsafe.Add(b, uint32(h)+16)) = s
	*(*int32)(unsafe.Add(b, uint32(h))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = 72
	G = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if G == 0 {
		goto l
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ah
	Fn10004(m, l0, a+16, a)
	b = m.M
m:
	m.G0 = a + 2448
	return
a:
	return
c:
	O = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = R
	Fn9558(m, a+352, a+160, a+144)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+360))
	f = base.B2i32(S == 1)
	goto f
d:
	W = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Z
	Fn9558(m, a+320, a+96, a+80)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+328))
	if base.I32_wrap_i64(o) != 4 {
		goto n
	}
	p = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = p
	q = 1
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = q
	aa = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q
	Fn9070(m, a+256, 3, a+48, a+32)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(b, uint32(a)+256))
	t = ao
	goto g
n:
	if o == 1 {
		d = a + 320
		goto e
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ad
	Fn9067(m, a+256, a+64)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = a + 256
	goto e
h:
	e = 9221120237041090560
	goto i
j:
	s = -2243003720663040
	goto k
l:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aj
	goto m
}
func Fn120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, q, c, r, e, I, f, j, J, s, t, u, K int32
	var L, N, v, g, O, h, k, P, w, x, y, Q, R, S, T int32
	var d, U, V, W, X, Y, z, A, i, Z, aa, B, ab, ac, ad, ae int64
	var af, ag, l, ah, n, ai, aj, ak, al, am, an, ao, o, ap, aq, ar int64
	var as, at, au int64
	var av, aw, ax, C, D, ay, az, E, aA, aB, p float64
	F = m.G0
	b = F - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	r = c + l1
	U = int64(*(*uint8)(unsafe.Add(a, uint32(r)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	av = *(*float64)(unsafe.Add(a, uint32(r)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = av
	aw = *(*float64)(unsafe.Add(a, uint32(l3)))
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if V == 7 {
		goto h
	}
	e = q
i:
	if e == 0 {
		f = q
		goto j
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = I
j:
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(j)>>16) != f {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	s = c + J
	t = j & 65535
	u = t << 3
	W = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	ax = *(*float64)(unsafe.Add(a, uint32(s+u+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ax
k:
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = A
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	Fn9870(m, b+240, b+144, b+128, b+112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(B+-1) {
		goto l
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+240))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto e
	}
b:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto m
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn10004(m, l0, b+16, b)
	a = m.M
n:
	m.G0 = b + 2336
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aw)
	goto i
d:
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Fn9162(m, b+192, b+160, 214592, 3681312)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
e:
	v = 0
	ay = *(*float64)(unsafe.Add(a, uint32(l3)))
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ad == 7 {
		goto o
	}
	g = v
p:
	if g == 0 {
		h = v
		goto q
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = O
q:
	if h == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(k)>>16) != h {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + P
	x = k & 65535
	y = x << 3
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	az = *(*float64)(unsafe.Add(a, uint32(w+y+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = az
r:
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	ah = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	E = float64(0)
	n = 0
	if l == n {
		o = n
		p = E
		goto g
	}
	if l != 7 {
		goto s
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(aA) == 0 {
		o = n
		p = E
		goto g
	}
s:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	Fn10157(m, b+208, b+64, 106216, 3681456)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	Fn9881(m, b+192, b+48, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+200))
	aB = *(*float64)(unsafe.Add(a, uint32(b)+192))
	o = ao
	p = aB
g:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = p
	goto b
l:
	if B == 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	N = Fn10003(m, b+96)
	a = m.M
	if N == 0 {
		goto b
	}
	goto e
o:
	g = base.I32_trunc_sat_f64_u(ay)
	goto p
f:
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn9162(m, b+192, b+80, 428544, 3681384)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto r
m:
	at = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto n
}
func Fn317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, b, E, F, G, n, c, d, H, e, j, I, o, p, q, J int32
	var K, r, f, L, g, k, N, s, t, u, O, P, v, h, Q, i int32
	var l, R, w, x, y, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac float64
	var ad, ae, af, ag, z, ah, ai, aj, ak, al, am, an, ao, ap, A, aq int64
	var ar, as, at, au, av, aw, ax, ay, B, az, aA, aB, aC, aD, C int64
	D = m.G0
	b = D - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if G != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
g:
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ad == 7 {
		goto h
	}
	d = n
i:
	if d == 0 {
		e = n
		goto j
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = H
j:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[4])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + I
	p = j & 65535
	q = p << 3
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	Y = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = Y
k:
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	ah = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	if base.I32_wrap_i64(z) == 0 {
		goto l
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	Fn9166(m, b+144, b+112, 263048, b+96, 3582600, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = 0
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if am == 7 {
		goto m
	}
	f = r
n:
	if f == 0 {
		g = r
		goto o
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = L
o:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[5])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + N
	t = k & 65535
	u = t << 3
	an = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	aa = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = aa
p:
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	aq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	if base.I32_wrap_i64(A) == 0 {
		goto q
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	Fn9166(m, b+144, b+64, 263632, b+48, 3582744, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 0
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if av == 7 {
		goto r
	}
	h = v
s:
	if h == 0 {
		i = v
		goto t
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = Q
t:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[6])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + R
	x = l & 65535
	y = x << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	ac = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ac
f:
	B = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	az = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	if base.I32_wrap_i64(B) == 0 {
		goto u
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn9166(m, b+144, b+16, 263664, b, 3582888, 1)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
		*(*int64)(unsafe.Add(a, uint32(l0))) = C
		m.G0 = b + 2224
		return
	}
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(X)
	goto i
c:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	Fn9162(m, b+144, b+128, 245536, 3582528)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto k
u:
	Fn10017(m, 42, 96824)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 96824)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f = base.I32_trunc_sat_f64_u(Z)
	goto n
d:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	Fn9162(m, b+144, b+80, 245536, 3582672)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto p
r:
	h = base.I32_trunc_sat_f64_u(ab)
	goto s
e:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn9162(m, b+144, b+32, 245536, 3582816)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, n, c, d, K, e, j, L, o, p, q, N, O int32
	var r, f, P, g, k, Q, s, t, u, R, S, v, h, T, i, l int32
	var U, w, x, y, V, W int32
	var X, Y, Z, aa, ab, ac, z, A, B, C, ad, ae, af, ag, ah, ai int64
	var aj, ak, D, E, al, am, an, ao, ap, aq, F, G, ar, as, at, au int64
	var av, aw int64
	var ax, ay, az, aA, aB, aC float64
	H = m.G0
	b = H - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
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
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = *(*float64)(unsafe.Add(a, uint32(l1)))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z == 7 {
		goto g
	}
	d = n
h:
	if d == 0 {
		e = n
		goto i
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = K
i:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[7])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + L
	p = j & 65535
	q = p << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	ay = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ay
j:
	z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	B = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn9876(m, b+224, b+176, b+160, b+144, b+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	az = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah == 7 {
		goto k
	}
	f = r
l:
	if f == 0 {
		g = r
		goto m
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = P
m:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[8])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + Q
	t = k & 65535
	u = t << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	aA = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aA
n:
	D = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	Fn9881(m, b+224, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 0
	aB = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an == 7 {
		goto o
	}
	h = v
p:
	if h == 0 {
		i = v
		goto q
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = T
q:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[9])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + U
	x = l & 65535
	y = x << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	aC = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aC
f:
	F = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(ax)
	goto h
c:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	Fn9162(m, b+224, b+192, 305992, 3499728)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(az)
	goto l
d:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	Fn9162(m, b+224, b+112, 306120, 3499800)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
o:
	h = base.I32_trunc_sat_f64_u(aB)
	goto p
e:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	Fn9162(m, b+224, b+64, 245008, 3499872)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1525(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, g, d, e, u, h, v, w, x, y, z, i, c int32
	var j, k, A, B, C, D, E int32
	var F, G float64
	var l, H, I, J, n, o, K, L, N, O, f, P, Q, R, S, T int64
	var U, V, p, W, X, Y, Z, aa, ab, ac, q int64
	r = m.G0
	b = r - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	g = 2
	Fn9120(m, b+256, g)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*float64)(unsafe.Add(a, uint32(b)+256))
	e = d + base.I32_trunc_sat_f64_u(F)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	u = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(u)
	h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	if h != 0 {
		goto c
	}
	v = Fn10115(m, 489848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(v)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	Fn9394(m, b+224, b+160, 2299344, b+144)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	o = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	Fn9304(m, b+224, b+128, b+112, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto e
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	Fn9166(m, b+224, b+80, 489872, b+64, 4373160, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	T = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	i = 14
	Fn9120(m, b+224, i)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	G = *(*float64)(unsafe.Add(a, uint32(b)+256))
	c = d + base.I32_trunc_sat_f64_u(G)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4692145805446873088
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4686613337813811200
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4692144568496291840
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4692146217763733504
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4692145393130012672
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4692144843374198784
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4692143881301524480
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4692145530568966144
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4692145668007919616
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4692145118252105728
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4692159824220127232
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4692146492641640448
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4692160099098034176
	j = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4692145942885826560
	*(*uint8)(unsafe.Add(a, uint32(c)+93)) = uint8(j)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if k != 0 {
		goto f
	}
	A = Fn10115(m, 489920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(A)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Fn9394(m, b+224, b+48, 2299416, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	if T == 0 {
		goto h
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn9166(m, b+224, b+16, 489872, b, 4373232, 1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
		*(*int64)(unsafe.Add(a, uint32(l0))) = q
		m.G0 = b + 2320
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(h)
	goto d
h:
	Fn10017(m, 42, 96824)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(k)
	goto g
}
func Fn1941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, w, x, c, e, y, z, A, B, i, C, D, E, F, j int32
	var G, H, I, k, J, K int32
	var d, l, L, N, n, O, P, Q, R, o, f, S, T, U, V, W int64
	var X, Y, Z, aa, g, ab, ac, ad, ae, af, ag, ah, ai, h, aj, ak int64
	var al, am, an, ao, ap, aq, p int64
	var ar, q, r, as, s, t, u float64
	v = m.G0
	b = v - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e = c + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	ar = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ar
	if l != 6 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	Fn8778(m, b+304, b+176)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(n+-1) {
		goto g
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+304))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto c
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(c+H)))
	k = c + I
	h = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	u = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	aj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	Fn9876(m, b+352, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto h
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
i:
	m.G0 = b + 2464
	return
a:
	return
f:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	Fn10157(m, b+368, b+272, 96720, 6212544)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(c+E)))
	j = c + F
	t = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = t
	g = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	ab = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	Fn9933(m, b+320, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
c:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	Fn10157(m, b+352, b+144, 96720, 3685560)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = as
	o = *(*int64)(unsafe.Add(a, uint32(b)+360))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(c+A)))
	i = c + B
	s = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	f = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = s
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	T = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Fn9933(m, b+288, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
g:
	if n == 0 {
		goto d
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	y = Fn10003(m, b+160)
	a = m.M
	if y == 0 {
		goto d
	}
	goto c
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn2389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, e, d, c, x, h, y, z, A, i, B, C, D int32
	var j, k, E, F, G, H, I, J, K int32
	var l, n, o, p, L, N, O, P, Q, R, S, T, U, q, V, f int64
	var g, W, X, Y, Z, aa, ab, ac, ad, r, ae, af, ag, ah, ai, aj int64
	var s, ak, al, am, an, t int64
	var ao, ap, aq, ar, as, at float64
	u = m.G0
	b = u - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = e + d
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ao
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	ap = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ap
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	h = e + x
	aq = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aq
	p = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	Fn10157(m, b+288, b+240, 127168, 5650800)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	Fn9876(m, b+272, b+224, b+208, b+192, b+176)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	i = e + A
	ar = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ar
	q = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	Fn10157(m, b+256, b+160, 127168, 5650872)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	Fn9876(m, b+256, b+144, b+128, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	Fn10157(m, b+256, b+80, 721928, 5650944)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	as = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = as
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	E = Fn10113(m, k+6420, j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(E)
	if base.I32_wrap_i64(r) == j {
		goto e
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	Fn9166(m, b+272, b+64, 244040, b+48, 5651016, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	Fn10157(m, b+256, b+32, 721928, 5651088)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	at = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = at
	H = Fn10113(m, k+6421, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(H)
	if base.I32_wrap_i64(s) == 0 {
		goto f
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn9166(m, b+256, b+16, 721656, b, 5652312, 1)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
		*(*int64)(unsafe.Add(a, uint32(l0))) = t
		m.G0 = b + 2368
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2413(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, k, c, d, I, e, i, J, l, n, o, K, L int32
	var p, f, N, g, j, O, q, r, s, P, Q, t, R, S, T, U int32
	var h, V, W, X, Y, u, v, w, Z, aa, ab, ac, x, y, z, A int64
	var ad, ae, B, af, ag, ah, C, D, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, E, as, at, au float64
	F = m.G0
	b = F - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if V == 7 {
		goto h
	}
	d = k
i:
	if d == 0 {
		e = k
		goto j
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = I
j:
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[17])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + J
	n = i & 65535
	o = n << 3
	W = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	ar = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ar
k:
	u = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	Fn10157(m, b+304, b+176, 97528, 3214608)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+304))
	w = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if w != 1 {
		goto l
	}
	if base.F64_eq(E, float64(78)) != 0 {
		goto d
	}
e:
	t = c + l1
	au = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = au
	B = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	Fn10157(m, b+288, b+160, 376, 3214752)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	Fn8763(m, b+224, b+144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	D = 4688375717514182656
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	ai = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	Fn9218(m, b+272, b+128, b+112, b+96)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	Fn9881(m, l0, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
m:
	m.G0 = b + 2384
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(aq)
	goto i
c:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Fn9162(m, b+304, b+192, 245536, 3214536)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
d:
	p = 0
	as = *(*float64)(unsafe.Add(a, uint32(l2)))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Z == 7 {
		goto n
	}
	f = p
o:
	if f == 0 {
		g = p
		goto p
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = N
p:
	if g == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[18])))
	if int32(uint32(j)>>16) != g {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + O
	r = j & 65535
	s = r << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	at = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = at
g:
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	A = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto m
l:
	if base.I32_wrap_i64(w) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(E) != 78 {
		goto e
	}
	goto d
n:
	f = base.I32_trunc_sat_f64_u(as)
	goto o
f:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	Fn9162(m, b+256, b+48, 269720, 3214680)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn2704(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, d int32
	var c, B, C, D, E, F, G, e, H, I, J, K, L, N, O, P int64
	var Q, R, S, T, f, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, ah, ai, aj, ak, al, am, an int64
	var g, h, i, j float64
	k = m.G0
	a = k - 2464
	m.G0 = a
	if 33030144 <= uint32(a+416) {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+416)) < 131073 {
		goto d
	}
	Fn8678(m, a+416)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	B = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = C
	Fn10157(m, a+400, a+240, 106808, 4139520)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = G
	Fn9881(m, a+272, a+224, a+208)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if 1 < uint64(e+-1) {
		goto g
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+272))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) != 1 {
		goto c
	}
	d = l1
e:
	am = *(*int64)(unsafe.Add(b, uint32(d)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = an
	m.G0 = a + 2464
	return
a:
	return
c:
	J = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = K
	Fn10157(m, a+384, a+176, 428544, 4139592)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = N
	Fn10157(m, a+368, a+160, 268120, 4139664)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = P
	Fn10157(m, a+352, a+144, 433000, 4139736)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = T
	Fn9881(m, a+336, a+128, a+112)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if 1 < uint64(f+-1) {
		goto h
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+336))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) != 1 {
		goto b
	}
f:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a))) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aj
	Fn10157(m, a+256, a, 430584, 4140024)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = al
	d = a + 320
	goto e
g:
	if e == 0 {
		goto c
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = I
	q = Fn10003(m, a+192)
	b = m.M
	if q != 0 {
		d = l1
		goto e
	}
	goto c
b:
	W = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = X
	Fn10157(m, a+320, a+80, 428544, 4139808)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Z
	Fn10157(m, a+304, a+64, 268120, 4139880)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ab
	Fn10157(m, a+288, a+48, 433024, 4139952)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = af
	Fn9881(m, a+256, a+32, a+16)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ah
	goto f
h:
	if f == 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = V
	v = Fn10003(m, a+96)
	b = m.M
	if v != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn2756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, o, c, e, K, f, i, L, p, q, r, N, s int32
	var O, P, t, g, Q, h, j, R, u, v, w, S, T, U, V, k int32
	var x, W, X, Y, Z, aa, ab, ac, l, ad, ae, af, ag, ah, y, ai int64
	var aj, ak, al, am, an, z, A, ao, ap, B, aq, ar, as, at, au, C int64
	var av, aw int64
	var ax, ay, n, D, E, az, aA, aB, F, G, d float64
	H = m.G0
	b = H - 2304
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+240)) < 131073 {
		goto c
	}
	Fn8678(m, b+240)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Y == 7 {
		goto i
	}
	e = o
j:
	if e == 0 {
		f = o
		goto k
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = K
k:
	if f == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[19])))
	if int32(uint32(i)>>16) != f {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + L
	q = i & 65535
	r = q << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	s = p + r + i&65528 + 8
	l = Z
l:
	ay = *(*float64)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	Fn9870(m, b+176, b+144, b+128, b+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(y+-1) {
		goto m
	}
	n = float64(0)
	D = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_gt(D, n)|base.F64_lt(D, n) == 1 {
		goto e
	}
	d = n
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2304
	return
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(ax)
	goto j
d:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	Fn9162(m, b+2288, b+160, 308560, 3595848)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	s = b + 2288
	l = ac
	goto l
e:
	t = 0
	az = *(*float64)(unsafe.Add(a, uint32(l2)))
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ak == 7 {
		goto n
	}
	g = t
o:
	if g == 0 {
		h = t
		goto p
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = Q
p:
	if h == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[20])))
	if int32(uint32(j)>>16) != h {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	u = c + R
	v = j & 65535
	w = v << 3
	al = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = al
	aA = *(*float64)(unsafe.Add(a, uint32(u+w+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = aA
q:
	z = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	Fn9900(m, b+192, b+64, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	aq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	if base.I32_wrap_i64(B) != 0 {
		goto g
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(aB) != 0 {
		goto g
	}
	d = float64(0)
	goto b
m:
	E = float64(0)
	if y == 0 {
		d = E
		goto b
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	P = Fn10003(m, b+96)
	a = m.M
	if P == 0 {
		d = E
		goto b
	}
	goto e
n:
	g = base.I32_trunc_sat_f64_u(az)
	goto o
f:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	Fn9162(m, b+2288, b+80, 304832, 3595920)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto q
g:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	Fn2753(m, b+2288, b+32, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if 1 < uint64(C+-1) {
		goto r
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	G = float64(0)
	k = base.F64_gt(F, G) | base.F64_lt(F, G) ^ 1
h:
	d = base.F64_convert_i32_u(k)
	goto b
r:
	if base.B2i32(C == 0) != 0 {
		k = 1
		goto h
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	V = Fn10003(m, b)
	a = m.M
	k = base.B2i32(V == 0)
	goto h
}
func Fn3079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, i, g, j, c, d, k, C, D, E, F, h, l int32
	var n, G, H, I, J, K, L, N, O, P int32
	var o, p, Q, R, S, q, r, T, U, V, W, s, X, e, Y, Z int64
	var aa, ab, t, f, ac, u, v, ad, w, x, ae, af, ag, ah, ai, aj int64
	var ak, al, y int64
	var am, an, ao float64
	z = m.G0
	b = z - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	i = 1
	g = Fn10114(m, l1, i)
	a = m.M
	j = 2
	Fn9120(m, b+352, j)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	am = *(*float64)(unsafe.Add(a, uint32(b)+352))
	d = c + base.I32_trunc_sat_f64_u(am)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(i)
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if k != 0 {
		goto c
	}
	C = Fn10115(m, 484896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(C)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	Fn9394(m, b+368, b+224, 2296536, b+208)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	V = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	Fn9304(m, b+368, b+192, b+176, b+160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = X
	if base.I32_wrap_i64(s) == 0 {
		goto e
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	Fn9166(m, b+288, b+144, 6328, b+128, 4338528, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	h = c + g
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(l)
	n = c + l
	t = int64(*(*uint8)(unsafe.Add(a, uint32(n)+2976)))
	an = *(*float64)(unsafe.Add(a, uint32(n)+2968))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	ac = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	Fn9881(m, b+288, b+112, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+288))
	u = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = ao
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, _consts[16]))
	I = Fn10113(m, H+4141, g)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(I)
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	ad = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	Fn10157(m, b+368, b+80, 376, 4340472)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	x = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	ae = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn9136(m, b+288, b+64, b+48, b+32, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L == 0 {
		goto g
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn9166(m, b+288, b+16, 6328, b, 4340544, 1)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
		*(*int64)(unsafe.Add(a, uint32(l0))) = y
		m.G0 = b + 2432
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(k)
	goto d
g:
	Fn10017(m, 42, 96824)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, o, c, e, J, f, k, K, p, q, r, L, N int32
	var s, g, O, h, l, P, t, u, v, Q, R, w, i, S, j, n int32
	var T, x, y, z, U, V int32
	var d, W, X, Y, Z, A, B, aa, ab, ac, ad, ae, af, C, D, ag int64
	var ah, ai, aj, ak, al, am, an, ao, ap, E, F, aq, ar, as, at, au int64
	var av int64
	var aw, ax, ay, az, aA, aB float64
	G = m.G0
	b = G - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if W == 7 {
		goto g
	}
	e = o
h:
	if e == 0 {
		f = o
		goto i
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = J
i:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[22])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + K
	q = k & 65535
	r = q << 3
	X = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	ax = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ax
j:
	A = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	Fn9881(m, b+272, b+176, b+160)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = 0
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ac == 7 {
		goto k
	}
	g = s
l:
	if g == 0 {
		h = s
		goto m
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = O
m:
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[23])))
	if int32(uint32(l)>>16) != h {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + P
	u = l & 65535
	v = u << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	az = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = az
n:
	C = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	Fn9876(m, b+240, b+128, b+112, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	aA = *(*float64)(unsafe.Add(a, uint32(l1)))
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if am == 7 {
		goto o
	}
	i = w
p:
	if i == 0 {
		j = w
		goto q
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = S
q:
	if j == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[24])))
	if int32(uint32(n)>>16) != j {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	x = c + T
	y = n & 65535
	z = y << 3
	an = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = an
	aB = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aB
f:
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	as = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	au = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		m.G0 = b + 2336
		return
	}
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(aw)
	goto h
c:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	Fn9162(m, b+208, b+192, 244960, 3136416)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
k:
	g = base.I32_trunc_sat_f64_u(ay)
	goto l
d:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	Fn9162(m, b+208, b+144, 278192, 3136488)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto n
o:
	i = base.I32_trunc_sat_f64_u(aA)
	goto p
e:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	Fn9162(m, b+208, b+64, 278256, 3136560)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn3349(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var k, a, l, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var c, e, A, B, f, C, D, E, g, h, F, G, H, I, J, K int64
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var i, j, d, ac, ad, ae, af int64
	var ag, ah float64
	k = m.G0
	a = k - 2448
	m.G0 = a
	if 33030144 <= uint32(a+400) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+400)) < 131073 {
		goto b
	}
	Fn8678(m, a+400)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto g
	}
	ag = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ag) == 0 {
		goto c
	}
g:
	A = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	Fn10157(m, a+368, a+160, 664648, 4993368)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = f
	C = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = C
	if base.I32_wrap_i64(f) != 7 {
		goto d
	}
	ah = *(*float64)(unsafe.Add(b, uint32(a)+384))
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4693958144206831616
e:
	m.G0 = a + 2448
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = E
	Fn10157(m, a+320, a+144, 3152, 4993440)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	Fn10157(m, a+352, a+128, 139696, 4993512)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = G
	r = Fn10129(m, a+112, 98552, 18)
	b = m.M
	if r != 0 {
		goto h
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = I
	s = Fn10129(m, a+96, 98512, 12)
	b = m.M
	if s == 0 {
		goto i
	}
h:
	J = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = K
	Fn10157(m, a+336, a+80, 111736, 4993584)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if L&4294967167 != 67 {
		goto j
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = O
k:
	R = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = U
	Fn10157(m, a+304, a+48, 3152, 4993656)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = W
	Fn10157(m, a+288, a+32, 139696, 4993728)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if X&4294967167 != 67 {
		goto l
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Z
f:
	i = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = j
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = 4672772685443366912
	ac = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = 4693958350365261824
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	Fn10143(m, l0, 5, a+176)
	b = m.M
	goto e
i:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a))) = af
	Fn1980(m, l0, l1, a)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
j:
	P = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Q
	Fn9072(m, a+272, a+64)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto k
l:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ab
	Fn9072(m, a+256, a+16)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn3464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, H, I, n, c, d, J, e, i, K, o, p, q int32
	var L, N, r, f, O, g, j, P, s, t, u, Q, R, S int32
	var v, w, T, U, h, V, W, X, Y, Z, aa, ab, ac, k, l, x int64
	var y, ad, ae, af, ag, ah, ai, aj, ak, z, A, al, am, an, ao, ap int64
	var aq, ar, as, B int64
	var C, D, at, au, av, aw float64
	E = m.G0
	b = E - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(w+-1) {
		goto g
	}
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		goto b
	}
h:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z == 7 {
		goto i
	}
	d = n
j:
	if d == 0 {
		e = n
		goto k
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = J
k:
	if e == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[25])))
	if int32(uint32(i)>>16) != e {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + K
	p = i & 65535
	q = p << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	au = *(*float64)(unsafe.Add(a, uint32(o+q+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = au
l:
	k = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	x = 4683533605744410624
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	Fn9876(m, b+240, b+176, b+160, b+144, b+128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = 0
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah == 7 {
		goto m
	}
	f = r
n:
	if f == 0 {
		g = r
		goto o
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = O
o:
	if g == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[26])))
	if int32(uint32(j)>>16) != g {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + P
	t = j & 65535
	u = t << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	aw = *(*float64)(unsafe.Add(a, uint32(s+u+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aw
f:
	z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn10157(m, b+272, b+96, 442080, 4004520)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	Fn9876(m, b+240, b+80, b+64, b+48, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
p:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2368
	return
a:
	return
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn9881(m, b+304, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto p
g:
	if w == 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	H = Fn10003(m, b+208)
	a = m.M
	if H != 0 {
		goto h
	}
	goto b
i:
	d = base.I32_trunc_sat_f64_u(at)
	goto j
d:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	Fn9162(m, b+240, b+192, 451224, 4004376)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto l
m:
	f = base.I32_trunc_sat_f64_u(av)
	goto n
e:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	Fn9162(m, b+240, b+112, 441472, 4004448)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn3495(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, f, e, C, D, E, F, G, H, I, J, K, L int32
	var k, l, n, c, o, p, N, O int32
	var q, r, s, t, P, Q, u, d, R, S, T, U, V, v, W, w int64
	var x, X, Y, Z, aa, ab, ac, g, ad, h, y, ae, af, ag int64
	var ah, ai, aj, ak, al, i, am, j, an float64
	z = m.G0
	b = z - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	e = f + l1
	ah = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ah
	r = 4683465985779302400
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	t = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	P = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	Fn9900(m, b+400, b+208, b+192)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Q
	ai = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ai
	D = *(*int32)(unsafe.Add(a, _consts[16]))
	E = Fn10113(m, D+7452, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(E)
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	R = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	Fn7140(m, b+336, b+176, F, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aj
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	Fn10157(m, b+368, b+80, 111736, 4611480)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+368))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn3492(m, b+336, I, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	al = *(*float64)(unsafe.Add(a, uint32(b)+336))
	Fn10157(m, b+336, b+48, 214592, 4611552)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn10157(m, b+240, b+32, 128032, 4611624)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if g == 0 {
		goto d
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if g != 7 {
		h = g
		j = i
		goto c
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		h = g
		j = i
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	l = f + k
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))))
	am = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	h = ad
	j = am
c:
	n = 5
	Fn9120(m, l0, n)
	a = m.M
	an = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = f + base.I32_trunc_sat_f64_u(an)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aa)
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4686656218767294464
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4693384474015039488
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = al
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = j
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(n)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	if p != 0 {
		goto e
	}
	N = Fn10115(m, 613944)
	a = m.M
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(N)
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9394(m, b+240, b+16, 2370480, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	m.G0 = b + 2464
	return
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto f
}
func Fn3500(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, f, e, C, D, E, F, G, H, I, J, K, L int32
	var k, l, n, c, o, p, N, O int32
	var q, r, s, t, P, Q, u, d, R, S, T, U, V, v, W, w int64
	var x, X, Y, Z, aa, ab, ac, g, ad, h, y, ae, af, ag int64
	var ah, ai, aj, ak, al, i, am, j, an float64
	z = m.G0
	b = z - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	e = f + l1
	ah = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ah
	r = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	t = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	P = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	Fn9900(m, b+400, b+208, b+192)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Q
	ai = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ai
	D = *(*int32)(unsafe.Add(a, _consts[16]))
	E = Fn10113(m, D+7452, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(E)
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	R = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	Fn7140(m, b+336, b+176, F, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(e)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aj
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	Fn10157(m, b+368, b+80, 111736, 4621776)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+368))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn3492(m, b+336, I, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	al = *(*float64)(unsafe.Add(a, uint32(b)+336))
	Fn10157(m, b+336, b+48, 214592, 4621848)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn10157(m, b+240, b+32, 128032, 4621920)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if g == 0 {
		goto d
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if g != 7 {
		h = g
		j = i
		goto c
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		h = g
		j = i
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	l = f + k
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))))
	am = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	h = ad
	j = am
c:
	n = 5
	Fn9120(m, l0, n)
	a = m.M
	an = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = f + base.I32_trunc_sat_f64_u(an)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aa)
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4686656218767294464
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4693531327536824320
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = al
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = j
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(n)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	if p != 0 {
		goto e
	}
	N = Fn10115(m, 615856)
	a = m.M
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(N)
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9394(m, b+240, b+16, 2372352, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	m.G0 = b + 2464
	return
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto f
}
func Fn3503(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, f, e, C, D, E, F, G, H, I, J, K, L int32
	var k, l, n, c, o, p, N, O int32
	var q, r, s, t, P, Q, u, d, R, S, T, U, V, v, W, w int64
	var x, X, Y, Z, aa, ab, ac, g, ad, h, y, ae, af, ag int64
	var ah, ai, aj, ak, al, i, am, j, an float64
	z = m.G0
	b = z - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	e = f + l1
	ah = *(*float64)(unsafe.Add(a, uint32(e)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ah
	r = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	t = int64(*(*uint8)(unsafe.Add(a, uint32(e)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	P = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	Fn9900(m, b+400, b+208, b+192)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Q
	ai = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ai
	D = *(*int32)(unsafe.Add(a, _consts[16]))
	E = Fn10113(m, D+7452, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(E)
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	R = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	Fn7140(m, b+336, b+176, F, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(e)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aj
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	Fn10157(m, b+368, b+80, 111736, 4628544)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+368))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn3492(m, b+336, I, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	al = *(*float64)(unsafe.Add(a, uint32(b)+336))
	Fn10157(m, b+336, b+48, 214592, 4628616)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn10157(m, b+240, b+32, 128032, 4628688)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if g == 0 {
		goto d
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if g != 7 {
		h = g
		j = i
		goto c
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		h = g
		j = i
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	l = f + k
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))))
	am = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	h = ad
	j = am
c:
	n = 5
	Fn9120(m, l0, n)
	a = m.M
	an = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = f + base.I32_trunc_sat_f64_u(an)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aa)
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4686656218767294464
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4693531327536824320
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = al
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = j
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(n)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	if p != 0 {
		goto e
	}
	N = Fn10115(m, 617304)
	a = m.M
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(N)
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9394(m, b+240, b+16, 2373936, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	m.G0 = b + 2464
	return
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto f
}
func Fn3504(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, f, e, C, D, E, F, G, H, I, J, K, L int32
	var k, l, n, c, o, p, N, O int32
	var q, r, s, t, P, Q, u, d, R, S, T, U, V, v, W, w int64
	var x, X, Y, Z, aa, ab, ac, g, ad, h, y, ae, af, ag int64
	var ah, ai, aj, ak, al, i, am, j, an float64
	z = m.G0
	b = z - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	e = f + l1
	ah = *(*float64)(unsafe.Add(a, uint32(e)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ah
	r = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	t = int64(*(*uint8)(unsafe.Add(a, uint32(e)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	P = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	Fn9900(m, b+400, b+208, b+192)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Q
	ai = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ai
	D = *(*int32)(unsafe.Add(a, _consts[16]))
	E = Fn10113(m, D+7452, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(E)
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	R = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	Fn7140(m, b+336, b+176, F, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(e)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aj
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	Fn10157(m, b+368, b+80, 111736, 4630776)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+368))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn3492(m, b+336, I, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	al = *(*float64)(unsafe.Add(a, uint32(b)+336))
	Fn10157(m, b+336, b+48, 214592, 4630848)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn10157(m, b+240, b+32, 128032, 4630920)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if g == 0 {
		goto d
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if g != 7 {
		h = g
		j = i
		goto c
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		h = g
		j = i
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	l = f + k
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))))
	am = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	h = ad
	j = am
c:
	n = 5
	Fn9120(m, l0, n)
	a = m.M
	an = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = f + base.I32_trunc_sat_f64_u(an)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aa)
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4686656218767294464
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4693531327536824320
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = al
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = j
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(n)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	if p != 0 {
		goto e
	}
	N = Fn10115(m, 617752)
	a = m.M
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(N)
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9394(m, b+240, b+16, 2374368, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	m.G0 = b + 2464
	return
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto f
}
func Fn3505(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, f, e, C, D, E, F, G, H, I, J, K, L int32
	var k, l, n, c, o, p, N, O int32
	var q, r, s, t, P, Q, u, d, R, S, T, U, V, v, W, w int64
	var x, X, Y, Z, aa, ab, ac, g, ad, h, y, ae, af, ag int64
	var ah, ai, aj, ak, al, i, am, j, an float64
	z = m.G0
	b = z - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	e = f + l1
	ah = *(*float64)(unsafe.Add(a, uint32(e)+488))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ah
	r = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	t = int64(*(*uint8)(unsafe.Add(a, uint32(e)+496)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	P = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	Fn9900(m, b+400, b+208, b+192)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Q
	ai = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ai
	D = *(*int32)(unsafe.Add(a, _consts[16]))
	E = Fn10113(m, D+7452, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(E)
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	R = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	Fn7140(m, b+336, b+176, F, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(e)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aj
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	Fn10157(m, b+368, b+80, 111736, 4633152)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+368))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn3492(m, b+336, I, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	al = *(*float64)(unsafe.Add(a, uint32(b)+336))
	Fn10157(m, b+336, b+48, 214592, 4633224)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn10157(m, b+240, b+32, 128032, 4633296)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if g == 0 {
		goto d
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if g != 7 {
		h = g
		j = i
		goto c
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		h = g
		j = i
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	l = f + k
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))))
	am = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	h = ad
	j = am
c:
	n = 5
	Fn9120(m, l0, n)
	a = m.M
	an = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = f + base.I32_trunc_sat_f64_u(an)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aa)
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4686656218767294464
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4693531327536824320
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = al
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = j
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(n)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	if p != 0 {
		goto e
	}
	N = Fn10115(m, 618448)
	a = m.M
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(N)
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9394(m, b+240, b+16, 2375088, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	m.G0 = b + 2464
	return
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto f
}
func Fn3574(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, L, j, c, d, r, N, f, O, g, k, P, s, t int32
	var u, Q, R, v, h, S, i, l, T, w, x, y, U, V, W int32
	var e, z, X, Y, Z, aa, A, ab, ac, ad, n, o, B, C, ae, af int64
	var D, ag, ah, ai, p, q, E, F, G, aj, ak, al int64
	var am, H, an, I, ao, ap float64
	J = m.G0
	b = J - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	am = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = am
	r = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+r))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(r)
	if z == e {
		goto f
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	Fn9166(m, b+240, b+160, 162888, b+144, 3242616, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	H = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = H
	if A == 7 {
		goto g
	}
	f = 0
h:
	if f == 0 {
		g = j
		goto i
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = O
i:
	if g == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[34])))
	if int32(uint32(k)>>16) != g {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + P
	t = k & 65535
	u = t << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	an = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = an
j:
	n = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	B = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	Fn9870(m, b+208, b+112, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	D = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	I = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = I
	v = 0
	if D == 7 {
		goto k
	}
	h = v
l:
	if h == 0 {
		i = v
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = S
m:
	if i == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[35])))
	if int32(uint32(l)>>16) != i {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + T
	x = l & 65535
	y = x << 3
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	ao = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ao
e:
	p = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	E = 4681676530605096960
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	G = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ap = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	aj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		m.G0 = b + 2336
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = base.I32_trunc_sat_f64_u(H)
	goto h
c:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	Fn9162(m, b+208, b+128, 268080, 3242688)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto j
k:
	h = base.I32_trunc_sat_f64_u(I)
	goto l
d:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	Fn9162(m, b+208, b+64, 245008, 3242760)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var y, a, z, A, B, C, d, D, E, F, G, H, I, J, K int32
	var e, f, i, L, N, O, g, j, k, P, Q, l, R, S, n, h int64
	var T, U, V, o, W, X, Y, Z, aa, p, q, r, c, s, t, u int64
	var ab, ac, ad, ae, v int64
	var af, ag, w, x, ah float64
	y = m.G0
	a = y - 2560
	m.G0 = a
	if 33030144 <= uint32(a+512) {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(z-(a+512)) < 131073 {
		goto c
	}
	Fn8678(m, a+512)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = e
	B = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if B != 0 {
		goto f
	}
	af = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.I32_trunc_sat_f64_u(af) == 0 {
		goto d
	}
f:
	C = *(*int32)(unsafe.Add(b, _consts[1]))
	d = C + l1
	ag = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = ag
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = f
	i = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	L = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = L
	Fn9881(m, a+480, a+240, a+224)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = O
	Fn10157(m, a+464, a+208, 502880, 4391808)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	j = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = k
	P = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Q
	Fn9870(m, a+416, a+192, a+176, a+160)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+424))
	if 1 < uint64(l+-1) {
		goto g
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+416))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto b
	}
d:
	v = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(b, uint32(l0))) = v
	m.G0 = a + 2560
	return
a:
	return
b:
	ah = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = ah
	n = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = n
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	T = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = V
	Fn9870(m, a+384, a+128, a+112, a+96)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = o
	W = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = W
	if o&4294967167 != 67 {
		goto h
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = Y
e:
	p = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = 4692493388560203776
	Fn10143(m, a+448, 3, a+320)
	b = m.M
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	t = 7
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	u = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	ab = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ac
	Fn9118(m, a+304, a+64, a+48, a+32, a+16)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a))) = ae
	Fn10015(m, a)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l == 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = S
	G = Fn10003(m, a+144)
	b = m.M
	if G != 0 {
		goto d
	}
	goto b
h:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aa
	Fn9072(m, a+384, a+80)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var t, a, u, v, w, x, y, z, A, B, f, C, D, E, F, G int32
	var H int32
	var c, I, J, K, L, g, N, O, P, Q, R, S, h, T, U, V int64
	var i, W, X, Y, Z, d, e, j, k, aa, ab, ac, l, n, ad, ae int64
	var af, ag, ah, ai, aj, ak, o int64
	var p, q, al, r, s, am float64
	t = m.G0
	a = t - 2480
	m.G0 = a
	if 33030144 <= uint32(a+432) {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(u-(a+432)) < 131073 {
		goto d
	}
	Fn8678(m, a+432)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	I = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = J
	Fn10157(m, a+416, a+256, 214592, 3710544)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = L
	Fn10157(m, a+400, a+240, 111736, 3710616)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+408))
	if 1 < uint64(g+-1) {
		goto f
	}
	p = *(*float64)(unsafe.Add(b, uint32(a)+400))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto e
	}
b:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(b, uint32(l0))) = o
	m.G0 = a + 2480
	return
a:
	return
e:
	P = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Q
	Fn10157(m, a+384, a+208, 214592, 3710688)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = S
	Fn10157(m, a+368, a+192, 111736, 3710760)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, _consts[1]))
	f = B + l1
	al = *(*float64)(unsafe.Add(b, uint32(f)+264))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = al
	h = int64(*(*uint8)(unsafe.Add(b, uint32(f)+272)))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = h
	T = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	V = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = V
	Fn9878(m, a+320, a+176, a+160)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+328))
	if 1 < uint64(i+-1) {
		goto g
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+320))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto c
	}
	goto b
f:
	if g == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = O
	y = Fn10003(m, a+224)
	b = m.M
	if y == 0 {
		goto b
	}
	goto e
c:
	Y = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = Z
	Fn10157(m, a+304, a+128, 268120, 3710832)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	e = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	Fn10157(m, a+304, a+112, 433048, 3710904)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = 4682414852663148544
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = k
	aa = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aa
	am = *(*float64)(unsafe.Add(b, uint32(a)+304))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = am
	ab = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = k
	Fn9900(m, a+336, a+96, a+80)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = l
	n = 4684309586075713536
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = l
	ad = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ak
	Fn9933(m, a+304, a+64, a+48, a+32, a+16, a)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
g:
	if i == 0 {
		goto c
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = X
	D = Fn10003(m, a+144)
	b = m.M
	if D != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4546(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, b, L, N, n, c, d, O, e, j, P, o, p, q, Q, R int32
	var r, f, S, g, k, T, s, t, u, U, V, v, h, W, i, l int32
	var X, w, x, y, Y, Z int32
	var z, aa, ab, ac, ad, ae, af, A, B, C, D, ag, ah, ai, aj, ak int64
	var al, E, F, am, an, ao, ap, aq, ar, G, H, I, J, as, at int64
	var au, av, aw, ax, ay, az float64
	K = m.G0
	b = K - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ac == 7 {
		goto g
	}
	d = n
h:
	if d == 0 {
		e = n
		goto i
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = O
i:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[36])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + P
	p = j & 65535
	q = p << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	av = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = av
j:
	A = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	C = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn9870(m, b+208, b+144, b+128, b+112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = 0
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ai == 7 {
		goto k
	}
	f = r
l:
	if f == 0 {
		g = r
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = S
m:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[37])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + T
	t = k & 65535
	u = t << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ax = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ax
n:
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	Fn9881(m, l0, b+80, b+64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = 0
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ao == 7 {
		goto o
	}
	h = v
p:
	if h == 0 {
		i = v
		goto q
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = W
q:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[38])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + X
	x = l & 65535
	y = x << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	az = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = az
f:
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	I = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	Fn9870(m, b+208, b+32, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		m.G0 = b + 2304
		return
	}
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(au)
	goto h
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	Fn9162(m, b+208, b+160, 268080, 3398424)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(aw)
	goto l
d:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	Fn9162(m, b+208, b+96, 277096, 3398496)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto n
o:
	h = base.I32_trunc_sat_f64_u(ay)
	goto p
e:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	Fn9162(m, b+208, b+48, 268080, 3398568)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var I, b, J, K, L, i, N, O, P, j, k, Q, l, n, o, R int32
	var p, q, S, T, U, f, V int32
	var e, r, s, W, X, Y, t, Z, aa, ab, ac, ad, ae, af, ag, u int64
	var v, ah, ai, aj, ak, al, am, w, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, c, x, g, y, d, z, h, A, B, C, D, E, F float64
	var G, H float64
	I = m.G0
	b = I - 2352
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	i = L + l1
	av = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = av
	r = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	aw = *(*float64)(unsafe.Add(a, uint32(l7)))
	s = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	Fn10157(m, b+240, b+176, 442360, 3788664)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Fn10157(m, b+224, b+160, 182800, 3788736)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if base.I32_wrap_i64(s) == 4 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if t&4294967295 == 4 {
		goto c
	}
	if s == 1 {
		c = aw
		goto g
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	Fn9067(m, b+2336, b+144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	c = ax
g:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
i:
	if t == 1 {
		l = b + 224
		goto j
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	Fn9067(m, b+2320, b+128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = b + 2320
j:
	d = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
l:
	C = base.F64_convert_i32_s(o & k)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 2
	D = float64(0)
	p = base.F64_gt(C, D)
	if p != 0 {
		goto n
	}
	E = D
o:
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = E
	if p != 0 {
		goto d
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto p
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn10004(m, l0, b+16, b)
	a = m.M
q:
	m.G0 = b + 2352
	return
a:
	return
d:
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	Fn10157(m, b+192, b+48, 135208, 3788808)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(w+-1) {
		goto r
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+192))
	H = float64(0)
	f = base.F64_gt(G, H) | base.F64_lt(G, H) ^ 1
f:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(f)
	goto e
s:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	q = Fn10149(m, b+80, b+64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 2
	if q == 1 {
		goto t
	}
	F = float64(0)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = F
	if q != 1 {
		goto e
	}
	goto d
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn9070(m, b+2336, 6, b+112, b+96)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	u = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = v
	if u != v {
		goto s
	}
	C = B
	goto m
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		j = 0
		goto v
	}
	x = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), x)), c)
	if base.F64_lt(g, float64(0)) != 0 {
		goto w
	}
	y = g
x:
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
v:
	k = j
	goto i
w:
	y = base.F64_add(g, x)
	goto x
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto y
	}
	z = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), z)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto z
	}
	A = h
A:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
y:
	o = n
	goto l
z:
	A = base.F64_add(h, z)
	goto A
n:
	E = float64(1)
	goto o
t:
	F = float64(1)
	goto u
r:
	if base.B2i32(w == 0) != 0 {
		f = 1
		goto f
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	U = Fn10003(m, b+32)
	a = m.M
	f = base.B2i32(U == 0)
	goto f
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto q
}
func Fn4980(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, K, L, c, d, N, o, O, p, f, P, q, r, g, h int32
	var Q, s, R, t, u, S, T, v, U, V, W, i, X int32
	var e, w, x, Y, Z, aa, ab, y, z, A, ac, ad, B, C, D, ae int64
	var af, ag, j, ah, ai, aj, ak, al, am, an, ao, k, E, F, ap, aq int64
	var G int64
	var ar, as, H, at, l, I, au, n, av, aw float64
	J = m.G0
	b = J - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+320)) < 131073 {
		goto d
	}
	Fn8678(m, b+320)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l1
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	o = c + N
	ar = *(*float64)(unsafe.Add(a, uint32(o)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ar
	w = int64(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	as = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	Fn9873(m, b+2368, b+192, b+176, b+160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	f = c + p
	y = int64(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	H = *(*float64)(unsafe.Add(a, uint32(f)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = H
	if y != 1 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = base.F64_add(H, float64(1))
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = c + q
	l = *(*float64)(unsafe.Add(a, uint32(r)+40))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(r)+48)))
	C = base.I64_extend_i32_u(g)
	if C&127 != 67 {
		t = q
		goto g
	}
	h = -32
h:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	if Q != base.I32_trunc_sat_f64_u(l) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40]))) = 0
i:
	s = h + 4
	if s != 0 {
		h = s
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	t = R
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = l
	u = c + t
	D = int64(*(*uint8)(unsafe.Add(a, uint32(u)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	I = *(*float64)(unsafe.Add(a, uint32(u)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = I
	if D != 72 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(I))))
	j = 1
	n = base.F64_convert_i32_u(S)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = n
	if g != 1 {
		goto l
	}
	if j != 1 {
		goto a
	}
	if base.F64_eq(l, n) != 0 {
		goto c
	}
a:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 2384
	return
b:
	return
f:
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = z
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	Fn9559(m, b+2368, b+144, b+128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	B = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = at
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto e
	}
	Fn10056(m, p)
	a = m.M
	goto e
j:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn9872(m, b+2368, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	au = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	j = ag
	n = au
	goto k
c:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	i = c + W
	av = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = av
	aw = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aw
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	E = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	F = int64(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	Fn9870(m, b+2368, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
l:
	v = base.I32_wrap_i64(j)
	if g&127 != 67 {
		goto m
	}
	if v&-129 == 67 {
		goto n
	}
m:
	if g != v {
		goto a
	}
	if g != 4 {
		goto o
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	U = Fn10146(m, b+96, b+80)
	a = m.M
	if U == 0 {
		goto c
	}
	goto a
n:
	al = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	V = Fn10130(m, b+64, b+48)
	a = m.M
	if V == 0 {
		goto a
	}
	goto c
o:
	if base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(n) {
		goto c
	}
	goto a
	goto a
}
func Fn5304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, B, C, D, n, E, F, G, o, p, c, H, q int32
	var I, J, r, s, d, K, t, L, N, e int32
	var f, O, P, Q, R, g, S, j, T, U, V, W, h, X, Y, Z int64
	var aa, u, ab, ac, v, ad, ae, af, ag, ah, ai, w, aj, ak, al, am int64
	var an int64
	var k, ao, l, i, x, ap, aq, ar, as, at float64
	y = m.G0
	b = y - 2304
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+240)) < 131073 {
		goto d
	}
	Fn8678(m, b+240)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Fn10157(m, b+224, b+144, 214592, 4554600)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	Fn10157(m, b+2288, b+128, 128032, 4554672)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if g == 0 {
		goto f
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	if g != 7 {
		j = g
		l = k
		goto e
	}
	if base.I32_trunc_sat_f64_u(k) != 0 {
		j = g
		l = k
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(l1)
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	n = D + l1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))))
	ao = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	j = S
	l = ao
e:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = l
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Fn5305(m, b+2288, l1, b+112, b+96)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = i
	if 1 < uint64(h+-1) {
		goto g
	}
	x = float64(0)
	if base.F64_gt(i, x)|base.F64_lt(i, x) != 1 {
		goto b
	}
h:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	r = 3
	Fn9120(m, b+208, r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	as = *(*float64)(unsafe.Add(a, uint32(b)+208))
	d = s + base.I32_trunc_sat_f64_u(as)
	K = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681506106302791680
	at = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = at
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = i
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(r)
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[41])))
	if t != 0 {
		goto i
	}
	L = Fn10115(m, 597016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(L)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	aj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	Fn9394(m, b+2288, b+64, 2350824, b+48)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = b + 208
c:
	am = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	m.G0 = b + 2304
	return
a:
	return
b:
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn10157(m, b+2288, b+32, 214592, 4557840)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	o = 3
	Fn9120(m, b+192, o)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+192))
	c = p + base.I32_trunc_sat_f64_u(aq)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ap
	H = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4693352519458357248
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(u)
	ar = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ar
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ac)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	if q != 0 {
		goto j
	}
	I = Fn10115(m, 596960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(I)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	ad = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	Fn9394(m, b+2288, b+16, 2350752, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = b + 192
	goto c
g:
	if h == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	F = Fn10003(m, b+80)
	a = m.M
	if F != 0 {
		goto h
	}
	goto b
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(q)
	e = b + 192
	goto c
i:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(t)
	e = b + 208
	goto c
}
func Fn5336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, e, i, d, k, l, A, B, C, D, f, E, F int32
	var g, G, H, I, J, K, L int32
	var c, n, o, h, p, q, N, O, P, Q, R, S, T, r, U, V int64
	var W, s, X, Y, t, Z, aa, ab, ac, ad, ae, af, j, ag, u, ah int64
	var ai, aj, ak, al int64
	var am, an, v, w, ao, ap, aq, ar, as float64
	x = m.G0
	b = x - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	i = Fn10114(m, l1, 1)
	a = m.M
	d = e + i
	am = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = am
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto f
	}
	Fn10056(m, i)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(k)
	l = e + k
	o = int64(*(*uint8)(unsafe.Add(a, uint32(l)+128)))
	an = *(*float64)(unsafe.Add(a, uint32(l)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = an
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	p = 4691800833673658368
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	Fn9933(m, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	Fn10157(m, b+352, b+128, 466240, 4229088)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(r+-1) {
		goto g
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+352))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto c
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	g = e + F
	aq = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aq
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(g)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	ar = *(*float64)(unsafe.Add(a, uint32(g)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ar
	t = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	Fn10157(m, b+272, b+80, 467768, 4229232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	Fn9878(m, b+336, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
	if j == 0 {
		goto i
	}
	if j != 7 {
		goto e
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(as) != 0 {
		goto e
	}
i:
	Fn10017(m, 42, 97192)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + D
	ao = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ao
	W = int64(*(*uint8)(unsafe.Add(a, uint32(f)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	ap = *(*float64)(unsafe.Add(a, uint32(f)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ap
	s = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn10157(m, b+272, b+96, 467784, 4229160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
g:
	if r == 0 {
		goto d
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	C = Fn10003(m, b+112)
	a = m.M
	if C == 0 {
		goto d
	}
	goto c
e:
	J = *(*int32)(unsafe.Add(a, _consts[16]))
	K = Fn10113(m, J+3836, i)
	a = m.M
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(K)
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn9898(m, l0, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.G0 = b + 2416
	return
}
func Fn5829(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, C, D, E, F, o, p int32
	var c, G, q, H, I, d int32
	var e, J, K, L, N, O, P, Q, R, S, T, r, U, V, W, X int64
	var Y, Z, f, h, aa, ab, g, i, ac, ad, ae, af, ag, ah, s, ai int64
	var aj, ak, al, am int64
	var an, ao, j, k, l, n, ap, aq, ar float64
	t = m.G0
	b = t - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	Fn10157(m, b+256, b+176, 97528, 5424360)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	x = Fn10129(m, b+160, 97848, 23)
	a = m.M
	if x != 0 {
		d = l1
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Fn10157(m, b+240, b+144, 97528, 5424432)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	z = Fn10129(m, b+128, 98552, 18)
	a = m.M
	if z != 0 {
		d = l1
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	Fn10157(m, b+208, b+112, 135208, 5424504)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	an = *(*float64)(unsafe.Add(a, uint32(b)+240))
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Fn10157(m, b+208, b+96, 135192, 5424576)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+208))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	Fn10157(m, b+208, b+80, 128032, 5424648)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if f == 0 {
		goto f
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if f != 7 {
		h = f
		k = j
		goto d
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		h = f
		k = j
		goto d
	}
f:
	h = 7
	k = float64(0)
d:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	Fn10157(m, b+208, b+64, 111736, 5424720)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if g == 0 {
		goto g
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if g != 7 {
		i = g
		n = l
		goto e
	}
	if base.I32_trunc_sat_f64_u(l) != 0 {
		i = g
		n = l
		goto e
	}
g:
	i = 7
	n = float64(0)
e:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	Fn10157(m, b+208, b+48, 135176, 5424792)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+208))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	Fn10157(m, b+208, b+32, 127048, 5424864)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+208))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	o = 7
	Fn9120(m, b+224, o)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+224))
	c = p + base.I32_trunc_sat_f64_u(ar)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(ae)
	G = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681508855081861120
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ao
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = n
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = ap
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = aq
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43])))
	if q != 0 {
		goto h
	}
	H = Fn10115(m, 709488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(H)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	ai = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	Fn9394(m, b+208, b+16, 2468760, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = b + 224
b:
	al = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	m.G0 = b + 2320
	return
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(q)
	d = b + 224
	goto b
}
func Fn5948(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, c, u, v, w, x, y, z, A, B, e int32
	var C, D, E, F, G, H, I, J int32
	var d, f, K, L, N, O, P, g, Q, h, R, S, T, U, V, i int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, j, k, ai, aj int64
	var ak, al, am, an int64
	var ao, ap, aq, l, n, o, ar, as float64
	p = m.G0
	b = p - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+368)) < 131073 {
		goto d
	}
	Fn8678(m, b+368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	c = t + l1
	ao = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ao
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	u = Fn10129(m, b+224, 265928, 1)
	a = m.M
	if u == s {
		goto g
	}
	Fn5927(m, b+320, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn5935(m, b+336, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	x = Fn10129(m, b+208, 7128, 1)
	a = m.M
	if x != 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	y = Fn10129(m, b+192, 210600, 1)
	a = m.M
	if y != 0 {
		goto b
	}
	ap = *(*float64)(unsafe.Add(a, uint32(c)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ap
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	Q = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	Fn10157(m, b+272, b+176, 569624, 4489008)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aq
	h = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	Fn9870(m, b+256, b+160, b+144, b+128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(i+-1) {
		goto h
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+256))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto b
	}
e:
	Fn5939(m, b+240, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	Fn10015(m, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	Fn5927(m, b+352, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	Fn5930(m, b+288, l1, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	Fn10015(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = o
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = base.I64_extend_i32_u(e)
	if e&127 != 67 {
		goto i
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if Y&4294967167 != 67 {
		goto c
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	Fn10122(m, b+272, b+64, b+48)
	a = m.M
j:
	as = *(*float64)(unsafe.Add(a, uint32(b)+272))
	j = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = as
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto f
	}
	Fn10056(m, l1)
	a = m.M
f:
	E = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4686878869871919104
	Fn10056(m, l1)
	a = m.M
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2416
	return
h:
	if i == 0 {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	B = Fn10003(m, b+112)
	a = m.M
	if B == 0 {
		goto e
	}
	goto b
c:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn9559(m, b+272, b+96, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto j
i:
	if e != 1 {
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if ad != 1 {
		goto c
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+336))
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_add(o, ar)
	goto f
}
func Fn6032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, s, t, u, e, v, f, w, g, c, x, h, y int32
	var z, A, B, C, D int32
	var d, E, F, G, H, I, J, i, K, j, L, N, O, k, P, Q int64
	var R, S, T, U, V, W, X, l, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, n, aj, ak, al, am, an, ao, ap, o int64
	var aq, ar, as, at, au float64
	p = m.G0
	b = p - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	Fn10157(m, b+320, b+240, 139696, 4852464)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	t = Fn10129(m, b+224, 102208, 10)
	a = m.M
	if t != 0 {
		e = l1
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	Fn10157(m, b+304, b+208, 594416, 4852536)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = b + 304
c:
	aq = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aq
	i = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	K = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	Fn10157(m, b+272, b+192, 128032, 4852608)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = L
	ar = *(*float64)(unsafe.Add(a, uint32(b)+320))
	f = 3
	Fn9120(m, b+272, f)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	as = *(*float64)(unsafe.Add(a, uint32(b)+304))
	c = g + base.I32_trunc_sat_f64_u(as)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	x = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4693366194634227712
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	if h != 0 {
		goto d
	}
	y = Fn10115(m, 645656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(y)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	Fn9394(m, b+272, b+176, 2398560, b+160)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Fn10157(m, b+272, b+144, 645224, 4852680)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = at
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	Fn9876(m, b+272, b+128, b+112, b+96, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	Fn10157(m, b+272, b+64, 435776, 4852752)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = au
	n = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	aj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn9876(m, b+272, b+48, b+32, b+16, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(a, uint32(l0))) = o
		m.G0 = b + 2400
		return
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto e
}
func Fn6073(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, L, N, o, d, c, O, g, j, P, p, q, r int32
	var s, Q, R, S, h, k, T, t, u, v, w, U, V, W int32
	var x, y, X, Y, z, A, e, B, i, C, Z, aa, ab, ac, D, E int64
	var f, F, l, ad, ae, af, ag, ah, ai, aj int64
	var G, H, n, ak, al float64
	I = m.G0
	b = I - 2368
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(y+-1) {
		goto i
	}
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 871880)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	z = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	Fn8869(m, b+272, b+144, b+128, b+112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if base.I32_wrap_i64(i) == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = n
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if i == 7 {
		goto k
	}
	c = o
l:
	if c == 0 {
		g = o
		goto m
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	g = O
m:
	if g == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[45])))
	if int32(uint32(j)>>16) != g {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	P = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	p = d + P
	q = j & 65535
	r = 3
	s = q << (uint(r) % 32)
	ak = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(p+s+j&65528)+8)) = ak
	*(*uint8)(unsafe.Add(a, uint32(p+q+s&524224))) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < uint32(r) {
		goto g
	}
	Fn10056(m, c)
	a = m.M
g:
	D = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	Fn8869(m, b+2352, b+64, b+48, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = n
	if c != 0 {
		goto n
	}
	h = 0
o:
	if h == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[46])))
	if int32(uint32(k)>>16) != h {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	t = d + T
	u = k & 65535
	v = 3
	w = u << (uint(v) % 32)
	al = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(t+w+k&65528)+8)) = al
	*(*uint8)(unsafe.Add(a, uint32(t+u+w&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(v) {
		goto b
	}
	Fn10056(m, c)
	a = m.M
b:
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	m.G0 = b + 2368
	return
i:
	if y == 0 {
		goto e
	}
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	L = Fn10003(m, b+160)
	a = m.M
	if L == 0 {
		goto e
	}
	goto d
j:
	Fn10017(m, 42, 96824)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c = base.I32_trunc_sat_f64_u(n)
	goto l
f:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn9166(m, b+2352, b+96, 469880, b+80, 5915328, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
n:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	h = S
	goto o
h:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn9166(m, b+2352, b+16, 592120, b, 5915400, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, b, r, s, t, i, u, v, w, x, y, z, A int32
	var e, g, f, j, B, C, D, E, F, G, H, I, J, K, c, L int64
	var N, O, P, Q, R, S, k, l, h, d, T, U, n, o, p, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag float64
	q = m.G0
	b = q - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	g = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	switch base.I32_wrap_i64(g) {
	case 0:
		goto d
	default:
	case 2:
		goto b
	}
	if g&4294967167 == 67 {
		goto b
	}
e:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	i = t + l1
	ag = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = ag
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	j = int64(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	B = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	Fn9870(m, b+512, b+224, b+208, b+192)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if E&4294967167 != 67 {
		goto f
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = G
g:
	J = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	Fn8818(m, b+480, b+160, b+144, b+128)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if O&4294967167 != 67 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Q
i:
	k = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	T = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 4692477308202647552
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	Fn10143(m, b+448, 5, b+304)
	a = m.M
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	p = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	V = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn9118(m, b+288, b+96, b+80, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Fn10015(m, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto j
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn10004(m, l0, b+16, b)
	a = m.M
k:
	m.G0 = b + 2592
	return
d:
	af = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(af) == 0 {
		goto b
	}
	if g&4294967167 != 67 {
		goto e
	}
	goto b
f:
	H = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	Fn9072(m, b+464, b+176)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	R = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	Fn9072(m, b+384, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto i
j:
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto k
}
func Fn6644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, g, d, c, A, k, B, C, D, E, F, G, H int32
	var l, I, J, K, L, N, O, P, Q int32
	var e, n, o, p, R, q, r, S, T, U, V, W, X, Y, Z, s int64
	var aa, ab, t, u, ac, ad, f, ae, h, af, ag, ah, ai, aj, ak, v int64
	var al, am, an, ao, w int64
	var ap, aq, ar, as, i, at, j, au float64
	x = m.G0
	b = x - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = g + d
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ap
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	aq = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aq
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	k = g + A
	ar = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ar
	p = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	R = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	Fn10157(m, b+272, b+208, 127168, 5581608)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Fn9876(m, b+224, b+192, b+176, b+160, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	Fn10157(m, b+224, b+128, 721928, 5581680)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	as = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = as
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn10157(m, b+224, b+112, 721928, 5581752)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn10157(m, b+256, b+96, 723760, 5581824)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	Fn10157(m, b+224, b+80, 137896, 5581896)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if f == 0 {
		goto f
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if f != 7 {
		h = f
		j = i
		goto c
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		h = f
		j = i
		goto c
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	l = g + H
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[47]))))
	at = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	h = ae
	j = at
c:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = j
	if base.I32_wrap_i64(s) == 0 {
		goto g
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	Fn9166(m, b+224, b+64, 137896, b+48, 5581968, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn10157(m, b+224, b+32, 721928, 5582040)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	au = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = au
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[16]))
	N = Fn10113(m, L+6212, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(N)
	if base.I32_wrap_i64(v) == K {
		goto h
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn9166(m, b+224, b+16, 244040, b, 5582544, 1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		w = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
		*(*int64)(unsafe.Add(a, uint32(l0))) = w
		m.G0 = b + 2352
		return
	}
a:
	return
h:
	Fn10017(m, 42, 96824)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6696(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var q, a, r, s, t, u, v, w, x, y, e, z, f, g, A, B int32
	var C, D, E, F, G, H, I, J int32
	var c, K, L, N, O, P, Q, R, S, T, U, h, V, W, i, j int64
	var k, l, n, X, Y, Z, aa, ab, ac, ad, ae, af, d, ag, ah, ai int64
	var aj, ak, al int64
	var o, p float64
	q = m.G0
	a = q - 2448
	m.G0 = a
	if 33030144 <= uint32(a+400) {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(r-(a+400)) < 131073 {
		goto b
	}
	Fn8678(m, a+400)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	K = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = L
	Fn10157(m, a+384, a+240, 268120, 6022680)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = O
	Fn10157(m, a+368, a+224, 319032, 6022752)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(a)+376))
	switch v + -11 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = U
	Fn10157(m, a+352, a+176, 293344, 6022824)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	o = *(*float64)(unsafe.Add(b, uint32(a)+352))
	h = *(*int64)(unsafe.Add(b, uint32(a)+360))
	if h != 1 {
		goto i
	}
	if base.F64_eq(o, float64(0)) != 0 {
		goto d
	}
e:
	e = 0
	z = *(*int32)(unsafe.Add(b, _consts[1]))
	f = Fn10106(m, e, 2)
	b = m.M
	g = z + f
	*(*int32)(unsafe.Add(b, uint32(g))) = e
	V = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = W
	Fn10157(m, a+288, a+160, 268120, 6022896)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = i
	Fn10157(m, a+288, a+144, 143416, 6022968)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = p
	k = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = l
	n = 72
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = k
	X = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = X
	Fn9212(m, a+288, a+128, a+112)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = p
	D = 0
	E = *(*int32)(unsafe.Add(b, _consts[16]))
	F = Fn10113(m, E+7936, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = base.F64_convert_i32_u(F)
	G = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if G == D {
		goto j
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Z
	Fn10157(m, a+304, a+96, 266656, 6023184)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = af
	Fn9870(m, a+320, a+80, a+64, a+48)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
f:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(l0))) = al
k:
	m.G0 = a + 2448
	return
a:
	return
g:
	R = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = S
	Fn8796(m, a+352, a+208)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
h:
	P = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Q
	Fn8760(m, a+352, a+192)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4607182418800017408
	goto k
i:
	if base.I32_wrap_i64(h) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		goto e
	}
	goto d
j:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d
	ag = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aj
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	Fn9195(m, a+320, a+32, a+16, a)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, A, B, C, D, g, E, k int32
	var i, h, l, F, G, H, I, J, n, o, p, K, L, N, O, P int64
	var Q, R, S, T, q, c, r, U, V, W, X, Y, s, t, u, j int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, d int64
	var v, aj, w, e, ak, al, am, f float64
	x = m.G0
	b = x - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+320)) < 131073 {
		goto d
	}
	Fn8678(m, b+320)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	v = float64(0)
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l == h {
		c = i
		e = v
		goto e
	}
	if l != 7 {
		goto f
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aj) == 0 {
		c = i
		e = v
		goto e
	}
f:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if F&4294967167 != 67 {
		goto g
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
h:
	n = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4692461915039858688
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4672774884466622464
	Fn10143(m, b+272, 3, b+208)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if K&4294967167 != 67 {
		goto i
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn10122(m, b+256, b+96, b+80)
	a = m.M
j:
	w = *(*float64)(unsafe.Add(a, uint32(b)+256))
	q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = w
	c = q
	e = w
e:
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		d = c
		f = e
		goto b
	}
	if r != 7 {
		goto k
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ak) == 0 {
		d = c
		f = e
		goto b
	}
k:
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if U&4294967167 != 67 {
		goto l
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W
m:
	s = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4692461502722998272
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4692461777600905216
	Fn10143(m, b+256, 3, b+160)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	if c&4294967167 != 67 {
		goto n
	}
	if j&4294967167 != 67 {
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn10122(m, b+256, b+16, b)
	a = m.M
o:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	am = *(*float64)(unsafe.Add(a, uint32(b)+256))
	d = ai
	f = am
b:
	if d&-129 != 67 {
		goto p
	}
	g = -32
q:
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	if E != base.I32_trunc_sat_f64_u(f) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40]))) = 0
r:
	k = g + 4
	if k != 0 {
		g = k
		goto q
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2368
	return
a:
	return
g:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	Fn9072(m, b+256, b+144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto h
i:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	Fn9559(m, b+256, b+128, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto j
l:
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Fn9072(m, b+256, b+64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto m
c:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn9559(m, b+256, b+48, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto o
n:
	if c != 1 {
		goto c
	}
	if j != 1 {
		goto c
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+272))
	d = 1
	f = base.F64_add(e, al)
	goto b
}
func Fn6788(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, x, y, z, A, B, C, D, E, F, G, i, H int32
	var I, f int32
	var c, J, K, L, N, O, P, Q, R, S, T, U, V, W, j, X int64
	var Y, g, Z, aa, ab, ac, ad, k, l, n, ae, af, h, ag, ah int64
	var d, o, p, q, r, ai, s, e, t float64
	u = m.G0
	b = u - 2320
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	Fn10157(m, b+240, b+176, 97528, 2963328)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	y = Fn10129(m, b+160, 102696, 19)
	a = m.M
	if y == 0 {
		d = float64(0)
		goto g
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Fn10157(m, b+224, b+144, 133880, 2963400)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	Fn10157(m, l0, b+128, 97528, 2963472)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	B = Fn10129(m, b+112, 137248, 7)
	a = m.M
	d = base.F64_convert_i32_s(B)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = d
	o = float64(0)
	if base.F64_gt(d, o)|base.F64_lt(d, o) != 1 {
		goto h
	}
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+2304, b+96, 133880, 2963544)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	j = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Fn10157(m, b+208, b+80, 3152, 2963616)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 2
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if Y&4294967167 == 67 {
		goto i
	}
	p = float64(0)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = p
h:
	g = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	if 1 < uint64(g+-1) {
		goto k
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+224))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto d
	}
b:
	m.G0 = b + 2320
	return
a:
	return
i:
	p = float64(1)
	goto j
d:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	Fn10157(m, b+2304, b+48, 133880, 2963688)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	Fn10157(m, b+192, b+32, 207456, 2963760)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if base.B2i32(n == 0) == 0 {
		goto l
	}
	e = float64(0)
e:
	t = float64(0)
	f = base.F64_gt(e, t) | base.F64_lt(e, t) ^ 1
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	goto b
k:
	if g == 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	E = Fn10003(m, b+64)
	a = m.M
	if E == 0 {
		goto b
	}
	goto d
m:
	if base.B2i32(h == 0) == 0 {
		goto n
	}
	f = 1
	goto f
l:
	ai = *(*float64)(unsafe.Add(a, uint32(b)+192))
	i = base.B2i32(n != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ai) != 0)
	if i == 0 {
		e = base.F64_convert_i32_u(i)
		goto e
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	Fn10157(m, b+2304, b+16, 244688, 2963832)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = s
	if 1 < uint64(h+-1) {
		goto m
	}
	e = s
	goto e
n:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	I = Fn10003(m, b)
	a = m.M
	f = base.B2i32(I == 0)
	goto f
}
func Fn7087(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, o, c, f, L, g, j, N, p, q, r, O, P int32
	var s, k, Q, R, e, t, h, S, i, l, T, u, v, w, U, V int32
	var W, n int32
	var d, X, Y, Z, aa, x, y, z, A, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, B, C, D, an, ao int64
	var ap, aq, E, F, ar, as, G, H float64
	I = m.G0
	b = I - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X == 7 {
		goto h
	}
	f = o
i:
	if f == 0 {
		g = o
		goto j
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = L
j:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[49])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + N
	q = j & 65535
	r = q << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	aq = *(*float64)(unsafe.Add(a, uint32(p+r+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = aq
k:
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	Fn10157(m, b+192, b+112, 97528, 3079968)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l2)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if A != 1 {
		goto l
	}
	e = base.B2i32(z == 1) & base.F64_eq(F, E)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(e)
	if e == 0 {
		goto e
	}
	t = 0
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aj == 7 {
		goto m
	}
	h = t
n:
	if h == 0 {
		i = t
		goto o
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = S
o:
	if i == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[50])))
	if int32(uint32(l)>>16) != i {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	u = c + T
	v = l & 65535
	w = v << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	as = *(*float64)(unsafe.Add(a, uint32(u+w+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = as
p:
	B = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	Fn10157(m, b+160, b+16, 263592, 3080112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(D+-1) {
		goto q
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+160))
	H = float64(0)
	n = base.F64_gt(G, H) | base.F64_lt(G, H) ^ 1
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
e:
	m.G0 = b + 2272
	return
a:
	return
h:
	f = base.I32_trunc_sat_f64_u(ap)
	goto i
d:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	Fn9162(m, b+144, b+128, 245536, 3079896)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto k
l:
	s = base.I32_wrap_i64(z)
	k = base.I32_wrap_i64(A)
	if k&-129 != 67 {
		goto r
	}
	if s&-129 == 67 {
		ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
		ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
		ad = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
		ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
		Q = Fn10130(m, b+64, b+48)
		a = m.M
		e = Q
		goto b
	}
r:
	if k != s {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto e
	}
	if k == 4 {
		af = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
		ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
		ah = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
		R = Fn10146(m, b+96, b+80)
		a = m.M
		e = base.B2i32(R == 0)
		goto b
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(F) == base.I32_trunc_sat_f64_u(E))
	goto b
m:
	h = base.I32_trunc_sat_f64_u(ar)
	goto n
f:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	Fn9162(m, b+144, b+32, 245536, 3080040)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto p
q:
	if base.B2i32(D == 0) != 0 {
		n = 1
		goto g
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	W = Fn10003(m, b)
	a = m.M
	n = base.B2i32(W == 0)
	goto g
}
func Fn7413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, e, c, y, l, z, n, A, B, h, C, i, o int32
	var d, D, p, E, F, G int32
	var f, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var q, r, j, s, X, Y, Z, aa, ab, t, ac, ad, ae, g, af, ag int64
	var ah, ai, aj, ak, al, am int64
	var an, ao, ap, aq, ar, k, u, as float64
	v = m.G0
	b = v - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = e + l1
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	l = e + y
	J = int64(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = J
	an = *(*float64)(unsafe.Add(a, uint32(l)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = an
	ao = *(*float64)(unsafe.Add(a, uint32(c)+8))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ao
	ap = *(*float64)(unsafe.Add(a, uint32(c)+24))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(c)+40))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aq
	if n&127 != 67 {
		goto d
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
e:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if S&4294967167 != 67 {
		goto f
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = U
g:
	q = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4664559333583880192
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	Fn10143(m, b+2432, 5, b+192)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	k = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto h
	}
	u = float64(0)
	i = base.F64_gt(k, u) | base.F64_lt(k, u)
c:
	o = 3
	Fn9120(m, b+288, o)
	a = m.M
	as = *(*float64)(unsafe.Add(a, uint32(b)+288))
	d = e + base.I32_trunc_sat_f64_u(as)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(z)
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ap
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ar
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_s(i)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	if p != 0 {
		goto i
	}
	E = Fn10115(m, 504128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(E)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	Fn9394(m, b+2432, b+96, 2306688, b+80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
j:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	af = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		m.G0 = b + 2448
		return
	}
a:
	return
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Fn9072(m, b+272, b+144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
f:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	Fn9072(m, b+2432, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto g
h:
	if h&255 == 0 {
		i = 0
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	C = Fn10003(m, b+112)
	a = m.M
	i = C
	goto c
i:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(p)
	goto j
}
func Fn7441(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var o, a, p, q, r, s, t, u, v, w, x, y, z, A, e, B int32
	var C int32
	var c, D, E, F, G, H, I, f, J, K, d, g, h, L, N, i int64
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, al int64
	var j, k, l, n float64
	o = m.G0
	a = o - 2496
	m.G0 = a
	if 33030144 <= uint32(a+448) {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(p-(a+448)) < 131073 {
		goto d
	}
	Fn8678(m, a+448)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	D = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = E
	Fn10157(m, a+432, a+272, 104176, 5394480)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = I
	Fn9881(m, l0, a+256, a+240)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	if 1 < uint64(f+-1) {
		goto g
	}
	j = *(*float64)(unsafe.Add(b, uint32(l0)))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto e
	}
b:
	m.G0 = a + 2496
	return
a:
	return
e:
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d
	h = 4693433471001952256
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	Fn9329(m, a+416, a+208, a+192)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = N
	Fn8778(m, a+288, a+176)
	b = m.M
	i = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if 1 < uint64(i+-1) {
		goto h
	}
	l = *(*float64)(unsafe.Add(b, uint32(a)+288))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto c
	}
f:
	ac = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ad
	Fn10157(m, a+384, a+48, 214592, 5394768)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = af
	e = 368
	Fn10157(m, a+e, a+32, e, 5394840)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a))) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aj
	Fn8800(m, a+400, a+16, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(l0))) = al
	goto b
g:
	if f == 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = K
	t = Fn10003(m, a+224)
	b = m.M
	if t == 0 {
		goto b
	}
	goto e
c:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = R
	Fn10157(m, a+368, a+144, 97168, 5394552)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = T
	Fn10157(m, a+352, a+128, 214592, 5394624)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = V
	Fn10157(m, a+336, a+112, 368, 5394696)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ab
	Fn9870(m, a+400, a+96, a+80, a+64)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto i
h:
	if i == 0 {
		goto f
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = P
	v = Fn10003(m, a+160)
	b = m.M
	if v == 0 {
		goto f
	}
	goto c
	goto c
}
func Fn7447(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var u, a, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var c, J, K, L, N, O, P, Q, R, e, S, T, U, V, f, g int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, d, ag, ah, ai, aj, ak int64
	var h, i, j, k, l, n, o, p int64
	var q, r, s, t float64
	u = m.G0
	a = u - 2464
	m.G0 = a
	if 33030144 <= uint32(a+416) {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(v-(a+416)) < 131073 {
		goto e
	}
	Fn8678(m, a+416)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	J = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = K
	Fn10157(m, a+400, a+256, 428544, 5399232)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = N
	Fn10157(m, a+384, a+240, 98880, 5399304)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = R
	Fn9881(m, a+368, a+224, a+208)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+376))
	if 1 < uint64(e+-1) {
		goto g
	}
	q = *(*float64)(unsafe.Add(b, uint32(a)+368))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto f
	}
b:
	d = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d
	ag = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ag
	if 1 < uint64(d+-1) {
		goto h
	}
	s = *(*float64)(unsafe.Add(b, uint32(a)+368))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto c
	}
d:
	m.G0 = a + 2464
	return
a:
	return
f:
	U = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = V
	Fn10157(m, l0, a+176, 428544, 5399376)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = f
	g = 4683614969604866048
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = g
	W = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	Fn9900(m, a+352, a+160, a+144)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Z
	Fn10157(m, a+336, a+128, 101728, 5399448)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ad
	Fn9881(m, a+304, a+112, a+96)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = af
	goto b
g:
	if e == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = T
	A = Fn10003(m, a+192)
	b = m.M
	if A == 0 {
		goto b
	}
	goto f
c:
	aj = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ak
	Fn10157(m, a+304, a+64, 428544, 5399520)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = i
	j = 4683614969604866048
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = h
	Fn9900(m, a+304, a+48, a+32)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = n
	o = 4694307651465510912
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = p
	*(*int64)(unsafe.Add(b, uint32(a))) = o
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	Fn7449(m, l0, a+16, a)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
h:
	if d == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ai
	F = Fn10003(m, a+80)
	b = m.M
	if F == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn7476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, q, c, r, e, I, f, j, J, s, t, u, K int32
	var L, N, v, g, O, h, k, P, w, x, y, Q, R, S, T int32
	var d, U, V, W, X, Y, z, A, i, Z, aa, B, ab, ac, ad, ae int64
	var af, ag, l, ah, n, ai, aj, ak, al, am, an, ao, o, ap, aq, ar int64
	var as, at, au int64
	var av, aw, ax, C, D, ay, az, E, aA, aB, p float64
	F = m.G0
	b = F - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	r = c + l1
	U = int64(*(*uint8)(unsafe.Add(a, uint32(r)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	av = *(*float64)(unsafe.Add(a, uint32(r)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = av
	aw = *(*float64)(unsafe.Add(a, uint32(l3)))
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if V == 7 {
		goto h
	}
	e = q
i:
	if e == 0 {
		f = q
		goto j
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = I
j:
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[52])))
	if int32(uint32(j)>>16) != f {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	s = c + J
	t = j & 65535
	u = t << 3
	W = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	ax = *(*float64)(unsafe.Add(a, uint32(s+u+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ax
k:
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = A
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	Fn9870(m, b+240, b+144, b+128, b+112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(B+-1) {
		goto l
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+240))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto e
	}
b:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto m
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn10004(m, l0, b+16, b)
	a = m.M
n:
	m.G0 = b + 2336
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aw)
	goto i
d:
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Fn9162(m, b+192, b+160, 214592, 3681816)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
e:
	v = 0
	ay = *(*float64)(unsafe.Add(a, uint32(l3)))
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ad == 7 {
		goto o
	}
	g = v
p:
	if g == 0 {
		h = v
		goto q
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = O
q:
	if h == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[53])))
	if int32(uint32(k)>>16) != h {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + P
	x = k & 65535
	y = x << 3
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	az = *(*float64)(unsafe.Add(a, uint32(w+y+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = az
r:
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	ah = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	E = float64(0)
	n = 0
	if l == n {
		o = n
		p = E
		goto g
	}
	if l != 7 {
		goto s
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(aA) == 0 {
		o = n
		p = E
		goto g
	}
s:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	Fn10157(m, b+208, b+64, 106120, 3681960)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	Fn9881(m, b+192, b+48, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+200))
	aB = *(*float64)(unsafe.Add(a, uint32(b)+192))
	o = ao
	p = aB
g:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = p
	goto b
l:
	if B == 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	N = Fn10003(m, b+96)
	a = m.M
	if N == 0 {
		goto b
	}
	goto e
o:
	g = base.I32_trunc_sat_f64_u(ay)
	goto p
f:
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn9162(m, b+192, b+80, 428544, 3681888)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto r
m:
	at = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto n
}
func Fn7621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, w, x, y, f, z, A, B, C, D, E, F, G, H int32
	var g, h, I, e, J, K, L, N, i, O, P, j, Q, R, k, c int64
	var S, T, U, V, W, X, Y, Z, aa, l, ab, n, o, p, q, d int64
	var r, ac, ad, ae, af, s int64
	var ag, t, u, ah, ai, aj float64
	v = m.G0
	b = v - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+480)) < 131073 {
		goto d
	}
	Fn8678(m, b+480)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	f = y + l1
	ag = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ag
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	I = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	Fn10157(m, b+448, b+224, 6328, 2873688)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	J = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	Fn9870(m, b+416, b+208, b+192, b+176)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(i+-1) {
		goto f
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+416))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) != 1 {
		goto b
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto h
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
i:
	m.G0 = b + 2528
	return
a:
	return
b:
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if j == 0 {
		goto c
	}
	if j != 7 {
		goto j
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		goto c
	}
j:
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn10157(m, b+432, b+144, 97528, 2873760)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if k == 0 {
		goto c
	}
	if k != 7 {
		goto e
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(ai) != 0 {
		goto e
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	Fn8818(m, b+384, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = V
e:
	W = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if W&4294967167 != 67 {
		goto k
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
l:
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 4683926956029247488
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	aj = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4686017402511556608
	Fn10143(m, b+384, 3, b+304)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	p = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	Fn9125(m, b+288, b+64, b+48, b+32, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	Fn10015(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if i == 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	B = Fn10003(m, b+160)
	a = m.M
	if B != 0 {
		goto g
	}
	goto b
k:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	Fn9072(m, b+384, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto l
h:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto i
}
func Fn7637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var v, b, w, x, y, i, z, e, g, A, c, j, B, C, D, E int32
	var F, G, H, I, J, K, L int32
	var d, k, N, O, P, Q, R, S, T, l, U, V, W, X, Y, Z int64
	var aa, ab, n, o, p, q, ac, h, r, s, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, t, u, f float64
	v = m.G0
	b = v - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+432)) < 131073 {
		goto c
	}
	Fn8678(m, b+432)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	i = y + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	ax = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	Fn10157(m, b+400, b+264, 6328, 4260912)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	e = b + 304
	g = b + 248
	A = m.G0
	c = A - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if j == 6 {
		goto h
	}
	if j != 33 {
		goto i
	}
	Q = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	Fn8721(m, c+32, c+16)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	l = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(l+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+304))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*float64)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(ay))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[54]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(D)>>4) & 1)
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+384, 4)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	Fn10157(m, b+368, b+216, 376, 4260984)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	Fn9306(m, b+288, b+200, b+184)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = n + -1
	if 3 < uint64(o) {
		goto b
	}
	switch base.I32_wrap_i64(o) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	p = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(p) {
		goto l
	}
	q = p
m:
	h = q
g:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	r = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	Fn9895(m, b+352, b+168, b+152, b+136, 1, b+280)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	Fn10157(m, b+336, b+120, 470640, 4261056)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	Fn9933(m, b+320, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto n
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	Fn10004(m, l0, b+24, b+8)
	a = m.M
o:
	m.G0 = b + 2480
	return
j:
	if l == 0 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	E = Fn10003(m, b+232)
	a = m.M
	if E == 0 {
		goto f
	}
	goto e
b:
	h = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
k:
	if base.F64_ge(f, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	ac = Fn9997(m, f)
	a = m.M
	h = ac
	goto g
l:
	q = 9221120237041090560
	goto m
n:
	av = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto o
}
func Fn7672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, j, d, e, w, f, g, x, k, l, n, y, z int32
	var A, B, C, D, E, F, G int32
	var c, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, o, p, h, q, ag, ah, i int64
	var r, ai, aj, ak, al, am, an, ao, ap, s int64
	var aq, ar float64
	t = m.G0
	b = t - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H == 7 {
		goto d
	}
	e = j
e:
	if e == 0 {
		f = j
		goto f
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = w
f:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[55])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	k = d + x
	l = g & 65535
	n = l << 3
	I = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	ar = *(*float64)(unsafe.Add(a, uint32(k+n+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ar
g:
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Fn10157(m, b+336, b+128, 137896, 3914376)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if Q&4294967167 != 67 {
		goto h
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
i:
	V = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B != 9 {
		goto j
	}
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn8798(m, b+304, b+80)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
k:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if ab&4294967167 != 67 {
		goto l
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
m:
	o = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	q = 4683504468686274560
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	Fn10143(m, b+272, 5, b+176)
	a = m.M
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn9876(m, b+256, b+48, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G == 0 {
		goto n
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
o:
	m.G0 = b + 2416
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(aq)
	goto e
c:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	Fn9162(m, b+256, b+144, 444072, 3914304)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
h:
	T = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	Fn9072(m, b+256, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
j:
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn10157(m, b+304, b+96, 46304, 3914448)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto k
l:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	Fn9072(m, b+256, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto m
n:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto o
}
func Fn7709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, b, B, C, D, c, d, n, E, o, e, F, G, f, H, I int32
	var g, J, K, h, L, N int32
	var p, O, P, Q, q, i, r, R, S, T, U, s, j, t, V, W int64
	var X, Y, u, k, v, Z, aa, ab, ac, ad, ae, w, l, x, af, ag int64
	var ah, ai, aj, ak, al, am int64
	var y, z, an, ao, ap, aq, ar, as, at, au, av float64
	A = m.G0
	b = A - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(p+-1) {
		goto e
	}
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto b
	}
d:
	Fn10017(m, 42, 886976)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l1
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if E != 0 {
		goto f
	}
	o = c + n
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = Q
	an = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(l5))) = an
f:
	e = c + n
	ao = *(*float64)(unsafe.Add(a, uint32(e)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ao
	q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	ap = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	R = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	U = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	Fn9876(m, b+352, b+272, b+256, b+240, b+224)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	f = c + G
	aq = *(*float64)(unsafe.Add(a, uint32(f)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aq
	s = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	t = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[60]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	ar = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Fn9876(m, b+352, b+208, b+192, b+176, b+160)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	g = c + I
	as = *(*float64)(unsafe.Add(a, uint32(g)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = as
	u = int64(*(*uint8)(unsafe.Add(a, uint32(g)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	v = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	at = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	ac = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	Fn9933(m, b+352, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	h = c + K
	au = *(*float64)(unsafe.Add(a, uint32(h)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = au
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[60]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	av = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	af = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	Fn9933(m, b+352, b+64, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	m.G0 = b + 2464
	return
e:
	if p == 0 {
		goto d
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	D = Fn10003(m, b+288)
	a = m.M
	if D == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn7794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, B, C, D, i, d, E, e, c, F, j, f, G, k, H int32
	var I, J, K, L, N, O, l, n, P, o, p, Q, R int32
	var q, S, T, r, U, V, W, s, t, X, Y, Z, aa, ab, ac, ad int64
	var ae, u, af, ag, ah, v, g, ai, w, x, h, aj, y, z int64
	var ak, al, am, an, ao, ap float64
	_ = D
	A = m.G0
	b = A - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	D = 0
	i = *(*int32)(unsafe.Add(a, _consts[16]))
	d = Fn10114(m, l1, 3)
	a = m.M
	E = Fn10113(m, i+4287, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + e
	F = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(E)
	Fn10056(m, d)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	j = 2
	Fn9120(m, b+304, j)
	a = m.M
	ak = *(*float64)(unsafe.Add(a, uint32(b)+304))
	f = e + base.I32_trunc_sat_f64_u(ak)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(G)
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	if k != 0 {
		goto c
	}
	H = Fn10115(m, 490144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(H)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	Fn9394(m, b+256, b+192, 2299560, b+176)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	t = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	Fn9304(m, b+256, b+160, b+144, b+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn10113(m, i+4288, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(K)
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L == 0 {
		goto e
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	Fn9166(m, b+320, b+112, 490168, b+96, 4373736, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	al = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = al
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn9166(m, b+256, b+80, 490192, b+64, 4373808, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(l)
	n = e + l
	v = int64(*(*uint8)(unsafe.Add(a, uint32(n)+2928)))
	am = *(*float64)(unsafe.Add(a, uint32(n)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	ai = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn9881(m, b+256, b+48, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+256))
	w = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = an
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(o)
	p = e + o
	x = int64(*(*uint8)(unsafe.Add(a, uint32(p)+3104)))
	ao = *(*float64)(unsafe.Add(a, uint32(p)+3096))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	aj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	Fn9881(m, b+256, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+256))
	y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ap
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2384
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(k)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7805(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, L, N, o, d, c, O, g, j, P, p, q, r int32
	var s, Q, R, S, h, k, T, t, u, v, w, U, V, W int32
	var x, y, X, Y, z, A, e, B, i, C, Z, aa, ab, ac, D, E int64
	var f, F, l, ad, ae, af, ag, ah, ai, aj int64
	var G, H, n, ak, al float64
	I = m.G0
	b = I - 2368
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(y+-1) {
		goto i
	}
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 835296)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	z = 4680779329116831744
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	Fn9127(m, b+272, b+144, b+128, b+112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if base.I32_wrap_i64(i) == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = n
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if i == 7 {
		goto k
	}
	c = o
l:
	if c == 0 {
		g = o
		goto m
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	g = O
m:
	if g == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[63])))
	if int32(uint32(j)>>16) != g {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	P = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	p = d + P
	q = j & 65535
	r = 3
	s = q << (uint(r) % 32)
	ak = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(p+s+j&65528)+8)) = ak
	*(*uint8)(unsafe.Add(a, uint32(p+q+s&524224))) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < uint32(r) {
		goto g
	}
	Fn10056(m, c)
	a = m.M
g:
	D = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	Fn9121(m, b+2352, b+64, b+48, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = n
	if c != 0 {
		goto n
	}
	h = 0
o:
	if h == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[64])))
	if int32(uint32(k)>>16) != h {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	t = d + T
	u = k & 65535
	v = 3
	w = u << (uint(v) % 32)
	al = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(t+w+k&65528)+8)) = al
	*(*uint8)(unsafe.Add(a, uint32(t+u+w&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(v) {
		goto b
	}
	Fn10056(m, c)
	a = m.M
b:
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	m.G0 = b + 2368
	return
i:
	if y == 0 {
		goto e
	}
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	L = Fn10003(m, b+160)
	a = m.M
	if L == 0 {
		goto e
	}
	goto d
j:
	Fn10017(m, 42, 96824)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c = base.I32_trunc_sat_f64_u(n)
	goto l
f:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn9166(m, b+2352, b+96, 440760, b+80, 5776080, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
n:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	h = S
	goto o
h:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn9166(m, b+2352, b+16, 726568, b, 5776152, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7823(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, E, h, F, k, G, H, I, J, l, K, n, d, o int32
	var e, L, f, i, N, p, q, r, O, P int32
	var c, Q, R, S, T, U, j, s, g, t, u, V, W, v, w, X int64
	var Y, Z, aa, ab, ac, ad, ae, af, ag, x, ah, ai, y, aj, ak, al int64
	var z, A, am, an, ao, ap, aq, ar int64
	var as, B, at float64
	C = m.G0
	b = C - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = base.I32_wrap_i64(Q)
	if uint32(h+-80) < 12 {
		g = c
		goto b
	}
	if h == 72 {
		g = 0
		goto b
	}
	if h == 195 {
		g = 0
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	Fn9115(m, b+352, b+208)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	Fn10116(m, b+192)
	a = m.M
	as = *(*float64)(unsafe.Add(a, uint32(b)+352))
	k = base.I32_trunc_sat_f64_u(as)
	j = *(*int64)(unsafe.Add(a, uint32(b)+360))
	s = j & 4294967295
	if s != 0 {
		goto d
	}
	if k != 0 {
		goto d
	}
	g = j
b:
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn9878(m, b+320, b+144, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	w = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	Fn9878(m, b+304, b+112, b+96)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = 0
	x = g
g:
	if x != 0 {
		goto h
	}
	if l == 0 {
		goto i
	}
h:
	Fn10117(m)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	Fn9116(m, b+224, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
i:
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	o = d + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	B = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = B
	if y == 7 {
		goto j
	}
	e = n
k:
	if e == 0 {
		f = n
		goto l
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = L
l:
	if f == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[65])))
	if int32(uint32(i)>>16) != f {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	p = d + N
	q = i & 65535
	r = q << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	at = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = at
f:
	z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		m.G0 = b + 2416
		return
	}
a:
	return
d:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	Fn9207(m, b+320, b+176)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	Fn9207(m, b+304, b+160)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = base.B2i32(s == 0) | base.B2i32(k != 0)
	x = j
	goto g
j:
	e = base.I32_trunc_sat_f64_u(B)
	goto k
e:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	Fn9162(m, b+224, b+64, 245448, 3014520)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn8448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, t, u, v, f, g, c, h, w, x, y, z, A int32
	var B, C, D, E int32
	var e, F, G, H, I, J, K, i, j, k, d, l, L, N, O, P int64
	var Q, R, n, S, T, U, V, W, X, Y, o, p, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as float64
	q = m.G0
	b = q - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+400)) < 131073 {
		goto b
	}
	Fn8678(m, b+400)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	Fn10157(m, b+384, b+256, 130624, 6125496)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	Fn9900(m, l0, b+240, b+224)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		goto d
	}
	if i != 7 {
		goto c
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(ap) != 0 {
		goto c
	}
d:
	j = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	Fn9121(m, b+336, b+128, b+112, b+96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	f = 2
	Fn9120(m, b+352, f)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+352))
	c = g + base.I32_trunc_sat_f64_u(aq)
	ar = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ar
	Q = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Q)
	as = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = as
	R = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(R)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	if h != 0 {
		goto e
	}
	w = Fn10115(m, 896280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	S = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	Fn9394(m, b+336, b+80, 2614416, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Fn10157(m, b+336, b+48, 130624, 6125568)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn9901(m, b+336, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	m.G0 = b + 2448
	return
a:
	return
h:
	Fn10017(m, 42, 96824)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	Fn10157(m, b+368, b+208, 896072, 6125640)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	Fn8449(m, b+352, b, b+192, b+176)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if C == 0 {
		goto h
	}
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	Fn9166(m, b+336, b+160, 896072, b+144, 6125712, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto f
}
func Fn8496(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, H, k, c, l, I, J, d, K, L, N, O, P int32
	var n, o, Q, R, p, e, q, S, T, f int32
	var h, U, r, V, W, X, Y, Z, aa, ab, ac, s, t, ad, ae, af int64
	var ag, u, v, w, ah, ai, x, aj, ak, al, am, an, ao, ap, aq int64
	var i, y, ar, z, A, B, C, j, D, g float64
	E = m.G0
	b = E - 2336
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+272)) < 131073 {
		goto e
	}
	Fn8678(m, b+272)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if U&4294967167 != 67 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	k = H + l1
	i = *(*float64)(unsafe.Add(a, uint32(k)+8))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = i
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	if c != 1 {
		goto h
	}
	d = base.B2i32(r == 1) & base.F64_eq(i, y)
b:
	g = base.F64_convert_i32_s(d)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2336
	return
a:
	return
g:
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	t = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	Fn9878(m, b+256, b+192, b+176)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if L != 72 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+256))
	O = *(*int32)(unsafe.Add(a, uint32(N+base.I32_trunc_sat_f64_u(ar))))
	A = base.F64_convert_i32_u(O)
j:
	n = base.F64_eq(A, float64(0))
	if n != 0 {
		goto f
	}
	if n != 0 {
		goto k
	}
	B = float64(0)
l:
	g = B
	goto c
h:
	l = base.I32_wrap_i64(r)
	if c&127 != 67 {
		goto m
	}
	if l&-129 == 67 {
		V = *(*int64)(unsafe.Add(a, uint32(b)+2328))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
		W = *(*int64)(unsafe.Add(a, uint32(b)+2320))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
		X = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b))) = X
		Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
		I = Fn10130(m, b+16, b)
		a = m.M
		d = I
		goto b
	}
m:
	if c != l {
		d = 0
		goto b
	}
	if c == 4 {
		Z = *(*int64)(unsafe.Add(a, uint32(b)+2328))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
		aa = *(*int64)(unsafe.Add(a, uint32(b)+2320))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
		ab = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
		ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
		J = Fn10146(m, b+48, b+32)
		a = m.M
		d = base.B2i32(J == 0)
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(y))
	goto b
f:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	Fn9878(m, b+224, b+144, b+128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	p = R + l1
	j = *(*float64)(unsafe.Add(a, uint32(p)+8))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = j
	D = *(*float64)(unsafe.Add(a, uint32(b)+224))
	x = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if x != 1 {
		goto n
	}
	f = base.B2i32(e == 1) & base.F64_eq(D, j)
d:
	g = base.F64_convert_i32_s(f)
	goto c
o:
	if base.I32_wrap_i64(u) != 1 {
		g = float64(0)
		goto c
	}
	o = base.I32_trunc_sat_f64_u(z)
	if o == 0 {
		goto f
	}
	if o != 0 {
		goto p
	}
	C = float64(1)
q:
	g = C
	goto c
i:
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	Fn9872(m, b+2320, b+160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	u = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if u != 1 {
		goto o
	}
	A = z
	goto j
k:
	B = float64(1)
	goto l
p:
	C = float64(0)
	goto q
n:
	q = base.I32_wrap_i64(x)
	if q&-129 != 67 {
		goto r
	}
	if e&127 == 67 {
		aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
		ak = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
		al = *(*int64)(unsafe.Add(a, uint32(b)+2320))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
		am = *(*int64)(unsafe.Add(a, uint32(b)+2328))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
		S = Fn10130(m, b+80, b+64)
		a = m.M
		f = S
		goto d
	}
r:
	if q != e {
		f = 0
		goto d
	}
	if e == 4 {
		an = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
		ao = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
		ap = *(*int64)(unsafe.Add(a, uint32(b)+2320))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
		aq = *(*int64)(unsafe.Add(a, uint32(b)+2328))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
		T = Fn10146(m, b+112, b+96)
		a = m.M
		f = base.B2i32(T == 0)
		goto d
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(D) == base.I32_trunc_sat_f64_u(j))
	goto d
}
func Fn8607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, d, o, p, q, r, s, t, u, v, w, x int32
	var c, e, y, z, f, A, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, g int64
	var ar, h, i float64
	j = m.G0
	b = j - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+464)) < 131073 {
		goto b
	}
	Fn8678(m, b+464)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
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
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	d = n + l1
	ar = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ar
	if e != 6 {
		goto f
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	Fn8778(m, b+352, b+208)
	a = m.M
	f = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(f+-1) {
		goto g
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+352))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto c
	}
d:
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	Fn10157(m, b+416, b+64, 127112, 3798024)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	an = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	Fn9876(m, b+336, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto h
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
i:
	m.G0 = b + 2512
	return
a:
	return
f:
	R = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = S
	Fn10157(m, b+384, b+320, 96720, 6217296)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = U
	Fn10157(m, b+368, b+304, 127112, 6217368)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	Fn9933(m, b+336, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	Fn10157(m, b+432, b+176, 96720, 3797880)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	Fn10157(m, b+400, b+160, 127112, 3797952)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn9933(m, b+336, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto e
g:
	if f == 0 {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	o = Fn10003(m, b+192)
	a = m.M
	if o == 0 {
		goto d
	}
	goto c
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto i
}
func Fn8646(m *base.Module, l0 float64, l1 float64, l2 float64) float64 {
	var Q, R, S, T, U, V, W, X, Y, A, g, Z, u, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj, h, k, ak, al, am, an, ao, b, d int64
	var i, j, ap, B, C, D, aq, E, l, F, G, ar, as, at, au, e int64
	var av, aw, ax, ay, H, az, aA, aB int64
	var aC, aD, aE, aF, I, aG, aH, aI, aJ, J, aK, aL, aM, aN, v, w int32
	var K, aO, aP, aQ, o, c, L, aR, f, aS, x, aT, aU, aV, n, M int32
	var N, a, aW, aX, aY, aZ, p, a0, a1, a2, a3, q int32
	var a4, y, O, a5, z, a6, P, a7, a8, r, s, a9, ba, t float64
	Q = base.I64_reinterpret_f64(l0)
	aC = base.I32_wrap_i64(int64(uint64(Q) >> 52))
	aD = aC & 2047
	if aD != 0 {
		S = Q
		I = aD
		goto f
	}
	R = base.I64_reinterpret_f64(base.F64_mul(l0, float64(9.223372036854776e+18)))
	aE = base.I32_wrap_i64(int64(uint64(R)>>52)) & 2047
	if aE != 0 {
		goto g
	}
	aF = 2048
h:
	S = R
	I = aF
f:
	T = base.I64_reinterpret_f64(l1)
	aG = base.I32_wrap_i64(int64(uint64(T) >> 52))
	aH = aG & 2047
	if aH != 0 {
		V = T
		J = aH
		goto i
	}
	U = base.I64_reinterpret_f64(base.F64_mul(l1, float64(9.223372036854776e+18)))
	aI = base.I32_wrap_i64(int64(uint64(U)>>52)) & 2047
	if aI != 0 {
		goto j
	}
	aJ = 2048
k:
	V = U
	J = aJ
i:
	W = base.I64_reinterpret_f64(l2)
	aK = base.I32_wrap_i64(int64(uint64(W) >> 52))
	aL = aK & 2047
	if aL != 0 {
		v = aL
		Y = W
		goto l
	}
	X = base.I64_reinterpret_f64(base.F64_mul(l2, float64(9.223372036854776e+18)))
	aM = base.I32_wrap_i64(int64(uint64(X)>>52)) & 2047
	if aM != 0 {
		goto m
	}
	aN = 2048
n:
	v = aN
	Y = X
l:
	if 2046 < I {
		goto o
	}
	if J < 2047 {
		goto p
	}
o:
	return base.F64_add(base.F64_mul(l0, l1), l2)
g:
	aF = aE + -63
	goto h
j:
	aJ = aI + -63
	goto k
m:
	aN = aM + -63
	goto n
p:
	w = v + -1076
	if v < 2047 {
		goto q
	}
	if w == 971 {
		goto r
	}
	a4 = base.F64_add(base.F64_mul(l0, l1), l2)
s:
	return a4
q:
	K = 2048
	aO = aC & K
	aP = aG & K
	aQ = aK & K
	A = 1
	g = Y<<(uint(A)%64)&9007199254740990 | 9007199254740992
	Z = V << (uint(A) % 64)
	u = 32
	aa = 2097151
	ab = 2097152
	ac = int64(uint64(Z)>>(uint(u)%64))&aa | ab
	ad = S << (uint(A) % 64)
	ae = 4294967294
	af = ad & ae
	ag = Z & ae
	ah = int64(uint64(ad)>>(uint(u)%64))&aa | ab
	ai = ac*af + ag*ah
	aj = ai << (uint(u) % 64)
	h = aj + ag*af
	k = int64(uint64(ai)>>(uint(u)%64)) + ac*ah + base.I64_extend_i32_u(base.B2i32(uint64(h) < uint64(aj)))
	o = I + J + -2152
	c = w - o
	if c < 1 {
		goto t
	}
	if 63 < uint32(c) {
		goto u
	}
	b = g << (uint(base.I64_extend_i32_u(c)) % 64)
	f = o
	d = h
	i = int64(uint64(g) >> (uint(base.I64_extend_i32_u(64-c)) % 64))
	j = k
a:
	aS = aP ^ aO
	if aS != aQ {
		goto v
	}
	ap = b + d
	F = i + j + base.I64_extend_i32_u(base.B2i32(uint64(ap) < uint64(b)))
	aT = aQ
	G = ap
w:
	ar = base.I64_clz(F)
	aU = base.I32_wrap_i64(ar) + -1
	as = base.I64_extend_i32_u(aU)
	e = F<<(uint(as)%64) | int64(uint64(G)>>(uint(65-ar)%64)) | base.I64_extend_i32_u(base.B2i32(G<<(uint(as)%64) != 0))
	n = aT
	M = f + 64
	N = aU
e:
	if n != 0 {
		goto x
	}
	av = e
y:
	y = base.F64_convert_i64_s(av)
	a = M - N
	if -1085 < a {
		s = y
		goto d
	}
	if a != -1085 {
		goto z
	}
	if n != 0 {
		goto A
	}
	O = float64(9.223372036854776e+18)
B:
	if base.F64_eq(O, y) != 0 {
		goto C
	}
	if e&2047 == 0 {
		s = y
		goto d
	}
	aw = 1
	ax = e&aw | int64(uint64(e)>>(uint(aw)%64)) | 4611686018427387904
	if n != 0 {
		goto D
	}
	ay = ax
E:
	a5 = base.F64_convert_i64_s(ay)
	z = base.F64_sub(base.F64_add(a5, a5), O)
	a6 = base.F64_mul(z, float64(1.8928834978668395e-270))
	P = base.F64_add(base.F64_mul(base.F64_mul(a6, a6), base.F64_sub(z, z)), z)
	if a < 1024 {
		goto F
	}
	a7 = base.F64_mul(P, float64(8.98846567431158e+307))
	if 2047 <= uint32(a) {
		goto G
	}
	r = a7
	p = a + -1023
b:
	return base.F64_mul(r, base.F64_reinterpret_i64(base.I64_extend_i32_u(p+1023)<<52))
r:
	a4 = l2
	goto s
t:
	if w != o {
		goto H
	}
	b = g
	f = w
	d = h
	i = 0
	j = k
	goto a
u:
	L = v + -1140
	aR = c + -64
	if aR == 0 {
		b = 0
		f = L
		d = h
		i = g
		j = k
		goto a
	}
	if !(uint32(c) <= 127) {
		ak = 0
		b = ak
		f = L
		d = 1
		i = g
		j = ak
		goto a
	}
	al = 0
	am = base.I64_extend_i32_u(128 - c)
	an = base.I64_extend_i32_u(aR)
	b = al
	f = L
	d = k<<(uint(am)%64) | int64(uint64(h)>>(uint(an)%64)) | base.I64_extend_i32_u(base.B2i32(h<<(uint(am)%64) != al))
	i = g
	j = int64(uint64(k) >> (uint(an) % 64))
	goto a
H:
	if !(4294967233 <= uint32(c)) {
		b = 1
		f = o
		d = h
		i = 0
		j = k
		goto a
	}
	ao = 0
	b = int64(uint64(g)>>(uint(base.I64_extend_i32_u(0-c))%64)) | base.I64_extend_i32_u(base.B2i32(g<<(uint(base.I64_extend_i32_u(c+64))%64) != ao))
	f = o
	d = h
	i = ao
	j = k
	goto a
I:
	if l == 0 {
		goto J
	}
	at = base.I64_clz(l)
	if at != 0 {
		goto K
	}
	au = 1
	e = int64(uint64(l)>>(uint(au)%64)) | l&au
	n = x
	M = f
	N = -1
	goto e
v:
	B = d - b
	C = j - i - base.I64_extend_i32_u(base.B2i32(uint64(d) < uint64(b)))
	if C <= -1 {
		goto L
	}
	E = C
	x = aS
	l = B
M:
	if E == 0 {
		goto I
	}
	F = E
	aT = x
	G = l
	goto w
L:
	D = 0
	if B != D {
		goto N
	}
	aq = D
O:
	E = aq - C
	x = base.B2i32(aO == aP)
	l = D - B
	goto M
N:
	aq = -1
	goto O
K:
	aV = base.I32_wrap_i64(at) + -1
	e = l << (uint(base.I64_extend_i32_u(aV)) % 64)
	n = x
	M = f
	N = aV
	goto e
J:
	return base.F64_add(base.F64_mul(l0, l1), l2)
x:
	av = 0 - e
	goto y
d:
	if a < 1024 {
		goto P
	}
	a9 = base.F64_mul(s, float64(8.98846567431158e+307))
	if 2047 <= uint32(a) {
		goto Q
	}
	t = a9
	q = a + -1023
c:
	return base.F64_mul(t, base.F64_reinterpret_i64(base.I64_extend_i32_u(q+1023)<<52))
z:
	H = 0
	if e&1023 == H {
		goto R
	}
	az = 1024
S:
	aA = az | e&-1024
	if n != 0 {
		goto T
	}
	aB = aA
U:
	s = base.F64_convert_i64_s(aB)
	goto d
C:
	return base.F64_mul(base.F64_promote_f32(base.F32_demote_f64(base.F64_mul(y, float64(1.2744734909236908e-57)))), float64(1.8928834978668395e-270))
A:
	O = float64(-9.223372036854776e+18)
	goto B
D:
	ay = 0 - ax
	goto E
F:
	if -1023 < a {
		r = P
		p = a
		goto b
	}
	a8 = base.F64_mul(P, float64(2.004168360008973e-292))
	if uint32(a) <= 4294965304 {
		goto V
	}
	r = a8
	p = a + 969
	goto b
G:
	aW = 3069
	if uint32(a) < uint32(aW) {
		goto W
	}
	aX = aW
X:
	r = base.F64_mul(a7, float64(8.98846567431158e+307))
	p = aX + -2046
	goto b
W:
	aX = a
	goto X
V:
	aY = -2960
	if uint32(aY) < uint32(a) {
		goto Y
	}
	aZ = aY
Z:
	r = base.F64_mul(a8, float64(2.004168360008973e-292))
	p = aZ + 1938
	goto b
Y:
	aZ = a
	goto Z
R:
	az = H
	goto S
T:
	aB = H - aA
	goto U
P:
	if -1023 < a {
		t = s
		q = a
		goto c
	}
	ba = base.F64_mul(s, float64(2.004168360008973e-292))
	if uint32(a) <= 4294965304 {
		goto aa
	}
	t = ba
	q = a + 969
	goto c
Q:
	a0 = 3069
	if uint32(a) < uint32(a0) {
		goto ab
	}
	a1 = a0
ac:
	t = base.F64_mul(a9, float64(8.98846567431158e+307))
	q = a1 + -2046
	goto c
ab:
	a1 = a
	goto ac
aa:
	a2 = -2960
	if uint32(a2) < uint32(a) {
		goto ad
	}
	a3 = a2
ae:
	t = base.F64_mul(ba, float64(2.004168360008973e-292))
	q = a3 + 1938
	goto c
ad:
	a3 = a
	goto ae
}
func Fn8732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, p, C, D, E, F, h, q, G, H, I, r, s, J, K, L int64
	var t, N, O, P, u, Q, R, S, T, U, V, W, X int64
	var Y, b, Z, aa, ab, ac, ad, ae, af, ag, v, ah, ai, j, aj, ak int32
	var k, al, l, n, am, an, e, o, w, x, c, i, y, f, ao, z float64
	var A, B, g float64
	d = 0
	Y = m.G0
	b = Y - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z != 0 {
		goto g
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l3))) = p
g:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	Fn8723(m, b+288, b+192)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	Fn9188(m, b+304, b+176)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.F64_eq(k, float64(0)) != 0 {
		g = float64(-1)
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	al = *(*float64)(unsafe.Add(a, uint32(l4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+base.I32_trunc_sat_f64_u(al))))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(ad)
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	l = float64(-1)
	n = base.F64_add(k, l)
	ae = Fn10148(m, b+160, b+144)
	a = m.M
	if ae != 1 {
		c = n
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af != 1 {
		goto h
	}
	am = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = am
i:
	o = float64(0)
	if base.F64_gt(e, o)|base.F64_lt(e, o) != 1 {
		c = o
		goto e
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto j
	}
	c = e
e:
	if base.F64_eq(c, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		g = l
		goto d
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto k
	}
	if base.F64_gt(c, n) == 0 {
		i = c
		goto f
	}
	i = n
f:
	if base.F64_ge(i, float64(0)) == 0 {
		g = l
		goto d
	}
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = base.I32_wrap_i64(r)
	f = i
l:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = f
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	J = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	Fn9189(m, b+304, b+112, b+96)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.F64_eq(ao, float64(0)) != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = f
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9193(m, b+208, b+80, b+64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+208))
	u = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if u != 1 {
		goto m
	}
	if r != 1 {
		goto a
	}
	if base.F64_eq(z, y) != 0 {
		goto c
	}
a:
	A = float64(-1)
	B = base.F64_add(f, A)
	if base.F64_ge(B, float64(0)) != 0 {
		f = B
		goto l
	}
	g = A
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 320
	return
b:
	return
h:
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	Fn9062(m, b+304, b+128)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = an
	goto i
j:
	w = float64(0)
	x = base.F64_trunc(e)
	if base.F64_eq(x, w) != 0 {
		c = w
		goto e
	}
	c = x
	goto e
k:
	i = base.F64_add(k, c)
	goto f
c:
	g = f
	goto d
m:
	j = base.I32_wrap_i64(u)
	if j&-129 != 67 {
		goto n
	}
	if v&-129 == 67 {
		goto o
	}
n:
	if j != v {
		goto a
	}
	if j != 4 {
		goto p
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	aj = Fn10146(m, b+48, b+32)
	a = m.M
	if aj == 0 {
		goto c
	}
	goto a
o:
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	ak = Fn10130(m, b+16, b)
	a = m.M
	if ak != 0 {
		goto c
	}
	goto a
p:
	if base.I32_trunc_sat_f64_u(z) != base.I32_trunc_sat_f64_u(y) {
		goto a
	}
	goto c
	goto c
}
func Fn8821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, K, b, k, L, l, c, N, O, e, i, f, P, n, Q, o int32
	var p, R, S, T, q, h, r, s, t, g, U, u, V, v, w, W int32
	var X int32
	var x, y, z, A, d, B, C, D, E, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, ah, ai, aj, ak, F, al, am, an, G, ao, ap, aq, H, ar int64
	var I, as, at, J float64
	j = 0
	x = 0
	K = m.G0
	b = K - 352
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	L = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	l = Fn10049(m, L, 32)
	a = m.M
	c = k + l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	y = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	*(*uint8)(unsafe.Add(a, uint32(c)+34)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 32
	I = base.F64_convert_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = I
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 39 {
		goto c
	}
	z = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = z
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	C = 4677694099489292288
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	Fn9125(m, b+336, b+208, b+192, b+176, b+160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+344))
	as = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	Fn9168(m, b+336, b+144, b+128)
	a = m.M
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 32
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 352
	return
c:
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = k + base.I32_trunc_sat_f64_u(at)
	i = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if i != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = 1
	f = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if f == 0 {
		goto b
	}
	P = 0
	n = *(*int32)(unsafe.Add(a, _consts[68]))
	if n == P {
		goto b
	}
	if uint32(f) < uint32(n) {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, _consts[70]))
	o = int32(uint32(f) >> 5)
	p = Q + o&134217472 + o&224
	ab = *(*int64)(unsafe.Add(a, uint32(p)))
	ac = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if ab&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(ac^-1) == 0 {
		goto b
	}
f:
	R = *(*int32)(unsafe.Add(a, _consts[69]))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(f)>>9)))) = uint8(S)
b:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn8767(m, b+336, b+32, b+16, l3, b)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto a
	}
d:
	return
e:
	q = 0
	h = Fn10106(m, q, 3)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	Fn10112(m, h, q, b+112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_s(l3)
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	r = 1
	Fn10112(m, h, r, b+96)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	Fn10112(m, h, 2, b+80)
	a = m.M
	J = base.F64_convert_i32_u(h)
	if i != r {
		goto g
	}
	s = 0
	t = Fn10106(m, s, 2)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = J
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	Fn10120(m, b+336, t, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = t
	g = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if g == s {
		goto a
	}
	U = 0
	u = *(*int32)(unsafe.Add(a, _consts[68]))
	if u == U {
		goto a
	}
	if uint32(g) < uint32(u) {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, _consts[70]))
	v = int32(uint32(g) >> 5)
	w = V + v&134217472 + v&224
	ap = *(*int64)(unsafe.Add(a, uint32(w)))
	aq = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if ap&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(aq^-1) == 0 {
		goto a
	}
h:
	W = *(*int32)(unsafe.Add(a, _consts[69]))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(W+int32(uint32(g)>>9)))) = uint8(X)
	goto a
g:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = J
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	Fn10120(m, b+336, i, b+64)
	a = m.M
	goto a
}
func Fn8851(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, d, h, k, i, l, n, o, b, x, p, g, j, e, y, z int32
	var A, B, C, D, E, f, q, r, s, F int32
	var c, t, u float64
	var G, v int64
	_ = F
	w = m.G0
	d = w - 16
	m.G0 = d
	h = l1 << 3
	k = h + 8
	i = *(*int32)(unsafe.Add(a, _consts[71]))
	if k <= i {
		goto d
	}
	if i != 0 {
		goto e
	}
	c = float64(4096)
f:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto b
	}
	o = base.I32_trunc_sat_f64_s(c)
g:
	b = o
h:
	if b < k {
		b = b << 1
		goto h
	}
	if uint32(b) < 8193 {
		goto i
	}
	x = Fn10019(m, b, 0)
	a = m.M
	f = x
a:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 195
	q = 2147483647
	if uint32(f) < uint32(q) {
		goto j
	}
	r = q
k:
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(r)
	G = *(*int64)(unsafe.Add(a, uint32(d)+8))
	t = *(*float64)(unsafe.Add(a, uint32(d)))
	u = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(u, float64(0)) != 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, s+base.I32_trunc_sat_f64_u(t), s+base.I32_trunc_sat_f64_u(u), h)
c:
	*(*int64)(unsafe.Add(a, _consts[73])) = G
	F = 0
	*(*float64)(unsafe.Add(a, _consts[72])) = t
	*(*int32)(unsafe.Add(a, _consts[71])) = b
d:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = d + 16
	return
b:
	if base.F64_lt(c, float64(0)) != 0 {
		goto l
	}
	l = 2147483647
m:
	if base.F64_ne(c, c) != 0 {
		goto n
	}
	n = l
o:
	o = n
	goto g
e:
	c = base.F64_convert_i32_s(i)
	goto f
l:
	l = -2147483648
	goto m
n:
	n = 0
	goto o
i:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[74]))))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[75]))))
	j = p * 12
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	if uint32(y) <= uint32(e) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76]))) = e + g
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[78]))
	B = 254
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(e)>>4)))) = uint8(B)
	if g == z {
		f = e
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, D+e, C, g)
	f = e
	goto a
p:
	E = Fn10019(m, g, 0)
	a = m.M
	f = E
	goto a
j:
	r = f
	goto k
}
func Fn9261(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, ab, b, g, y, c, ac, p, z, A, l, B, C, D, E, ad int32
	var ae, q, F, n, G, r, s, H, t, i, I, J, K, L, af, N int32
	var ag, O, u, P, v, Q, R, w, S, ah, ai, aj int32
	var o, ak, d, al, am, an, T, U, ao, x, ap, aq, ar, j, V, as float64
	var W, h, e float64
	var X, Y, Z, k, at, au, f int64
	_ = aa
	aa = 0
	ab = m.G0
	b = ab - 32
	m.G0 = b
	o = float64(1)
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	y = g + l1*24
	ak = *(*float64)(unsafe.Add(a, _consts[79]))
	c = y + base.I32_trunc_sat_f64_u(ak)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ac + -1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
		e = o
		f = 2
	case 4:
		goto j
	case 5, 8:
		goto k
	case 7:
		goto l
	case 9:
		goto m
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 32
	return
b:
	e = h
	f = 2
	goto a
c:
	h = float64(0)
	goto b
m:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9261(m, b+16, ah)
	a = m.M
	j = *(*float64)(unsafe.Add(a, uint32(b)+16))
	k = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = j
	if 1 < uint64(k+-1) {
		goto n
	}
	V = float64(0)
	if base.F64_gt(j, V)|base.F64_lt(j, V) != 1 {
		goto d
	}
	e = j
	f = k
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R == -1 {
		h = o
		goto b
	}
	w = R
o:
	Fn9261(m, b+16, w)
	a = m.M
	aq = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_eq(aq, float64(0)) != 0 {
		goto c
	}
	ar = *(*float64)(unsafe.Add(a, _consts[79]))
	S = *(*int32)(unsafe.Add(a, uint32(g+w*24+base.I32_trunc_sat_f64_u(ar))+16))
	if S != -1 {
		w = S
		goto o
	}
	h = o
	goto b
l:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P == -1 {
		goto c
	}
	v = P
	U = float64(0)
p:
	Fn9261(m, b+16, v)
	a = m.M
	ao = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_ne(ao, float64(0)) != 0 {
		goto q
	}
	x = U
r:
	ap = *(*float64)(unsafe.Add(a, _consts[79]))
	Q = *(*int32)(unsafe.Add(a, uint32(g+v*24+base.I32_trunc_sat_f64_u(ap))+16))
	if Q != -1 {
		v = Q
		U = x
		goto p
	}
	h = x
	goto b
j:
	Z = 2
	*(*int64)(unsafe.Add(a, _consts[80])) = Z
	*(*int64)(unsafe.Add(a, _consts[81])) = 4607182418800017408
	e = o
	f = Z
	goto a
i:
	Y = 2
	*(*int64)(unsafe.Add(a, _consts[80])) = Y
	*(*int64)(unsafe.Add(a, _consts[81])) = 4607182418800017408
	e = float64(0)
	f = Y
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q < 1 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = F
s:
	am = *(*float64)(unsafe.Add(a, _consts[82]))
	G = g + base.I32_trunc_sat_f64_u(am) + n<<3
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	if r < 256 {
		goto t
	}
	*(*int64)(unsafe.Add(a, _consts[83])) = 2
	*(*int64)(unsafe.Add(a, _consts[84])) = 4607182418800017408
e:
	if q != 0 {
		goto u
	}
	T = float64(1)
v:
	h = T
	goto b
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p < 65536 {
		goto w
	}
	d = base.F64_convert_i32_u(int32(uint32(p+-65536)>>10) + 55296)
x:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto f
	}
	l = base.I32_trunc_sat_f64_s(d)
y:
	if l < 256 {
		goto z
	}
	X = 2
	*(*int64)(unsafe.Add(a, _consts[83])) = X
	*(*int64)(unsafe.Add(a, _consts[84])) = 4607182418800017408
	e = float64(0)
	f = X
	goto a
w:
	d = base.F64_convert_i32_s(p)
	goto x
f:
	if base.F64_lt(d, float64(0)) != 0 {
		goto A
	}
	z = 2147483647
B:
	if base.F64_ne(d, d) != 0 {
		goto C
	}
	A = z
D:
	l = A
	goto y
A:
	z = -2147483648
	goto B
C:
	A = 0
	goto D
z:
	al = *(*float64)(unsafe.Add(a, _consts[85]))
	B = l>>3 + base.I32_trunc_sat_f64_u(al)
	C = 2147483647
	if uint32(B) < uint32(C) {
		goto E
	}
	D = C
F:
	E = g + D
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ae = int32(int64(ad) | int64(int32(1)<<(uint(l&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ae)
	goto c
E:
	D = B
	goto F
t:
	s = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = 255
	if s < H {
		goto G
	}
	t = H
H:
	if s < 256 {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[83])) = 2
	*(*int64)(unsafe.Add(a, _consts[84])) = 4607182418800017408
I:
	if t < r {
		goto J
	}
	i = r
K:
	an = *(*float64)(unsafe.Add(a, _consts[85]))
	I = i>>3 + base.I32_trunc_sat_f64_u(an)
	J = 2147483647
	if uint32(I) < uint32(J) {
		goto L
	}
	K = J
M:
	L = g + K
	af = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = 1
	ag = int32(int64(af) | int64(N<<(uint(i&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ag)
	if i < t {
		i = i + N
		goto K
	}
J:
	O = n + 1
	if O < n {
		goto N
	}
	u = O
O:
	if u < q+F {
		n = u
		goto s
	}
	goto e
G:
	t = s
	goto H
L:
	K = I
	goto M
N:
	u = 2147483647
	goto O
u:
	T = float64(0)
	goto v
q:
	x = float64(1)
	goto r
d:
	as = *(*float64)(unsafe.Add(a, _consts[79]))
	aj = *(*int32)(unsafe.Add(a, uint32(y+base.I32_trunc_sat_f64_u(as))+4))
	if aj != 0 {
		goto P
	}
	W = float64(1)
Q:
	h = W
	goto b
n:
	if k == 0 {
		goto d
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	ai = Fn10003(m, b)
	a = m.M
	if ai != 0 {
		e = j
		f = k
		goto a
	}
	goto d
P:
	W = float64(0)
	goto Q
}
func Fn9618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, t, ak, al, k, am, G, l, H, I, J, an, d, h, ao int32
	var ap, aq, u, ar, K, v, n, as, at, L, au, av, aw, ax, N, O int32
	var w, o, ay, az, aA, P, aB, e, i, aC, aD, aE, x, aF, Q, y int32
	var p, aG, aH, R, aI, aJ, aK, aL, q, S, T, z, A, U, aM, V int32
	var aN, aO, B, C, aP, aQ, aR, aS, aT int32
	var r, aU, aV, aW, aX, aY, aZ, a0, a1, a2, W, a3, a4, a5, a6, X int64
	var a7, a8, a9, ba, bb, bc, Y, bd, be, bf, Z, bg int64
	var bh, aa, ab, bi, D, bj, bk, f, E, ac, ad, s, ae, c, bl, bm float64
	var g, F, af, ag, j, ah, ai float64
	_, _, _, _, _, _ = ap, au, ax, aD, aI, aL
	aj = m.G0
	b = aj - 144
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 7 {
		goto k
	}
	if t == 67 {
		goto l
	}
	if t != 0 {
		goto f
	}
	Fn10017(m, 42, 57456)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(D))))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aP != 1 {
		goto m
	}
	bj = *(*float64)(unsafe.Add(a, uint32(l2)))
	f = bj
n:
	E = float64(0)
	if base.F64_gt(f, E)|base.F64_lt(f, E) != 1 {
		c = E
		goto b
	}
	if base.F64_eq(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		s = f
		goto o
	}
	ac = float64(0)
	ad = base.F64_trunc(f)
	if base.F64_eq(ad, ac) != 0 {
		c = ac
		goto b
	}
	s = ad
o:
	if base.F64_lt(s, float64(0)) != 0 {
		goto p
	}
	c = s
b:
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_sub(base.F64_convert_i32_s(C), c)
q:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS != 1 {
		goto r
	}
	bl = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = bl
s:
	F = float64(0)
	if base.F64_gt(g, F)|base.F64_lt(g, F) != 1 {
		j = F
		goto d
	}
	if base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto t
	}
	j = g
d:
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = c
	ah = base.F64_convert_i32_s(C)
	if base.F64_gt(base.F64_add(c, j), ah) != 0 {
		goto u
	}
	ai = j
v:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_add(c, ai)
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	bg = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn9567(m, l0, b+32, b+16, b)
	a = m.M
	m.G0 = b + 144
	return
w:
	Fn10017(m, 42, 57456)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bi = *(*float64)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	B = aN
	D = bi
	goto c
f:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aU&4294967167 != 67 {
		goto x
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
y:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l1))) = a0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*float64)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if am != 195 {
		B = k
		D = aa
		goto c
	}
	G = k + base.I32_trunc_sat_f64_u(aa)
	l = *(*int32)(unsafe.Add(a, uint32(G)))
	H = l << 1
	I = H + 6
	if uint32(I) < 8193 {
		goto z
	}
	J = 67
	an = m.G0
	d = an - 32
	m.G0 = d
	h = I
g:
	ao = *(*int32)(unsafe.Add(a, _consts[68]))
	if ao != 0 {
		goto A
	}
	Fn10023(m)
	a = m.M
	goto g
k:
	bh = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bh) == 0 {
		goto w
	}
	goto f
a:
	return
x:
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	Fn9072(m, b+128, b+80)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto y
e:
	S = k + q
	*(*int32)(unsafe.Add(a, uint32(S))) = l
	if l == 0 {
		goto B
	}
	T = 4
	z = S + T
	A = G + T
	U = l
C:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(aM)
	V = U + -1
	if V != 0 {
		z = z + 2
		A = A + 1
		U = V
		goto C
	}
B:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	ab = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(l1))) = ab
	B = k
	D = ab
	goto c
z:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H+13)>>3))+uint32(_consts[74]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[75]))))
	w = N * 12
	o = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[76])))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[77])))
	if uint32(ay) <= uint32(o) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[76]))) = o + O
	az = *(*int32)(unsafe.Add(a, _consts[78]))
	aA = 67
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(o)>>4)))) = uint8(aA)
	q = o
	goto e
E:
	q = L
	goto e
F:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = av
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	a4 = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(a4) >> 20)
	aw = *(*int32)(unsafe.Add(a, _consts[88]))
	ax = Fn9991(m, aw, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 32
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[76]))) = n + K
	at = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(n)>>4)))) = uint8(J)
	L = n
	goto h
A:
	ap = 0
	a1 = *(*int64)(unsafe.Add(a, _consts[89]))
	a2 = *(*int64)(unsafe.Add(a, _consts[90]))
	W = a1 + a2
	a3 = Fn10050(m)
	a = m.M
	if W < a3 {
		goto H
	}
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	Fn10051(m, W)
	a = m.M
H:
	if !(uint32(h) < 8193) {
		aq = Fn10052(m, h, J)
		a = m.M
		L = aq
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[74]))))
	ar = Fn10048(m, u)
	a = m.M
	if ar == 0 {
		goto F
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[75]))))
	v = u * 12
	n = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[76])))
	as = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[77])))
	if uint32(as) <= uint32(n) {
		h = K
		goto g
	}
	goto G
D:
	P = 67
	aB = m.G0
	e = aB - 32
	m.G0 = e
	i = O
i:
	aC = *(*int32)(unsafe.Add(a, _consts[68]))
	if aC != 0 {
		goto I
	}
	Fn10023(m)
	a = m.M
	goto i
J:
	q = R
	goto e
K:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aJ
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	a8 = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a8) >> 20)
	aK = *(*int32)(unsafe.Add(a, _consts[88]))
	aL = Fn9991(m, aK, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = e + 32
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[76]))) = p + Q
	aH = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(p)>>4)))) = uint8(P)
	R = p
	goto j
I:
	aD = 0
	a5 = *(*int64)(unsafe.Add(a, _consts[89]))
	a6 = *(*int64)(unsafe.Add(a, _consts[90]))
	X = a5 + a6
	a7 = Fn10050(m)
	a = m.M
	if X < a7 {
		goto M
	}
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	Fn10051(m, X)
	a = m.M
M:
	if !(uint32(i) < 8193) {
		aE = Fn10052(m, i, P)
		a = m.M
		R = aE
		goto j
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[74]))))
	aF = Fn10048(m, x)
	a = m.M
	if aF == 0 {
		goto K
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[75]))))
	y = x * 12
	p = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[76])))
	aG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[77])))
	if uint32(aG) <= uint32(p) {
		i = Q
		goto i
	}
	goto L
m:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	Fn9062(m, b+128, b+64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+128))
	f = bk
	goto n
p:
	ae = base.F64_add(s, base.F64_convert_i32_s(C))
	if base.F64_lt(ae, float64(0)) == 0 {
		c = ae
		goto b
	}
	c = float64(0)
	goto b
r:
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	Fn9062(m, b+128, b+48)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+128))
	g = bm
	goto s
t:
	af = float64(0)
	ag = base.F64_trunc(g)
	if base.F64_eq(ag, af) != 0 {
		j = af
		goto d
	}
	j = ag
	goto d
u:
	ai = base.F64_sub(ah, c)
	goto v
}
func Fn9738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, h, e, d, j, y, z, A, k, c, B, C int32
	var l, D, E, F, G, H int32
	var I, J, K, L, N, n, O, P, Q, f, o, p, R, S, T, U int64
	var V, W, X, Y, i, q, Z, aa, ab, g, r, s, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, t int64
	var ao, ap, aq float64
	_ = x
	u = m.G0
	b = u - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = 0
	I = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = I
	J = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = L
	h = 2
	Fn9120(m, b+384, h)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+384))
	d = e + base.I32_trunc_sat_f64_u(ao)
	ap = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ap
	N = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	if j != 0 {
		goto c
	}
	y = Fn10115(m, 1142744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(y)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	Fn9394(m, b+352, b+256, 6330912, b+240)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	o = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	R = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	V = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	Fn9933(m, b+352, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Y
	k = 3
	Fn9120(m, b+400, k)
	a = m.M
	aq = *(*float64)(unsafe.Add(a, uint32(b)+400))
	c = e + base.I32_trunc_sat_f64_u(aq)
	B = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(B)
	C = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(C)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	if l != 0 {
		goto e
	}
	D = Fn10115(m, 1142776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(D)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	Fn9394(m, b+352, b+144, 6330984, b+128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	r = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	ag = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	Fn9933(m, b+352, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	Fn10157(m, b+416, b+32, 376, 6346032)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn9737(m, b+352, b+16, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
		*(*int64)(unsafe.Add(a, uint32(l0))) = t
		m.G0 = b + 2480
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(l)
	goto f
}
func Fn9759(m *base.Module) {
	a := m.M
	var s, b, t, u, d, v, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I, J, K, L, N, O, P, Q, R, S, g, h, T, U int32
	var V int32
	var i, j, c, W, X, k, Y, Z, aa, l, ab, ac, ad, n, ae, af int64
	var ag, o, ah, ai, aj, e, p, ak, al, am, an, q, ao, ap, aq, r int64
	var ar, as, at, f int64
	_, _, _, _ = G, H, J, S
	s = m.G0
	b = s - 304
	m.G0 = b
	i = 4697715862633709568
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	Fn9732(m, b+288, b+176, b+160, b+144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, _consts[95])) = W
	u = 0
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, _consts[96])) = X
	d = *(*int32)(unsafe.Add(a, _consts[97]))
	v = Fn10113(m, d+106, u)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(v)
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	Y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Fn9733(m, b+224, b+128)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[98])) = Z
	x = 0
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[99])) = aa
	y = Fn10113(m, d+107, x)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(y)
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	Fn9734(m, b+224, b+112)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[100])) = ac
	A = 0
	ad = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[101])) = ad
	B = Fn10113(m, d+108, A)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(B)
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	Fn9733(m, b+224, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[102])) = af
	D = 0
	ag = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[103])) = ag
	E = Fn10113(m, d+109, D)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(E)
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	ah = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	Fn9733(m, b+224, b+80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 8
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[104])) = ai
	H = 0
	aj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[105])) = aj
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	ak = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	Fn9870(m, b+224, b+64, b+48, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 8
	am = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[108])) = am
	K = 0
	an = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[109])) = an
	L = Fn10115(m, 1177248)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[110])) = 72
	*(*float64)(unsafe.Add(a, _consts[111])) = base.F64_convert_i32_u(L)
	N = Fn10113(m, d+110, K)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(N)
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	Fn9733(m, b+224, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[112])) = ap
	P = 0
	aq = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[113])) = aq
	Q = Fn10113(m, d+111, P)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(Q)
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	Fn9733(m, b+224, b)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		S = 8
		as = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, _consts[114])) = as
		g = 0
		at = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, _consts[115])) = at
		h = Fn10106(m, g, 2)
		a = m.M
		f = 72
		*(*int64)(unsafe.Add(a, _consts[116])) = f
		*(*float64)(unsafe.Add(a, _consts[117])) = base.F64_convert_i32_u(h)
		T = *(*int32)(unsafe.Add(a, _consts[1]))
		*(*int32)(unsafe.Add(a, uint32(h+T))) = g
		U = Fn10115(m, 1177288)
		a = m.M
		*(*int64)(unsafe.Add(a, _consts[118])) = f
		*(*float64)(unsafe.Add(a, _consts[119])) = base.F64_convert_i32_u(U)
		V = Fn10115(m, 1177344)
		a = m.M
		*(*int64)(unsafe.Add(a, _consts[120])) = f
		*(*float64)(unsafe.Add(a, _consts[121])) = base.F64_convert_i32_u(V)
		m.G0 = b + 304
		return
	}
a:
	return
}
func Fn10126(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aK, b, d, e, t, aL, aM, aN, aO, f, c, l, V, W, aP, g int32
	var n, aQ, aR, aS, C, aT, X, D, u, aU, aV, Y, aW, aX, aY, aZ int32
	var Z, aa, E, v, a0, a1, a2, ab, a3, h, o, a4, a5, a6, F, a7 int32
	var ac, G, w, a8, a9, ad, ba, bb, bc, bd, p, be, ae, af, ag, ah int32
	var ai, aj, ak, al, bf, i, q, bg, bh, bi, H, bj, am, I, x, bk int32
	var bl, an, bm, bn, bo, bp, ao, ap, J, y, bq, br, bs, aq, bt, j int32
	var r, bu, bv, bw, K, bx, ar, L, z, by, bz, as, bA, bB, bC, bD int32
	var k, N, at, O, P, Q, au, bE, av, aw, ax, bF, R, S, ay, bG int32
	var az, aA, bH, A, s, aB, bI, aC, bJ, T, bK int32
	var bL, bM float64
	var U, aD, bN, bO, aE, bP, bQ, bR, bS, aF, bT, bU, bV, bW, aG, bX int64
	var bY, bZ, b0, aH, b1, b2, aI, B, aJ, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb int64
	_, _, _, _, _, _, _, _, _, _, _, _ = aR, aW, aZ, a5, ba, bd, bh, bm, bp, bv, bA, bD
	aK = m.G0
	b = aK - 112
	m.G0 = b
	bL = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(bL)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	bM = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = base.I32_trunc_sat_f64_u(bM)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if U == 58 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aM = *(*int32)(unsafe.Add(a, uint32(t+aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aO = *(*int32)(unsafe.Add(a, uint32(t+aN)))
	if 1023 < uint32(aM+aO) {
		goto p
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	f = *(*int32)(unsafe.Add(a, uint32(t+e)))
	c = *(*int32)(unsafe.Add(a, uint32(t+d)))
	l = f + c
	if U != 195 {
		goto f
	}
	if aD != 195 {
		goto f
	}
	V = l + 4
	if uint32(V) < 8193 {
		goto q
	}
	W = 195
	aP = m.G0
	g = aP - 32
	m.G0 = g
	n = V
g:
	aQ = *(*int32)(unsafe.Add(a, _consts[68]))
	if aQ != 0 {
		goto r
	}
	Fn10023(m)
	a = m.M
	goto g
h:
	m.G0 = b + 112
	return
e:
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cb
	Fn10125(m, l0, b+16, b)
	a = m.M
	goto h
p:
	s = 0
	aB = Fn10049(m, s, s)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(aB+bI)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = Fn10049(m, s, 58)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	T = aC + bJ
	*(*int32)(unsafe.Add(a, uint32(T))) = s
	bK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(aC)
	aJ = 58
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b5
	Fn10125(m, b+80, b+48, b+32)
	a = m.M
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b7
	goto e
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(A)
	goto h
f:
	aj = l << 1
	ak = aj + 4
	if uint32(ak) < 8193 {
		goto s
	}
	al = 67
	bf = m.G0
	i = bf - 32
	m.G0 = i
	q = ak
i:
	bg = *(*int32)(unsafe.Add(a, _consts[68]))
	if bg != 0 {
		goto t
	}
	Fn10023(m)
	a = m.M
	goto i
b:
	be = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	af = ae + p
	*(*int32)(unsafe.Add(a, uint32(af))) = l
	if c == be {
		goto u
	}
	ag = 4
	base.MemoryCopy(m, af+ag, ae+d+ag, c)
u:
	if f == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = 4
	base.MemoryCopy(m, ah+p+c+ai, ah+e+ai, f)
v:
	A = p
	B = 195
	goto a
q:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+11)>>3))+uint32(_consts[74]))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[75]))))
	E = Z * 12
	v = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[76])))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[77])))
	if uint32(a0) <= uint32(v) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[76]))) = v + aa
	a1 = *(*int32)(unsafe.Add(a, _consts[78]))
	a2 = 195
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(v)>>4)))) = uint8(a2)
	p = v
	goto b
x:
	p = Y
	goto b
y:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aX
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	bQ = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bQ) >> 20)
	aY = *(*int32)(unsafe.Add(a, _consts[88]))
	aZ = Fn9991(m, aY, 33555012, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = g + 32
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[76]))) = u + X
	aV = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(u)>>4)))) = uint8(W)
	Y = u
	goto j
r:
	aR = 0
	bN = *(*int64)(unsafe.Add(a, _consts[89]))
	bO = *(*int64)(unsafe.Add(a, _consts[90]))
	aE = bN + bO
	bP = Fn10050(m)
	a = m.M
	if aE < bP {
		goto A
	}
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	Fn10051(m, aE)
	a = m.M
A:
	if !(uint32(n) < 8193) {
		aS = Fn10052(m, n, W)
		a = m.M
		Y = aS
		goto j
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[74]))))
	aT = Fn10048(m, C)
	a = m.M
	if aT == 0 {
		goto y
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[75]))))
	D = C * 12
	u = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[76])))
	aU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[77])))
	if uint32(aU) <= uint32(u) {
		n = X
		goto g
	}
	goto z
w:
	ab = 195
	a3 = m.G0
	h = a3 - 32
	m.G0 = h
	o = aa
k:
	a4 = *(*int32)(unsafe.Add(a, _consts[68]))
	if a4 != 0 {
		goto B
	}
	Fn10023(m)
	a = m.M
	goto k
C:
	p = ad
	goto b
D:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bb
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	bU = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bU) >> 20)
	bc = *(*int32)(unsafe.Add(a, _consts[88]))
	bd = Fn9991(m, bc, 33555012, h)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = h + 32
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[76]))) = w + ac
	a9 = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(w)>>4)))) = uint8(ab)
	ad = w
	goto l
B:
	a5 = 0
	bR = *(*int64)(unsafe.Add(a, _consts[89]))
	bS = *(*int64)(unsafe.Add(a, _consts[90]))
	aF = bR + bS
	bT = Fn10050(m)
	a = m.M
	if aF < bT {
		goto F
	}
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	Fn10051(m, aF)
	a = m.M
F:
	if !(uint32(o) < 8193) {
		a6 = Fn10052(m, o, ab)
		a = m.M
		ad = a6
		goto l
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[74]))))
	a7 = Fn10048(m, F)
	a = m.M
	if a7 == 0 {
		goto D
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[75]))))
	G = F * 12
	w = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[76])))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[77])))
	if uint32(a8) <= uint32(w) {
		o = ac
		goto k
	}
	goto E
c:
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	at = N + k
	*(*int32)(unsafe.Add(a, uint32(at))) = l
	O = at + 4
	if U != 195 {
		goto G
	}
	if c == 0 {
		goto d
	}
	P = N + d + 4
	Q = O
	au = c
H:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(bE)
	av = au + -1
	if av != 0 {
		P = P + 1
		Q = Q + 2
		au = av
		goto H
	}
d:
	ax = O + c<<1
	if aD != 195 {
		goto I
	}
	aI = 67
	if f == 0 {
		A = k
		B = aI
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	R = ax
	S = bF + e + 4
	ay = f
J:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(bG)
	az = ay + -1
	if az != 0 {
		R = R + 2
		S = S + 1
		ay = az
		goto J
	}
	A = k
	B = aI
	goto a
s:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj+11)>>3))+uint32(_consts[74]))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[75]))))
	J = ao * 12
	y = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[76])))
	bq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[77])))
	if uint32(bq) <= uint32(y) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[76]))) = y + ap
	br = *(*int32)(unsafe.Add(a, _consts[78]))
	bs = 67
	*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(y)>>4)))) = uint8(bs)
	k = y
	goto c
L:
	k = an
	goto c
M:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bn
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	bY = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(bY) >> 20)
	bo = *(*int32)(unsafe.Add(a, _consts[88]))
	bp = Fn9991(m, bo, 33555012, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = i + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[76]))) = x + am
	bl = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*uint8)(unsafe.Add(a, uint32(bl+int32(uint32(x)>>4)))) = uint8(al)
	an = x
	goto m
t:
	bh = 0
	bV = *(*int64)(unsafe.Add(a, _consts[89]))
	bW = *(*int64)(unsafe.Add(a, _consts[90]))
	aG = bV + bW
	bX = Fn10050(m)
	a = m.M
	if aG < bX {
		goto O
	}
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	Fn10051(m, aG)
	a = m.M
O:
	if !(uint32(q) < 8193) {
		bi = Fn10052(m, q, al)
		a = m.M
		an = bi
		goto m
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[74]))))
	bj = Fn10048(m, H)
	a = m.M
	if bj == 0 {
		goto M
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[75]))))
	I = H * 12
	x = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[76])))
	bk = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[77])))
	if uint32(bk) <= uint32(x) {
		q = am
		goto i
	}
	goto N
K:
	aq = 67
	bt = m.G0
	j = bt - 32
	m.G0 = j
	r = ap
n:
	bu = *(*int32)(unsafe.Add(a, _consts[68]))
	if bu != 0 {
		goto P
	}
	Fn10023(m)
	a = m.M
	goto n
Q:
	k = as
	goto c
R:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = bB
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	b2 = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(b2) >> 20)
	bC = *(*int32)(unsafe.Add(a, _consts[88]))
	bD = Fn9991(m, bC, 33555012, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = j + 32
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[76]))) = z + ar
	bz = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(z)>>4)))) = uint8(aq)
	as = z
	goto o
P:
	bv = 0
	bZ = *(*int64)(unsafe.Add(a, _consts[89]))
	b0 = *(*int64)(unsafe.Add(a, _consts[90]))
	aH = bZ + b0
	b1 = Fn10050(m)
	a = m.M
	if aH < b1 {
		goto T
	}
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	Fn10051(m, aH)
	a = m.M
T:
	if !(uint32(r) < 8193) {
		bw = Fn10052(m, r, aq)
		a = m.M
		as = bw
		goto o
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[74]))))
	bx = Fn10048(m, K)
	a = m.M
	if bx == 0 {
		goto R
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[75]))))
	L = K * 12
	z = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[76])))
	by = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[77])))
	if uint32(by) <= uint32(z) {
		r = ar
		goto n
	}
	goto S
G:
	aw = c << 1
	if aw == 0 {
		goto d
	}
	base.MemoryCopy(m, O, N+d+4, aw)
	goto d
I:
	aA = f << 1
	if aA == 0 {
		goto U
	}
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ax, bH+e+4, aA)
U:
	A = k
	B = 67
	goto a
}
