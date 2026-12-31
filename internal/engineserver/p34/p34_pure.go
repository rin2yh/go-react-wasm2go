package p34

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p33"
	"math"
	"unsafe"
)

func Fn37(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var E, b, F, G, e, H, I, o, p, q, f, J, r, s, K, L int32
	var g, h, i, t, u, v, w, j, d, N, O, P, k, l, n int32
	var c, x, y, Q, R, S, T, z, A, U, V, W, X, B, C, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, D, ar, as, at float64
	E = m.G0
	b = E - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+288)) < 131073 {
		goto e
	}
	Fn465(m, b+288)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if e < 6 {
		goto b
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ap) == 0) != 0 {
		goto b
	}
	if e|128 == 195 {
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	Fn651(m, b+272, b+160, b+144)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	Fn888(m, b+256, b+128, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	o = b + 96
	p = 91496
	q = 1
	B = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if B&-129 == 67 {
		goto i
	}
	d = 0
c:
	if d != 0 {
		goto j
	}
	D = float64(91520)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = D
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	Fn602(m, b+224, b+80, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if ab != 1 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if ac != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	ar = *(*float64)(unsafe.Add(a, uint32(b)+224))
	as = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_add(ar, as)
l:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		goto m
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	k = b + 16
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto g
	}
	if l&2147483519 == 67 {
		goto g
	}
	at = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(at) != 0) != 0 {
		n = k
		goto n
	}
g:
	n = b
n:
	al = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
o:
	m.G0 = b + 2336
	return
a:
	return
b:
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	goto h
i:
	aq = *(*float64)(unsafe.Add(a, uint32(o)))
	f = base.I32_trunc_sat_f64_u(aq)
	if p == f {
		d = 1
		goto c
	}
	J = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = r + f
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if K != q {
		j = J
		goto d
	}
	if B == 195 {
		goto p
	}
	L = Fn2073(m, p, f, q)
	a = m.M
	d = L
	goto c
d:
	d = j
	goto c
p:
	g = s + 4
	h = r + 91500
	i = 0
q:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = base.B2i32(t == u)
	if t != u {
		j = v
		goto d
	}
	w = 1
	if i != 0 {
		g = g + w
		h = h + w
		i = i + -1
		goto q
	}
	j = v
	goto d
j:
	D = float64(91504)
	goto k
f:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	Fn602(m, b+208, b+48, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto l
m:
	an = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto o
}
func Fn38(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, I, J, K, L, N, O, q, P, r, s, j, f, Q int32
	var R, S, T, g, U, V, h, t, u, v, w, c, x, W, X, y int32
	var Y, Z, d, aa, e, k, z, l, ab, ac, ad, n, o, p, ae, af int32
	var A, B, ag int32
	var C, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, i, D, E int64
	var at, F, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE float64
	G = m.G0
	b = G - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+144)) < 131073 {
		goto b
	}
	Fn465(m, b+144)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J != 7 {
		goto c
	}
	az = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(az) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 2192
	return
a:
	return
c:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	Fn2092(m, b+112, b+80, 102592, 1184184)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+112))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	Fn2092(m, b+112, b+64, 102592, 1184256)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+112))
	am = *(*int64)(unsafe.Add(a, uint32(b)+120))
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn2092(m, b+112, b+48, 103624, 1184328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+112))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+120))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	Fn2092(m, b+112, b+32, 103624, 1184400)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+112))
	as = *(*int64)(unsafe.Add(a, uint32(b)+120))
	q = b + 128
	P = 16
	r = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[3]))))
	j = r * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	if uint32(Q) <= uint32(f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4]))) = f + s
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = 7
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(f)>>4)))) = uint8(S)
	g = f
f:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(g)
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	h = V + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(P)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	t = g + 16
	u = 2147483647
	if uint32(t) < uint32(u) {
		goto g
	}
	v = u
h:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = w + base.I32_trunc_sat_f64_u(aE)
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aj)
	x = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(am)
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(ap)
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(W)
	i = 4681788680791130112
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aA
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aB
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = aC
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = aD
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 0
	X = 9
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	if y != 0 {
		goto i
	}
	Y = 0
	Z = m.G0
	d = Z - 32
	m.G0 = d
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[8])))
	k = Fn2053(m, e, e)
	a = m.M
	z = e << 3
	if z == Y {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(l+k)+4))
	base.MemoryCopy(m, l+ab, l+103744, z)
j:
	if e < 1 {
		goto k
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	n = 103744
	o = ac
	p = ad
l:
	D = *(*int64)(unsafe.Add(a, uint32(p+n)))
	if D&-8796093022208 != -1618481116086272 {
		A = p
		goto m
	}
	ae = Fn2062(m, base.I32_wrap_i64(D))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(ae)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	at = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = at
	Fn2059(m, k, o, d)
	a = m.M
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	A = af
m:
	B = o + 1
	if e != B {
		n = n + 8
		o = B
		p = A
		goto l
	}
k:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(k)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	au = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn994(m, b+112, b+16, 1059408, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
n:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto d
e:
	T = Fn1985(m, s, 7)
	a = m.M
	g = T
	goto f
g:
	v = t
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(y)
	goto n
}
func Fn70(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, e, r, s, t, u, v, w, x int32
	var f, g, y, h, i, j, k, z, A, B, C, d, D, E, c, F int64
	var G, H, I, J, K, L, N int64
	var O, l float64
	n = m.G0
	b = n - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+256)) < 131073 {
		goto b
	}
	Fn465(m, b+256)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	e = q + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+224)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	O = *(*float64)(unsafe.Add(a, uint32(e)+216))
	*(*float64)(unsafe.Add(a, uint32(l0))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	Fn2092(m, b+224, b+128, 75712, 1247760)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn1291(m, b+240, b+112, b+96, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn2092(m, b+160, b+64, 75032, 1247832)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+160))
	d = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	if d == 0 {
		goto d
	}
	if d != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(l) != 0 {
		goto c
	}
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	Fn1302(m, b+208, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if v == 0 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn718(m, b+192, b+16, 75032, b, 1247904, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
c:
	m.G0 = b + 2304
	return
a:
	return
e:
	Fn1983(m, 42, 72808)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn92(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var E, b, F, G, e, H, I, o, p, q, f, J, r, s, K, L int32
	var g, h, i, t, u, v, w, j, d, N, O, P, k, l, n int32
	var c, x, y, Q, R, S, T, z, A, U, V, W, X, B, C, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, D, ar, as, at float64
	E = m.G0
	b = E - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+288)) < 131073 {
		goto e
	}
	Fn465(m, b+288)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if e < 6 {
		goto b
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ap) == 0) != 0 {
		goto b
	}
	if e|128 == 195 {
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	Fn651(m, b+272, b+160, b+144)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	Fn888(m, b+256, b+128, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	o = b + 96
	p = 91496
	q = 1
	B = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if B&-129 == 67 {
		goto i
	}
	d = 0
c:
	if d != 0 {
		goto j
	}
	D = float64(102968)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = D
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	Fn602(m, b+224, b+80, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if ab != 1 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if ac != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	ar = *(*float64)(unsafe.Add(a, uint32(b)+224))
	as = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_add(ar, as)
l:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		goto m
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	k = b + 16
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto g
	}
	if l&2147483519 == 67 {
		goto g
	}
	at = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(at) != 0) != 0 {
		n = k
		goto n
	}
g:
	n = b
n:
	al = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
o:
	m.G0 = b + 2336
	return
a:
	return
b:
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	goto h
i:
	aq = *(*float64)(unsafe.Add(a, uint32(o)))
	f = base.I32_trunc_sat_f64_u(aq)
	if p == f {
		d = 1
		goto c
	}
	J = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = r + f
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if K != q {
		j = J
		goto d
	}
	if B == 195 {
		goto p
	}
	L = Fn2073(m, p, f, q)
	a = m.M
	d = L
	goto c
d:
	d = j
	goto c
p:
	g = s + 4
	h = r + 91500
	i = 0
q:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = base.B2i32(t == u)
	if t != u {
		j = v
		goto d
	}
	w = 1
	if i != 0 {
		g = g + w
		h = h + w
		i = i + -1
		goto q
	}
	j = v
	goto d
j:
	D = float64(102960)
	goto k
f:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	Fn602(m, b+208, b+48, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto l
m:
	an = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto o
}
func Fn95(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, C, D, E, F, G, H, I, J, k, l, n, i, e, K int32
	var L, N, d, f, o, O, p, P, j, q, r, Q, R, s, S, T int32
	var U, V int32
	var g, W, X, Y, Z, aa, ab, ac, ad, ae, t, u, v, w, x, h int64
	var y, z, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, A int64
	var as, at, c float64
	B = m.G0
	b = B - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+224)) < 131073 {
		goto c
	}
	Fn465(m, b+224)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Fn2092(m, b+176, b+144, 99496, 1134936)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+176))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Y
	*(*float64)(unsafe.Add(a, uint32(l3))) = as
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	Fn2092(m, b+176, b+128, 99520, 1135008)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if G != 7 {
		goto g
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(at) == 0 {
		goto d
	}
g:
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	Fn2092(m, b+208, b+112, 99520, 1135080)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if I != 72 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	k = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	l = 72
	n = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[3]))))
	i = k * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	K = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if uint32(K) <= uint32(e) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4]))) = e + n
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(e)>>4)))) = uint8(l)
	d = e
j:
	f = J + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	o = b + 32
	c = *(*float64)(unsafe.Add(a, uint32(o)))
	t = *(*int64)(unsafe.Add(a, uint32(o)+8))
	u = t + -1
	if 3 < uint64(u) {
		goto b
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	v = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(v) {
		goto l
	}
	w = v
m:
	h = w
e:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	s = R + d
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	if h == 0 {
		goto n
	}
	y = h
o:
	*(*int64)(unsafe.Add(a, uint32(s+Q)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(d)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	Fn660(m, b+176, b+16, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V == 0 {
		goto p
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
q:
	m.G0 = b + 2272
	return
a:
	return
h:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	Fn2092(m, b+192, b+96, 108416, 1256040)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	Fn1291(m, b+176, b+80, b+64, b+48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
i:
	N = Fn1985(m, n, l)
	a = m.M
	d = N
	goto j
b:
	h = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
k:
	if base.F64_ge(c, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	r = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
s:
	h = base.I64_extend_i32_u(r) | -2212217395085312
	goto e
l:
	w = 9221120237041090560
	goto m
f:
	O = 0
	p = Fn1963(m, O, 4)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	j = p + P
	x = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(c, float64(0))
	if uint64(x) < 4294967296 {
		goto t
	}
	q = 2
u:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	r = p
	goto s
t:
	q = 1
	goto u
n:
	y = -2243003720663040
	goto o
p:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto q
}
func Fn97(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, b, L, N, l, n, o, p, q, j, g, O, P, Q, f, h int32
	var r, R, s, S, k, t, u, T, U, v, V, W, X int32
	var w, x, y, z, A, B, C, D, E, i, F, e, G, H, I, Y int64
	var c, Z, aa, ab, ac int64
	var J, d float64
	K = m.G0
	b = K - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+320)) < 131073 {
		goto c
	}
	Fn465(m, b+320)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = l + l1
	J = *(*float64)(unsafe.Add(a, uint32(n)+2360))
	x = int64(*(*uint8)(unsafe.Add(a, uint32(n)+2368)))
	if x != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(J) != 0 {
		goto d
	}
	o = 72
	p = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[3]))))
	j = p * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	if uint32(O) <= uint32(g) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4]))) = g + q
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(g)>>4)))) = uint8(o)
	f = g
h:
	h = l + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	y = 4644354707911868416
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	r = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(r)))
	A = *(*int64)(unsafe.Add(a, uint32(r)+8))
	B = A + -1
	if 3 < uint64(B) {
		goto b
	}
	switch base.I32_wrap_i64(B) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto i
	}
	C = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(C) {
		goto j
	}
	D = C
k:
	i = D
e:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	v = U + f
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	if i == 0 {
		goto l
	}
	F = i
m:
	*(*int64)(unsafe.Add(a, uint32(v+T)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	G = 4644354707911868416
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(f)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn232(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn742(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn1981(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2368
	return
g:
	Q = Fn1985(m, q, o)
	a = m.M
	f = Q
	goto h
b:
	i = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
i:
	if base.F64_ge(d, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
n:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	u = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
o:
	i = base.I64_extend_i32_u(u) | -2212217395085312
	goto e
j:
	D = 9221120237041090560
	goto k
f:
	R = 0
	s = Fn1963(m, R, 4)
	a = m.M
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	k = s + S
	E = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(E) < 4294967296 {
		goto p
	}
	t = 2
q:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	u = s
	goto o
p:
	t = 1
	goto q
l:
	F = -2243003720663040
	goto m
}
func Fn153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, e, j, k, h, f, R, S, T, U, c, V, g int32
	var l, n, W, o, X, p, q, Y, d, Z, r, aa, s, t, ab, ac int32
	var u, v, ad, ae, w, x, af, y, ag, z, A, ah, ai, aj, ak, al int32
	var am, B, an, C, ao, D, E, ap int32
	var F, G, H, aq, ar, I, as, at, au, av, aw, ax, ay, i, J, az int64
	var aA, aB, K, aC, aD, aE, L int64
	var aF, aG, aH, N, aI float64
	O = m.G0
	b = O - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+160)) < 131073 {
		goto d
	}
	Fn465(m, b+160)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	j = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[3]))))
	h = j * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	if uint32(R) <= uint32(f) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4]))) = f + k
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	T = 37
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(f)>>4)))) = uint8(T)
	c = f
g:
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(V+c))) = l1
	g = c + 32
	l = 0
h:
	n = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	o = W + g
	*(*uint8)(unsafe.Add(a, uint32(o+-16))) = uint8(n)
	G = 0
	*(*int64)(unsafe.Add(a, uint32(o+-24))) = G
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	p = X + g
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(p+-8))) = G
	q = l + 2
	if 2 != q {
		g = g + 32
		l = q
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Y+c)+4)) = 2
	d = e + c
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aF
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto b
	}
	Z = 0
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	if r == Z {
		goto b
	}
	if uint32(c) < uint32(r) {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, _consts[13]))
	s = int32(uint32(c) >> 5)
	t = aa + s&134217472 + s&224
	aq = *(*int64)(unsafe.Add(a, uint32(t)))
	ar = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if aq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ar^-1) == 0 {
		goto b
	}
i:
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(c)>>9)))) = uint8(ac)
b:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = e + u
	aG = *(*float64)(unsafe.Add(a, uint32(v)+1720))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = aG
	I = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1728)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	Fn143(m, b+112, u, b+96, b+80)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	w = e + ae
	aH = *(*float64)(unsafe.Add(a, uint32(w)+1720))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1728)))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aH
	if uint32(x) < 3 {
		goto c
	}
	af = 0
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	if y == af {
		goto c
	}
	if uint32(c) < uint32(y) {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, _consts[13]))
	z = int32(uint32(c) >> 5)
	A = ag + z&134217472 + z&224
	av = *(*int64)(unsafe.Add(a, uint32(A)))
	aw = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if av&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aw^-1) == 0 {
		goto c
	}
j:
	ah = *(*int32)(unsafe.Add(a, _consts[12]))
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(c)>>9)))) = uint8(ai)
c:
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn2092(m, b+112, b+64, 88704, 1122408)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	N = *(*float64)(unsafe.Add(a, uint32(b)+112))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = N
	if i == 0 {
		goto k
	}
	if i != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto e
	}
k:
	Fn1983(m, 42, 73624)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	U = Fn1985(m, k, 37)
	a = m.M
	c = U
	goto g
e:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[14]))
	B = Fn1963(m, al, 6)
	a = m.M
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	C = B + an
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C))) = am + 171
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(B)
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	az = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	Fn1315(m, b+112, b+48, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = e + D
	aI = *(*float64)(unsafe.Add(a, uint32(E)+1736))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = aI
	K = int64(*(*uint8)(unsafe.Add(a, uint32(E)+1744)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn143(m, b+112, D, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	m.G0 = b + 2208
	return
}
func Fn156(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, u, v, w, x int32
	var c, y, z, d, e, f, A, B, C, D, E, F, G, H, g, h int64
	var i, I, J, K, L, N, O, P, Q, j int64
	var R, S float64
	k = m.G0
	b = k - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+224)) < 131073 {
		goto b
	}
	Fn465(m, b+224)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn2092(m, b+192, b+144, 76752, 1132488)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if d == 0 {
		goto e
	}
	if d != 7 {
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(R) != 0 {
		goto c
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	Fn1292(m, b+208, b+128, b+112)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	Fn718(m, b+192, b+96, 76752, b+80, 1132560, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn2092(m, b+192, b+64, 76840, 1132632)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if g == 0 {
		goto g
	}
	if g != 7 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto d
	}
g:
	h = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	Fn1292(m, b+192, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	if t == 0 {
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn718(m, b+192, b+16, 76840, b, 1132704, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2272
	return
a:
	return
h:
	Fn1983(m, 42, 72808)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1983(m, 42, 72808)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, w, x, y, l, z, f, A, B, C, d, D, g, h, i int32
	var E, F int32
	var G, n, o, p, q, j, H float64
	var e, r, I, J, K, s, L, N, k, O, P, Q, R, S, T, U int64
	var V, c, t, u, W, X int64
	v = m.G0
	b = v - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+304)) < 131073 {
		goto c
	}
	Fn465(m, b+304)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	l = y + l1
	G = *(*float64)(unsafe.Add(a, uint32(l)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = G
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	r = int64(*(*uint8)(unsafe.Add(a, uint32(l)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn1291(m, b+272, b+160, b+144, b+128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(s+-1) {
		goto g
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+272))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto d
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	t = 4679825502779736064
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn742(m, b+240, b+64, b+48, b+32, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Fn1981(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto h
	}
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	g = b + 96
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 6 {
		goto f
	}
	if h&2147483519 == 67 {
		goto f
	}
	H = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(H) != 0) != 0 {
		i = g
		goto i
	}
f:
	i = b + 80
i:
	S = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
j:
	m.G0 = b + 2352
	return
g:
	if s == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	f = b + 112
	k = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if k != 1 {
		goto k
	}
	p = *(*float64)(unsafe.Add(a, uint32(f)))
	q = float64(0)
	d = base.F64_gt(p, q) | base.F64_lt(p, q)
b:
	if d == 0 {
		goto e
	}
	goto d
k:
	j = *(*float64)(unsafe.Add(a, uint32(f)))
	if k&-129 == 67 {
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[1]))
		C = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(j))))
		d = base.B2i32(C != A)
		goto b
	}
	if k == 4 {
		d = base.F64_ne(j, float64(0))
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(j) != 0)
	goto b
h:
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto j
}
func Fn183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aj, b, ak, al, g, j, am, G, an, H, I, r, k, ao, ap, aq int32
	var ar, l, as, at, n, J, K, L, f, au, av, N, aw, ax, c, ay int32
	var h, s, O, t, az, aA, aB, u, v, w, aC, aD, P, Q, aE, aF int32
	var R, aG, S, T, x, o, aH, aI, aJ, aK, p, aL, aM, q, U, V int32
	var W, d, aN, X, aO, aP, e, aQ, i, y, Y, z, aR, aS, aT, A int32
	var B, C, aU, aV, Z, aa, aW, aX, D, E, F int32
	var ab, aY, ac, ad, aZ, ae, a0, a1, a2, a3, af, ag, a4, ah, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, ai, bi, bj, bk float64
	aj = m.G0
	b = aj - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+176)) < 131073 {
		goto b
	}
	Fn465(m, b+176)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	j = g + l1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+128)))
	bg = *(*float64)(unsafe.Add(a, uint32(j)+120))
	bh = *(*float64)(unsafe.Add(a, uint32(l4)))
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	G = b + 160
	an = 2
	H = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[3]))))
	r = H * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	if uint32(ao) <= uint32(k) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = k + I
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	aq = 7
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(k)>>4)))) = uint8(aq)
	l = k
e:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_convert_i32_u(l)
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	n = at + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(an)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(as)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	J = l + 16
	K = 2147483647
	if uint32(J) < uint32(K) {
		goto f
	}
	L = K
g:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = L
	ai = *(*float64)(unsafe.Add(a, uint32(b)+160))
	f = g + base.I32_trunc_sat_f64_u(ai)
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aY)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bh
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = -4616189618054758400
	av = 2
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(av)
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if N != 0 {
		goto h
	}
	aw = 0
	ax = m.G0
	c = ax - 32
	m.G0 = c
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[18])))
	s = Fn2053(m, h, h)
	a = m.M
	O = h << 3
	if O == aw {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	az = *(*int32)(unsafe.Add(a, uint32(t+s)+4))
	base.MemoryCopy(m, t+az, t+75216, O)
i:
	if h < 1 {
		goto j
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	u = 75216
	v = aA
	w = aB
k:
	ac = *(*int64)(unsafe.Add(a, uint32(w+u)))
	if ac&-8796093022208 != -1618481116086272 {
		P = w
		goto l
	}
	aC = Fn2062(m, base.I32_wrap_i64(ac))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(aC)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ
	Fn2059(m, s, v, c)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	P = aD
l:
	Q = v + 1
	if h != Q {
		u = u + 8
		v = Q
		w = P
		goto k
	}
j:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(s)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	Fn994(m, b+112, b+80, 1053720, b+64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
m:
	bi = *(*float64)(unsafe.Add(a, uint32(j)+344))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+352)))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	R = b + 144
	aG = 3
	S = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[3]))))
	x = S * 12
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	if uint32(aH) <= uint32(o) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4]))) = o + T
	aI = *(*int32)(unsafe.Add(a, _consts[6]))
	aJ = 7
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(o)>>4)))) = uint8(aJ)
	p = o
o:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_convert_i32_u(p)
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	q = aM + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(aG)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aL)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	U = p + 16
	V = 2147483647
	if uint32(U) < uint32(V) {
		goto p
	}
	W = V
q:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = W
	bj = *(*float64)(unsafe.Add(a, uint32(b)+144))
	d = g + base.I32_trunc_sat_f64_u(bj)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bg
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ai
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bi
	aN = 3
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aN)
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	if X != 0 {
		goto r
	}
	aO = 0
	aP = m.G0
	e = aP - 32
	m.G0 = e
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[19])))
	y = Fn2053(m, i, i)
	a = m.M
	Y = i << 3
	if Y == aO {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = *(*int32)(unsafe.Add(a, uint32(z+y)+4))
	base.MemoryCopy(m, z+aR, z+75248, Y)
s:
	if i < 1 {
		goto t
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	A = 75248
	B = aS
	C = aT
u:
	af = *(*int64)(unsafe.Add(a, uint32(C+A)))
	if af&-8796093022208 != -1618481116086272 {
		Z = C
		goto v
	}
	aU = Fn2062(m, base.I32_wrap_i64(af))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(aU)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ag
	a4 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = a4
	Fn2059(m, y, B, e)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = aV
v:
	aa = B + 1
	if i != aa {
		A = A + 8
		B = aa
		C = Z
		goto u
	}
t:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(y)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	Fn994(m, b+112, b+48, 1053792, b+32)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
w:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aX == 0 {
		goto x
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	D = b + 16
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E < 6 {
		goto c
	}
	if E&2147483519 == 67 {
		goto c
	}
	bk = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.B2i32(E != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bk) != 0) != 0 {
		F = D
		goto y
	}
c:
	F = b
y:
	bc = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
z:
	m.G0 = b + 2224
	return
a:
	return
d:
	ar = Fn1985(m, I, 7)
	a = m.M
	l = ar
	goto e
f:
	L = J
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(N)
	goto m
n:
	aK = Fn1985(m, T, 7)
	a = m.M
	p = aK
	goto o
p:
	W = U
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(X)
	goto w
x:
	be = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto z
}
func Fn214(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, j, k, L, N, p, O, q, r, s, l, e, P int32
	var Q, R, d, f, t, S, u, T, n, v, w, U, V, x, W, X int32
	var Y, Z int32
	var g, y, aa, o, h, z, ab, ac, ad, ae, af, A, B, C, D, E int64
	var i, F, G, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, H int64
	var ar, as, at, c float64
	I = m.G0
	b = I - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+304)) < 131073 {
		goto c
	}
	Fn465(m, b+304)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = j + l1
	ar = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ar
	y = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	aa = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn2092(m, b+272, b+160, 88664, 1249272)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if o == 0 {
		goto d
	}
	if o != 7 {
		goto g
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(as) == 0 {
		goto d
	}
g:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	p = j + N
	at = *(*float64)(unsafe.Add(a, uint32(p)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = at
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	z = int64(*(*uint8)(unsafe.Add(a, uint32(p)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	Fn1291(m, b+240, b+144, b+128, b+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if base.I32_wrap_i64(o) != 72 {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	r = 72
	s = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[3]))))
	l = q * 12
	e = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	P = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	if uint32(P) <= uint32(e) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4]))) = e + s
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(e)>>4)))) = uint8(r)
	d = e
j:
	f = j + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	ae = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	t = b + 32
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	A = *(*int64)(unsafe.Add(a, uint32(t)+8))
	B = A + -1
	if 3 < uint64(B) {
		goto b
	}
	switch base.I32_wrap_i64(B) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	C = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(C) {
		goto l
	}
	D = C
m:
	i = D
e:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	x = V + d
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	if i == 0 {
		goto n
	}
	F = i
o:
	*(*int64)(unsafe.Add(a, uint32(x+U)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(d)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	Fn660(m, b+192, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
p:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2352
	return
a:
	return
d:
	Fn1983(m, 42, 73624)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	Fn2092(m, b+224, b+96, 108416, 1269576)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	Fn1291(m, b+192, b+80, b+64, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto p
i:
	R = Fn1985(m, s, r)
	a = m.M
	d = R
	goto j
b:
	i = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
k:
	if base.F64_ge(c, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
q:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	w = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
r:
	i = base.I64_extend_i32_u(w) | -2212217395085312
	goto e
l:
	D = 9221120237041090560
	goto m
f:
	S = 0
	u = Fn1963(m, S, 4)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	n = u + T
	E = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(n))) = base.F64_lt(c, float64(0))
	if uint64(E) < 4294967296 {
		goto s
	}
	v = 2
t:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	w = u
	goto r
s:
	v = 1
	goto t
n:
	F = -2243003720663040
	goto o
}
func Fn235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, K, L, l, n, o, j, g, N, O, P, f, h int32
	var p, Q, q, R, k, r, s, S, T, t, U, V, W int32
	var u, X, Y, Z, v, w, x, y, z, A, B, C, i, D, e, E int64
	var F, G, aa, c, ab, ac, ad, ae int64
	var d float64
	H = m.G0
	b = H - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+320)) < 131073 {
		goto c
	}
	Fn465(m, b+320)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if X&4294967167 != 67 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto g
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
h:
	m.G0 = b + 2368
	return
a:
	return
f:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	l = 72
	n = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[3]))))
	j = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	if uint32(N) <= uint32(g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4]))) = g + o
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(g)>>4)))) = uint8(l)
	f = g
j:
	h = L + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	w = 4647151865492930560
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	p = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(p)))
	y = *(*int64)(unsafe.Add(a, uint32(p)+8))
	z = y + -1
	if 3 < uint64(z) {
		goto b
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	A = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(A) {
		goto l
	}
	B = A
m:
	i = B
d:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	t = T + f
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	if i == 0 {
		goto n
	}
	D = i
o:
	*(*int64)(unsafe.Add(a, uint32(t+S)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	E = 4647151865492930560
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(f)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	Fn232(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn742(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	Fn1981(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto h
i:
	P = Fn1985(m, o, l)
	a = m.M
	f = P
	goto j
b:
	i = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto d
k:
	if base.F64_ge(d, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
q:
	i = base.I64_extend_i32_u(s) | -2212217395085312
	goto d
l:
	B = 9221120237041090560
	goto m
e:
	Q = 0
	q = Fn1963(m, Q, 4)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	k = q + R
	C = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(C) < 4294967296 {
		goto r
	}
	r = 2
s:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	s = q
	goto q
r:
	r = 1
	goto s
n:
	D = -2243003720663040
	goto o
}
func Fn247(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, Q, n, g, o, p, q, k, h, R, S, T, f, i int32
	var r, U, s, V, l, t, u, W, X, v, Y, Z, aa, ab, ac, w int32
	var ad, x, y, ae, af int32
	var z, A, B, C, D, E, F, G, H, j, I, e, J, K, L, ag int64
	var c, ah, ai, aj, ak, al, am int64
	var N, d float64
	O = m.G0
	b = O - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+320)) < 131073 {
		goto c
	}
	Fn465(m, b+320)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	g = n + l1
	N = *(*float64)(unsafe.Add(a, uint32(g)+2312))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2320)))
	if A != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto d
	}
	o = 72
	p = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[3]))))
	k = p * 12
	h = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	if uint32(R) <= uint32(h) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4]))) = h + q
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(h)>>4)))) = uint8(o)
	f = h
i:
	i = n + f
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	B = 4646782429585997824
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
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
		goto j
	}
	F = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(F) {
		goto k
	}
	G = F
l:
	j = G
e:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	v = X + f
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	if j == 0 {
		goto m
	}
	I = j
n:
	*(*int64)(unsafe.Add(a, uint32(v+W)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	J = 4646782429585997824
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(f)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	ag = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn232(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	Fn742(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	Fn1981(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	ab = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+2320)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(g)+2312)) = 0
	ac = 0
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	if w == ac {
		goto f
	}
	if uint32(l1) < uint32(w) {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, _consts[13]))
	x = int32(uint32(l1) >> 5)
	y = ad + x&134217472 + x&224
	al = *(*int64)(unsafe.Add(a, uint32(y)))
	am = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if al&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(am^-1) == 0 {
		goto f
	}
o:
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(l1)>>9)))) = uint8(af)
f:
	m.G0 = b + 2368
	return
h:
	T = Fn1985(m, q, o)
	a = m.M
	f = T
	goto i
b:
	j = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
j:
	if base.F64_ge(d, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	u = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
q:
	j = base.I64_extend_i32_u(u) | -2212217395085312
	goto e
k:
	G = 9221120237041090560
	goto l
g:
	U = 0
	s = Fn1963(m, U, 4)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	l = s + V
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
m:
	I = -2243003720663040
	goto n
}
func Fn260(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, b, az, aA, s, G, H, t, g, aB, aC, aD, aE, c, aF, h int32
	var I, J, aG, K, aH, L, N, aI, i, aJ, O, aK, P, Q, aL, aM int32
	var R, aN, S, T, u, j, aO, aP, aQ, aR, k, aS, aT, l, U, V int32
	var W, aU, X, aV, Y, Z, aW, aX, v, aY, aZ, a0, n, a1, a2, aa int32
	var a3, ab, ac, a4, ad, ae, w, o, a5, a6, a7, a8, p, a9, ba, q int32
	var af, ag, ah, e, bb, bc, bd, ai, be, bf, d, bg, f, x, aj, y int32
	var bh, bi, bj, z, A, B, bk, bl, ak, al, bm, bn int32
	var r, am, an, bo, bp, bq, C, br, bs, D, bt, bu, bv, E, ao, ap int64
	var aq, bw, ar, bx, by, bz, as, at, bA, bB, bC, bD int64
	var bE, bF, au, av, aw, ax, F, bG float64
	ay = m.G0
	b = ay - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(az-(b+176)) < 131073 {
		goto f
	}
	Fn465(m, b+176)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[3]))))
	t = G * 12
	g = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	aB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if uint32(aB) <= uint32(g) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4]))) = g + H
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	aD = 37
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(g)>>4)))) = uint8(aD)
	c = g
i:
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aF+c))) = l1
	h = c + 32
	I = 0
j:
	J = 0
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	K = aG + h
	*(*uint8)(unsafe.Add(a, uint32(K+-16))) = uint8(J)
	am = 0
	*(*int64)(unsafe.Add(a, uint32(K+-24))) = am
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	L = aH + h
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(L+-8))) = am
	N = I + 2
	if 2 != N {
		h = h + 32
		I = N
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aI+c)+4)) = 2
	i = s + c
	bE = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = bE
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(an)
	if uint32(base.I32_wrap_i64(an)) < 3 {
		goto b
	}
	aJ = 0
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	if O == aJ {
		goto b
	}
	if uint32(c) < uint32(O) {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, _consts[13]))
	P = int32(uint32(c) >> 5)
	Q = aK + P&134217472 + P&224
	bo = *(*int64)(unsafe.Add(a, uint32(Q)))
	bp = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	if bo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bp^-1) == 0 {
		goto b
	}
k:
	aL = *(*int32)(unsafe.Add(a, _consts[12]))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(c)>>9)))) = uint8(aM)
b:
	R = b + 160
	aN = 2
	S = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[3]))))
	u = S * 12
	j = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	aO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if uint32(aO) <= uint32(j) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = j + T
	aP = *(*int32)(unsafe.Add(a, _consts[6]))
	aQ = 7
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(j)>>4)))) = uint8(aQ)
	k = j
m:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_convert_i32_u(k)
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	l = aT + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(aN)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aS)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	U = k + 16
	V = 2147483647
	if uint32(U) < uint32(V) {
		goto n
	}
	W = V
o:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = W
	bq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(C)
	bF = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = bF
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto c
	}
	aU = 0
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	if X == aU {
		goto c
	}
	if uint32(c) < uint32(X) {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, _consts[13]))
	Y = int32(uint32(c) >> 5)
	Z = aV + Y&134217472 + Y&224
	br = *(*int64)(unsafe.Add(a, uint32(Z)))
	bs = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	if br&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bs^-1) == 0 {
		goto c
	}
p:
	aW = *(*int32)(unsafe.Add(a, _consts[12]))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(c)>>9)))) = uint8(aX)
c:
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bt
	if 1 < uint64(D+-1) {
		goto q
	}
	au = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto g
	}
d:
	m.G0 = b + 2224
	return
a:
	return
h:
	aE = Fn1985(m, H, 37)
	a = m.M
	c = aE
	goto i
l:
	aR = Fn1985(m, T, 7)
	a = m.M
	k = aR
	goto m
n:
	W = U
	goto o
g:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[14]))
	aa = Fn1963(m, a1, 6)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = aa + a3
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ab))) = a2 + 277
	ac = b + 144
	a4 = 3
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[3]))))
	w = ad * 12
	o = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	if uint32(a5) <= uint32(o) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4]))) = o + ae
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
	a7 = 7
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(o)>>4)))) = uint8(a7)
	p = o
s:
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_convert_i32_u(p)
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	q = ba + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(a4)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(a9)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	af = p + 16
	ag = 2147483647
	if uint32(af) < uint32(ag) {
		goto t
	}
	ah = ag
u:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ah
	bG = *(*float64)(unsafe.Add(a, uint32(b)+144))
	e = s + base.I32_trunc_sat_f64_u(bG)
	bb = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bb)
	bc = 1538
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(bc)
	ao = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ao
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(aa)
	bd = 3
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bd)
	ai = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20])))
	if ai != 0 {
		goto v
	}
	be = 0
	bf = m.G0
	d = bf - 32
	m.G0 = d
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[21])))
	x = Fn2053(m, f, f)
	a = m.M
	aj = f << 3
	if aj == be {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+bh, y+104656, aj)
w:
	if f < 1 {
		goto x
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	z = 104656
	A = bi
	B = bj
y:
	ap = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if ap&-8796093022208 != -1618481116086272 {
		ak = B
		goto z
	}
	bk = Fn2062(m, base.I32_wrap_i64(ap))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(bk)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aq
	bw = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bw
	Fn2059(m, x, A, d)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = bl
z:
	al = A + 1
	if f != al {
		z = z + 8
		A = al
		B = ak
		goto y
	}
x:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(x)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	bx = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	Fn994(m, b+112, b+64, 1060704, b+48)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
A:
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = 4681698520837652480
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	bA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	bC = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	Fn663(m, b+112, b+32, b+16, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto d
q:
	if D == 0 {
		goto d
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	v = b + 80
	E = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if E != 1 {
		goto B
	}
	aw = *(*float64)(unsafe.Add(a, uint32(v)))
	ax = float64(0)
	n = base.F64_gt(aw, ax) | base.F64_lt(aw, ax)
e:
	if n == 0 {
		goto d
	}
	goto g
B:
	F = *(*float64)(unsafe.Add(a, uint32(v)))
	if E&-129 == 67 {
		aY = 0
		aZ = *(*int32)(unsafe.Add(a, _consts[1]))
		a0 = *(*int32)(unsafe.Add(a, uint32(aZ+base.I32_trunc_sat_f64_u(F))))
		n = base.B2i32(a0 != aY)
		goto e
	}
	if E == 4 {
		n = base.F64_ne(F, float64(0))
		goto e
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(F) != 0)
	goto e
r:
	a8 = Fn1985(m, ae, 7)
	a = m.M
	p = a8
	goto s
t:
	ah = af
	goto u
v:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ai)
	goto A
}
func Fn280(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, t, u, v int32
	var c, w, x, y, z, A, B, C, D, E, F, G, f, H, I, J int64
	var K, L, N, O, d, P, Q, g int64
	var h, R, S, T, e float64
	i = m.G0
	b = i - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+240)) < 131073 {
		goto b
	}
	Fn465(m, b+240)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	Fn2092(m, b+176, b+144, 88856, 1110096)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = float64(1)
	n = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if n != 7 {
		goto d
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(R) == 0 {
		e = h
		goto c
	}
d:
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	Fn2092(m, b+176, b+128, 88040, 1110168)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if p != 7 {
		goto e
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(S) == 0 {
		e = h
		goto c
	}
e:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	Fn2092(m, b+192, b+112, 88040, 1110240)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn2092(m, b+176, b+96, 73776, 1110312)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	T = *(*float64)(unsafe.Add(a, uint32(b)+176))
	e = base.F64_convert_i32_u(base.B2i32(G != 1) | base.F64_ne(T, float64(5)))
c:
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = e
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	Fn418(m, b+176, l1, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn317(m, b+176, l1, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn2092(m, b+224, b+32, 89696, 1110384)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn1302(m, b+176, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2288
		return
	}
a:
	return
}
func Fn284(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, N, O, l, e, n, o, p, j, f, P, Q, R, d, g int32
	var q, S, r, T, k, s, t, U, V, u, W, X, Y, Z, aa, ab int32
	var h, v, ac, ad, w, x, y, z, A, i, B, C, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, D, ap, E, F, G, H, I, J, aq int64
	var ar, K int64
	var as, c, at float64
	L = m.G0
	b = L - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+288)) < 131073 {
		goto c
	}
	Fn465(m, b+288)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	e = l + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	as = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = as
	if v != 72 {
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	o = 72
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[3]))))
	j = n * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	if uint32(P) <= uint32(f) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4]))) = f + p
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(f)>>4)))) = uint8(o)
	d = f
h:
	g = l + d
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	q = b + 112
	c = *(*float64)(unsafe.Add(a, uint32(q)))
	w = *(*int64)(unsafe.Add(a, uint32(q)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto i
	}
	y = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(y) {
		goto j
	}
	z = y
k:
	i = z
d:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	u = V + d
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	if i == 0 {
		goto l
	}
	B = i
m:
	*(*int64)(unsafe.Add(a, uint32(u+U)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(d)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn660(m, b+256, b+96, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
n:
	at = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = at
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	Fn2092(m, b+208, b+64, 87984, 1090224)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	Fn2092(m, b+208, b+48, 88000, 1090296)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	Fn1291(m, b+208, b+32, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		K = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
		*(*int64)(unsafe.Add(a, uint32(l0))) = K
		m.G0 = b + 2336
		return
	}
a:
	return
f:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	Fn2092(m, b+240, b+176, 108416, 1252944)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	Fn1291(m, b+256, b+160, b+144, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto n
g:
	R = Fn1985(m, p, o)
	a = m.M
	d = R
	goto h
b:
	i = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
i:
	if base.F64_ge(c, float64(0)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
o:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	t = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
p:
	i = base.I64_extend_i32_u(t) | -2212217395085312
	goto d
j:
	z = 9221120237041090560
	goto k
e:
	S = 0
	r = Fn1963(m, S, 4)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	k = r + T
	A = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(A) < 4294967296 {
		goto q
	}
	s = 2
r:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	t = r
	goto p
q:
	s = 1
	goto r
l:
	B = -2243003720663040
	goto m
}
func Fn330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, q, r, d, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, c, J int64
	var K, L, N, O, P, Q, R, S, T, U, V, e, f, W, X int64
	g = m.G0
	b = g - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+384)) < 131073 {
		goto b
	}
	Fn465(m, b+384)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	Fn2092(m, b+368, b+256, 85864, 1118736)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	Fn2092(m, b+352, b+240, 90360, 1118808)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	Fn2092(m, b+336, b+224, 88568, 1118880)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	Fn322(m, b+320, l1, b+208, b+192, b+176, b+160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	q = Fn1963(m, o, 6)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	d = q + r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 316
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	J = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	Fn329(m, b+272, b+144, l1, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn2092(m, b+272, b+32, 90360, 1119024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Fn323(m, l0, l1, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2432
		return
	}
a:
	return
}
func Fn383(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, d, p, q, r, s, f, t, g, u, v, w int32
	var x, y int32
	var c, h, z, A, B, C, D, E, e, F, G, H, I, J, K, L int64
	var N, O, P, Q, R, S, T, U, V, W, i int64
	var X, j, Y float64
	k = m.G0
	b = k - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+256)) < 131073 {
		goto b
	}
	Fn465(m, b+256)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	d = o + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	X = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = X
	if h == c {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	Fn718(m, b+224, b+160, 108272, b+144, 1248552, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	Fn2092(m, b+208, b+128, 106712, 1248624)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	j = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = j
	if e == 0 {
		goto c
	}
	if e != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto c
	}
f:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[14]))
	f = Fn1963(m, r, 6)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	g = f + t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 405
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(f)
	F = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	Y = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = Y
	if base.I32_wrap_i64(e) != 32 {
		goto g
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn1038(m, b+176, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2304
	return
a:
	return
c:
	Fn1983(m, 42, 73624)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1983(m, 42, 72808)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	Fn2092(m, b+192, b+112, 31320, 1269432)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn1298(m, b+176, b+96, b+80, b+64, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, b, L, N, j, e, O, P, c, u, k, Q, R, S, v, w int32
	var x, y, l, T, n, o, U, V, W, X, Y, Z, f, aa, ab, z int32
	var g, A, ac, h, ad, p, q, r int32
	var B, C, ae, af, D, d, E, F, ag, ah, ai, aj, ak, G, al, am int64
	var H, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, s, aC, i, I, t, J, aD float64
	K = m.G0
	b = K - 2224
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+160)) < 131073 {
		goto d
	}
	Fn465(m, b+160)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
d:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	j = base.I32_wrap_i64(C)
	if j != 33 {
		goto h
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	e = b + 112
	O = 0
	P = m.G0
	c = P - 48
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	az = *(*float64)(unsafe.Add(a, uint32(b+96)))
	k = u + base.I32_trunc_sat_f64_u(az)
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if Q == O {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if R != 0 {
		goto j
	}
i:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
a:
	F = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	ag = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ag
	v = base.I32_wrap_i64(F)
	if v == 33 {
		goto k
	}
	if v != 6 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
f:
	m.G0 = c + 48
	aj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	w = b + 80
	x = 7664
	y = 6
	G = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if G&-129 == 67 {
		goto m
	}
	f = 0
b:
	s = base.F64_convert_i32_s(f)
n:
	if base.F64_eq(s, float64(0)) != 0 {
		i = s
		goto o
	}
	aC = *(*float64)(unsafe.Add(a, uint32(l4)))
	i = base.F64_convert_i32_u(base.B2i32(C&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aC) != 0))
o:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = i
	I = float64(0)
	if base.F64_gt(i, I)|base.F64_lt(i, I) != 1 {
		goto p
	}
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	Fn2092(m, b+128, b+64, 73488, 1067904)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	z = ab + l1
	t = *(*float64)(unsafe.Add(a, uint32(z)+56))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(z)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = t
	J = *(*float64)(unsafe.Add(a, uint32(b)+128))
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if H != 1 {
		goto q
	}
	h = base.B2i32(g == 1) & base.F64_eq(J, t)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(h)
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto r
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	p = b + 16
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q < 6 {
		goto g
	}
	if q&2147483519 == 67 {
		goto g
	}
	aD = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.B2i32(q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0) != 0 {
		r = p
		goto s
	}
g:
	r = b
s:
	av = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
t:
	m.G0 = b + 2224
	return
e:
	return
h:
	s = base.F64_convert_i32_u(base.B2i32(2 < uint32(j&-5)) & base.B2i32(j&-129 != 67))
	goto n
j:
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = *(*int64)(unsafe.Add(a, uint32(u+S)))
	if d == 0 {
		E = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		Fn1964(m, c+32, d)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto f
k:
	ah = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ai
	Fn1036(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	aA = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aA))
	goto f
m:
	aB = *(*float64)(unsafe.Add(a, uint32(w)))
	l = base.I32_trunc_sat_f64_u(aB)
	if x == l {
		f = 1
		goto b
	}
	T = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = n + l
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if U != y {
		goto u
	}
	if G == 195 {
		goto v
	}
	V = Fn2073(m, x, l, y)
	a = m.M
	f = V
	goto b
u:
	f = T
	goto b
v:
	W = *(*int32)(unsafe.Add(a, uint32(o+4)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	Y = *(*int32)(unsafe.Add(a, uint32(o+6)))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	f = base.B2i32(W == X) & base.B2i32(Y == Z)
	goto b
q:
	A = base.I32_wrap_i64(H)
	if A&-129 != 67 {
		goto w
	}
	if g&127 == 67 {
		an = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
		ao = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
		ap = *(*int64)(unsafe.Add(a, uint32(b)+2208))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
		aq = *(*int64)(unsafe.Add(a, uint32(b)+2216))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
		ac = Fn2075(m, b+48, b+32)
		a = m.M
		h = ac
		goto c
	}
w:
	if A != g {
		h = 0
		goto c
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(J) == base.I32_trunc_sat_f64_u(t))
	goto c
r:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto t
}
func Fn403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, C, D, E, o, p, h, F, e, G, q, H, r, I, s int32
	var t, J, i, j, k int32
	var f, K, L, N, g, u, O, P, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa, ab, ac, ad int64
	var c, v, l, w, ae, x, af, ag, y, d, z, n, A, ah float64
	B = m.G0
	b = B - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+240)) < 131073 {
		goto b
	}
	Fn465(m, b+240)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if K == 1 {
		o = l4
		goto d
	}
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	Fn773(m, b+208, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = b + 208
d:
	c = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_u(h)
	if h != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4629700416936869888
h:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto c
	}
	if j&2147483519 == 67 {
		goto c
	}
	ah = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ah) != 0) != 0 {
		k = i
		goto j
	}
c:
	k = b
j:
	aa = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
k:
	m.G0 = b + 2288
	return
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		p = 0
		goto l
	}
	v = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), v)), c)
	if base.F64_lt(l, float64(0)) != 0 {
		goto m
	}
	w = l
n:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
l:
	h = p
	goto f
m:
	w = base.F64_add(l, v)
	goto n
g:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	e = F + l1
	ae = *(*float64)(unsafe.Add(a, uint32(e)+2264))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ae
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2272)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn1291(m, b+192, b+96, b+80, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(e)+2280))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = x
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2288)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(q) & 255
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if R == 1 {
		r = b + 192
		goto o
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	Fn773(m, b+144, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = b + 144
o:
	af = *(*float64)(unsafe.Add(a, uint32(r)))
	if q&255 == 1 {
		y = x
		goto p
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn773(m, b+128, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+128))
	y = ag
p:
	d = base.F64_div(af, y)
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
r:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_s(31 - t)
	goto h
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		s = 0
		goto s
	}
	z = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), z)), d)
	if base.F64_lt(n, float64(0)) != 0 {
		goto t
	}
	A = n
u:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
s:
	t = s
	goto r
t:
	A = base.F64_add(n, z)
	goto u
i:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto k
}
func Fn415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, u, v, w, d, x, e, y, z int32
	var f, A, B, C, D, E, g, h, i, F, G, H, I, j, c, J int64
	var K, L, N, O, P, Q, R, S, T, U, k int64
	var V, l float64
	n = m.G0
	b = n - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+320)) < 131073 {
		goto b
	}
	Fn465(m, b+320)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	Fn2092(m, b+288, b+176, 89512, 1106712)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	V = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = V
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	Fn2092(m, b+256, b+160, 89536, 1106784)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	l = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = l
	switch base.I32_wrap_i64(g) {
	case 0:
		goto c
	default:
	case 7:
		goto d
	}
e:
	h = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	Fn718(m, b+256, b+144, 73776, b+128, 1106856, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	Fn2092(m, b+272, b+112, 88680, 1106928)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	d = Fn1963(m, v, 6)
	a = m.M
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 310
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(d)
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	Fn278(m, b+192, b+96, l1, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto g
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
h:
	m.G0 = b + 2368
	return
a:
	return
d:
	if base.I32_trunc_sat_f64_u(l) == 0 {
		goto f
	}
	goto e
c:
	Fn1983(m, 42, 72808)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto h
}
func Fn420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, r, c, s, t, u, v, w, x, y, z, A int32
	var e, f, B, C, g, h, D, E, i, j, F, d, G, H, k, I int64
	var J, K, L, N, l int64
	var O, P, Q, R, S, n, T float64
	o = m.G0
	b = o - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+224)) < 131073 {
		goto b
	}
	Fn465(m, b+224)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	c = r + l1
	O = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = O
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	Fn2092(m, b+192, b+96, 73776, 1239048)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if C != 1 {
		goto c
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_ne(P, float64(10)) != 0 {
		goto c
	}
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = Q
	if g == 0 {
		goto e
	}
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	i = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	Fn718(m, b+176, b+80, 73776, b+64, 1239120, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	R = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = R
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn2092(m, b+160, b+48, 88856, 1239192)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if v != 7 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto d
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = n
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	Fn2092(m, b+112, b+32, 88016, 1239264)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	T = *(*float64)(unsafe.Add(a, uint32(b)+112))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.B2i32(H == 1) & base.F64_eq(T, float64(0)))
	k = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn418(m, b+112, x, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
g:
	m.G0 = b + 2272
	return
a:
	return
e:
	Fn1983(m, 42, 72808)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto g
}
func Fn427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ac, b, ad, ae, o, s, t, p, h, af, ag, ah, ai, c, aj, i int32
	var u, v, ak, w, al, x, y, am, f, an, z, ao, A, B, ap, aq int32
	var ar, C, as, D, E, at, au, av, F, j, aw, ax, G, ay, H, I int32
	var J, K, q, k, az, aA, aB, g, l, L, aC, N, aD, r, O, P int32
	var aE, aF, Q, aG, aH, aI, aJ int32
	var e, R, S, aK, aL, T, aM, aN, aO, aP, U, V, W, X, Y, n int64
	var Z, aa, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, ab, d float64
	ac = m.G0
	b = ac - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ad-(b+176)) < 131073 {
		goto e
	}
	Fn465(m, b+176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[3]))))
	p = s * 12
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	af = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	if uint32(af) <= uint32(h) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4]))) = h + t
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = 37
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(h)>>4)))) = uint8(ah)
	c = h
j:
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aj+c))) = l1
	i = c + 32
	u = 0
k:
	v = 0
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	w = ak + i
	*(*uint8)(unsafe.Add(a, uint32(w+-16))) = uint8(v)
	R = 0
	*(*int64)(unsafe.Add(a, uint32(w+-24))) = R
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	x = al + i
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(x+-8))) = R
	y = u + 2
	if 2 != y {
		i = i + 32
		u = y
		goto k
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(am+c)+4)) = 2
	f = o + c
	a1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = a1
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(S)
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto b
	}
	an = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	if z == an {
		goto b
	}
	if uint32(c) < uint32(z) {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, _consts[13]))
	A = int32(uint32(c) >> 5)
	B = ao + A&134217472 + A&224
	aK = *(*int64)(unsafe.Add(a, uint32(B)))
	aL = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if aK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aL^-1) == 0 {
		goto b
	}
l:
	ap = *(*int32)(unsafe.Add(a, _consts[12]))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(c)>>9)))) = uint8(aq)
b:
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(T)
	a2 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = a2
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto c
	}
	ar = 0
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	if C == ar {
		goto c
	}
	if uint32(c) < uint32(C) {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, _consts[13]))
	D = int32(uint32(c) >> 5)
	E = as + D&134217472 + D&224
	aM = *(*int64)(unsafe.Add(a, uint32(E)))
	aN = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if aM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aN^-1) == 0 {
		goto c
	}
m:
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(c)>>9)))) = uint8(au)
c:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	F = o + av
	ab = *(*float64)(unsafe.Add(a, uint32(F)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ab
	j = int32(*(*uint8)(unsafe.Add(a, uint32(F)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(j)
	if j == 0 {
		goto f
	}
	if j != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(ab) == 0 {
		goto f
	}
n:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[14]))
	G = Fn1963(m, aw, 6)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	H = G + ay
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(H))) = ax + 371
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(G)
	if j != 72 {
		goto o
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	J = 72
	K = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[3]))))
	q = I * 12
	k = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
	az = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	if uint32(az) <= uint32(k) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4]))) = k + K
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(k)>>4)))) = uint8(J)
	g = k
q:
	l = o + g
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	aO = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	L = b + 32
	d = *(*float64)(unsafe.Add(a, uint32(L)))
	U = *(*int64)(unsafe.Add(a, uint32(L)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto d
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto r
	}
	W = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(W) {
		goto s
	}
	X = W
t:
	n = X
g:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = aF + g
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	if n == 0 {
		goto u
	}
	Z = n
v:
	*(*int64)(unsafe.Add(a, uint32(Q+aE)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(g)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	Fn660(m, l0, b+16, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
w:
	m.G0 = b + 2224
	return
a:
	return
i:
	ai = Fn1985(m, t, 37)
	a = m.M
	c = ai
	goto j
f:
	Fn1983(m, 42, 73624)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	Fn2092(m, b+128, b+96, 108416, 1269000)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	Fn1291(m, l0, b+80, b+64, b+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto w
p:
	aB = Fn1985(m, K, J)
	a = m.M
	g = aB
	goto q
d:
	n = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
r:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	P = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
y:
	n = base.I64_extend_i32_u(P) | -2212217395085312
	goto g
s:
	X = 9221120237041090560
	goto t
h:
	aC = 0
	N = Fn1963(m, aC, 4)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	r = N + aD
	Y = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(r))) = base.F64_lt(d, float64(0))
	if uint64(Y) < 4294967296 {
		goto z
	}
	O = 2
A:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	P = N
	goto y
z:
	O = 1
	goto A
u:
	Z = -2243003720663040
	goto v
}
func Fn456(m *base.Module, l0 float64) float64 {
	var d int64
	var e int32
	var h, i, b, j, k, c, l, a, g, f, n, o float64
	d = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(d)>>32)) & 2147483647
	if uint32(e) < 1072693248 {
		goto b
	}
	if e+-1072693248|base.I32_wrap_i64(d) != 0 {
		goto c
	}
	if -1 < d {
		goto d
	}
	h = float64(3.141592653589793)
e:
	return h
b:
	if uint32(e) < 1071644672 {
		goto f
	}
	if -1 < d {
		goto g
	}
	i = float64(1)
	b = base.F64_mul(base.F64_add(l0, i), float64(0.5))
	j = base.F64_sqrt(b)
	k = base.F64_sub(float64(1.5707963267948966), base.F64_add(j, base.F64_add(base.F64_mul(j, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), i))), float64(-6.123233995736766e-17))))
	return base.F64_add(k, k)
c:
	return base.F64_div(float64(0), base.F64_sub(l0, l0))
d:
	h = float64(0)
	goto e
a:
	return o
g:
	l = float64(1)
	a = base.F64_mul(base.F64_sub(l, l0), float64(0.5))
	g = base.F64_sqrt(a)
	f = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	n = base.F64_add(base.F64_add(base.F64_div(base.F64_sub(a, base.F64_mul(f, f)), base.F64_add(g, f)), base.F64_mul(g, base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), l)))), f)
	o = base.F64_add(n, n)
	goto a
f:
	if uint32(e) < 1012924417 {
		o = float64(1.5707963267948966)
		goto a
	}
	c = base.F64_mul(l0, l0)
	return base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(l0, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), l0), float64(1.5707963267948966))
}
func Fn461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, L, h, n, N, O, aM, P, Q, R, aN, S, o, T, p, U int32
	var V, W, X, Y, Z, q, aO, aa, ab, r, e, s, aP, t, ac, u int32
	var aQ, ad, ae, v, af, b, aR, ag, c, i, ah, w, x, y, j, ai int32
	var aj, f, ak, al, am, an, ao, ap, z, aq, A, ar, as, at, au, av int32
	var aw, B, aS, ax, ay, C, g, D, aT, E, az, F, aU, aA, aB, G int32
	var aC, d, H, I, k, aV, aD, aE, aW, aF, aG, aH, aX, aY, l, aI int32
	var aJ, J, aK, aL int64
	if l1 != 0 {
		goto f
	}
	K = 0
	if l0 == K {
		aI = K
		goto d
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	L = int32(1) << (uint(base.I32_wrap_i64(aJ)) % 32)
	h = l0 - L
	n = int32(int64(base.I32_wrap_i64(int64(uint64(aJ)>>5))) + int64(L))
	if 32768 < uint32(n+4) {
		goto g
	}
	N = 32 - base.I32_clz(n+3)
	O = N & 65535 << 2
	aM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(N)&65535)%64))+-4))) = aM
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[28]))) = h
	return 0
d:
	return aI
f:
	if l0 != 0 {
		goto h
	}
	S = l1 + 20
	if uint32(S) < uint32(l1+16) {
		goto i
	}
	o = S
j:
	T = 16
	if uint32(T) < uint32(o) {
		goto k
	}
	p = T
l:
	U = base.I32_clz(p + -1)
	if U != 0 {
		goto m
	}
	af = 0
n:
	b = af
a:
	if b == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(l1)<<5 | 4
	return b + 16
g:
	P = 16
	Q = 32 - base.I32_clz(int32(uint32(n+65543)>>(uint(P)%32))+-1)
	R = Q & 65535 << 2
	aN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(Q)&65535)%64))<<(uint(P)%32)+-4))) = aN
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[26]))) = h
	return 0
h:
	J = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	ag = base.I32_wrap_i64(J)
	c = int32(1) << (uint(ag) % 32)
	i = int32(int64(c) + int64(l1))
	ah = i + 4
	if uint32(ah) < uint32(i) {
		goto p
	}
	w = ah
q:
	if uint32(c) < uint32(w) {
		goto r
	}
	x = c
s:
	y = base.I32_wrap_i64(int64(uint64(J) >> 5))
	j = int32(int64(y) + int64(c))
	ai = 32 - base.I32_clz(j+3)
	aj = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(ai)&65535) % 64))
	f = l0 - c
	ak = j + 4
	if 32768 < uint32(ak) {
		goto t
	}
	al = base.I32_clz(x + -1)
	if al == 0 {
		goto c
	}
	if aj != base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(32-al)&65535)%64)) {
		goto c
	}
u:
	l = int32(int64(f) + int64(c))
e:
	*(*int64)(unsafe.Add(a, uint32(l+-8))) = J&31 | base.I64_extend_i32_u(l1)<<5
	aI = l
	goto d
o:
	aR = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = 48
	return aR
m:
	V = 32 - U
	W = V&65535 + -3
	if uint32(W) < 13 {
		goto v
	}
	X = 32 - base.I32_clz(int32(uint32(p+65539)>>16)+-1)
	Y = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(X)&65535) % 64))
	Z = X & 65535 << 2
	q = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[26])))
	if q == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Y<<16+q+-4)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[26]))) = aO
	b = q
	goto a
i:
	o = -1
	goto j
k:
	p = o
	goto l
v:
	r = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(V)&65535) % 64))
	e = W << 2
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	if s == 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r+s+-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))) = aP
	b = s
	goto a
w:
	aa = base.MemoryGrow(m, Y)
	a = m.M
	if aa == -1 {
		goto y
	}
	ab = aa << 16
z:
	b = ab
	goto a
y:
	ab = 0
	goto z
x:
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	if t&65535 != 0 {
		goto A
	}
	ac = 0
	u = *(*int32)(unsafe.Add(a, _consts[26]))
	if u == ac {
		goto B
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, _consts[26])) = aQ
	v = u
C:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))) = v + r
	b = v
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))) = t + r
	b = t
	goto a
B:
	ad = 1
	ae = base.MemoryGrow(m, ad)
	a = m.M
	if uint32(ae+ad) < 2 {
		af = ac
		goto n
	}
	v = ae << 16
	goto C
p:
	w = -1
	goto q
r:
	x = w
	goto s
c:
	ap = i + 4
	if uint32(ap) < uint32(i) {
		goto D
	}
	z = ap
E:
	aq = int32(1) << (uint(ag) % 32)
	if uint32(aq) < uint32(z) {
		goto F
	}
	A = aq
G:
	ar = base.I32_clz(A + -1)
	if ar != 0 {
		goto H
	}
	aC = 0
I:
	d = aC
b:
	if d == 0 {
		goto J
	}
	H = int32(int64(d) + int64(c))
	if uint32(l1) < uint32(y) {
		goto K
	}
	I = y
L:
	if I == 0 {
		goto M
	}
	k = 0
N:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0+k))))
	*(*uint8)(unsafe.Add(a, uint32(H+k))) = uint8(aV)
	aD = k + 1
	if uint32(aD) < uint32(I) {
		k = aD
		goto N
	}
M:
	if 32768 < uint32(ak) {
		goto O
	}
	aE = ai << 2
	aW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(f+aj+-4))) = aW
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[28]))) = f
	l = H
	goto e
t:
	aK = 1
	am = 32
	an = 16
	ao = -1
	aL = 65535
	if base.I32_wrap_i64(aK<<(uint(base.I64_extend_i32_u(am-base.I32_clz(int32(uint32(j+65543)>>(uint(an)%32))+ao))&aL)%64)) == base.I32_wrap_i64(aK<<(uint(base.I64_extend_i32_u(am-base.I32_clz(int32(uint32(x+65539)>>(uint(an)%32))+ao))&aL)%64)) {
		goto u
	}
	goto c
J:
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = 48
	return aY
H:
	as = 32 - ar
	at = as&65535 + -3
	if uint32(at) < 13 {
		goto P
	}
	au = 32 - base.I32_clz(int32(uint32(A+65539)>>16)+-1)
	av = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(au)&65535) % 64))
	aw = au & 65535 << 2
	B = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[26])))
	if B == 0 {
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(av<<16+B+-4)))
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[26]))) = aS
	d = B
	goto b
D:
	z = -1
	goto E
F:
	A = z
	goto G
P:
	C = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(as)&65535) % 64))
	g = at << 2
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	if D == 0 {
		goto R
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C+D+-4)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = aT
	d = D
	goto b
Q:
	ax = base.MemoryGrow(m, av)
	a = m.M
	if ax == -1 {
		goto S
	}
	ay = ax << 16
T:
	d = ay
	goto b
S:
	ay = 0
	goto T
R:
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	if E&65535 != 0 {
		goto U
	}
	az = 0
	F = *(*int32)(unsafe.Add(a, _consts[26]))
	if F == az {
		goto V
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, _consts[26])) = aU
	G = F
W:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25]))) = G + C
	d = G
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25]))) = E + C
	d = E
	goto b
V:
	aA = 1
	aB = base.MemoryGrow(m, aA)
	a = m.M
	if uint32(aB+aA) < 2 {
		aC = az
		goto I
	}
	G = aB << 16
	goto W
K:
	I = l1
	goto L
O:
	aF = 16
	aG = 32 - base.I32_clz(int32(uint32(j+65543)>>(uint(aF)%32))+-1)
	aH = aG & 65535 << 2
	aX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aG)&65535)%64))<<(uint(aF)%32)+-4))) = aX
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[26]))) = f
	l = H
	goto e
}
func Fn498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, p, h, i, q, r, s, t, u, v, e, f, g int32
	var c, w, j, k, x, y, z, A, B, C, D, E, F, G, d, H int64
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z int64
	var aa, ab, ac float64
	l = m.G0
	b = l - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+304)) < 131073 {
		goto b
	}
	Fn465(m, b+304)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	p = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	aa = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aa
	ab = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(ab))+12))
	if q == p {
		goto d
	}
	j = 4679550075116978176
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	Fn662(m, b+240, b+192, b+176, -2005222134)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	F = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	Fn1291(m, b+272, b+160, b+144, b+128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	L = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	Fn1040(m, b+256, b+64, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto f
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	ac = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ac) != 0) != 0 {
		g = e
		goto g
	}
c:
	g = b
g:
	W = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
h:
	m.G0 = b + 2352
	return
a:
	return
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	Fn576(m, b+272, b+112, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
f:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto h
}
func Fn499(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, aa, ab, ac, l, u, v, n, g, ad, ae, af, ag, c, ah int32
	var w, ai, x, aj, y, ak, z, al, A, B, am, an, ao, C, D, ap int32
	var E, aq, F, G, o, h, ar, as, at, au, i, av, aw, j, H, I int32
	var J, k, ax, ay, K, az, aA, d, aB, f, p, L, q, aC, aD, aE int32
	var r, s, t, aF, aG, N, O, aH, aI, P, Q, aJ, R, aK, aL int32
	var e, S, aM, aN, T, U, aO, V, aP, aQ, aR, aS, aT, W, X, Y int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4 float64
	Z = m.G0
	b = Z - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+224)) < 131073 {
		goto c
	}
	Fn465(m, b+224)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	ac = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[3]))))
	n = u * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	if uint32(ad) <= uint32(g) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4]))) = g + v
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	af = 37
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(g)>>4)))) = uint8(af)
	c = g
e:
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ah+c))) = ac
	w = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	x = ai + c + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(w)
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aj+c)+4)) = 1
	y = l + c
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(y)+8)) = a3
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(S)
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto b
	}
	ak = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	if z == ak {
		goto b
	}
	if uint32(c) < uint32(z) {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, _consts[13]))
	A = int32(uint32(c) >> 5)
	B = al + A&134217472 + A&224
	aM = *(*int64)(unsafe.Add(a, uint32(B)))
	aN = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if aM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aN^-1) == 0 {
		goto b
	}
f:
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(c)>>9)))) = uint8(an)
b:
	ao = 0
	C = *(*int32)(unsafe.Add(a, _consts[33]))
	D = Fn1963(m, ao, 6)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	E = D + ap
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(E))) = C + 42
	aq = 2
	F = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[3]))))
	o = F * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if uint32(ar) <= uint32(h) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4]))) = h + G
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(h)>>4)))) = uint8(at)
	i = h
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(i)
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	j = aw + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(aq)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	H = i + 16
	I = 2147483647
	if uint32(H) < uint32(I) {
		goto i
	}
	J = I
j:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = J
	a4 = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = l + base.I32_trunc_sat_f64_u(a4)
	ax = 6
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ax)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = base.F64_convert_i32_u(D)
	ay = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ay)
	K = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	if K != 0 {
		goto k
	}
	az = 0
	aA = m.G0
	d = aA - 32
	m.G0 = d
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[35])))
	p = Fn2053(m, f, f)
	a = m.M
	L = f << 3
	if L == az {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = *(*int32)(unsafe.Add(a, uint32(q+p)+4))
	base.MemoryCopy(m, q+aC, q+70152, L)
l:
	if f < 1 {
		goto m
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	r = 70152
	s = aD
	t = aE
n:
	T = *(*int64)(unsafe.Add(a, uint32(t+r)))
	if T&-8796093022208 != -1618481116086272 {
		N = t
		goto o
	}
	aF = Fn2062(m, base.I32_wrap_i64(T))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aF)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = U
	aO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aO
	Fn2059(m, p, s, d)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	N = aG
o:
	O = s + 1
	if f != O {
		r = r + 8
		s = O
		t = N
		goto n
	}
m:
	m.G0 = d + 32
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(p)
	aP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	Fn994(m, b+160, b+128, 1050544, b+112)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
p:
	aS = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	Fn621(m, b+208, b+96)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	P = 0
	Q = Fn1963(m, P, 6)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	R = Q + aJ
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R))) = C + 43
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(Q)
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	aU = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	Fn890(m, b+160, b+80, b+64, b+48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn622(m, b+160, b+32, b+16, b)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
d:
	ag = Fn1985(m, v, 37)
	a = m.M
	c = ag
	goto e
g:
	au = Fn1985(m, G, 7)
	a = m.M
	i = au
	goto h
i:
	J = H
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(K)
	goto p
}
func Fn517(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, b, X, Y, Z, aa, ab, v, w, o, g, ac, ad, ae, af, e int32
	var ag, x, h, y, ah, f, p, ai, c, z, aj, A, q, ak, al, am int32
	var an, ao, ap, r, aq, ar, as, i, at, B, au, C, D, s, j, av int32
	var aw, ax, ay, k, az, aA, l, E, F, G, aB, aC, aD int32
	var n, aE, aF, H, aG, aH, aI, aJ, aK, I, d, J, K, L, N, aL int64
	var aM, t, aN, aO, aP, aQ, aR, aS, O, P, Q, aT, aU, aV int64
	var R, aW, aX, S, T, U, V, u float64
	W = m.G0
	b = W - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+304)) < 131073 {
		goto e
	}
	Fn465(m, b+304)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	aE = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	Fn2092(m, b+288, b+176, 70464, 1051768)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[3]))))
	o = v * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if uint32(ac) <= uint32(g) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4]))) = g + w
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = 72
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(g)>>4)))) = uint8(ae)
	e = g
h:
	ag = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	h = x + e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	y = e + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	base.MemoryFill(m, x+y, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(ab+e))) = 0
	R = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = R
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	aG = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	Fn1177(m, b+224, b+160, b+144)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	f = b + 208
	p = b + 128
	ai = m.G0
	c = ai - 48
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if z == 6 {
		goto i
	}
	if z != 33 {
		goto j
	}
	aj = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*float64)(unsafe.Add(a, uint32(p)))
	q = A + base.I32_trunc_sat_f64_u(aW)
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if ak == aj {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if al != 0 {
		goto l
	}
k:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = I
b:
	K = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(c))) = L
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K
	Fn1031(m, f, c)
	a = m.M
f:
	m.G0 = c + 48
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(N+-1) {
		goto m
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+208))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) != 1 {
		goto c
	}
n:
	B = b + 272
	au = 4
	C = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[3]))))
	s = C * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	av = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	if uint32(av) <= uint32(j) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = j + D
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = 7
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(j)>>4)))) = uint8(ax)
	k = j
p:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(k)
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	l = aA + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(au)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(az)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	E = k + 16
	F = 2147483647
	if uint32(E) < uint32(F) {
		goto q
	}
	G = F
r:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = G
	aN = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	Fn2092(m, b+256, b+96, 328, 1051840)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	Fn672(m, b+224, b+80, b+64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = R
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	aT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	aV = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	Fn1928(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		m.G0 = b + 2352
		return
	}
a:
	return
g:
	af = Fn1985(m, w, 72)
	a = m.M
	e = af
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = *(*float64)(unsafe.Add(a, uint32(p)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+base.I32_trunc_sat_f64_u(aX))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[41]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(ap)>>4) & 1)
	goto f
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto f
l:
	am = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = *(*int64)(unsafe.Add(a, uint32(A+am)))
	if d == 0 {
		J = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = J
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = J
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn1964(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
c:
	Fn1983(m, 42, 70480)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if N == 0 {
		goto c
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	r = b + 112
	t = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if t != 1 {
		goto s
	}
	U = *(*float64)(unsafe.Add(a, uint32(r)))
	V = float64(0)
	i = base.F64_gt(U, V) | base.F64_lt(U, V)
d:
	if i != 0 {
		goto n
	}
	goto c
s:
	u = *(*float64)(unsafe.Add(a, uint32(r)))
	if t&-129 == 67 {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[1]))
		as = *(*int32)(unsafe.Add(a, uint32(ar+base.I32_trunc_sat_f64_u(u))))
		i = base.B2i32(as != aq)
		goto d
	}
	if t == 4 {
		i = base.F64_ne(u, float64(0))
		goto d
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(u) != 0)
	goto d
o:
	ay = Fn1985(m, D, 7)
	a = m.M
	k = ay
	goto p
q:
	G = E
	goto r
}
func Fn521(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, I, b, n, f, o, J, K, g, p, q, r, L, N, s, h int32
	var i, c, t, O, P, u, Q, v, R, w, x, d, y, S, T, U int32
	var V, z, W, X, Y, Z, A, B, j, C, D, aa, k, ab, ac, ad int32
	var E, e, ae, af, ag, ah, F, G, ai, aj, ak, al, am, H int64
	_, _, _, _ = N, O, U, W
	l = 0
	I = m.G0
	b = I - 2192
	m.G0 = b
	n = -1
	f = l
	o = l
f:
	if n == 1 {
		d = f
		y = o
		goto b
	}
	if 33030144 <= uint32(b+128) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+128)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = f
	Fn465(m, b+128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	g = 0
	p = *(*int32)(unsafe.Add(a, _consts[42]))
	q = p + 1
	*(*int32)(unsafe.Add(a, _consts[42])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	r = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	L = *(*int32)(unsafe.Add(a, _consts[44]))
	if p < L {
		v = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = r
	N = 0
	s = *(*int32)(unsafe.Add(a, _consts[42]))
	h = *(*int32)(unsafe.Add(a, _consts[44]))
	if s <= h {
		t = h
		goto g
	}
	i = h
h:
	if i != 0 {
		goto i
	}
	c = 8
j:
	if c < s {
		i = c
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = c
	t = c
g:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[45]))
	u = Fn461(m, P, t*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[45])) = u
	if u != 0 {
		goto k
	}
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ad != 2 {
		goto n
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
o:
	m.G0 = b + 2192
	return
a:
	Z = int32(m.ExcTag)
	ak = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Z == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
b:
	if y != 0 {
		goto r
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = d
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1302(m, b+88, b+32, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 2
	T = *(*int32)(unsafe.Add(a, _consts[42]))
	z = T
s:
	W = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = d
	*(*int32)(unsafe.Add(a, _consts[42])) = z + -1
	X = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if X != 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = d
	ai = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	Fn1981(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto l
d:
	R = *(*int32)(unsafe.Add(a, _consts[45]))
	w = R + v*164 + -164
	x = b + 52
	if x == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	d = r
	y = 0
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, _consts[42]))
	v = Q
	goto d
i:
	c = i << 1
	goto j
t:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[42]))
	F = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 1
	z = V
	goto s
p:
	A = int32(ak)
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	C = b + 52
	D = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if D == 0 {
		goto e
	}
	if C == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa == C {
		goto u
	}
	k = 0
v:
	if k != 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(b)+2188))
		n = k
		f = ab
		o = B
		goto f
	}
	Fn23(m, j, B)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k = D
	goto v
n:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto o
}
func Fn565(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, b, L, p, q, r, h, d, N, O, P, i, c, Q, j, R int32
	var s, t, S, k, T, u, v, w, U, l, x, n, y, V, W int32
	var o, z, A, B, C, D, E, F float64
	var G, H, e, X, Y, I, f, Z, aa, ab, J, g, ac, ad, ae int64
	_, _, _ = Q, S, U
	K = m.G0
	b = K - 224
	m.G0 = b
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	q = 195
	r = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[3]))))
	h = p * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	if uint32(N) <= uint32(d) {
		P = Fn1985(m, r, q)
		a = m.M
		i = P
	} else {
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4]))) = d + r
		O = *(*int32)(unsafe.Add(a, _consts[6]))
		*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(d)>>4)))) = uint8(q)
		i = d
	}
	c = L + i
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	z = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = z
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	H = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	A = base.F64_floor(base.F64_div(o, float64(3.6e+06)))
	B = float64(24)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_sub(A, base.F64_mul(base.F64_floor(base.F64_div(A, B)), B))
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Q = Fn702(m, b+128, b+112, b+96)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	R = 58
	*(*uint8)(unsafe.Add(a, uint32(c+j)+4)) = uint8(R)
	s = -1
	if s < j {
		t = j
	} else {
		t = s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	C = base.F64_floor(base.F64_div(o, float64(60000)))
	D = float64(60)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_sub(C, base.F64_mul(base.F64_floor(base.F64_div(C, D)), D))
	I = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	S = Fn702(m, b+80, b+64, b+48)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	T = 58
	*(*uint8)(unsafe.Add(a, uint32(c+k)+4)) = uint8(T)
	u = -1
	if u < k {
		v = k
	} else {
		v = u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	E = base.F64_floor(base.F64_div(o, float64(1000)))
	F = float64(60)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_sub(E, base.F64_mul(base.F64_floor(base.F64_div(E, F)), F))
	J = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	w = 32
	U = Fn702(m, b+w, b+16, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(c+l)+4)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	x = -1
	if x < l {
		n = l
	} else {
		n = x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 4
	y = c + n
	V = 19783
	*(*uint16)(unsafe.Add(a, uint32(y+5))) = uint16(V)
	W = 84
	*(*uint8)(unsafe.Add(a, uint32(y+7))) = uint8(W)
	m.G0 = b + 224
	return
}
func Fn566(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, n, o, f, g, p, q, h, i, r, s, j, k, t, u int64
	var v, w, x, y, z int64
	var A, b, c, B, l, C, D, E, F int32
	var G float64
	d = 0
	A = m.G0
	b = A - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = base.I32_wrap_i64(e)
	if c&-129 != 67 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
a:
	m.G0 = b + 160
	return
d:
	switch c {
	case 0:
		goto e
	default:
	case 5:
		goto f
	}
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = base.I32_trunc_sat_f64_u(G)
	if e&4294967295 != 7 {
		goto c
	}
	if l != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4657935875538157568
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4657900691166068736
	goto a
f:
	Fn1983(m, 42, 2536)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
c:
	switch c + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if c == 36 {
		goto i
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	k = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	Fn651(m, b+128, b+32, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if v&4294967167 != 67 {
		goto j
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto a
g:
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	Fn1023(m, l0, b+96, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
h:
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	g = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	C = Fn2088(m, b+64, b+48)
	a = m.M
	switch C {
	case 0, 2:
		goto k
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4657953467724201984
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4657971059910246400
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	goto a
j:
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn566(m, l0, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn593(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, w, x, j, y, z, A, B, C, k, l, c, n, D, E, o int64
	var F, G, H, I, J int64
	var K, b, L, N, e, p, O, P, q, Q, r, s, t, f, u, d int32
	var g, R, S, T, v, U, V int32
	var W, X, h float64
	i = 0
	K = m.G0
	b = K - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L != 12 {
		goto e
	}
	N = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(W))+8))
	if p == N {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	O = Fn590(m, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(O)
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	q = Fn591(m, b+64, b+48, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+p+q<<2)))
	if r != 0 {
		goto f
	}
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
g:
	m.G0 = b + 160
	return
e:
	Fn1983(m, 42, 3880)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 72
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(X))+4))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(s)
	t = -1
	f = r + t
	h = base.F64_convert_i32_s(f)
	if t < f {
		d = f
		goto h
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto i
	}
	u = 0
j:
	d = u
h:
	if 2147483646 < uint32(d) {
		goto d
	}
	if base.F64_ne(h, base.F64_convert_i32_u(d)) != 0 {
		goto d
	}
	g = e + s
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(R) <= uint32(d) {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(d) < uint32(S) {
		goto l
	}
k:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
b:
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
m:
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto g
a:
	return
i:
	u = -1
	goto j
d:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = h
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	H = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn647(m, b+128, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto m
l:
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int64)(unsafe.Add(a, uint32(e+T+d<<3)))
	if c == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		v = b + 112
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
}
func Fn635(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, c, e, B, d, f, g, C int64
	var D, h, E, F, G, i, j, H, I, J, K, L, N, O int64
	var k, P, l float64
	n = m.G0
	b = n - 224
	m.G0 = b
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if s&4294967167 != 67 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn2071(m, b+208, b+16, b)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
d:
	m.G0 = b + 224
	return
b:
	Fn1983(m, 42, 61352)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(c) != 58 {
		l = k
		d = c
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	e = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	Fn2072(m, b+208, b+128)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	P = *(*float64)(unsafe.Add(a, uint32(b)+208))
	l = P
	d = B
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	g = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	Fn651(m, b+208, b+112, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	i = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	Fn651(m, b+160, b+80, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if q == 5 {
		goto b
	}
	J = int64(*(*uint32)(unsafe.Add(a, uint32(b)+168)))
	if J == 5 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn2085(m, l0, b+48, b+32)
	a = m.M
	goto d
a:
	return
}
func Fn667(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, p, h, ah, ai, aj, c, i, d, C, q, e int32
	var j, D, ak, E, F, al, G, r, H, I, J, am, K, k, an, s int32
	var t, L, u, N, O, P, l, v, ao, Q, R, S, T, U, n, g int32
	var V, W, w, f, o, X, ap, Y, Z, aq, aa, x, ab, ac, ad, ar int32
	var ae, af, ag, as int32
	var at float64
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 6 {
		goto c
	}
	if y != 33 {
		goto d
	}
c:
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	A = 195
	B = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[3]))))
	p = z * 12
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	if uint32(ah) <= uint32(h) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4]))) = h + B
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(h)>>4)))) = uint8(A)
	c = h
f:
	i = b + c
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	if d < 1 {
		goto a
	}
	C = 2147483647
	if uint32(c) < uint32(C) {
		goto g
	}
	q = C
h:
	if d == 1 {
		I = q
		J = 32776
		goto i
	}
	e = q
	j = 0
j:
	D = b + j
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(b+e)+4)) = uint8(ak)
	E = e + 1
	if E < e {
		goto k
	}
	F = E
l:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(b+F)+4)) = uint8(al)
	G = e + 2
	if G < e {
		goto m
	}
	r = G
n:
	H = j + 2
	if d&2147483646 != H {
		e = r
		j = H
		goto j
	}
	if d&1 == 0 {
		goto a
	}
	I = r
	J = j + 32778
i:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+J)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b+I)+4)) = uint8(am)
a:
	K = 0
	if K < d {
		goto o
	}
	k = K
p:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(b+base.I32_trunc_sat_f64_u(at))))
	s = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[53])))
	t = *(*int32)(unsafe.Add(a, uint32(b+s)))
	if t < 1 {
		goto q
	}
	L = 2147483647
	if uint32(s) < uint32(L) {
		goto r
	}
	u = L
s:
	N = k + c
	O = 2147483647
	if uint32(N) < uint32(O) {
		goto t
	}
	P = O
u:
	l = P
	v = u
v:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+4+v))))
	*(*uint8)(unsafe.Add(a, uint32(b+l)+4)) = uint8(ao)
	Q = l + 1
	if Q < l {
		goto w
	}
	R = Q
x:
	S = v + 1
	if S < u+t {
		l = R
		v = S
		goto v
	}
q:
	T = t + k
	U = 0
	if U < T {
		goto y
	}
	n = U
z:
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	g = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if g < 1 {
		goto b
	}
	V = n + c
	W = 2147483647
	if uint32(V) < uint32(W) {
		goto A
	}
	w = W
B:
	if g == 1 {
		ac = w
		ad = 32792
		goto C
	}
	f = w
	o = 0
D:
	X = b + o
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(b+f)+4)) = uint8(ap)
	Y = f + 1
	if Y < f {
		goto E
	}
	Z = Y
F:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[56]))))
	*(*uint8)(unsafe.Add(a, uint32(b+Z)+4)) = uint8(aq)
	aa = f + 2
	if aa < f {
		goto G
	}
	x = aa
H:
	ab = o + 2
	if g&2147483646 != ab {
		f = x
		o = ab
		goto D
	}
	if g&1 == 0 {
		goto b
	}
	ac = x
	ad = o + 32794
C:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+ad)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b+ac)+4)) = uint8(ar)
b:
	ae = g + n
	af = 0
	if af < ae {
		goto I
	}
	ag = af
J:
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	return
d:
	Fn1983(m, 42, 32712)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aj = Fn1985(m, B, A)
	a = m.M
	c = aj
	goto f
g:
	q = c
	goto h
k:
	F = 2147483647
	goto l
m:
	r = 2147483647
	goto n
o:
	k = d
	goto p
r:
	u = s
	goto s
t:
	P = N
	goto u
w:
	R = 2147483647
	goto x
y:
	n = T
	goto z
A:
	w = V
	goto B
E:
	Z = 2147483647
	goto F
G:
	x = 2147483647
	goto H
I:
	ag = ae
	goto J
K:
	return
}
func Fn688(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, f, o, i, u, J, j, k, g, v, w, h, p, x, y int32
	var q, z, A, B, r, K, L, N, O, P, C, D, E, s, l, Q int32
	var R, S, t, F, T int32
	var d, U, n, e, c, V, W, G float64
	var H, X, Y, Z, aa, ab, ac, ad, ae int64
	I = m.G0
	b = I - 64
	m.G0 = b
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = base.I32_trunc_sat_f64_u(U)
	i = f + o
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != -1 {
		r = u
		goto c
	}
	n = float64(0)
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f+(J-j)+-4)))
	if k < 0 {
		c = n
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= g {
		goto g
	}
	h = 1
b:
	p = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if -1 < p {
		goto h
	}
	if k < j {
		c = n
		goto a
	}
	e = base.F64_floor(base.F64_div(base.F64_convert_i32_s(k-j), base.F64_convert_i32_u(h)))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto d
	}
	q = base.I32_trunc_sat_f64_s(e)
i:
	if q < 0 {
		c = n
		goto a
	}
	z = q
j:
	c = base.F64_convert_i32_u(z)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	r = base.I32_trunc_sat_f64_s(c)
c:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H != 1 {
		goto k
	}
	V = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = V
l:
	if (base.F64_lt(d, float64(0))|base.F64_ge(d, base.F64_convert_i32_s(r))^-1)&base.F64_eq(base.F64_trunc(G), d) != 0 {
		goto m
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn647(m, l0, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto n
	}
f:
	m.G0 = b + 64
	return
g:
	if !(85 <= uint32(g)) {
		h = 2
		goto b
	}
	if !(87 <= uint32(g)) {
		h = 4
		goto b
	}
	if g == 90 {
		goto o
	}
	v = 8
p:
	if g == 89 {
		goto q
	}
	w = v
r:
	h = w
	goto b
o:
	v = 4
	goto p
q:
	w = 2
	goto r
d:
	if base.F64_lt(e, float64(0)) != 0 {
		goto s
	}
	x = 2147483647
t:
	if base.F64_ne(e, e) != 0 {
		goto u
	}
	y = x
v:
	q = y
	goto i
h:
	if p*h+j <= k {
		z = p
		goto j
	}
	c = n
	goto a
s:
	x = -2147483648
	goto t
u:
	y = 0
	goto v
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto w
	}
	A = 2147483647
x:
	if base.F64_ne(c, c) != 0 {
		goto y
	}
	B = A
z:
	r = B
	goto c
w:
	A = -2147483648
	goto x
y:
	B = 0
	goto z
k:
	if base.I32_wrap_i64(H) != 1 {
		goto A
	}
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
B:
	W = *(*float64)(unsafe.Add(a, uint32(b)+48))
	G = W
	goto l
A:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	Fn740(m, b+48, b+32)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto B
	}
n:
	return
m:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 195 {
		O = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(base.F64_add(d, base.F64_convert_i32_u(o))))+4)))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(O<<3 + 376)
		goto f
	}
	P = 1
	C = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	D = 67
	E = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(P)%32))+uint32(_consts[3]))))
	s = C * 12
	l = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	Q = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	if uint32(Q) <= uint32(l) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = l + E
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(l)>>4)))) = uint8(D)
	t = l
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	F = f + t
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(t)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(d, d), base.F64_convert_i32_u(o))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(F)+4)) = uint16(T)
	goto f
C:
	S = Fn1985(m, E, D)
	a = m.M
	t = S
	goto D
}
func Fn692(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, A, o, B, C, ag, b, e, ah, ai, aj, p, ak, D, q, h int32
	var al, am, E, an, ao, ap, aq, F, G, r, i, ar, as, at, H, au int32
	var c, f, av, aw, ax, s, ay, I, t, j, az, aA, J, aB, aC, aD int32
	var aE, g, aF, aG, k, K, L, N int32
	var aH, aI, O, u, aJ, aK, P, Q, v, R, w, S, T, l, U, V int64
	var W, aL, aM, aN, X, x, aO, aP, Y, Z, y, aa, z, ab, ac, n int64
	var ad, ae, af, aQ int64
	_, _, _, _, _, _ = ai, an, aq, aw, aB, aE
	if 8 < l1 {
		goto f
	}
	d = l1
g:
	A = 9
	if d < A {
		goto h
	}
	o = d * A
i:
	B = o + 16
	if uint32(B) < 8193 {
		goto j
	}
	C = 7
	ag = m.G0
	b = ag - 32
	m.G0 = b
	e = B
b:
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	if ah != 0 {
		goto k
	}
	Fn1987(m)
	a = m.M
	goto b
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	k = aG + g
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aF)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	K = g + 16
	L = 2147483647
	if uint32(K) < uint32(L) {
		goto l
	}
	N = L
m:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	return
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+23)>>3))+uint32(_consts[58]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[3]))))
	r = F * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	ar = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	if uint32(ar) <= uint32(i) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = i + G
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(i)>>4)))) = uint8(at)
	g = i
	goto a
f:
	d = (l1 + 7) & 2147483640
	goto g
h:
	o = d<<3 + 8
	goto i
o:
	g = E
	goto a
p:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ao
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	aL = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aL) >> 20)
	ap = *(*int32)(unsafe.Add(a, _consts[61]))
	aq = Fn1957(m, ap, 33561946, b)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4]))) = h + D
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(h)>>4)))) = uint8(C)
	E = h
	goto c
k:
	ai = 0
	aH = *(*int64)(unsafe.Add(a, _consts[62]))
	aI = *(*int64)(unsafe.Add(a, _consts[63]))
	O = aH + aI
	u = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	aJ = *(*int64)(unsafe.Add(a, _consts[65]))
	if aJ < 51 {
		w = u
		goto r
	}
	aK = *(*int64)(unsafe.Add(a, _consts[66]))
	P = aK << 1
	Q = 134217728
	if P < Q {
		goto s
	}
	v = Q
t:
	if u < v {
		goto u
	}
	R = u
v:
	w = R
r:
	S = 134217728
	T = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(T) < uint64(S) {
		goto w
	}
	l = 0
x:
	U = 1048576
	if uint64(U) < uint64(l) {
		goto y
	}
	V = U
z:
	if uint64(l) < uint64(w) {
		goto A
	}
	W = w
B:
	if O < W {
		goto C
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn2006(m, O)
	a = m.M
C:
	if uint32(e) < 8193 {
		goto D
	}
	aj = Fn2007(m, e, C)
	a = m.M
	E = aj
	goto c
s:
	v = P
	goto t
u:
	R = v
	goto v
w:
	l = int64(uint64(S-T) >> 2)
	goto x
y:
	V = l
	goto z
A:
	W = V
	goto B
D:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[58]))))
	ak = Fn2005(m, p)
	a = m.M
	if ak == 0 {
		goto p
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[3]))))
	q = p * 12
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
	al = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	if uint32(al) <= uint32(h) {
		e = D
		goto b
	}
	goto q
n:
	H = 7
	au = m.G0
	c = au - 32
	m.G0 = c
	f = G
d:
	av = *(*int32)(unsafe.Add(a, _consts[11]))
	if av != 0 {
		goto E
	}
	Fn1987(m)
	a = m.M
	goto d
F:
	g = J
	goto a
G:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aC
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	aQ = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aQ) >> 20)
	aD = *(*int32)(unsafe.Add(a, _consts[61]))
	aE = Fn1957(m, aD, 33561946, c)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4]))) = j + I
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(j)>>4)))) = uint8(H)
	J = j
	goto e
E:
	aw = 0
	aM = *(*int64)(unsafe.Add(a, _consts[62]))
	aN = *(*int64)(unsafe.Add(a, _consts[63]))
	X = aM + aN
	x = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	aO = *(*int64)(unsafe.Add(a, _consts[65]))
	if aO < 51 {
		z = x
		goto I
	}
	aP = *(*int64)(unsafe.Add(a, _consts[66]))
	Y = aP << 1
	Z = 134217728
	if Y < Z {
		goto J
	}
	y = Z
K:
	if x < y {
		goto L
	}
	aa = x
M:
	z = aa
I:
	ab = 134217728
	ac = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(ac) < uint64(ab) {
		goto N
	}
	n = 0
O:
	ad = 1048576
	if uint64(ad) < uint64(n) {
		goto P
	}
	ae = ad
Q:
	if uint64(n) < uint64(z) {
		goto R
	}
	af = z
S:
	if X < af {
		goto T
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn2006(m, X)
	a = m.M
T:
	if uint32(f) < 8193 {
		goto U
	}
	ax = Fn2007(m, f, H)
	a = m.M
	J = ax
	goto e
J:
	y = Y
	goto K
L:
	aa = y
	goto M
N:
	n = int64(uint64(ab-ac) >> 2)
	goto O
P:
	ae = n
	goto Q
R:
	af = ae
	goto S
U:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[58]))))
	ay = Fn2005(m, s)
	a = m.M
	if ay == 0 {
		goto G
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[3]))))
	t = s * 12
	j = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	az = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if uint32(az) <= uint32(j) {
		f = I
		goto d
	}
	goto H
l:
	N = K
	goto m
}
func Fn695(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, d, G, H, q, h, r, I, i, j, s, t, g, n, u int32
	var v, o, w, x, y, p, J, K int32
	var L, N, k, e, c, z, O, f, A, B, l float64
	var C, D, P, Q, E, R, S int64
	F = m.G0
	b = F - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 72 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(G+base.I32_trunc_sat_f64_u(L))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(H)
a:
	m.G0 = b + 96
	return
i:
	if 11 < uint32(d+-80) {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = q + base.I32_trunc_sat_f64_u(N)
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != -1 {
		p = r
		goto d
	}
	k = float64(0)
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(q+(I-i)+-4)))
	if j < 0 {
		c = k
		goto b
	}
	if 83 <= uint32(d) {
		goto k
	}
	g = 1
c:
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < n {
		goto l
	}
	if j < i {
		c = k
		goto b
	}
	e = base.F64_floor(base.F64_div(base.F64_convert_i32_s(j-i), base.F64_convert_i32_u(g)))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto e
	}
	o = base.I32_trunc_sat_f64_s(e)
m:
	if o < 0 {
		c = k
		goto b
	}
	w = o
n:
	c = base.F64_convert_i32_u(w)
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto f
	}
	p = base.I32_trunc_sat_f64_s(c)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(p)
	goto a
j:
	C = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	Fn647(m, b+80, b+32, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+80))
	E = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = z
	if base.I32_wrap_i64(E) == 1 {
		f = z
		goto o
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn740(m, b+80, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+80))
	f = O
o:
	A = float64(0)
	if base.F64_gt(f, A)|base.F64_lt(f, A) != 1 {
		goto h
	}
	if base.F64_eq(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		l = f
		goto p
	}
	B = base.F64_trunc(f)
	if base.F64_eq(B, float64(0)) != 0 {
		goto h
	}
	l = B
p:
	if base.F64_le(l, float64(0)) == 0 {
		goto q
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
k:
	if !(85 <= uint32(d)) {
		g = 2
		goto c
	}
	if !(87 <= uint32(d)) {
		g = 4
		goto c
	}
	if d == 90 {
		goto r
	}
	s = 8
s:
	if d == 89 {
		goto t
	}
	t = s
u:
	g = t
	goto c
r:
	s = 4
	goto s
t:
	t = 2
	goto u
e:
	if base.F64_lt(e, float64(0)) != 0 {
		goto v
	}
	u = 2147483647
w:
	if base.F64_ne(e, e) != 0 {
		goto x
	}
	v = u
y:
	o = v
	goto m
l:
	if n*g+i <= j {
		w = n
		goto n
	}
	c = k
	goto b
v:
	u = -2147483648
	goto w
x:
	v = 0
	goto y
f:
	if base.F64_lt(c, float64(0)) != 0 {
		goto z
	}
	x = 2147483647
A:
	if base.F64_ne(c, c) != 0 {
		goto B
	}
	y = x
C:
	p = y
	goto d
z:
	x = -2147483648
	goto A
B:
	y = 0
	goto C
g:
	return
q:
	if base.F64_gt(l, float64(9.007199254740991e+15)) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4845873199050653695
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	goto a
}
func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, l, n, o, E, F, p, q, G, h, r, i, f, H int32
	var s, I, t, u, j, v, J, K, L, N, O int32
	var P, Q, R, d, k, w, x, e, S, g, y, c float64
	var T, U, z, A, B, V, W, X int64
	C = m.G0
	b = C - 96
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(P)
	o = *(*int32)(unsafe.Add(a, uint32(l+n)))
	h = o
	r = n
	i = l
	g = base.F64_convert_i32_s(o)
f:
	if h <= -1 {
		goto g
	}
	f = i + r
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if H&2147483647 == 2147483646 {
		goto h
	}
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = 2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = g
	V = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	s = Fn1135(m, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	y = base.F64_convert_i32_u(h)
	if base.F64_lt(g, y) != 0 {
		goto i
	}
	c = y
j:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto c
	}
	j = base.I32_trunc_sat_f64_s(c)
k:
	if j == 0 {
		goto l
	}
	v = 8
	base.MemoryCopy(m, i+s+v, f+v, j)
l:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if J&2147483647 != 2147483646 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 13
		*(*int32)(unsafe.Add(a, uint32(f))) = -1
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(s)
		m.G0 = b + 96
		return
	}
	Fn1983(m, 42, 47136)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1983(m, 42, 47088)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn1983(m, 42, 47040)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn1983(m, 45, 36456)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E != 1 {
		goto m
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = Q
n:
	k = float64(0)
	if base.F64_gt(d, k)|base.F64_lt(d, k) != 1 {
		e = k
		goto b
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto o
	}
	e = d
b:
	if base.F64_lt(e, float64(0)) != 0 {
		goto d
	}
	if base.F64_gt(e, float64(9.007199254740991e+15)) != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = base.I32_trunc_sat_f64_u(S)
	G = *(*int32)(unsafe.Add(a, uint32(p+q)))
	h = G
	r = q
	i = p
	g = e
	goto f
m:
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn740(m, b+80, b+48)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		R = *(*float64)(unsafe.Add(a, uint32(b)+80))
		d = R
		goto n
	}
a:
	return
o:
	w = float64(0)
	x = base.F64_trunc(d)
	if base.F64_eq(x, w) != 0 {
		e = w
		goto b
	}
	e = x
	goto b
c:
	if base.F64_lt(c, float64(0)) != 0 {
		goto p
	}
	t = 2147483647
q:
	if base.F64_ne(c, c) != 0 {
		goto r
	}
	u = t
s:
	j = u
	goto k
i:
	c = g
	goto j
p:
	t = -2147483648
	goto q
r:
	u = 0
	goto s
}
func Fn702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, x, S, y, aS, e, f, b, l, T, U, j, V, g, h float64
	var n float64
	var W, X, o, Y, z, Z, aa, ab, A, B, ac, aT, ad, C, aU, ae int32
	var af, p, ag, ah, D, q, E, aV, ai, r, F, aj, ak, al, s, am int32
	var an, ao, ap, G, t, u, aq, ar, H, as, at, v, au, av, aw, ax int32
	var ay, az, aA, aW, aB, aC int32
	var k, I, i, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, J, K int64
	var L, N, aO, aP, O, P, w, Q, aQ, R, aR int64
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto b
	}
	o = base.I32_trunc_sat_f64_s(c)
n:
	if o < 10 {
		x = float64(1)
		goto o
	}
	Y = o
	z = 1
p:
	Z = z + 1
	d = base.F64_trunc(base.F64_div(base.F64_convert_i32_u(Y), float64(10)))
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto c
	}
	A = base.I32_trunc_sat_f64_s(d)
q:
	if Z < z {
		goto r
	}
	B = Z
s:
	if 9 < A {
		Y = A
		z = B
		goto p
	}
	x = base.F64_convert_i32_s(B)
o:
	S = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(S, x) != 0 {
		goto t
	}
	y = S
u:
	aS = *(*float64)(unsafe.Add(a, uint32(l0)))
	ac = base.I32_trunc_sat_f64_u(aS)
	aT = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	C = ad + ac
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	e = base.F64_add(base.F64_convert_i32_u(ac), base.F64_convert_i32_s(aU))
	if base.F64_gt(e, float64(-2.147483649e+09)) == aT {
		goto d
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto d
	}
	p = base.I32_trunc_sat_f64_s(e)
v:
	f = base.F64_add(y, base.F64_convert_i32_s(p))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto e
	}
	D = base.I32_trunc_sat_f64_s(f)
w:
	if D <= p {
		goto x
	}
	q = o
	E = D
y:
	b = base.F64_convert_i32_s(q)
	if q < 1 {
		goto z
	}
	aV = base.I32_rem_u_s(q, int32(10))
	V = base.F64_convert_i32_u(aV)
A:
	g = base.F64_add(V, float64(48))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto f
	}
	aw = base.I32_trunc_sat_f64_s(g)
B:
	*(*uint8)(unsafe.Add(a, uint32(ad+3+E))) = uint8(aw)
	h = base.F64_trunc(base.F64_div(b, float64(10)))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto g
	}
	az = base.I32_trunc_sat_f64_s(h)
C:
	aA = E + -1
	if p < aA {
		q = az
		E = aA
		goto y
	}
x:
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	n = base.F64_add(y, base.F64_convert_i32_s(aW))
	if base.F64_gt(n, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto h
	}
	aC = base.I32_trunc_sat_f64_u(n)
D:
	*(*int32)(unsafe.Add(a, uint32(C))) = aC
	return 1
b:
	if base.F64_lt(c, float64(0)) != 0 {
		goto E
	}
	W = 2147483647
F:
	if base.F64_ne(c, c) != 0 {
		goto G
	}
	X = W
H:
	o = X
	goto n
E:
	W = -2147483648
	goto F
G:
	X = 0
	goto H
c:
	if base.F64_lt(d, float64(0)) != 0 {
		goto I
	}
	aa = 2147483647
J:
	if base.F64_ne(d, d) != 0 {
		goto K
	}
	ab = aa
L:
	A = ab
	goto q
I:
	aa = -2147483648
	goto J
K:
	ab = 0
	goto L
r:
	B = 2147483647
	goto s
t:
	y = x
	goto u
d:
	if base.F64_lt(e, float64(0)) != 0 {
		goto M
	}
	ae = 2147483647
N:
	if base.F64_ne(e, e) != 0 {
		goto O
	}
	af = ae
P:
	p = af
	goto v
M:
	ae = -2147483648
	goto N
O:
	af = 0
	goto P
e:
	if base.F64_lt(f, float64(0)) != 0 {
		goto Q
	}
	ag = 2147483647
R:
	if base.F64_ne(f, f) != 0 {
		goto S
	}
	ah = ag
T:
	D = ah
	goto w
Q:
	ag = -2147483648
	goto R
S:
	ah = 0
	goto T
z:
	l = float64(10)
	k = base.I64_reinterpret_f64(l)
	I = k << 1
	if I == 0 {
		goto i
	}
	if base.F64_ne(l, l) != 0 {
		goto i
	}
	i = base.I64_reinterpret_f64(b)
	ai = 2047
	r = base.I32_wrap_i64(int64(uint64(i)>>52)) & ai
	if r != ai {
		goto U
	}
i:
	T = base.F64_mul(b, l)
	j = base.F64_div(T, T)
a:
	V = j
	goto A
U:
	aD = i << 1
	if uint64(I) < uint64(aD) {
		goto V
	}
	if aD == I {
		goto W
	}
	U = b
X:
	j = U
	goto a
V:
	F = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	if r != 0 {
		goto Y
	}
	aj = 0
	aE = i << 12
	if aE < 0 {
		s = aj
		goto Z
	}
	aF = aE
	ak = aj
aa:
	al = ak + -1
	aG = aF << 1
	if -1 < aG {
		aF = aG
		ak = al
		goto aa
	}
	s = al
Z:
	aH = i << (uint(base.I64_extend_i32_u(1-s)) % 64)
	if F != 0 {
		aJ = aH
		am = s
		goto j
	}
	aK = aH
	an = s
ab:
	aL = k << 12
	if 0 <= aL {
		goto ac
	}
	G = 0
ad:
	J = k << (uint(base.I64_extend_i32_u(1-G)) % 64)
	K = aK
	t = an
	u = G
ae:
	if t <= u {
		O = K
		H = t
		goto k
	}
	L = K
	aq = t
af:
	N = L - J
	if N <= -1 {
		aO = L
		goto l
	}
	if N != 0 {
		aO = N
		goto l
	}
	j = base.F64_mul(b, float64(0))
	goto a
W:
	U = base.F64_mul(b, float64(0))
	goto X
j:
	J = k&4503599627370495 | 4503599627370496
	K = aJ
	t = am
	u = F
	goto ae
Y:
	aI = i&4503599627370495 | 4503599627370496
	if F == 0 {
		aK = aI
		an = r
		goto ab
	}
	aJ = aI
	am = r
	goto j
ac:
	aM = aL
	ao = 0
ag:
	ap = ao + -1
	aN = aM << 1
	if -1 < aN {
		aM = aN
		ao = ap
		goto ag
	}
	G = ap
	goto ad
k:
	P = O - J
	if P <= -1 {
		w = O
		goto m
	}
	if P != 0 {
		w = P
		goto m
	}
	j = base.F64_mul(b, float64(0))
	goto a
ah:
	O = aP
	H = u
	goto k
l:
	aP = aO << 1
	ar = aq + -1
	if u < ar {
		L = aP
		aq = ar
		goto af
	}
	goto ah
m:
	if 4503599627370495 < uint64(w) {
		R = w
		v = H
		goto ai
	}
	Q = w
	as = H
aj:
	at = as + -1
	aQ = Q << 1
	if uint64(Q) < 2251799813685248 {
		Q = aQ
		as = at
		goto aj
	}
	R = aQ
	v = at
ai:
	if v <= 0 {
		goto ak
	}
	aR = R + -4503599627370496 | base.I64_extend_i32_u(v)<<52
al:
	j = base.F64_reinterpret_i64(aR | i&int64(-9223372036854775807-1))
	goto a
ak:
	aR = int64(uint64(R) >> (uint(base.I64_extend_i32_u(1-v)) % 64))
	goto al
f:
	if base.F64_lt(g, float64(0)) != 0 {
		goto am
	}
	au = 2147483647
an:
	if base.F64_ne(g, g) != 0 {
		goto ao
	}
	av = au
ap:
	aw = av
	goto B
am:
	au = -2147483648
	goto an
ao:
	av = 0
	goto ap
g:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aq
	}
	ax = 2147483647
ar:
	if base.F64_ne(h, h) != 0 {
		goto as
	}
	ay = ax
at:
	az = ay
	goto C
aq:
	ax = -2147483648
	goto ar
as:
	ay = 0
	goto at
h:
	if base.F64_gt(n, float64(0)) != 0 {
		goto au
	}
	aB = 0
av:
	aC = aB
	goto D
au:
	aB = -1
	goto av
}
func Fn714(m *base.Module, l0 int32) int32 {
	a := m.M
	var aJ, b, c, D, d, E, ab, ac, l, f, F, G, H, ad, ae, s int32
	var t, u, v, I, aK, g, n, aL, aM, aN, J, aO, w, K, h, aP int32
	var aQ, aR, aS, aT, L, aU, aV, aW, aX, af, x, N, i, aY, aZ, a0 int32
	var a1, a2, j, o, a3, a4, a5, O, a6, y, P, k, a7, a8, a9, ba int32
	var bb, Q, bc, bd, be, bf, p, ag, q, ah, ai, z, R, S, T, A int32
	var aj, ak, al, bg, bh, am, U, r, an, ao, ap, bi, aq, bj, bk int32
	var bl, e, bm, bn, bo float64
	var bp, bq, ar, V, br, bs, as, at, W, au, X, av, aw, B, ax, ay int64
	var az, bt, bu, bv, aA, Y, bw, bx, aB, aC, Z, aD, aa, aE, aF, C int64
	var aG, aH, aI, by int64
	_, _, _, _, _, _ = aM, aU, aX, a4, bc, bf
	aJ = 0
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = b + base.I32_trunc_sat_f64_u(bl)
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 5 <= uint32(d) {
		goto h
	}
	s = aJ
	t = 162
	u = 80
	v = 0
b:
	I = s + u
	if uint32(I) < 8193 {
		goto i
	}
	aK = m.G0
	g = aK - 32
	m.G0 = g
	n = I
e:
	aL = *(*int32)(unsafe.Add(a, _consts[11]))
	if aL != 0 {
		goto j
	}
	Fn1987(m)
	a = m.M
	goto e
h:
	E = 2
k:
	ab = 1
	ac = E + ab
	if ac < E {
		goto l
	}
	l = ac
m:
	if ab<<(uint(l)%32) < d {
		E = l
		goto k
	}
	f = l & 31
	F = int32(20) << (uint(f) % 32)
	G = base.B2i32(3 < uint32(f))
	H = l | -96
	if 4 <= uint32(f) {
		goto n
	}
	s = 0
	t = H
	u = F
	v = G
	goto b
l:
	l = 2147483647
	goto m
n:
	if 15 < uint32(f) {
		goto o
	}
	e = base.F64_convert_i32_u(int32(5) << (uint(f) % 32))
p:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.147483648e+09)) != 0 {
		s = base.I32_trunc_sat_f64_s(e)
		t = H
		u = F
		v = G
		goto b
	}
q:
	if base.F64_lt(e, float64(0)) != 0 {
		goto r
	}
	ad = 2147483647
s:
	if base.F64_ne(e, e) != 0 {
		goto t
	}
	ae = ad
u:
	s = ae
	t = H
	u = F
	v = G
	goto b
o:
	e = base.F64_convert_i32_s(int32(10) << (uint(f) % 32))
	goto p
r:
	ad = -2147483648
	goto s
t:
	ae = 0
	goto u
a:
	ag = 2147483647
	if uint32(p) < uint32(ag) {
		goto v
	}
	q = ag
w:
	ah = b + q
	*(*uint8)(unsafe.Add(a, uint32(ah)+19)) = uint8(t)
	if d == 0 {
		goto f
	}
	if d == 1 {
		r = 0
		goto x
	}
	ai = 0
	z = ai
	R = ai
	S = 8
	T = q
y:
	A = b + T
	aj = 8
	ak = b + (S + (D + z&-8))
	bm = *(*float64)(unsafe.Add(a, uint32(ak)))
	*(*float64)(unsafe.Add(a, uint32(A+aj))) = bm
	al = b + (z + (D + R&-64))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(A+17))) = uint8(bg)
	bn = *(*float64)(unsafe.Add(a, uint32(ak+aj)))
	*(*float64)(unsafe.Add(a, uint32(A+28))) = bn
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(al+1))))
	*(*uint8)(unsafe.Add(a, uint32(A+37))) = uint8(bh)
	am = 16
	U = z + 2
	if d&65534 != U {
		z = U
		R = R + am
		S = S + am
		T = T + 40
		goto y
	}
	if d&1 == 0 {
		goto f
	}
	r = U
x:
	an = ah + r*20
	ao = b + D
	ap = r << 3
	bo = *(*float64)(unsafe.Add(a, uint32(ao+8+ap+r&2147483640)))
	*(*float64)(unsafe.Add(a, uint32(an)+8)) = bo
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ao+r+ap&-64))))
	*(*uint8)(unsafe.Add(a, uint32(an)+17)) = uint8(bi)
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(aq)
	if v == aq {
		goto z
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bk = bj | 40
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bk)
z:
	return q
i:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[58]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[3]))))
	N = af * 12
	i = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4])))
	aY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[5])))
	if uint32(aY) <= uint32(i) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4]))) = i + x
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	a1 = 254
	*(*uint8)(unsafe.Add(a, uint32(a0+int32(uint32(i)>>4)))) = uint8(a1)
	if x == aZ {
		p = i
		goto a
	}
	base.MemoryFill(m, b+i, int32(0), x)
	p = i
	goto a
B:
	p = L
	goto a
C:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aV
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	bt = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bt) >> 20)
	aW = *(*int32)(unsafe.Add(a, _consts[61]))
	aX = Fn1957(m, aW, 33561946, g)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4]))) = h + w
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	aR = -2
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(h)>>4)))) = uint8(aR)
	if w == 0 {
		L = h
		goto c
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aT+h, aS, w)
	L = h
	goto c
j:
	aM = 0
	bp = *(*int64)(unsafe.Add(a, _consts[62]))
	bq = *(*int64)(unsafe.Add(a, _consts[63]))
	ar = bp + bq
	V = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	br = *(*int64)(unsafe.Add(a, _consts[65]))
	if br < 51 {
		X = V
		goto E
	}
	bs = *(*int64)(unsafe.Add(a, _consts[66]))
	as = bs << 1
	at = 134217728
	if as < at {
		goto F
	}
	W = at
G:
	if V < W {
		goto H
	}
	au = V
I:
	X = au
E:
	av = 134217728
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(aw) < uint64(av) {
		goto J
	}
	B = 0
K:
	ax = 1048576
	if uint64(ax) < uint64(B) {
		goto L
	}
	ay = ax
M:
	if uint64(B) < uint64(X) {
		goto N
	}
	az = X
O:
	if ar < az {
		goto P
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn2006(m, ar)
	a = m.M
P:
	if uint32(n) < 8193 {
		goto Q
	}
	aN = Fn2007(m, n, 0)
	a = m.M
	L = aN
	goto c
F:
	W = as
	goto G
H:
	au = W
	goto I
J:
	B = int64(uint64(av-aw) >> 2)
	goto K
L:
	ay = B
	goto M
N:
	az = ay
	goto O
Q:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[58]))))
	aO = Fn2005(m, J)
	a = m.M
	if aO == 0 {
		goto C
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[3]))))
	K = J * 12
	h = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	aP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	if uint32(aP) <= uint32(h) {
		n = w
		goto e
	}
	goto D
A:
	a2 = m.G0
	j = a2 - 32
	m.G0 = j
	o = x
g:
	a3 = *(*int32)(unsafe.Add(a, _consts[11]))
	if a3 != 0 {
		goto R
	}
	Fn1987(m)
	a = m.M
	goto g
S:
	p = Q
	goto a
T:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = bd
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	by = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(by) >> 20)
	be = *(*int32)(unsafe.Add(a, _consts[61]))
	bf = Fn1957(m, be, 33561946, j)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = j + 32
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4]))) = k + y
	a8 = *(*int32)(unsafe.Add(a, _consts[6]))
	a9 = -2
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(k)>>4)))) = uint8(a9)
	if y == 0 {
		Q = k
		goto d
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bb+k, ba, y)
	Q = k
	goto d
R:
	a4 = 0
	bu = *(*int64)(unsafe.Add(a, _consts[62]))
	bv = *(*int64)(unsafe.Add(a, _consts[63]))
	aA = bu + bv
	Y = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	bw = *(*int64)(unsafe.Add(a, _consts[65]))
	if bw < 51 {
		aa = Y
		goto V
	}
	bx = *(*int64)(unsafe.Add(a, _consts[66]))
	aB = bx << 1
	aC = 134217728
	if aB < aC {
		goto W
	}
	Z = aC
X:
	if Y < Z {
		goto Y
	}
	aD = Y
Z:
	aa = aD
V:
	aE = 134217728
	aF = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(aF) < uint64(aE) {
		goto aa
	}
	C = 0
ab:
	aG = 1048576
	if uint64(aG) < uint64(C) {
		goto ac
	}
	aH = aG
ad:
	if uint64(C) < uint64(aa) {
		goto ae
	}
	aI = aa
af:
	if aA < aI {
		goto ag
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn2006(m, aA)
	a = m.M
ag:
	if uint32(o) < 8193 {
		goto ah
	}
	a5 = Fn2007(m, o, 0)
	a = m.M
	Q = a5
	goto d
W:
	Z = aB
	goto X
Y:
	aD = Z
	goto Z
aa:
	C = int64(uint64(aE-aF) >> 2)
	goto ab
ac:
	aH = C
	goto ad
ae:
	aI = aH
	goto af
ah:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[58]))))
	a6 = Fn2005(m, O)
	a = m.M
	if a6 == 0 {
		goto T
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[3]))))
	P = O * 12
	k = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	if uint32(a7) <= uint32(k) {
		o = y
		goto g
	}
	goto U
v:
	q = p
	goto w
}
func Fn716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, R, n, S, c, e, d, o, p, j, T, q, r, s, t int32
	var U, u, g, V, k, l, v, w, h, x, W, X, y, z, A, Y int32
	var Z, B, aa, C, D, E, F, G, f, ab, ac, H, i, ad, I, J int32
	var ae, af, K, ag, L, ah int32
	var ai, aj, ak, al float64
	var am, an, N, ao, O, P, ap, aq, ar int64
	Q = m.G0
	b = Q - 48
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R != 7 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(ai)
	if n == 0 {
		goto a
	}
	S = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e = c + n
	d = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if d == S {
		goto a
	}
	o = c + l3
	p = o + d<<2&28
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	if int32(uint32(j)>>16) != d {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = c + T
	r = j & 65535
	s = r << 3
	am = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	aj = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = aj
b:
	m.G0 = b + 48
	return
a:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_s(l2)
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn717(m, l0, b+16, b, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto f
	}
	goto b
e:
	t = l3 + 32
	U = *(*int32)(unsafe.Add(a, uint32(c+t)))
	if U == d {
		goto g
	}
	u = l3 + 48
h:
	g = c + u
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if V != d {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = base.B2i32(l == 0)
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 65536 {
		goto d
	}
	if w != -1 {
		goto d
	}
	if base.B2i32(k == l)|v == 0 {
		goto d
	}
	x = c + k
	W = int32(*(*uint16)(unsafe.Add(a, uint32(x)+6)))
	if int32(uint32(h)>>16) != W {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = c + X
	z = h & 65535
	A = z << 3
	an = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ak = *(*float64)(unsafe.Add(a, uint32(y+A+h&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = ak
	goto b
c:
	B = *(*int32)(unsafe.Add(a, uint32(o)+64))
	if B == 0 {
		goto a
	}
	aa = 0
	C = *(*int32)(unsafe.Add(a, _consts[67]))
	if C == aa {
		goto a
	}
	D = 15
	E = B ^ d<<(uint(D)%32)
	F = (int32(uint32(E)>>(uint(D)%32)) ^ E) * -2048144777
	G = (int32(uint32(F)>>13) ^ F) * -1028477379
	f = c + C + (int32(uint32(G)>>16)^G)&4095*20
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if ab != d {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ac != l2 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if H != -3 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = i | d<<16
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = c + ad
	J = i << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(i+I+J&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	al = *(*float64)(unsafe.Add(a, uint32(I+J+i&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = al
	goto b
g:
	u = t
	goto h
d:
	if k != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[68]))
	if w != Y {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+l)+4)))
	if v|int32(uint32(Z&16)>>4) == 0 {
		goto c
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto b
i:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[68]))
	if H != af {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c+K)+4)))
	L = 0
	if (int32(uint32(ag)>>4)|base.B2i32(K == L))&1 == L {
		goto a
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto b
f:
	return
}
func Fn722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, u, v, i, P, Q, R, w, j, x, y, z, A, S, B int32
	var k, T, l, C, U, n, D, e, E, F, f, q, V, r, s, W int32
	var G, H, I, X, J, K, Y, Z int32
	var aa, g, ab, ac, d, h, ad, ae, o, p, c, L, t, N float64
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, ay, az, aA, aB, aC int64
	O = m.G0
	b = O - 160
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch u + -72 {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto m
	case 9:
		goto n
	default:
	}
	if u == 0 {
		goto o
	}
m:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn650(m, b+144, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
a:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	m.G0 = b + 160
	return
o:
	Fn1983(m, 42, 45728)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if an != 1 {
		goto p
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l3)))
	d = ab
q:
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(h, float64(-1)) == 0 {
		goto e
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto e
	}
	j = base.I32_trunc_sat_f64_u(h)
r:
	if base.F64_ne(h, base.F64_convert_i32_u(j)) != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = x + base.I32_trunc_sat_f64_u(ad)
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != -1 {
		I = z
		goto s
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	A = b + 112
	S = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*float64)(unsafe.Add(a, uint32(A)))
	k = B + base.I32_trunc_sat_f64_u(ae)
	T = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	C = T - l + B
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if U&2147483647 == 2147483646 {
		G = S
		goto f
	}
	o = float64(0)
	n = *(*int32)(unsafe.Add(a, uint32(C+-4)))
	if n < 0 {
		c = o
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if -1 < D {
		s = D
		goto g
	}
	au = *(*int64)(unsafe.Add(a, uint32(A)+8))
	e = base.I32_wrap_i64(au)
	if 83 <= e {
		goto t
	}
	f = 1
d:
	q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if -1 < q {
		goto u
	}
	if n < l {
		c = o
		goto b
	}
	p = base.F64_floor(base.F64_div(base.F64_convert_i32_s(n-l), base.F64_convert_i32_u(f)))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto h
	}
	r = base.I32_trunc_sat_f64_s(p)
v:
	if r < 0 {
		c = o
		goto b
	}
	s = r
g:
	c = base.F64_convert_i32_u(s)
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto i
	}
	H = base.I32_trunc_sat_f64_s(c)
w:
	I = H
s:
	if uint32(I) <= uint32(j) {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
y:
	*(*uint8)(unsafe.Add(a, uint32(x+X+j)+4)) = uint8(K)
	goto a
l:
	aa = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto j
	}
	i = base.I32_trunc_sat_f64_u(g)
z:
	if 2147483646 < uint32(i) {
		goto k
	}
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto k
	}
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn2059(m, base.I32_trunc_sat_f64_u(aa), i, b+48)
	a = m.M
	goto a
j:
	if base.F64_gt(g, float64(0)) != 0 {
		goto A
	}
	v = 0
B:
	i = v
	goto z
A:
	v = -1
	goto B
k:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	Fn650(m, b+144, b+96, b+80, b+64)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto a
	}
c:
	return
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q != 1 {
		goto C
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
D:
	ac = *(*float64)(unsafe.Add(a, uint32(b)+144))
	d = ac
	goto q
C:
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	Fn740(m, b+144, b+128)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto D
e:
	if base.F64_gt(h, float64(0)) != 0 {
		goto E
	}
	w = 0
F:
	j = w
	goto r
E:
	w = -1
	goto F
f:
	H = G
	goto w
t:
	if !(85 <= uint32(e)) {
		f = 2
		goto d
	}
	if !(87 <= uint32(e)) {
		f = 4
		goto d
	}
	if e == 90 {
		goto G
	}
	E = 8
H:
	if e == 89 {
		goto I
	}
	F = E
J:
	f = F
	goto d
G:
	E = 4
	goto H
I:
	F = 2
	goto J
h:
	V = Fn1972(m, p)
	a = m.M
	r = V
	goto v
u:
	if q*f+l <= n {
		s = q
		goto g
	}
	c = o
	goto b
i:
	W = Fn1972(m, c)
	a = m.M
	G = W
	goto f
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		J = 0
		goto K
	}
	L = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), L)), d)
	if base.F64_lt(t, float64(0)) != 0 {
		goto L
	}
	N = t
M:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
K:
	K = J
	goto y
L:
	N = base.F64_add(t, L)
	goto M
}
func Fn740(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, al, am, w, H, an, ao, ap, aq, ar, as, at, au, av, I int64
	var J, aw, ax, ay, az, aA, aB int64
	var aC, b, k, K, aD, L, aE, aF, N, aG, x, l, O, c, P, Q int32
	var R, d, y, S, n, z, T, f, g, A, o, h, U, aH, V, W int32
	var B, p, aI, aJ, aK, aL, q, X, Y, Z, aa, ab, aM, ac, ad, aN int32
	var ae, r, aO, s, t, af, i, ag, ah, j, C, aP, D, E, aQ, ai int32
	var aj, aR, aS, aT, aU int32
	var aV, aW, aX, u, aY, v, e, aZ, ak float64
	F = 0
	aC = m.G0
	b = aC - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(G)
	if k != 1 {
		goto m
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
a:
	m.G0 = b + 144
	return
n:
	Fn1983(m, 42, 32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if k&-2 == 4 {
		goto n
	}
	if k == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = base.I32_trunc_sat_f64_u(aV)
	w = G & 4294967295
	aD = base.B2i32(w != 2)
	if aD&base.B2i32(w != 7) != 0 {
		goto o
	}
	if K == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto a
	}
o:
	if w != 2 {
		goto p
	}
	if K == 1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
		goto a
	}
p:
	if k&-129 != 67 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	if L == 195 {
		goto r
	}
	if L != 67 {
		goto s
	}
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	Fn1227(m, b+128, b+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
t:
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+128))
	ac = *(*int32)(unsafe.Add(a, uint32(aM+base.I32_trunc_sat_f64_u(aX))))
	if ac != -1 {
		aj = ac
		goto u
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	ad = b + 16
	u = float64(0)
	aN = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(ad)))
	r = ae + base.I32_trunc_sat_f64_u(aY)
	aO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(ae+(aO-s)+-4)))
	if t < aN {
		e = u
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if -1 < af {
		E = af
		goto g
	}
	at = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	i = base.I32_wrap_i64(at)
	if 83 <= i {
		goto v
	}
	j = 1
d:
	C = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < C {
		goto w
	}
	if t < s {
		e = u
		goto c
	}
	v = base.F64_floor(base.F64_div(base.F64_convert_i32_s(t-s), base.F64_convert_i32_u(j)))
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto h
	}
	D = base.I32_trunc_sat_f64_s(v)
x:
	if D < 0 {
		e = u
		goto c
	}
	E = D
g:
	e = base.F64_convert_i32_u(E)
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto i
	}
	ai = base.I32_trunc_sat_f64_s(e)
y:
	aj = ai
u:
	if aj != 0 {
		goto z
	}
	ak = float64(0)
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = ak
	goto a
q:
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	J = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	Fn651(m, b+112, b+96, b+80)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aS != 1 {
		goto B
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto a
r:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	N = b + 128
	aG = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*float64)(unsafe.Add(a, uint32(b+48)))
	l = base.I32_trunc_sat_f64_u(aW)
	O = x + l
	c = *(*int32)(unsafe.Add(a, uint32(O)))
	if c < 1 {
		f = c
		g = aG
		goto e
	}
	P = 2147483647
	if uint32(l) < uint32(P) {
		goto C
	}
	Q = P
D:
	R = Q + x
	d = 0
E:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(R+4+d))))
	if uint32(y+-9) < 5 {
		goto f
	}
	if y == 32 {
		goto f
	}
	if y == 160 {
		goto f
	}
	if d < c {
		goto F
	}
	f = c
	g = d
e:
	if g != 0 {
		A = f
		o = g
		goto j
	}
	if f == c {
		ab = l
		goto G
	}
	A = f
	o = g
j:
	h = A - o
	U = h + 6
	if uint32(U) < 8193 {
		goto H
	}
	aH = Fn1985(m, U, 195)
	a = m.M
	q = aH
k:
	X = x + q
	if h == 0 {
		goto I
	}
	Y = 4
	base.MemoryCopy(m, X+Y, O+o+Y, h)
I:
	Z = 0
	if Z < h {
		goto J
	}
	aa = Z
K:
	*(*int32)(unsafe.Add(a, uint32(X))) = aa
	ab = q
G:
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_convert_i32_u(ab)
	goto t
s:
	Fn1983(m, 42, 80)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
C:
	Q = l
	goto D
F:
	n = c
L:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(R+3+n))))
	if uint32(z+-9) < 5 {
		goto l
	}
	if z == 160 {
		goto l
	}
	if z != 32 {
		f = n
		g = d
		goto e
	}
l:
	T = n + -1
	if d < T {
		n = T
		goto L
	}
	f = d
	g = d
	goto e
M:
	A = c
	o = c
	goto j
f:
	S = d + 1
	if c != S {
		d = S
		goto E
	}
	goto M
H:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+13)>>3))+uint32(_consts[58]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[3]))))
	B = V * 12
	p = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	aI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	if !(uint32(aI) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4]))) = p + W
		aJ = *(*int32)(unsafe.Add(a, _consts[6]))
		aK = 195
		*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(p)>>4)))) = uint8(aK)
		q = p
		goto k
	}
	aL = Fn1985(m, W, 195)
	a = m.M
	q = aL
	goto k
J:
	aa = h
	goto K
v:
	if !(85 <= uint32(i)) {
		j = 2
		goto d
	}
	if !(87 <= uint32(i)) {
		j = 4
		goto d
	}
	if i == 90 {
		goto N
	}
	ag = 8
O:
	if i == 89 {
		goto P
	}
	ah = ag
Q:
	j = ah
	goto d
N:
	ag = 4
	goto O
P:
	ah = 2
	goto Q
h:
	aP = Fn1972(m, v)
	a = m.M
	D = aP
	goto x
w:
	if C*j+s <= t {
		E = C
		goto g
	}
	e = u
	goto c
i:
	aQ = Fn1972(m, e)
	a = m.M
	ai = aQ
	goto y
z:
	au = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aZ = Fn2082(m, b, 1)
	a = m.M
	ak = aZ
	goto A
B:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	Fn740(m, l0, b+64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, e, c, D, k, l, E, n, o, F, G, H, p, I int32
	var J, f, K, L, N, g, O, P, q, Q, R, S, T, h, r, U int32
	var V, s, W, X, d, t, Y, Z, u, v, aa, w, x, ab, ac, ad int32
	var y, ae, af, i, ag, ah, ai, j, aj, ak, z, al, am, an, ao, ap int32
	var aq, ar, as float64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, A, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL int64
	B = m.G0
	b = B - 128
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 31 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e&-129 == 67 {
		goto d
	}
	if e < 5 {
		goto d
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aq) == 0) != 0 {
		goto d
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(ar)
	if c == 0 {
		goto b
	}
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	if k == D {
		goto b
	}
	l = int32(uint32(c) >> 4)
	if uint32(c) < uint32(k) {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, _consts[13]))
	n = int32(uint32(c) >> 5)
	o = E + n&134217472 + n&224
	at = *(*int64)(unsafe.Add(a, uint32(o)))
	au = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if at&(int64(1)<<(uint(base.I64_extend_i32_u(l))%64))&(au^-1) == 0 {
		goto j
	}
i:
	F = *(*int32)(unsafe.Add(a, _consts[12]))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(c)>>9)))) = uint8(G)
j:
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(H+l))))
	if p == 31 {
		goto b
	}
	if p == 246 {
		goto b
	}
	I = 31
	J = *(*int32)(unsafe.Add(a, _consts[69]))
	f = int32(uint32(c) >> 13)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+f))))
	switch K + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
b:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	Fn845(m, b+112, b+96, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(as))+8))
	if r != 0 {
		goto m
	}
	d = -1
e:
	t = h + c
	Y = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if Y <= d {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = d
n:
	if c == 0 {
		goto a
	}
	Z = 0
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	if u == Z {
		goto a
	}
	v = int32(uint32(c) >> 4)
	if uint32(c) < uint32(u) {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, _consts[13]))
	w = int32(uint32(c) >> 5)
	x = aa + w&134217472 + w&224
	aI = *(*int64)(unsafe.Add(a, uint32(x)))
	aJ = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if aI&(int64(1)<<(uint(base.I64_extend_i32_u(v))%64))&(aJ^-1) == 0 {
		goto p
	}
o:
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(c)>>9)))) = uint8(ac)
p:
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ad+v))))
	if y == 31 {
		goto a
	}
	if y == 246 {
		goto a
	}
	ae = 31
	af = *(*int32)(unsafe.Add(a, _consts[69]))
	i = int32(uint32(c) >> 13)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+i))))
	switch ag + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
a:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	m.G0 = b + 128
	return
d:
	Fn1983(m, 42, 3768)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1983(m, 42, 3712)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(c)>>4)))) = uint8(I)
	goto b
l:
	if c&8191 != 0 {
		goto b
	}
	goto f
k:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[70]))
	g = N + f*12
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if O&8 == L {
		q = f
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = P
s:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	R = base.I32_rem_u_s(c-q<<13, Q)
	if R == 0 {
		goto f
	}
	goto b
c:
	return
m:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	U = Fn590(m, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(U)
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	s = Fn591(m, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if s == -1 {
		d = -1
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(h+r+s<<2)))
	d = X + -1
	goto e
g:
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(c)>>4)))) = uint8(ae)
	goto a
r:
	if c&8191 != 0 {
		goto a
	}
	goto g
q:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[70]))
	j = ai + i*12
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if aj&8 == ah {
		z = i
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = ak
t:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	am = base.I32_rem_u_s(c-z<<13, al)
	if am == 0 {
		goto g
	}
	goto a
	goto a
}
func Fn828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, w, R, S, T, U, n, d, e, x, y, V, z, A, o int32
	var i, W, X, Y, Z, f, B, C, p, q, j, k, l, aa, D, ab int32
	var E, ac, ad, r, s, F, t, u, G, ae, H, af, ag, v, ah, I int32
	var ai, aj, J, K, g, ak int32
	var al, am, an, ao, ap, h, L, N, c, O float64
	var aq, ar, as, at, au, av, aw, P, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG int64
	Q = m.G0
	b = Q - 96
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch w {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6:
		goto c
	case 7:
		goto i
	default:
	}
	if w == 67 {
		goto d
	}
c:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aq&4294967167 != 67 {
		goto j
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
k:
	av = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aw
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U != 195 {
		goto d
	}
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(am)
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(d+n)))
	x = e << 1
	y = x + 6
	if uint32(y) < 8193 {
		goto l
	}
	V = Fn1985(m, y, 67)
	a = m.M
	f = V
e:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto f
	}
	B = e & 3
	if uint32(e) < 4 {
		s = 0
		goto m
	}
	C = 0
	p = f
	q = n
n:
	j = d + p
	k = 4
	l = d + q
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l+k))))
	*(*uint16)(unsafe.Add(a, uint32(j+k))) = uint16(aa)
	D = 6
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	*(*uint16)(unsafe.Add(a, uint32(j+D))) = uint16(ab)
	E = 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
	*(*uint16)(unsafe.Add(a, uint32(j+E))) = uint16(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	*(*uint16)(unsafe.Add(a, uint32(j+10))) = uint16(ad)
	r = C + k
	if e&-4 != r {
		C = r
		p = p + E
		q = q + k
		goto n
	}
	if B == 0 {
		goto f
	}
	s = r
m:
	F = 4
	t = s + n + d + F
	u = f + s<<1 + d + F
	G = B
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ae)
	H = G + -1
	if H != 0 {
		t = t + 1
		u = u + 2
		G = H
		goto o
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(f)
d:
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af != 0 {
		goto p
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l3))) = P
p:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	Fn766(m, b+80, b+48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aA
	v = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(an))))
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai != 1 {
		goto q
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = ao
r:
	L = float64(0)
	if base.F64_gt(h, L)|base.F64_lt(h, L) != 1 {
		g = v
		goto b
	}
	if base.F64_eq(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = h
		goto s
	}
	N = base.F64_trunc(h)
	if base.F64_eq(N, float64(0)) != 0 {
		g = v
		goto b
	}
	c = N
s:
	if base.F64_le(c, float64(0)) != 0 {
		g = v
		goto b
	}
	if base.F64_ge(c, base.F64_convert_i32_s(I)) != 0 {
		g = I
		goto b
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	g = base.I32_trunc_sat_f64_s(c)
b:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	ak = Fn1104(m, b+16, b, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if ak != -1 {
		goto t
	}
	O = float64(0)
u:
	*(*float64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 96
	return
i:
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(al) != 0 {
		goto c
	}
	Fn1983(m, 42, 40816)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1983(m, 42, 40816)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	Fn566(m, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto k
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+13)>>3))+uint32(_consts[58]))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[3]))))
	o = z * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if !(uint32(W) <= uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4]))) = i + A
		X = *(*int32)(unsafe.Add(a, _consts[6]))
		Y = 67
		*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(i)>>4)))) = uint8(Y)
		f = i
		goto e
	}
	Z = Fn1985(m, A, 67)
	a = m.M
	f = Z
	goto e
q:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	Fn740(m, b+80, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+80))
	h = ap
	goto r
g:
	if base.F64_lt(c, float64(0)) != 0 {
		goto v
	}
	J = 2147483647
w:
	if base.F64_ne(c, c) != 0 {
		goto x
	}
	K = J
y:
	g = K
	goto b
v:
	J = -2147483648
	goto w
x:
	K = 0
	goto y
t:
	O = float64(1)
	goto u
}
func Fn829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, w, P, Q, R, S, n, d, e, x, y, T, z, A, o int32
	var i, U, V, W, X, f, B, C, p, q, j, k, l, Y, D, Z int32
	var E, aa, ab, r, s, F, t, u, G, ac, H, ad, ae, v, af, I int32
	var ag, ah, J, K, g, ai int32
	var aj, ak, al, am, an, h, L, N, c float64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH int64
	O = m.G0
	b = O - 96
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch w {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6:
		goto c
	case 7:
		goto i
	default:
	}
	if w == 67 {
		goto d
	}
c:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ao&4294967167 != 67 {
		goto j
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
k:
	at = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = au
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if S != 195 {
		goto d
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(ak)
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(d+n)))
	x = e << 1
	y = x + 6
	if uint32(y) < 8193 {
		goto l
	}
	T = Fn1985(m, y, 67)
	a = m.M
	f = T
e:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto f
	}
	B = e & 3
	if uint32(e) < 4 {
		s = 0
		goto m
	}
	C = 0
	p = f
	q = n
n:
	j = d + p
	k = 4
	l = d + q
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l+k))))
	*(*uint16)(unsafe.Add(a, uint32(j+k))) = uint16(Y)
	D = 6
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	*(*uint16)(unsafe.Add(a, uint32(j+D))) = uint16(Z)
	E = 8
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
	*(*uint16)(unsafe.Add(a, uint32(j+E))) = uint16(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	*(*uint16)(unsafe.Add(a, uint32(j+10))) = uint16(ab)
	r = C + k
	if e&-4 != r {
		C = r
		p = p + E
		q = q + k
		goto n
	}
	if B == 0 {
		goto f
	}
	s = r
m:
	F = 4
	t = s + n + d + F
	u = f + s<<1 + d + F
	G = B
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ac)
	H = G + -1
	if H != 0 {
		t = t + 1
		u = u + 2
		G = H
		goto o
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(f)
d:
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
p:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if av&4294967167 != 67 {
		goto q
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
r:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aB
	v = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(af+base.I32_trunc_sat_f64_u(al))))
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag != 1 {
		goto s
	}
	am = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = am
t:
	L = float64(0)
	if base.F64_gt(h, L)|base.F64_lt(h, L) != 1 {
		g = v
		goto a
	}
	if base.F64_eq(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = h
		goto u
	}
	N = base.F64_trunc(h)
	if base.F64_eq(N, float64(0)) != 0 {
		g = v
		goto a
	}
	c = N
u:
	if base.F64_le(c, float64(0)) != 0 {
		g = v
		goto a
	}
	if base.F64_ge(c, base.F64_convert_i32_s(I)) != 0 {
		g = I
		goto a
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	g = base.I32_trunc_sat_f64_s(c)
a:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	ai = Fn1104(m, b+16, b, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(ai)
	m.G0 = b + 96
	return
i:
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aj) != 0 {
		goto c
	}
	Fn1983(m, 42, 31944)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1983(m, 42, 31944)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
j:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	Fn566(m, b+80, b+64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto k
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+13)>>3))+uint32(_consts[58]))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[3]))))
	o = z * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if !(uint32(U) <= uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4]))) = i + A
		V = *(*int32)(unsafe.Add(a, _consts[6]))
		W = 67
		*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>4)))) = uint8(W)
		f = i
		goto e
	}
	X = Fn1985(m, A, 67)
	a = m.M
	f = X
	goto e
q:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	Fn566(m, b+80, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto r
s:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	Fn740(m, b+80, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+80))
	h = an
	goto t
g:
	if base.F64_lt(c, float64(0)) != 0 {
		goto v
	}
	J = 2147483647
w:
	if base.F64_ne(c, c) != 0 {
		goto x
	}
	K = J
y:
	g = K
	goto a
v:
	J = -2147483648
	goto w
x:
	K = 0
	goto y
}
func Fn831(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, k, l, n, o, p, q, e, r, s, t, f, u, v, w int64
	var x, y, z, A, B, C, c, D, E, F, G, H, I, J, K, L int64
	var N int64
	var O, b, P, Q, g, h, R, S, i, T, U, V, W, X, Y, Z int32
	var aa int32
	var ab float64
	d = 0
	O = m.G0
	b = O - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j&4294967167 != 67 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
d:
	p = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l1))) = q
	e = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	r = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	if base.I32_wrap_i64(e) != 12 {
		goto e
	}
	Q = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+256))
	h = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(ab))+8))
	if h == Q {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	R = Fn590(m, b+176)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	u = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(R)
	v = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	i = Fn591(m, b+160, b+144, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(g+h+i<<2)))
	if U == 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn593(m, l0, b+112, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	m.G0 = b + 288
	return
c:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	Fn566(m, b+272, b+192)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto d
	}
a:
	return
g:
	Fn1983(m, 42, 7792)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1983(m, 42, 3984)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	Fn1129(m, b+240, b+80, b+64, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[71]))
	if X != 12 {
		goto g
	}
	F = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	Fn845(m, b+272, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto f
}
func Fn850(m *base.Module, l0 int32) {
	a := m.M
	var k, D, b, d, l, E, F, n, o, G, p, q, H, e, f, r int32
	var I, J, K, L, s, t, N, O, u, v, P, w, x, Q, g, R int32
	var S, T, U, V, i, W, X, y, Y, Z, aa, ab int32
	var z, ac, ad, j, ae, af, ag, ah, ai, aj, ak, al, am, an, c, A int64
	var B, h, ao, ap, aq, ar, C int64
	var as, at, au float64
	_, _, _, _ = E, J, N, T
	k = 0
	z = 0
	D = m.G0
	b = D - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, _consts[73]))
	if l == k {
		e = k
		goto c
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[74]))
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	o = *(*int32)(unsafe.Add(a, uint32(F+n<<2)))
	G = *(*int32)(unsafe.Add(a, _consts[76]))
	p = -1
	*(*int32)(unsafe.Add(a, _consts[75])) = (G + p) & (n + 1)
	q = l + p
	*(*int32)(unsafe.Add(a, _consts[73])) = q
	if q != 0 {
		e = o
		goto c
	}
	H = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = H
	e = o
c:
	if e == 0 {
		goto f
	}
	f = e
g:
	r = d + f
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	if I != 11 {
		goto h
	}
	J = 0
	ac = *(*int64)(unsafe.Add(a, _consts[77]))
	ad = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, _consts[77])) = ad
	Fn1968(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[77])) = ac
i:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[73]))
	if t == s {
		g = s
		goto d
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[74]))
	u = *(*int32)(unsafe.Add(a, _consts[75]))
	v = *(*int32)(unsafe.Add(a, uint32(O+u<<2)))
	P = *(*int32)(unsafe.Add(a, _consts[76]))
	w = -1
	*(*int32)(unsafe.Add(a, _consts[75])) = (P + w) & (u + 1)
	x = t + w
	*(*int32)(unsafe.Add(a, _consts[73])) = x
	if x != 0 {
		g = v
		goto d
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = Q
	g = v
d:
	if g != 0 {
		f = g
		goto g
	}
f:
	R = 0
	as = *(*float64)(unsafe.Add(a, _consts[78]))
	S = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(as))))
	if S == R {
		goto j
	}
k:
	j = int64(*(*uint32)(unsafe.Add(a, _consts[79])))
	T = base.B2i32(j != 6)
	if j != 6 {
		goto l
	}
	ae = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	Fn579(m, b+144, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
m:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	if j != 6 {
		goto b
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = d + base.I32_trunc_sat_f64_u(at)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+34)))
	if W&255 != 0 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if X&255 != 2 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	c = *(*int64)(unsafe.Add(a, uint32(i)))
	if 18444492273895866367 < uint64(c) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
e:
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	ao = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	aq = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	Fn1298(m, b+112, b+48, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	au = *(*float64)(unsafe.Add(a, _consts[78]))
	Z = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(au))))
	if Z != 0 {
		goto k
	}
j:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = ab + 1
	*(*int32)(unsafe.Add(a, _consts[83])) = aa
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 176
	return
h:
	Fn1033(m, b+160, f)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto i
	}
a:
	return
l:
	ag = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn577(m, b+112, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	goto m
n:
	if c&4398046511104 != 0 {
		y = b + 112
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto e
}
func Fn865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, n, o, p, D, E, F, G, H, I, J, K, q, r, L int64
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, b, ab, ac, s, t, h, d, ad, ae, af, ag, c, ah, u, e int32
	var v, w, ai, x, y, z, i, f, aj, ak, al, g, j, A, B, C int32
	var am, an, ao int32
	var ap float64
	k = 0
	aa = m.G0
	b = aa - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab != 6 {
		goto b
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ap) != 62408 {
		goto b
	}
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	n = 4678810103791484928
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn569(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	m.G0 = b + 336
	return
b:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[3]))))
	h = s * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	if uint32(ad) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4]))) = d + t
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	af = 72
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(d)>>4)))) = uint8(af)
	c = d
e:
	ah = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	e = u + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	v = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	base.MemoryFill(m, u+v, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	w = b + 320
	Fn2067(m, w, c, b+208)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	Fn2067(m, w, c, b+192)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	x = 7
	y = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[3]))))
	i = y * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if uint32(aj) <= uint32(f) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4]))) = f + z
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(f)>>4)))) = uint8(x)
	g = f
g:
	j = ai + g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 281474976972800
	A = g + 16
	B = 2147483647
	if uint32(A) < uint32(B) {
		goto h
	}
	C = B
i:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 7
	q = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(g)
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	Fn662(m, b+288, b+176, b+160, 132808088)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	Fn672(m, b+224, b+144, b+128)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	Fn1928(m, l0, b+112, b+96, b+80, b+64)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		goto c
	}
a:
	return
d:
	ag = Fn1985(m, t, 72)
	a = m.M
	c = ag
	goto e
f:
	al = Fn1985(m, z, x)
	a = m.M
	g = al
	goto g
h:
	C = A
	goto i
}
func Fn870(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bc, b, h, ag, ah, bd, be, bf, ai, bg, aj, ak, al, z, A, B int32
	var am, C, an, i, ao, D, bh, c, j, bi, bj, bk, E, bl, o, F int32
	var d, bm, bn, bo, bp, bq, G, br, bs, bt, bu, ap, p, H, e, bv int32
	var bw, bx, by, bz, f, k, bA, bB, bC, I, bD, q, J, g, bE, bF int32
	var bG, bH, bI, K, bJ, bK, bL, bM, l, aq, ar, L, as, at, N, O int32
	var au, av, aw, P, Q, R, ax, ay, S, az, aA, aB, T, U, V, aC int32
	var aD, W, aE, X, aF, Y, aG, Z, aH, aI, aJ, aK, r, bN, aL, bO int32
	var aM, s, t, aN, aO, u int32
	var v, aP, aQ, bP, bQ, bR, aR, aa, bS, bT, aS, aT, ab, aU, ac, aV int64
	var aW, w, aX, aY, aZ, bU, bV, bW, a0, ad, bX, bY, a1, a2, ae, a3 int64
	var af, a4, a5, x, a6, a7, a8, bZ, a9, ba int64
	var bb, n, y float64
	_, _, _, _, _, _ = bj, br, bu, bB, bJ, bM
	bc = m.G0
	b = bc - 64
	m.G0 = b
	if l1 != 0 {
		goto j
	}
	h = 33741096
c:
	v = *(*int64)(unsafe.Add(a, uint32(h)+8))
	bb = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	bP = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	ag = Fn2088(m, b+16, b)
	a = m.M
	if ag != 2 {
		ai = ag
		goto k
	}
	if base.I32_wrap_i64(v) == 2 {
		goto a
	}
	if v&4294967167 != 67 {
		goto a
	}
	ah = base.I32_trunc_sat_f64_u(bb)
	if ah == 0 {
		goto l
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = *(*int32)(unsafe.Add(a, uint32(be+ah)))
	ai = base.B2i32(bf == bd)
k:
	if ai == 0 {
		goto a
	}
l:
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = bg
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	if l1 == 2 {
		goto m
	}
	ak = 28012
n:
	if l1 == 1 {
		goto o
	}
	al = ak
p:
	if l1 != 0 {
		goto q
	}
	z = 25620
r:
	A = 0
	B = A
	am = A
	C = A
s:
	an = int32(*(*int8)(unsafe.Add(a, uint32(aj+z+B))))
	i = int32(int64(an&127<<(uint(C)%32)) | int64(am))
	ao = B + 1
	if an < 0 {
		B = ao
		am = i
		C = C + 7
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = ao
	D = i << 4
	if uint32(D) < 8193 {
		goto t
	}
	bh = m.G0
	c = bh - 32
	m.G0 = c
	j = D
g:
	bi = *(*int32)(unsafe.Add(a, _consts[11]))
	if bi != 0 {
		goto u
	}
	Fn1987(m)
	a = m.M
	goto g
j:
	switch l1 + -1 {
	case 0:
		h = 33741112
		goto c
	case 1:
		goto v
	default:
	}
	h = 33741144
	goto c
v:
	h = 33741128
	goto c
a:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	m.G0 = b + 64
	return
m:
	ak = 27108
	goto n
o:
	al = 26428
	goto p
q:
	z = al
	goto r
b:
	aq = b + 48
	ar = 2147483647
	if uint32(l) < uint32(ar) {
		goto w
	}
	L = ar
x:
	if i < 1 {
		goto y
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	N = at + z
	O = as
	au = as
z:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[84]))
	P = av
	Q = aw
	R = N + 2 + aw
	ax = av
A:
	ay = 1
	S = Q + ay
	az = int32(*(*int8)(unsafe.Add(a, uint32(N+Q))))
	aA = int32(int64(az&127<<(uint(P)%32)) | int64(ax))
	if az < 0 {
		P = P + 7
		Q = S
		R = R + ay
		ax = aA
		goto A
	}
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = S
	T = S
	U = aB
	V = R
	aC = aB
B:
	aD = 1
	W = T + aD
	aE = int32(*(*int8)(unsafe.Add(a, uint32(N+T))))
	X = int32(int64(aE&127<<(uint(U)%32)) | int64(aC))
	if aE < 0 {
		T = W
		U = U + 7
		V = V + aD
		aC = X
		goto B
	}
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = W
	Y = V
	aG = W
	Z = aF
	aH = aF
C:
	aI = 1
	aJ = aG + aI
	aK = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	r = int32(int64(aK&127<<(uint(Z)%32)) | int64(aH))
	if aK < 0 {
		Y = Y + aI
		aG = aJ
		Z = Z + 7
		aH = r
		goto C
	}
	bN = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = aJ
	if r&1 == bN {
		goto D
	}
	aL = 1
	n = base.F64_neg(base.F64_convert_i32_s((r + aL) >> (uint(aL) % 32)))
E:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto h
	}
	aM = base.I32_trunc_sat_f64_s(n)
F:
	s = at + L + O<<4
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aM
	t = 1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = X&t + t
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = X >> (uint(t) % 32)
	aN = aA + au
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	aO = O + t
	if aO != i {
		O = aO
		au = aN
		goto z
	}
y:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(aq))) = a9
	y = base.F64_convert_i32_u(L)
	if l1 != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, _consts[85])) = 195
	*(*float64)(unsafe.Add(a, _consts[86])) = y
	u = 33742012
d:
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	goto a
t:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>3))+uint32(_consts[58]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[3]))))
	H = ap * 12
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	bv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	if uint32(bv) <= uint32(e) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4]))) = e + p
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	by = 254
	*(*uint8)(unsafe.Add(a, uint32(bx+int32(uint32(e)>>4)))) = uint8(by)
	if p == bw {
		l = e
		goto b
	}
	base.MemoryFill(m, aj+e, int32(0), p)
	l = e
	goto b
I:
	l = G
	goto b
J:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bs
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	bU = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bU) >> 20)
	bt = *(*int32)(unsafe.Add(a, _consts[61]))
	bu = Fn1957(m, bt, 33561946, c)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4]))) = d + o
	bn = *(*int32)(unsafe.Add(a, _consts[6]))
	bo = -2
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(d)>>4)))) = uint8(bo)
	if o == 0 {
		G = d
		goto e
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bq+d, bp, o)
	G = d
	goto e
u:
	bj = 0
	bQ = *(*int64)(unsafe.Add(a, _consts[62]))
	bR = *(*int64)(unsafe.Add(a, _consts[63]))
	aR = bQ + bR
	aa = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	bS = *(*int64)(unsafe.Add(a, _consts[65]))
	if bS < 51 {
		ac = aa
		goto L
	}
	bT = *(*int64)(unsafe.Add(a, _consts[66]))
	aS = bT << 1
	aT = 134217728
	if aS < aT {
		goto M
	}
	ab = aT
N:
	if aa < ab {
		goto O
	}
	aU = aa
P:
	ac = aU
L:
	aV = 134217728
	aW = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(aW) < uint64(aV) {
		goto Q
	}
	w = 0
R:
	aX = 1048576
	if uint64(aX) < uint64(w) {
		goto S
	}
	aY = aX
T:
	if uint64(w) < uint64(ac) {
		goto U
	}
	aZ = ac
V:
	if aR < aZ {
		goto W
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn2006(m, aR)
	a = m.M
W:
	if uint32(j) < 8193 {
		goto X
	}
	bk = Fn2007(m, j, 0)
	a = m.M
	G = bk
	goto e
M:
	ab = aS
	goto N
O:
	aU = ab
	goto P
Q:
	w = int64(uint64(aV-aW) >> 2)
	goto R
S:
	aY = w
	goto T
U:
	aZ = aY
	goto V
X:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[58]))))
	bl = Fn2005(m, E)
	a = m.M
	if bl == 0 {
		goto J
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[3]))))
	F = E * 12
	d = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	bm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5])))
	if uint32(bm) <= uint32(d) {
		j = o
		goto g
	}
	goto K
H:
	bz = m.G0
	f = bz - 32
	m.G0 = f
	k = p
i:
	bA = *(*int32)(unsafe.Add(a, _consts[11]))
	if bA != 0 {
		goto Y
	}
	Fn1987(m)
	a = m.M
	goto i
Z:
	l = K
	goto b
aa:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bK
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	bZ = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bZ) >> 20)
	bL = *(*int32)(unsafe.Add(a, _consts[61]))
	bM = Fn1957(m, bL, 33561946, f)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = f + 32
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4]))) = g + q
	bF = *(*int32)(unsafe.Add(a, _consts[6]))
	bG = -2
	*(*uint8)(unsafe.Add(a, uint32(bF+int32(uint32(g)>>4)))) = uint8(bG)
	if q == 0 {
		K = g
		goto f
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bI+g, bH, q)
	K = g
	goto f
Y:
	bB = 0
	bV = *(*int64)(unsafe.Add(a, _consts[62]))
	bW = *(*int64)(unsafe.Add(a, _consts[63]))
	a0 = bV + bW
	ad = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	bX = *(*int64)(unsafe.Add(a, _consts[65]))
	if bX < 51 {
		af = ad
		goto ac
	}
	bY = *(*int64)(unsafe.Add(a, _consts[66]))
	a1 = bY << 1
	a2 = 134217728
	if a1 < a2 {
		goto ad
	}
	ae = a2
ae:
	if ad < ae {
		goto af
	}
	a3 = ad
ag:
	af = a3
ac:
	a4 = 134217728
	a5 = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(a5) < uint64(a4) {
		goto ah
	}
	x = 0
ai:
	a6 = 1048576
	if uint64(a6) < uint64(x) {
		goto aj
	}
	a7 = a6
ak:
	if uint64(x) < uint64(af) {
		goto al
	}
	a8 = af
am:
	if a0 < a8 {
		goto an
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn2006(m, a0)
	a = m.M
an:
	if uint32(k) < 8193 {
		goto ao
	}
	bC = Fn2007(m, k, 0)
	a = m.M
	K = bC
	goto f
ad:
	ae = a1
	goto ae
af:
	a3 = ae
	goto ag
ah:
	x = int64(uint64(a4-a5) >> 2)
	goto ai
aj:
	a7 = x
	goto ak
al:
	a8 = a7
	goto am
ao:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[58]))))
	bD = Fn2005(m, I)
	a = m.M
	if bD == 0 {
		goto aa
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[3]))))
	J = I * 12
	g = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	bE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[5])))
	if uint32(bE) <= uint32(g) {
		k = q
		goto i
	}
	goto ab
w:
	L = l
	goto x
D:
	n = base.F64_convert_i32_s(r >> 1)
	goto E
h:
	bO = Fn1972(m, n)
	a = m.M
	aM = bO
	goto F
G:
	switch l1 + -1 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	}
	*(*int64)(unsafe.Add(a, _consts[87])) = 195
	*(*float64)(unsafe.Add(a, _consts[88])) = y
	u = 33742024
	goto d
aq:
	*(*int64)(unsafe.Add(a, _consts[89])) = 195
	*(*float64)(unsafe.Add(a, _consts[90])) = y
	u = 33742020
	goto d
ap:
	*(*int64)(unsafe.Add(a, _consts[91])) = 195
	*(*float64)(unsafe.Add(a, _consts[92])) = y
	u = 33742016
	goto d
}
func Fn906(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a5, a6, b, W, c, a7, a8, G, X, Y, a9, Z, aa, ab, ba, bb int32
	var ac, H, bc, ad, e, bd, ae, y, I, i, be, bf, bg, bh, bi, bj int32
	var bk, n, af, J, bl, ag, ah, bm, bn, ai, o, bo, aj, K, bp, ak int32
	var f, bq, al, z, L, j, br, bs, bt, bu, bv, bw, bx, p, am, N int32
	var by, an, ao, bz, bA, A, bB, B, ap, d, C, aq, q, ar, as, at int32
	var au, bC, av, bD, aw, r, ax, ay, az, aA, bE, aB, bF, O, aC, aD int32
	var aE, aF, bG, bH, bI, bJ, aG, P, bK, aH, g, bL, aI, D, Q, k int32
	var bM, bN, bO, bP, bQ, bR, bS, s, aJ, R, bT, aK, aL, bU, bV, bW int32
	var aM, aN, bX, aO, aP, S, bY, aQ, h, bZ, aR, E, T, l, b0, b1 int32
	var b2, b3, b4, b5, b6, t, aS, U, b7, aT, aU, b8, b9, ca, cb, aV int32
	var V int32
	var cc, u, aW, cd, v, aX, ce, cf, cg, ch, ci, w, aY, cj, x, aZ float64
	var ck float64
	var a0, a1, F, a2, a3, a4 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = a7, ba, bm, bn, bz, bA, bI, bU, bV, bX, b8, b9
	a5 = 0
	a6 = m.G0
	b = a6 - 16
	m.G0 = b
	W = l2 + l1
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = base.B2i32(l2 < 1)
	if l2 < 1 {
		ab = a5
		goto n
	}
	a8 = 0
	cc = *(*float64)(unsafe.Add(a, _consts[93]))
	G = base.I32_trunc_sat_f64_u(cc) + l1<<3 + c + 4
	X = a8
	Y = l1
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	Z = X + base.B2i32(255 < a9)
	aa = Y + 1
	if aa < W {
		G = G + 8
		X = Z
		Y = aa
		goto o
	}
	ab = Z
n:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[94]))
	ac = bb + 2
	H = *(*int32)(unsafe.Add(a, _consts[95]))
	if ac <= H {
		goto p
	}
	if H != 0 {
		goto q
	}
	u = float64(4096)
r:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto e
	}
	ad = base.I32_trunc_sat_f64_s(u)
s:
	e = ad
t:
	if e < ac {
		e = e << 1
		goto t
	}
	if uint32(e) < 8193 {
		goto u
	}
	bd = Fn1985(m, e, 0)
	a = m.M
	n = bd
a:
	af = 2147483647
	if uint32(n) < uint32(af) {
		goto v
	}
	J = af
w:
	aW = *(*float64)(unsafe.Add(a, _consts[96]))
	if base.F64_eq(aW, float64(0)) != 0 {
		goto f
	}
	bl = 0
	ag = *(*int32)(unsafe.Add(a, _consts[94]))
	if ag == bl {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ah+J, ah+base.I32_trunc_sat_f64_u(aW), ag)
f:
	*(*int64)(unsafe.Add(a, _consts[97])) = 195
	bm = 0
	*(*float64)(unsafe.Add(a, _consts[96])) = base.F64_convert_i32_u(J)
	*(*int32)(unsafe.Add(a, _consts[95])) = e
p:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	bn = 0
	ai = *(*int32)(unsafe.Add(a, _consts[94]))
	o = ai + 2
	*(*int32)(unsafe.Add(a, _consts[94])) = o
	cd = *(*float64)(unsafe.Add(a, _consts[96]))
	*(*uint16)(unsafe.Add(a, uint32(ai+(c+base.I32_trunc_sat_f64_u(cd))))) = uint16(ab)
	bo = *(*int32)(unsafe.Add(a, _consts[94]))
	aj = bo + 32
	K = *(*int32)(unsafe.Add(a, _consts[95]))
	if aj <= K {
		goto x
	}
	if K != 0 {
		goto y
	}
	v = float64(4096)
z:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto g
	}
	ak = base.I32_trunc_sat_f64_s(v)
A:
	f = ak
B:
	if f < aj {
		f = f << 1
		goto B
	}
	if uint32(f) < 8193 {
		goto C
	}
	bq = Fn1985(m, f, 0)
	a = m.M
	p = bq
b:
	am = 2147483647
	if uint32(p) < uint32(am) {
		goto D
	}
	N = am
E:
	aX = *(*float64)(unsafe.Add(a, _consts[96]))
	if base.F64_eq(aX, float64(0)) != 0 {
		goto h
	}
	by = 0
	an = *(*int32)(unsafe.Add(a, _consts[94]))
	if an == by {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ao+N, ao+base.I32_trunc_sat_f64_u(aX), an)
h:
	*(*int64)(unsafe.Add(a, _consts[97])) = 195
	bz = 0
	*(*float64)(unsafe.Add(a, _consts[96])) = base.F64_convert_i32_u(N)
	*(*int32)(unsafe.Add(a, _consts[95])) = f
x:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	bA = 0
	ce = *(*float64)(unsafe.Add(a, _consts[96]))
	A = c + base.I32_trunc_sat_f64_u(ce) + o
	F = 0
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(A))) = F
	bB = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = bB + 32
	if l2 < 1 {
		goto F
	}
	B = l1
G:
	cf = *(*float64)(unsafe.Add(a, _consts[93]))
	ap = c + base.I32_trunc_sat_f64_u(cf) + B<<3
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	C = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = 255
	if C < aq {
		goto H
	}
	q = aq
I:
	if q < d {
		goto i
	}
	if (q+d)&1 != 0 {
		aw = d
		goto J
	}
	cg = *(*float64)(unsafe.Add(a, _consts[96]))
	ar = d>>3 + o + base.I32_trunc_sat_f64_u(cg)
	as = 2147483647
	if uint32(ar) < uint32(as) {
		goto K
	}
	at = as
L:
	au = c + at
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	av = 1
	bD = int32(int64(bC) | int64(av<<(uint(d&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bD)
	aw = d + av
J:
	if q == d {
		goto i
	}
	r = aw
M:
	ch = *(*float64)(unsafe.Add(a, _consts[96]))
	ax = r>>3 + o + base.I32_trunc_sat_f64_u(ch)
	ay = 2147483647
	if uint32(ax) < uint32(ay) {
		goto N
	}
	az = ay
O:
	aA = c + az
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aB = 1
	bF = int32(int64(bE) | int64(aB<<(uint(r&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bF)
	O = r + aB
	ci = *(*float64)(unsafe.Add(a, _consts[96]))
	aC = O>>3 + o + base.I32_trunc_sat_f64_u(ci)
	aD = 2147483647
	if uint32(aC) < uint32(aD) {
		goto P
	}
	aE = aD
Q:
	aF = c + aE
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bH = int32(int64(bG) | int64(int32(1)<<(uint(O&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(bH)
	if O != q {
		r = r + 2
		goto M
	}
i:
	if C < 256 {
		goto R
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[94]))
	aG = bJ + 4
	P = *(*int32)(unsafe.Add(a, _consts[95]))
	if aG <= P {
		goto S
	}
	if P != 0 {
		goto T
	}
	w = float64(4096)
U:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto j
	}
	aH = base.I32_trunc_sat_f64_s(w)
V:
	g = aH
W:
	if g < aG {
		g = g << 1
		goto W
	}
	if uint32(g) < 8193 {
		goto X
	}
	bL = Fn1985(m, g, 0)
	a = m.M
	s = bL
c:
	aJ = 2147483647
	if uint32(s) < uint32(aJ) {
		goto Y
	}
	R = aJ
Z:
	aY = *(*float64)(unsafe.Add(a, _consts[96]))
	if base.F64_eq(aY, float64(0)) != 0 {
		goto k
	}
	bT = 0
	aK = *(*int32)(unsafe.Add(a, _consts[94]))
	if aK == bT {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aL+R, aL+base.I32_trunc_sat_f64_u(aY), aK)
k:
	*(*int64)(unsafe.Add(a, _consts[97])) = 195
	bU = 0
	*(*float64)(unsafe.Add(a, _consts[96])) = base.F64_convert_i32_u(R)
	*(*int32)(unsafe.Add(a, _consts[95])) = g
S:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	bV = 0
	cj = *(*float64)(unsafe.Add(a, _consts[96]))
	bW = *(*int32)(unsafe.Add(a, _consts[94]))
	aM = 256
	if aM < d {
		goto aa
	}
	aN = aM
ab:
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cj)+bW))) = aN
	bX = 0
	aO = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = aO + 4
	aP = aO + 8
	S = *(*int32)(unsafe.Add(a, _consts[95]))
	if aP <= S {
		goto ac
	}
	if S != 0 {
		goto ad
	}
	x = float64(4096)
ae:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aQ = base.I32_trunc_sat_f64_s(x)
af:
	h = aQ
ag:
	if h < aP {
		h = h << 1
		goto ag
	}
	if uint32(h) < 8193 {
		goto ah
	}
	bZ = Fn1985(m, h, 0)
	a = m.M
	t = bZ
d:
	aS = 2147483647
	if uint32(t) < uint32(aS) {
		goto ai
	}
	U = aS
aj:
	aZ = *(*float64)(unsafe.Add(a, _consts[96]))
	if base.F64_eq(aZ, float64(0)) != 0 {
		goto m
	}
	b7 = 0
	aT = *(*int32)(unsafe.Add(a, _consts[94]))
	if aT == b7 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aU+U, aU+base.I32_trunc_sat_f64_u(aZ), aT)
m:
	*(*int64)(unsafe.Add(a, _consts[97])) = 195
	b8 = 0
	*(*float64)(unsafe.Add(a, _consts[96])) = base.F64_convert_i32_u(U)
	*(*int32)(unsafe.Add(a, _consts[95])) = h
ac:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	b9 = 0
	ck = *(*float64)(unsafe.Add(a, _consts[96]))
	ca = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ck)+ca))) = C
	cb = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = cb + 4
R:
	aV = B + 1
	if aV < B {
		goto ak
	}
	V = aV
al:
	if V < W {
		B = V
		goto G
	}
F:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	m.G0 = b + 16
	return
e:
	bc = Fn1972(m, u)
	a = m.M
	ad = bc
	goto s
q:
	u = base.F64_convert_i32_s(H)
	goto r
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[58]))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[3]))))
	I = ae * 12
	i = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	be = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	if uint32(be) <= uint32(i) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4]))) = i + y
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[6]))
	bh = 254
	*(*uint8)(unsafe.Add(a, uint32(bg+int32(uint32(i)>>4)))) = uint8(bh)
	if y == bf {
		n = i
		goto a
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bj+i, bi, y)
	n = i
	goto a
am:
	bk = Fn1985(m, y, 0)
	a = m.M
	n = bk
	goto a
v:
	J = n
	goto w
g:
	bp = Fn1972(m, v)
	a = m.M
	ak = bp
	goto A
y:
	v = base.F64_convert_i32_s(K)
	goto z
C:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[58]))))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[3]))))
	L = al * 12
	j = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4])))
	br = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[5])))
	if uint32(br) <= uint32(j) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4]))) = j + z
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[6]))
	bu = 254
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(j)>>4)))) = uint8(bu)
	if z == bs {
		p = j
		goto b
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bw+j, bv, z)
	p = j
	goto b
an:
	bx = Fn1985(m, z, 0)
	a = m.M
	p = bx
	goto b
D:
	N = p
	goto E
H:
	q = C
	goto I
K:
	at = ar
	goto L
N:
	az = ax
	goto O
P:
	aE = aC
	goto Q
j:
	bK = Fn1972(m, w)
	a = m.M
	aH = bK
	goto V
T:
	w = base.F64_convert_i32_s(P)
	goto U
X:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[58]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[3]))))
	Q = aI * 12
	k = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	if uint32(bM) <= uint32(k) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4]))) = k + D
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[6]))
	bP = 254
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(k)>>4)))) = uint8(bP)
	if D == bN {
		s = k
		goto c
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bR+k, bQ, D)
	s = k
	goto c
ao:
	bS = Fn1985(m, D, 0)
	a = m.M
	s = bS
	goto c
Y:
	R = s
	goto Z
aa:
	aN = d
	goto ab
l:
	bY = Fn1972(m, x)
	a = m.M
	aQ = bY
	goto af
ad:
	x = base.F64_convert_i32_s(S)
	goto ae
ah:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[58]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[3]))))
	T = aR * 12
	l = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	b0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	if uint32(b0) <= uint32(l) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4]))) = l + E
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[6]))
	b3 = 254
	*(*uint8)(unsafe.Add(a, uint32(b2+int32(uint32(l)>>4)))) = uint8(b3)
	if E == b1 {
		t = l
		goto d
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, b5+l, b4, E)
	t = l
	goto d
ap:
	b6 = Fn1985(m, E, 0)
	a = m.M
	t = b6
	goto d
ai:
	U = t
	goto aj
ak:
	V = 2147483647
	goto al
}
func Fn915(m *base.Module, l0 int32) {
	a := m.M
	var O, i, j, w, P, e, c, x, t, n, b, q, Q, R, o, y int32
	var k, S, T, z, U, V, A, W, X, B, p, C, f, g, l, D int32
	var r, u, Y, E, Z int32
	var aa, ab, F, d, G, s, H, h, I, v, J float64
	var K, L, N int64
	_ = Z
	O = m.G0
	i = O - 32
	m.G0 = i
	j = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1 <= j {
		goto c
	}
	J = float64(0)
	E = 0
d:
	*(*int64)(unsafe.Add(a, _consts[99])) = 2
	Z = 0
	*(*float64)(unsafe.Add(a, _consts[100])) = J
	*(*int32)(unsafe.Add(a, _consts[101])) = E
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	m.G0 = i + 32
	return
c:
	w = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*float64)(unsafe.Add(a, _consts[102]))
	e = P + base.I32_trunc_sat_f64_u(aa)
	ab = *(*float64)(unsafe.Add(a, _consts[103]))
	F = float64(0)
	d = F
	c = w
	x = w
	G = F
e:
	t = x
	s = G
f:
	n = t << 1
	b = t + 3
g:
	q = base.F64_eq(ab, float64(0))
	if q != 0 {
		goto h
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(e+n+4))))
	o = Q
i:
	if o != 92 {
		goto j
	}
	y = b + 2
	if b+-1 < j {
		n = n + 4
		b = y
		goto g
	}
	v = d
	r = c
	u = y
b:
	if r < 32767 {
		J = v
		E = r
		goto d
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = K
	L = 4665465331165167616
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(i))) = L
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = K
	Fn893(m, u, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if base.F64_eq(s, float64(0)) != 0 {
		goto l
	}
	if o == 93 {
		goto m
	}
	H = s
n:
	I = H
o:
	D = b + -2
	if D < j {
		t = D
		s = I
		goto f
	}
	v = d
	r = c
	u = b
	goto b
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e+b+1))))
	o = R
	goto i
l:
	if o == 91 {
		I = float64(1)
		goto o
	}
	if o != 40 {
		goto p
	}
	k = b + -2
	if j <= k {
		goto q
	}
	if q != 0 {
		goto r
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(e+n+6))))
	z = S
s:
	if z == 63 {
		goto t
	}
q:
	h = d
	f = c + 1
	g = k
	l = b
a:
	if g < j {
		d = h
		c = f
		x = g
		G = s
		goto e
	}
	v = h
	r = f
	u = l
	goto b
m:
	H = float64(0)
	goto n
p:
	h = d
	f = c
	g = b + -2
	l = b
	goto a
t:
	if j <= b+-1 {
		h = d
		f = c
		g = k
		l = b
		goto a
	}
	if q != 0 {
		goto u
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(e+n+8))))
	A = U
v:
	if A != 60 {
		h = d
		f = c
		g = k
		l = b
		goto a
	}
	if j <= b {
		C = b
		goto w
	}
	if q != 0 {
		goto x
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e+n+10))))
	B = W
y:
	p = B & 65535
	if p == 33 {
		h = d
		f = c
		g = k
		l = p
		goto a
	}
	if p == 61 {
		h = d
		f = c
		g = k
		l = p
		goto a
	}
	C = p
w:
	h = float64(1)
	f = c + 1
	g = k
	l = C
	goto a
r:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e+b+2))))
	z = T
	goto s
u:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e+b+3))))
	A = V
	goto v
x:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e+b+4))))
	B = X
	goto y
k:
	return
}
func Fn934(m *base.Module, l0 float64) float64 {
	var h int64
	var e, n, i, b int32
	var o, f, g, p, a, j, q, c, r, s, t, d, u, v, k, w float64
	var x, y, l float64
	h = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if uint32(e) < 1078159482 {
		goto e
	}
	if base.F64_ne(l0, l0) != 0 {
		l = l0
		goto a
	}
	if 0 <= h {
		goto f
	}
	return float64(-1)
a:
	return l
c:
	q = base.F64_mul(a, float64(0.5))
	c = base.F64_mul(a, q)
	r = base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	s = base.F64_sub(float64(3), base.F64_mul(r, q))
	t = base.F64_mul(c, base.F64_div(base.F64_sub(r, s), base.F64_sub(float64(6), base.F64_mul(a, s))))
	if b != 0 {
		goto g
	}
	return base.F64_sub(a, base.F64_sub(base.F64_mul(a, t), c))
h:
	if uint32(e) < 1016070144 {
		l = l0
		goto a
	}
	a = l0
	b = 0
	j = float64(0)
	goto c
b:
	p = base.F64_sub(f, g)
	a = p
	b = i
	j = base.F64_sub(base.F64_sub(f, p), g)
	goto c
d:
	n = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l0, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), l0)))
	o = base.F64_convert_i32_s(n)
	i = n
	f = base.F64_add(l0, base.F64_mul(o, float64(-0.6931471803691238)))
	g = base.F64_mul(o, float64(1.9082149292705877e-10))
	goto b
e:
	if uint32(e) < 1071001155 {
		goto h
	}
	if 1072734897 < uint32(e) {
		goto d
	}
	if h < 0 {
		goto i
	}
	i = 1
	f = base.F64_add(l0, float64(-0.6931471803691238))
	g = float64(1.9082149292705877e-10)
	goto b
f:
	if base.F64_gt(l0, float64(709.782712893384)) == 0 {
		goto d
	}
	return base.F64_mul(l0, float64(8.98846567431158e+307))
i:
	i = -1
	f = base.F64_add(l0, float64(0.6931471803691238))
	g = float64(-1.9082149292705877e-10)
	goto b
g:
	d = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(t, j)), j), c)
	switch b + 1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	v = base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023) << 52)
	if uint32(b) < 57 {
		goto l
	}
	k = base.F64_add(base.F64_sub(a, d), float64(1))
	if b == 1024 {
		goto m
	}
	w = base.F64_mul(k, v)
n:
	return base.F64_add(w, float64(-1))
k:
	if base.F64_lt(a, float64(-0.25)) == 0 {
		goto o
	}
	return base.F64_mul(base.F64_sub(d, base.F64_add(a, float64(0.5))), float64(-2))
j:
	return base.F64_add(base.F64_mul(base.F64_sub(a, d), float64(0.5)), float64(-0.5))
o:
	u = base.F64_sub(a, d)
	return base.F64_add(base.F64_add(u, u), float64(1))
l:
	x = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-b) << 52)
	if 19 < uint32(b) {
		goto p
	}
	y = base.F64_add(base.F64_sub(float64(1), x), base.F64_sub(a, d))
q:
	l = base.F64_mul(y, v)
	goto a
m:
	w = base.F64_mul(base.F64_add(k, k), float64(8.98846567431158e+307))
	goto n
p:
	y = base.F64_add(base.F64_sub(a, base.F64_add(d, x)), float64(1))
	goto q
}
func Fn938(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, F, G, e, l, H, n, I, J, K, o, L, p, q, N int64
	var O, f, r, s, P, Q, R, S int64
	var T, b, d, t, u, i, g, U, V, W, X, c, Y, v, Z, w int32
	var aa, h, ab, x, ac, y, z, ad, ae, af, A, ag, ah, B, ai, aj int32
	var ak, C, D, al, E, am, an int32
	var ao, ap, aq float64
	j = 0
	T = m.G0
	b = T - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[3]))))
	i = t * 12
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if uint32(U) <= uint32(g) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4]))) = g + u
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	W = 37
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(g)>>4)))) = uint8(W)
	c = g
d:
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Y+c))) = l1
	v = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	w = Z + c + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(v)
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aa+c)+4)) = 1
	h = d + c
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = ao
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto b
	}
	ab = 0
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	if x == ab {
		goto b
	}
	if uint32(c) < uint32(x) {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[13]))
	y = int32(uint32(c) >> 5)
	z = ac + y&134217472 + y&224
	F = *(*int64)(unsafe.Add(a, uint32(z)))
	G = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if F&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(G^-1) == 0 {
		goto b
	}
e:
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(c)>>9)))) = uint8(ae)
b:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	A = d + af
	ap = *(*float64)(unsafe.Add(a, uint32(A)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ap
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	l = int64(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	H = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	Fn1302(m, b+304, b+160, b+144)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	B = d + ah
	aq = *(*float64)(unsafe.Add(a, uint32(B)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aq
	n = int64(*(*uint8)(unsafe.Add(a, uint32(B)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	Fn939(m, b+272, b+128, b+112)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104]))) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[105]))) = 4507894594666496
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[106]))
	C = 6
	D = Fn1963(m, aj, C)
	a = m.M
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	E = D + al
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + C
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(D)
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	Fn2059(m, 1049560, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105]))) = 1
	p = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	Fn647(m, b+224, b+80, b+64)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	r = 4697258637595246592
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn1928(m, l0, b+48, b+32, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.G0 = b + 320
	return
c:
	X = Fn1985(m, u, 37)
	a = m.M
	c = X
	goto d
a:
	return
}
func Fn942(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, E, F, e, l, G, n, H, I, J, o, K, p, q, L int64
	var N, f, r, s, O, P, Q, R int64
	var S, b, d, t, u, i, g, T, U, V, W, c, X, v, Y, w int32
	var Z, h, aa, x, ab, y, z, ac, ad, ae, A, af, ag, B, ah, ai int32
	var aj, C, ak, D, al, am int32
	var an, ao, ap float64
	j = 0
	S = m.G0
	b = S - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[3]))))
	i = t * 12
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if uint32(T) <= uint32(g) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4]))) = g + u
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	V = 37
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(g)>>4)))) = uint8(V)
	c = g
d:
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(X+c))) = l1
	v = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	w = Y + c + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(v)
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Z+c)+4)) = 1
	h = d + c
	an = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = an
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto b
	}
	aa = 0
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	if x == aa {
		goto b
	}
	if uint32(c) < uint32(x) {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[13]))
	y = int32(uint32(c) >> 5)
	z = ab + y&134217472 + y&224
	E = *(*int64)(unsafe.Add(a, uint32(z)))
	F = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if E&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(F^-1) == 0 {
		goto b
	}
e:
	ac = *(*int32)(unsafe.Add(a, _consts[12]))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(c)>>9)))) = uint8(ad)
b:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	A = d + ae
	ao = *(*float64)(unsafe.Add(a, uint32(A)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ao
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	l = int64(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	Fn1302(m, b+304, b+160, b+144)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	B = d + ag
	ap = *(*float64)(unsafe.Add(a, uint32(B)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ap
	n = int64(*(*uint8)(unsafe.Add(a, uint32(B)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	H = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	Fn939(m, b+272, b+128, b+112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[108]))) = 4508032033619968
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[106]))
	C = Fn1963(m, ai, 6)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	D = C + ak
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 8
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(C)
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn2059(m, 1049592, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108]))) = 1
	p = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	Fn647(m, b+224, b+80, b+64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	r = 4697258775034200064
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	Fn1928(m, l0, b+48, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.G0 = b + 320
	return
c:
	W = Fn1985(m, u, 37)
	a = m.M
	c = W
	goto d
a:
	return
}
func Fn944(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[109]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[3]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	h = A + c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976972800
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, _consts[109])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4676235047559233536
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn946(m, b+256, b+160, b+144, b+128, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn946(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn947(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn672(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4625196817309499392
	J = *(*int32)(unsafe.Add(a, _consts[110]))
	if J != 0 {
		goto g
	}
	K = Fn943(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4678793611117068288
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn946(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[109]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn1985(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn948(m *base.Module) int32 {
	b := m.M
	var s, a, t, u, v, w, x, y, z, A int32
	var d, e, f, g, h, i, j, B, C, k, l, c, D, E, F, G int64
	var n, o, p, q, H, I, r, J, K, L, N, O int64
	s = m.G0
	a = s - 400
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d
	t = *(*int32)(unsafe.Add(b, _consts[111]))
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[111])) = 1
	e = 4678794710628696064
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	Fn653(m, a+384, a+208)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	h = 4676788101908004864
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = h
	i = 4678837591582179328
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = i
	j = 6
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j
	B = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = C
	Fn715(m, a+320, a+192, a+176, a+160, 10)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 4678835392558923776
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = k
	l = 6
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = l
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	D = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = E
	F = *(*int64)(unsafe.Add(b, _consts[112]))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = F
	G = *(*int64)(unsafe.Add(b, _consts[113]))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = G
	Fn949(m, a+320, a+144, a+128, a+112, a+96, 3)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 4676790300931260416
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = o
	p = 4678836492070551552
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = p
	q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	H = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = I
	Fn715(m, a+320, a+80, a+64, a+48, 10)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 4644477853214179328
	y = Fn950(m)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = base.F64_convert_i32_u(y)
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = r
	J = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	Fn715(m, a+320, a+32, a+16, a, 0)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = a + 400
	return 62296
a:
	return 0
}
func Fn967(m *base.Module) int32 {
	b := m.M
	var s, a, t, u, v, w, x, y, z, A int32
	var d, e, f, g, h, i, j, B, C, k, l, n, o, D, E, p int64
	var q, c, F, G, H, I, r, J, K, L, N, O int64
	s = m.G0
	a = s - 400
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d
	t = *(*int32)(unsafe.Add(b, _consts[114]))
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[114])) = 1
	e = 4678805705744973824
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	Fn653(m, a+384, a+208)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	h = 4676590189815005184
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = h
	i = 4679387347396067328
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = i
	j = 6
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j
	B = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = C
	Fn715(m, a+320, a+192, a+176, a+160, 10)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 4676592388838260736
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = l
	n = 4679386797640253440
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = o
	D = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = E
	Fn715(m, a+320, a+144, a+128, a+112, 10)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	p = 4679383499105370112
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = p
	q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = q
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	F = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = G
	H = *(*int64)(unsafe.Add(b, _consts[112]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = H
	I = *(*int64)(unsafe.Add(b, _consts[113]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = I
	Fn949(m, a+320, a+96, a+80, a+64, a+48, 3)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 4644477853214179328
	y = Fn968(m)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = base.F64_convert_i32_u(y)
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = r
	J = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	Fn715(m, a+320, a+32, a+16, a, 0)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = a + 400
	return 62376
a:
	return 0
}
func Fn970(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[115]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[3]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	h = A + c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976972800
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, _consts[115])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4676246042675511296
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn946(m, b+256, b+160, b+144, b+128, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn946(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn947(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn672(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4625196817309499392
	J = *(*int32)(unsafe.Add(a, _consts[116]))
	if J != 0 {
		goto g
	}
	K = Fn969(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4678807904768229376
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn946(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[115]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn1985(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn972(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[117]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[3]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	h = A + c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976972800
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, _consts[117])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4676240545117372416
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn946(m, b+256, b+160, b+144, b+128, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn946(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn947(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn672(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4625196817309499392
	J = *(*int32)(unsafe.Add(a, _consts[118]))
	if J != 0 {
		goto g
	}
	K = Fn971(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4678809004279857152
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn946(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[117]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn1985(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn983(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[119]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[3]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	h = A + c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976972800
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, _consts[119])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4676243843652255744
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn946(m, b+256, b+160, b+144, b+128, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn946(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn947(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn672(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4625196817309499392
	J = *(*int32)(unsafe.Add(a, _consts[120]))
	if J != 0 {
		goto g
	}
	K = Fn982(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4678814501837996032
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn946(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[119]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn1985(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn985(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[121]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[3]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	h = A + c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976972800
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, _consts[121])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4676238346094116864
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn946(m, b+256, b+160, b+144, b+128, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn946(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn947(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn672(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4625196817309499392
	J = *(*int32)(unsafe.Add(a, _consts[122]))
	if J != 0 {
		goto g
	}
	K = Fn984(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4678815601349623808
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn946(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[121]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn1985(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn989(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[123]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[3]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	h = A + c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976972800
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, _consts[123])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4676250440722022400
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn946(m, b+256, b+160, b+144, b+128, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn946(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn947(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn672(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4625196817309499392
	J = *(*int32)(unsafe.Add(a, _consts[124]))
	if J != 0 {
		goto g
	}
	K = Fn988(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4678817800372879360
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn946(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[123]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn1985(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn1045(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var av, b, K, aw, ax, ay, az, c, s, d, L, N, O, aA, e, h int32
	var aB, aC, aD, t, aE, P, u, j, aF, aG, Q, aH, aI, aJ, aK, R int32
	var S, v, k, aL, aM, aN, T, aO, f, i, aP, aQ, aR, w, aS, U int32
	var x, l, aT, aU, V, aV, aW, aX, aY, g, W, X, y, z, n, o int32
	var p, aZ, Y, a0, Z, a1, a2, A, B, aa, C, D, ab, a3, ac, a4 int32
	var a5, a6 float64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, ad, E, bg, bh, ae, af, F int64
	var ag, G, ah, ai, q, aj, ak, al, bi, bj, bk, am, H, bl, bm, an int64
	var ao, I, ap, J, aq, ar, r, as, at, au, bn, bo, bp, bq, br int64
	_, _, _, _, _, _ = aC, aH, aK, aQ, aV, aY
	av = m.G0
	b = av - 64
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch K {
	case 0:
		goto k
	case 1, 2, 3, 4, 5, 6:
		goto d
	case 7:
		goto l
	default:
	}
	if K == 67 {
		goto b
	}
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a7&4294967167 != 67 {
		goto m
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
n:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bd
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if az != 195 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(a6)
	d = *(*int32)(unsafe.Add(a, uint32(c+s)))
	L = d << 1
	N = L + 6
	if uint32(N) < 8193 {
		goto o
	}
	O = 67
	aA = m.G0
	e = aA - 32
	m.G0 = e
	h = N
e:
	aB = *(*int32)(unsafe.Add(a, _consts[11]))
	if aB != 0 {
		goto p
	}
	Fn1987(m)
	a = m.M
	goto e
b:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	Fn815(m, l0, b+16, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.G0 = b + 64
	return
l:
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(a5) != 0 {
		goto d
	}
	Fn1983(m, 42, 39840)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1983(m, 42, 39840)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
m:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	Fn566(m, b+48, b+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(c+g))) = d
	if d == 0 {
		goto f
	}
	W = d & 3
	if uint32(d) < 4 {
		B = 0
		goto q
	}
	X = 0
	y = g
	z = s
r:
	n = c + y
	o = 4
	p = c + z
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p+o))))
	*(*uint16)(unsafe.Add(a, uint32(n+o))) = uint16(aZ)
	Y = 6
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	*(*uint16)(unsafe.Add(a, uint32(n+Y))) = uint16(a0)
	Z = 8
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+Y))))
	*(*uint16)(unsafe.Add(a, uint32(n+Z))) = uint16(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	*(*uint16)(unsafe.Add(a, uint32(n+10))) = uint16(a2)
	A = X + o
	if d&-4 != A {
		X = A
		y = y + Z
		z = z + o
		goto r
	}
	if W == 0 {
		goto f
	}
	B = A
q:
	aa = 4
	C = B + s + c + aa
	D = g + B<<1 + c + aa
	ab = W
s:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(a3)
	ac = ab + -1
	if ac != 0 {
		C = C + 1
		D = D + 2
		ab = ac
		goto s
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(g)
	goto b
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+13)>>3))+uint32(_consts[58]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[3]))))
	v = R * 12
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	if uint32(aL) <= uint32(k) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4]))) = k + S
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	aN = 67
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(k)>>4)))) = uint8(aN)
	g = k
	goto c
u:
	g = Q
	goto c
v:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aI
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	bi = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bi) >> 20)
	aJ = *(*int32)(unsafe.Add(a, _consts[61]))
	aK = Fn1957(m, aJ, 33561946, e)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = e + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = j + P
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(j)>>4)))) = uint8(O)
	Q = j
	goto g
p:
	aC = 0
	be = *(*int64)(unsafe.Add(a, _consts[62]))
	bf = *(*int64)(unsafe.Add(a, _consts[63]))
	ad = be + bf
	E = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	bg = *(*int64)(unsafe.Add(a, _consts[65]))
	if bg < 51 {
		G = E
		goto x
	}
	bh = *(*int64)(unsafe.Add(a, _consts[66]))
	ae = bh << 1
	af = 134217728
	if ae < af {
		goto y
	}
	F = af
z:
	if E < F {
		goto A
	}
	ag = E
B:
	G = ag
x:
	ah = 134217728
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(ai) < uint64(ah) {
		goto C
	}
	q = 0
D:
	aj = 1048576
	if uint64(aj) < uint64(q) {
		goto E
	}
	ak = aj
F:
	if uint64(q) < uint64(G) {
		goto G
	}
	al = G
H:
	if ad < al {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn2006(m, ad)
	a = m.M
I:
	if uint32(h) < 8193 {
		goto J
	}
	aD = Fn2007(m, h, O)
	a = m.M
	Q = aD
	goto g
y:
	F = ae
	goto z
A:
	ag = F
	goto B
C:
	q = int64(uint64(ah-ai) >> 2)
	goto D
E:
	ak = q
	goto F
G:
	al = ak
	goto H
J:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[58]))))
	aE = Fn2005(m, t)
	a = m.M
	if aE == 0 {
		goto v
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[3]))))
	u = t * 12
	j = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if uint32(aF) <= uint32(j) {
		h = P
		goto e
	}
	goto w
t:
	T = 67
	aO = m.G0
	f = aO - 32
	m.G0 = f
	i = S
h:
	aP = *(*int32)(unsafe.Add(a, _consts[11]))
	if aP != 0 {
		goto K
	}
	Fn1987(m)
	a = m.M
	goto h
L:
	g = V
	goto c
M:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aW
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	bn = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bn) >> 20)
	aX = *(*int32)(unsafe.Add(a, _consts[61]))
	aY = Fn1957(m, aX, 33561946, f)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = f + 32
	goto L
j:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4]))) = l + U
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(l)>>4)))) = uint8(T)
	V = l
	goto i
K:
	aQ = 0
	bj = *(*int64)(unsafe.Add(a, _consts[62]))
	bk = *(*int64)(unsafe.Add(a, _consts[63]))
	am = bj + bk
	H = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	bl = *(*int64)(unsafe.Add(a, _consts[65]))
	if bl < 51 {
		J = H
		goto N
	}
	bm = *(*int64)(unsafe.Add(a, _consts[66]))
	an = bm << 1
	ao = 134217728
	if an < ao {
		goto O
	}
	I = ao
P:
	if H < I {
		goto Q
	}
	ap = H
R:
	J = ap
N:
	aq = 134217728
	ar = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(ar) < uint64(aq) {
		goto S
	}
	r = 0
T:
	as = 1048576
	if uint64(as) < uint64(r) {
		goto U
	}
	at = as
V:
	if uint64(r) < uint64(J) {
		goto W
	}
	au = J
X:
	if am < au {
		goto Y
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn2006(m, am)
	a = m.M
Y:
	if uint32(i) < 8193 {
		goto Z
	}
	aR = Fn2007(m, i, T)
	a = m.M
	V = aR
	goto i
O:
	I = an
	goto P
Q:
	ap = I
	goto R
S:
	r = int64(uint64(aq-ar) >> 2)
	goto T
U:
	at = r
	goto V
W:
	au = at
	goto X
Z:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[58]))))
	aS = Fn2005(m, w)
	a = m.M
	if aS == 0 {
		goto M
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[3]))))
	x = w * 12
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	if uint32(aT) <= uint32(l) {
		i = U
		goto h
	}
	goto j
	goto j
}
func Fn1111(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var av, b, K, aw, ax, ay, az, c, s, d, L, N, O, aA, e, h int32
	var aB, aC, aD, t, aE, P, u, j, aF, aG, Q, aH, aI, aJ, aK, R int32
	var S, v, k, aL, aM, aN, T, aO, f, i, aP, aQ, aR, w, aS, U int32
	var x, l, aT, aU, V, aV, aW, aX, aY, g, W, X, y, z, n, o int32
	var p, aZ, Y, a0, Z, a1, a2, A, B, aa, C, D, ab, a3, ac int32
	var a4, a5 float64
	var a6, a7, a8, a9, ba, bb, bc, bd, be, ad, E, bf, bg, ae, af, F int64
	var ag, G, ah, ai, q, aj, ak, al, bh, bi, bj, am, H, bk, bl, an int64
	var ao, I, ap, J, aq, ar, r, as, at, au, bm, bn, bo int64
	_, _, _, _, _, _ = aC, aH, aK, aQ, aV, aY
	av = m.G0
	b = av - 48
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch K {
	case 0:
		goto k
	case 1, 2, 3, 4, 5, 6:
		goto d
	case 7:
		goto l
	default:
	}
	if K == 67 {
		goto a
	}
d:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a6&4294967167 != 67 {
		goto m
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
n:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bc
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if az != 195 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(a5)
	d = *(*int32)(unsafe.Add(a, uint32(c+s)))
	L = d << 1
	N = L + 6
	if uint32(N) < 8193 {
		goto o
	}
	O = 67
	aA = m.G0
	e = aA - 32
	m.G0 = e
	h = N
e:
	aB = *(*int32)(unsafe.Add(a, _consts[11]))
	if aB != 0 {
		goto p
	}
	Fn1987(m)
	a = m.M
	goto e
a:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	Fn1102(m, l0, b, 0)
	a = m.M
	m.G0 = b + 48
	return
l:
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(a4) != 0 {
		goto d
	}
	Fn1983(m, 42, 34136)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1983(m, 42, 34136)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
m:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	Fn566(m, b+32, b+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(c+g))) = d
	if d == 0 {
		goto f
	}
	W = d & 3
	if uint32(d) < 4 {
		B = 0
		goto q
	}
	X = 0
	y = g
	z = s
r:
	n = c + y
	o = 4
	p = c + z
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p+o))))
	*(*uint16)(unsafe.Add(a, uint32(n+o))) = uint16(aZ)
	Y = 6
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	*(*uint16)(unsafe.Add(a, uint32(n+Y))) = uint16(a0)
	Z = 8
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+Y))))
	*(*uint16)(unsafe.Add(a, uint32(n+Z))) = uint16(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	*(*uint16)(unsafe.Add(a, uint32(n+10))) = uint16(a2)
	A = X + o
	if d&-4 != A {
		X = A
		y = y + Z
		z = z + o
		goto r
	}
	if W == 0 {
		goto f
	}
	B = A
q:
	aa = 4
	C = B + s + c + aa
	D = g + B<<1 + c + aa
	ab = W
s:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(a3)
	ac = ab + -1
	if ac != 0 {
		C = C + 1
		D = D + 2
		ab = ac
		goto s
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(g)
	goto a
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+13)>>3))+uint32(_consts[58]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[3]))))
	v = R * 12
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	if uint32(aL) <= uint32(k) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4]))) = k + S
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	aN = 67
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(k)>>4)))) = uint8(aN)
	g = k
	goto c
u:
	g = Q
	goto c
v:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aI
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	bh = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bh) >> 20)
	aJ = *(*int32)(unsafe.Add(a, _consts[61]))
	aK = Fn1957(m, aJ, 33561946, e)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = e + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = j + P
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(j)>>4)))) = uint8(O)
	Q = j
	goto g
p:
	aC = 0
	bd = *(*int64)(unsafe.Add(a, _consts[62]))
	be = *(*int64)(unsafe.Add(a, _consts[63]))
	ad = bd + be
	E = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	bf = *(*int64)(unsafe.Add(a, _consts[65]))
	if bf < 51 {
		G = E
		goto x
	}
	bg = *(*int64)(unsafe.Add(a, _consts[66]))
	ae = bg << 1
	af = 134217728
	if ae < af {
		goto y
	}
	F = af
z:
	if E < F {
		goto A
	}
	ag = E
B:
	G = ag
x:
	ah = 134217728
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(ai) < uint64(ah) {
		goto C
	}
	q = 0
D:
	aj = 1048576
	if uint64(aj) < uint64(q) {
		goto E
	}
	ak = aj
F:
	if uint64(q) < uint64(G) {
		goto G
	}
	al = G
H:
	if ad < al {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn2006(m, ad)
	a = m.M
I:
	if uint32(h) < 8193 {
		goto J
	}
	aD = Fn2007(m, h, O)
	a = m.M
	Q = aD
	goto g
y:
	F = ae
	goto z
A:
	ag = F
	goto B
C:
	q = int64(uint64(ah-ai) >> 2)
	goto D
E:
	ak = q
	goto F
G:
	al = ak
	goto H
J:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[58]))))
	aE = Fn2005(m, t)
	a = m.M
	if aE == 0 {
		goto v
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[3]))))
	u = t * 12
	j = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if uint32(aF) <= uint32(j) {
		h = P
		goto e
	}
	goto w
t:
	T = 67
	aO = m.G0
	f = aO - 32
	m.G0 = f
	i = S
h:
	aP = *(*int32)(unsafe.Add(a, _consts[11]))
	if aP != 0 {
		goto K
	}
	Fn1987(m)
	a = m.M
	goto h
L:
	g = V
	goto c
M:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aW
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	bm = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bm) >> 20)
	aX = *(*int32)(unsafe.Add(a, _consts[61]))
	aY = Fn1957(m, aX, 33561946, f)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = f + 32
	goto L
j:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4]))) = l + U
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(l)>>4)))) = uint8(T)
	V = l
	goto i
K:
	aQ = 0
	bi = *(*int64)(unsafe.Add(a, _consts[62]))
	bj = *(*int64)(unsafe.Add(a, _consts[63]))
	am = bi + bj
	H = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	bk = *(*int64)(unsafe.Add(a, _consts[65]))
	if bk < 51 {
		J = H
		goto N
	}
	bl = *(*int64)(unsafe.Add(a, _consts[66]))
	an = bl << 1
	ao = 134217728
	if an < ao {
		goto O
	}
	I = ao
P:
	if H < I {
		goto Q
	}
	ap = H
R:
	J = ap
N:
	aq = 134217728
	ar = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(ar) < uint64(aq) {
		goto S
	}
	r = 0
T:
	as = 1048576
	if uint64(as) < uint64(r) {
		goto U
	}
	at = as
V:
	if uint64(r) < uint64(J) {
		goto W
	}
	au = J
X:
	if am < au {
		goto Y
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn2006(m, am)
	a = m.M
Y:
	if uint32(i) < 8193 {
		goto Z
	}
	aR = Fn2007(m, i, T)
	a = m.M
	V = aR
	goto i
O:
	I = an
	goto P
Q:
	ap = I
	goto R
S:
	r = int64(uint64(aq-ar) >> 2)
	goto T
U:
	at = r
	goto V
W:
	au = at
	goto X
Z:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[58]))))
	aS = Fn2005(m, w)
	a = m.M
	if aS == 0 {
		goto M
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[3]))))
	x = w * 12
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	if uint32(aT) <= uint32(l) {
		i = U
		goto h
	}
	goto j
	goto j
}
func Fn1127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, S, T, U, c, u, V, W, X, v, Y, Z, aa, ab int64
	var ac, b, i, w, x, y, q, g, ad, ae, z, A, d, h, B, C int32
	var D, j, k, E, F, G, l, H, I, n, r, o, J, K, L, N int32
	var p, O, e, af, ag, ah, P, ai, Q, R int32
	var aj, ak, f, s, al float64
	t = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*float64)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(aj))))
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = base.I32_trunc_sat_f64_u(ak)
	if w == x {
		R = l2
		goto f
	}
	y = x
	q = l2
g:
	g = i + y
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	f = base.F64_add(base.F64_convert_i32_u(ae), float64(-1))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto c
	}
	d = base.I32_trunc_sat_f64_s(f)
h:
	if q < d {
		goto i
	}
	h = d
j:
	if 1 <= h {
		goto k
	}
	p = 0
d:
	s = base.F64_convert_i32_s(d)
	if -1 < d {
		e = d
		goto l
	}
	if base.F64_gt(s, float64(0)) != 0 {
		goto m
	}
	O = 0
n:
	e = O
l:
	if 2147483646 < uint32(e) {
		goto e
	}
	if base.F64_ne(s, base.F64_convert_i32_u(e)) != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(af) <= uint32(e) {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ag) <= uint32(e) {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int64)(unsafe.Add(a, uint32(i+ah+e<<3)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
b:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
p:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ab
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = base.I32_trunc_sat_f64_u(al)
	if w != Q {
		y = Q
		q = p
		goto g
	}
	R = p
f:
	m.G0 = b + 80
	return R
c:
	if base.F64_lt(f, float64(0)) != 0 {
		goto q
	}
	z = 2147483647
r:
	if base.F64_ne(f, f) != 0 {
		goto s
	}
	A = z
t:
	d = A
	goto h
q:
	z = -2147483648
	goto r
s:
	A = 0
	goto t
k:
	B = i + ad
	C = 0
	if h == 1 {
		o = C
		J = C
		goto u
	}
	D = 0
	j = B
	k = D
	E = D
v:
	F = k + 1
	if F < k {
		goto w
	}
	G = F
x:
	S = *(*int64)(unsafe.Add(a, uint32(j)))
	if S == -1 {
		goto y
	}
	l = G
z:
	H = l + 1
	if H < l {
		goto A
	}
	I = H
B:
	T = *(*int64)(unsafe.Add(a, uint32(j+8)))
	if T == -1 {
		goto C
	}
	n = I
D:
	r = E + 2
	if h&2147483646 != r {
		j = j + 16
		k = n
		E = r
		goto v
	}
	if h&1 == 0 {
		p = n
		goto d
	}
	o = n
	J = r
u:
	K = o + 1
	if K < o {
		goto E
	}
	L = K
F:
	U = *(*int64)(unsafe.Add(a, uint32(B+J<<3)))
	if U == -1 {
		goto G
	}
	N = L
H:
	p = N
	goto d
i:
	h = q
	goto j
w:
	G = 2147483647
	goto x
y:
	l = k
	goto z
A:
	I = 2147483647
	goto B
C:
	n = l
	goto D
E:
	L = 2147483647
	goto F
G:
	N = o
	goto H
m:
	O = -1
	goto n
a:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	goto b
e:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = s
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn647(m, b+64, b+16, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto I
	}
	goto p
o:
	if c&4398046511104 != 0 {
		P = b + 48
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
I:
	return 0
}
func Fn1129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, V, W, X, Y, Z, k, w, x, y, z, e, l, A, aa, ab int64
	var n, B, C, ac, ad, ae, af, ag, ah int64
	var ai, b, aj, ak, al, D, E, F, o, f, am, an, ao, G, ap, aq int32
	var H, I, J, p, g, ar, as, at, K, au, L, av, q, N, O, aw int32
	var ax, r, ay, az, aA, h, aB, s, P, aC int32
	var Q, c, d, i, j, t, R, S, T, U, u, aD, aE float64
	v = 0
	ai = m.G0
	b = ai - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aj != 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak != 0 {
		goto i
	}
	al = 1
	D = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	E = 5
	F = int32(*(*uint16)(unsafe.Add(a, uint32(D<<(uint(al)%32))+uint32(_consts[3]))))
	o = D * 12
	f = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	am = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if uint32(am) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4]))) = f + F
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(f)>>4)))) = uint8(E)
	G = f
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 5
	Q = base.F64_convert_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(l0))) = Q
	i = Q
	e = 0
	j = float64(0)
b:
	t = i
	l = e<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
e:
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(ax+base.I32_trunc_sat_f64_u(t)))) = l
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(A+-1) {
		goto l
	}
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto f
	}
a:
	m.G0 = b + 144
	return
h:
	Fn1983(m, 42, 2504)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if V&4294967167 != 67 {
		goto m
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
n:
	c = *(*float64)(unsafe.Add(a, uint32(b)+128))
	k = *(*int64)(unsafe.Add(a, uint32(b)+136))
	aq = 1
	H = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	I = 5
	J = int32(*(*uint16)(unsafe.Add(a, uint32(H<<(uint(aq)%32))+uint32(_consts[3]))))
	p = H * 12
	g = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	if uint32(ar) <= uint32(g) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4]))) = g + J
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(g)>>4)))) = uint8(I)
	K = g
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 5
	d = base.F64_convert_i32_u(K)
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	w = k + -1
	if 3 < uint64(w) {
		i = d
		e = k
		j = c
		goto b
	}
	switch base.I32_wrap_i64(w) {
	default:
	case 1, 2:
		i = d
		e = k
		j = c
		goto b
	case 3:
		goto q
	}
	x = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(x) {
		goto r
	}
	y = x
s:
	t = d
	l = y
	goto e
j:
	ao = Fn1985(m, F, E)
	a = m.M
	G = ao
	goto k
m:
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	Fn566(m, b+128, b+80)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto n
	}
c:
	return
o:
	at = Fn1985(m, J, I)
	a = m.M
	K = at
	goto p
q:
	if base.F64_ge(c, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		i = d
		e = 4
		j = c
		goto b
	}
t:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	O = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
u:
	t = d
	l = base.I64_extend_i32_u(O) | -2212217395085312
	goto e
r:
	y = 9221120237041090560
	goto s
g:
	au = 0
	L = Fn1963(m, au, 4)
	a = m.M
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	q = L + av
	z = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(q))) = base.F64_lt(c, float64(0))
	if uint64(z) < 4294967296 {
		goto v
	}
	N = 2
w:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = N
	O = L
	goto u
v:
	N = 1
	goto w
f:
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aD) == 62432 {
		goto a
	}
	B = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn662(m, b+128, b+48, b+32, 132808088)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s&-129 == 67 {
		goto a
	}
	if s < 6 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+128))
	P = 0
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aE) != P) == P {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn672(m, b+96, b+16, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	goto a
l:
	if A == 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	r = b + 64
	n = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if n != 1 {
		goto x
	}
	T = *(*float64)(unsafe.Add(a, uint32(r)))
	U = float64(0)
	h = base.F64_gt(T, U) | base.F64_lt(T, U)
d:
	if h == 0 {
		goto a
	}
	goto f
x:
	u = *(*float64)(unsafe.Add(a, uint32(r)))
	if n&-129 == 67 {
		ay = 0
		az = *(*int32)(unsafe.Add(a, _consts[1]))
		aA = *(*int32)(unsafe.Add(a, uint32(az+base.I32_trunc_sat_f64_u(u))))
		h = base.B2i32(aA != ay)
		goto d
	}
	if n == 4 {
		h = base.F64_ne(u, float64(0))
		goto d
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(u) != 0)
	goto d
}
func Fn1135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, u, N, av, b, O, d, e, P, aw, Q float64
	var v, R, S, T, U, V, o, ax, f, k, ay, az, aA, w, aB, p int32
	var x, g, aC, aD, aE, aF, aG, y, aH, aI, aJ, aK, W, q, z, h int32
	var aL, aM, aN, aO, aP, aQ, aR, i, l, aS, aT, aU, A, aV, r, B int32
	var j, aW, aX, aY, aZ, a0, C, a1, a2, a3, a4, n, X, D, Y, Z int32
	var aa, a5, E, ab, ac, F, a6, a7 int32
	var a8, a9, ad, G, ba, bb, ae, af, H, ag, I, ah, ai, s, aj, ak int64
	var al, bc, bd, be, am, J, bf, bg, an, ao, K, ap, L, aq, ar, t int64
	var as, at, au, bh int64
	_, _, _, _, _, _ = az, aH, aK, aT, a1, a4
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = base.F64_ge(u, float64(0))
	if v == 0 {
		goto k
	}
	if base.F64_gt(c, u) != 0 {
		goto l
	}
k:
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	av = *(*float64)(unsafe.Add(a, uint32(l0)))
	if v != 0 {
		goto m
	}
	b = av
n:
	if base.F64_eq(u, float64(-2)) != 0 {
		goto o
	}
	O = float64(2.147483647e+09)
p:
	if v != 0 {
		goto q
	}
	d = O
r:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto d
	}
	T = base.I32_trunc_sat_f64_s(d)
s:
	if base.F64_gt(b, float64(2.147483639e+09)) != 0 {
		goto t
	}
	e = base.F64_add(b, float64(8))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto e
	}
	o = base.I32_trunc_sat_f64_s(e)
u:
	if uint32(o) < 8193 {
		goto v
	}
	ax = m.G0
	f = ax - 32
	m.G0 = f
	k = o
f:
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	if ay != 0 {
		goto w
	}
	Fn1987(m)
	a = m.M
	goto f
t:
	Fn1983(m, 45, 37352)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1983(m, 45, 37312)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b = N
	goto n
d:
	if base.F64_lt(d, float64(0)) != 0 {
		goto x
	}
	R = 2147483647
y:
	if base.F64_ne(d, d) != 0 {
		goto z
	}
	S = R
A:
	T = S
	goto s
o:
	O = float64(2.147483646e+09)
	goto p
q:
	d = N
	goto r
x:
	R = -2147483648
	goto y
z:
	S = 0
	goto A
e:
	if base.F64_lt(e, float64(0)) != 0 {
		goto B
	}
	U = 2147483647
C:
	if base.F64_ne(e, e) != 0 {
		goto D
	}
	V = U
E:
	o = V
	goto u
B:
	U = -2147483648
	goto C
D:
	V = 0
	goto E
a:
	X = 2147483647
	if uint32(n) < uint32(X) {
		goto F
	}
	D = X
G:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto h
	}
	aa = base.I32_trunc_sat_f64_s(c)
H:
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	E = a5 + D
	*(*int32)(unsafe.Add(a, uint32(E))) = aa
	P = float64(0)
	aw = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ne(aw, P) != 0 {
		goto I
	}
	Q = P
J:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = T | base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto i
	}
	F = base.I32_trunc_sat_f64_s(b)
K:
	if F == 0 {
		goto L
	}
	base.MemoryFill(m, E+8, int32(0), F)
L:
	return D
v:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[58]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[3]))))
	z = W * 12
	h = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	aL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	if uint32(aL) <= uint32(h) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4]))) = h + q
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
	aO = 254
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(h)>>4)))) = uint8(aO)
	if q == aM {
		n = h
		goto a
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aQ+h, aP, q)
	n = h
	goto a
N:
	n = y
	goto a
O:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aI
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	bc = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bc) >> 20)
	aJ = *(*int32)(unsafe.Add(a, _consts[61]))
	aK = Fn1957(m, aJ, 33561946, f)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = f + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4]))) = g + p
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	aE = -2
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(g)>>4)))) = uint8(aE)
	if p == 0 {
		y = g
		goto b
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aG+g, aF, p)
	y = g
	goto b
w:
	az = 0
	a8 = *(*int64)(unsafe.Add(a, _consts[62]))
	a9 = *(*int64)(unsafe.Add(a, _consts[63]))
	ad = a8 + a9
	G = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	ba = *(*int64)(unsafe.Add(a, _consts[65]))
	if ba < 51 {
		I = G
		goto Q
	}
	bb = *(*int64)(unsafe.Add(a, _consts[66]))
	ae = bb << 1
	af = 134217728
	if ae < af {
		goto R
	}
	H = af
S:
	if G < H {
		goto T
	}
	ag = G
U:
	I = ag
Q:
	ah = 134217728
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(ai) < uint64(ah) {
		goto V
	}
	s = 0
W:
	aj = 1048576
	if uint64(aj) < uint64(s) {
		goto X
	}
	ak = aj
Y:
	if uint64(s) < uint64(I) {
		goto Z
	}
	al = I
aa:
	if ad < al {
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn2006(m, ad)
	a = m.M
ab:
	if uint32(k) < 8193 {
		goto ac
	}
	aA = Fn2007(m, k, 0)
	a = m.M
	y = aA
	goto b
R:
	H = ae
	goto S
T:
	ag = H
	goto U
V:
	s = int64(uint64(ah-ai) >> 2)
	goto W
X:
	ak = s
	goto Y
Z:
	al = ak
	goto aa
ac:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[58]))))
	aB = Fn2005(m, w)
	a = m.M
	if aB == 0 {
		goto O
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[3]))))
	x = w * 12
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	aC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	if uint32(aC) <= uint32(g) {
		k = p
		goto f
	}
	goto P
M:
	aR = m.G0
	i = aR - 32
	m.G0 = i
	l = q
j:
	aS = *(*int32)(unsafe.Add(a, _consts[11]))
	if aS != 0 {
		goto ad
	}
	Fn1987(m)
	a = m.M
	goto j
ae:
	n = C
	goto a
af:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = a2
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	bh = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(bh) >> 20)
	a3 = *(*int32)(unsafe.Add(a, _consts[61]))
	a4 = Fn1957(m, a3, 33561946, i)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = i + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4]))) = j + r
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	aY = -2
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(j)>>4)))) = uint8(aY)
	if r == 0 {
		C = j
		goto c
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, a0+j, aZ, r)
	C = j
	goto c
ad:
	aT = 0
	bd = *(*int64)(unsafe.Add(a, _consts[62]))
	be = *(*int64)(unsafe.Add(a, _consts[63]))
	am = bd + be
	J = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	bf = *(*int64)(unsafe.Add(a, _consts[65]))
	if bf < 51 {
		L = J
		goto ah
	}
	bg = *(*int64)(unsafe.Add(a, _consts[66]))
	an = bg << 1
	ao = 134217728
	if an < ao {
		goto ai
	}
	K = ao
aj:
	if J < K {
		goto ak
	}
	ap = J
al:
	L = ap
ah:
	aq = 134217728
	ar = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(ar) < uint64(aq) {
		goto am
	}
	t = 0
an:
	as = 1048576
	if uint64(as) < uint64(t) {
		goto ao
	}
	at = as
ap:
	if uint64(t) < uint64(L) {
		goto aq
	}
	au = L
ar:
	if am < au {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn2006(m, am)
	a = m.M
as:
	if uint32(l) < 8193 {
		goto at
	}
	aU = Fn2007(m, l, 0)
	a = m.M
	C = aU
	goto c
ai:
	K = an
	goto aj
ak:
	ap = K
	goto al
am:
	t = int64(uint64(aq-ar) >> 2)
	goto an
ao:
	at = t
	goto ap
aq:
	au = at
	goto ar
at:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[58]))))
	aV = Fn2005(m, A)
	a = m.M
	if aV == 0 {
		goto af
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[3]))))
	B = A * 12
	j = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	aW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	if uint32(aW) <= uint32(j) {
		l = r
		goto j
	}
	goto ag
F:
	D = n
	goto G
h:
	if base.F64_lt(c, float64(0)) != 0 {
		goto au
	}
	Y = 2147483647
av:
	if base.F64_ne(c, c) != 0 {
		goto aw
	}
	Z = Y
ax:
	aa = Z
	goto H
au:
	Y = -2147483648
	goto av
aw:
	Z = 0
	goto ax
I:
	Q = float64(2.147483648e+09)
	goto J
i:
	if base.F64_lt(b, float64(0)) != 0 {
		goto ay
	}
	ab = 2147483647
az:
	if base.F64_ne(b, b) != 0 {
		goto aA
	}
	ac = ab
aB:
	F = ac
	goto K
ay:
	ab = -2147483648
	goto az
aA:
	ac = 0
	goto aB
g:
	return 0
}
func Fn1142(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ax, b, ay, az, J, u, K, i, L, N, n, O, aA, e, j, aB int32
	var aC, aD, v, aE, P, w, o, aF, aG, Q, aH, aI, aJ, aK, R, S int32
	var x, p, aL, aM, aN, T, aO, f, k, aP, aQ, aR, y, aS, U, z int32
	var q, aT, aU, V, aV, aW, aX, aY, l, W, r, X, A, Y, Z, aa int32
	var aZ int32
	var a0, a1, g, B, ab, ac, c, a2, d, h, ad float64
	var a3, a4, ae, C, a5, a6, af, D, a7, a8, ag, ah, E, ai, F, aj int64
	var ak, s, al, am, an, a9, ba, bb, ao, G, bc, bd, ap, aq, H, ar int64
	var I, as, at, t, au, av, aw, be int64
	_, _, _, _, _, _ = aC, aH, aK, aQ, aV, aY
	ax = m.G0
	b = ax - 32
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay != 1 {
		goto i
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = a0
j:
	B = float64(0)
	if base.F64_gt(g, B)|base.F64_lt(g, B) != 1 {
		c = B
		goto a
	}
	if base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto k
	}
	c = g
a:
	ae = base.I64_reinterpret_f64(c)
	C = ae & 9223372036854775807
	J = base.B2i32(ae < 0)
	if base.B2i32(uint64(C+-1) < 4503599627370495)&J|base.B2i32(C == 9218868437227405312)|base.B2i32(uint64(C+-4503599627370496) < 9214364837600034816)&J == 1 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = u + base.I32_trunc_sat_f64_u(a2)
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	if i != 0 {
		goto m
	}
	ad = float64(0)
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = ad
	m.G0 = b + 32
	return
i:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn740(m, b+16, b)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		a1 = *(*float64)(unsafe.Add(a, uint32(b)+16))
		g = a1
		goto j
	}
o:
	return
k:
	ab = float64(0)
	ac = base.F64_trunc(g)
	if base.F64_eq(ac, ab) != 0 {
		c = ab
		goto a
	}
	c = ac
	goto a
l:
	Fn1983(m, 45, 39032)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d = base.F64_mul(base.F64_convert_i32_s(i), c)
	h = base.F64_add(d, float64(6))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto c
	}
	n = base.I32_trunc_sat_f64_s(h)
p:
	if uint32(n) < 8193 {
		goto q
	}
	O = 195
	aA = m.G0
	e = aA - 32
	m.G0 = e
	j = n
d:
	aB = *(*int32)(unsafe.Add(a, _consts[11]))
	if aB != 0 {
		goto r
	}
	Fn1987(m)
	a = m.M
	goto d
c:
	if base.F64_lt(h, float64(0)) != 0 {
		goto s
	}
	L = 2147483647
t:
	if base.F64_ne(h, h) != 0 {
		goto u
	}
	N = L
v:
	n = N
	goto p
s:
	L = -2147483648
	goto t
u:
	N = 0
	goto v
b:
	if base.F64_gt(c, float64(0)) == 0 {
		goto w
	}
	W = 4
	r = 0
x:
	if i == 0 {
		goto y
	}
	base.MemoryCopy(m, u+l+W+r*i, K+W, i)
y:
	X = r + 1
	if X < r {
		goto z
	}
	A = X
A:
	if base.F64_gt(c, base.F64_convert_i32_s(A)) != 0 {
		r = A
		goto x
	}
w:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto e
	}
	aa = base.I32_trunc_sat_f64_s(d)
B:
	*(*int32)(unsafe.Add(a, uint32(u+l))) = aa
	ad = base.F64_convert_i32_u(l)
	goto n
q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[58]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[3]))))
	x = R * 12
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	if uint32(aL) <= uint32(p) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4]))) = p + S
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	aN = 195
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(p)>>4)))) = uint8(aN)
	l = p
	goto b
D:
	l = Q
	goto b
E:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aI
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	a9 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a9) >> 20)
	aJ = *(*int32)(unsafe.Add(a, _consts[61]))
	aK = Fn1957(m, aJ, 33561946, e)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = e + 32
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4]))) = o + P
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(o)>>4)))) = uint8(O)
	Q = o
	goto f
r:
	aC = 0
	a5 = *(*int64)(unsafe.Add(a, _consts[62]))
	a6 = *(*int64)(unsafe.Add(a, _consts[63]))
	af = a5 + a6
	D = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	a7 = *(*int64)(unsafe.Add(a, _consts[65]))
	if a7 < 51 {
		F = D
		goto G
	}
	a8 = *(*int64)(unsafe.Add(a, _consts[66]))
	ag = a8 << 1
	ah = 134217728
	if ag < ah {
		goto H
	}
	E = ah
I:
	if D < E {
		goto J
	}
	ai = D
K:
	F = ai
G:
	aj = 134217728
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(ak) < uint64(aj) {
		goto L
	}
	s = 0
M:
	al = 1048576
	if uint64(al) < uint64(s) {
		goto N
	}
	am = al
O:
	if uint64(s) < uint64(F) {
		goto P
	}
	an = F
Q:
	if af < an {
		goto R
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn2006(m, af)
	a = m.M
R:
	if uint32(j) < 8193 {
		goto S
	}
	aD = Fn2007(m, j, O)
	a = m.M
	Q = aD
	goto f
H:
	E = ag
	goto I
J:
	ai = E
	goto K
L:
	s = int64(uint64(aj-ak) >> 2)
	goto M
N:
	am = s
	goto O
P:
	an = am
	goto Q
S:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[58]))))
	aE = Fn2005(m, v)
	a = m.M
	if aE == 0 {
		goto E
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[3]))))
	w = v * 12
	o = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	if uint32(aF) <= uint32(o) {
		j = P
		goto d
	}
	goto F
C:
	T = 195
	aO = m.G0
	f = aO - 32
	m.G0 = f
	k = S
g:
	aP = *(*int32)(unsafe.Add(a, _consts[11]))
	if aP != 0 {
		goto T
	}
	Fn1987(m)
	a = m.M
	goto g
U:
	l = V
	goto b
V:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aW
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	be = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(be) >> 20)
	aX = *(*int32)(unsafe.Add(a, _consts[61]))
	aY = Fn1957(m, aX, 33561946, f)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = f + 32
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4]))) = q + U
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(q)>>4)))) = uint8(T)
	V = q
	goto h
T:
	aQ = 0
	ba = *(*int64)(unsafe.Add(a, _consts[62]))
	bb = *(*int64)(unsafe.Add(a, _consts[63]))
	ao = ba + bb
	G = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	bc = *(*int64)(unsafe.Add(a, _consts[65]))
	if bc < 51 {
		I = G
		goto X
	}
	bd = *(*int64)(unsafe.Add(a, _consts[66]))
	ap = bd << 1
	aq = 134217728
	if ap < aq {
		goto Y
	}
	H = aq
Z:
	if G < H {
		goto aa
	}
	ar = G
ab:
	I = ar
X:
	as = 134217728
	at = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(at) < uint64(as) {
		goto ac
	}
	t = 0
ad:
	au = 1048576
	if uint64(au) < uint64(t) {
		goto ae
	}
	av = au
af:
	if uint64(t) < uint64(I) {
		goto ag
	}
	aw = I
ah:
	if ao < aw {
		goto ai
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn2006(m, ao)
	a = m.M
ai:
	if uint32(k) < 8193 {
		goto aj
	}
	aR = Fn2007(m, k, T)
	a = m.M
	V = aR
	goto h
Y:
	H = ap
	goto Z
aa:
	ar = H
	goto ab
ac:
	t = int64(uint64(as-at) >> 2)
	goto ad
ae:
	av = t
	goto af
ag:
	aw = av
	goto ah
aj:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[58]))))
	aS = Fn2005(m, y)
	a = m.M
	if aS == 0 {
		goto V
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[3]))))
	z = y * 12
	q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	if uint32(aT) <= uint32(q) {
		k = U
		goto g
	}
	goto W
z:
	A = 2147483647
	goto A
e:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ak
	}
	Y = 2147483647
al:
	if base.F64_ne(d, d) != 0 {
		goto am
	}
	Z = Y
an:
	aa = Z
	goto B
ak:
	Y = -2147483648
	goto al
am:
	Z = 0
	goto an
}
func Fn1172(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, C, l, c, n, D, E, o, p, q, F, G, H, r, s int64
	var I, J, K, L int64
	var N, b, O, t, P, f, g, Q, R, S, u, v, w, x, h, d int32
	var T, U, V, e, i, y, z, A, W, X, Y int32
	var Z, B float64
	j = 0
	N = m.G0
	b = N - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 != O {
		goto c
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = base.I32_trunc_sat_f64_u(Z)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(t)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn703(m, b+128, b+96)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = f + t
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(Q) < 3 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 2 < uint32(R) {
		goto e
	}
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
b:
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	v = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	w = 7
	x = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[3]))))
	h = v * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	if uint32(T) <= uint32(d) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4]))) = d + x
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(d)>>4)))) = uint8(w)
	e = d
g:
	i = f + e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 281474976841728
	y = e + 16
	z = 2147483647
	if uint32(y) < uint32(z) {
		goto h
	}
	A = z
i:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	B = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = B
	o = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	Fn665(m, b+176, b+80, b+64, b+48, 344506837)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = 4661542273677262848
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn665(m, b+176, b+32, b+16, b, 931225541)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 224
	return
c:
	Fn1983(m, 42, 43248)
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
e:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int64)(unsafe.Add(a, uint32(f+S)+16))
	if c == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		u = b + 208
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
f:
	V = Fn1985(m, x, w)
	a = m.M
	e = V
	goto g
h:
	A = y
	goto i
}
func Fn1183(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, i, j, n, k, l, e, K, L, N, r, O, P, Q, s int32
	var t, R, S, u, v, w, x, y, T, z, A int32
	var U, V, B, C, o, p, D, q, f float64
	var W, c, E, X, Y, d, F, g, G, Z, h, H, I int64
	_, _ = R, S
	J = m.G0
	b = J - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = i + base.I32_trunc_sat_f64_u(U)
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = i + base.I32_trunc_sat_f64_u(V)
	W = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	if base.I64_extend_i32_s(n) != W {
		goto f
	}
	if n < 1 {
		goto k
	}
	l = i
	e = 0
l:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(K) <= uint32(e) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(L) <= uint32(e) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = *(*int64)(unsafe.Add(a, uint32(l+N)))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
c:
	X = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(O) <= uint32(e) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(P) <= uint32(e) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = *(*int64)(unsafe.Add(a, uint32(l+Q)))
	if d == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(d) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
e:
	g = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	Z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	h = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	B = *(*float64)(unsafe.Add(a, uint32(b)+64))
	C = *(*float64)(unsafe.Add(a, uint32(b)+48))
	t = Fn2088(m, b+16, b)
	a = m.M
	if t != 2 {
		z = t
		goto g
	}
	R = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto o
	}
	o = C
p:
	S = base.B2i32(base.I32_wrap_i64(h) == 2)
	if base.I32_wrap_i64(h) == 2 {
		goto q
	}
	p = B
r:
	if base.I32_wrap_i64(g) == 2 {
		goto s
	}
	H = g
t:
	u = base.I32_wrap_i64(H)
	if base.I32_wrap_i64(h) == 2 {
		goto u
	}
	I = h
v:
	v = base.I32_wrap_i64(I)
	if v&-129 != 67 {
		goto h
	}
	if u != 1 {
		goto h
	}
	D = float64(0)
	if base.F64_ne(o, D) != 0 {
		f = D
		goto a
	}
	w = base.I32_trunc_sat_f64_u(p)
	if w != 0 {
		y = w
		goto i
	}
j:
	A = e + 1
	if n != A {
		l = l + 8
		e = A
		goto l
	}
k:
	f = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 80
	return
f:
	f = float64(0)
	goto a
b:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	goto c
m:
	if c&4398046511104 != 0 {
		r = b + 32
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto c
d:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	goto e
n:
	if d&4398046511104 != 0 {
		s = b + 32
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto e
g:
	if z == 0 {
		goto f
	}
	goto j
o:
	o = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto p
q:
	p = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(B))
	goto r
s:
	H = 1
	goto t
i:
	T = *(*int32)(unsafe.Add(a, uint32(i+y)))
	z = base.B2i32(T == 0)
	goto g
h:
	q = float64(0)
	if v != 1 {
		f = q
		goto a
	}
	if u&-129 != 67 {
		f = q
		goto a
	}
	if base.F64_ne(p, float64(0)) != 0 {
		f = q
		goto a
	}
	x = base.I32_trunc_sat_f64_u(o)
	if x == 0 {
		goto j
	}
	y = x
	goto i
u:
	I = 1
	goto v
}
func Fn1188(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, D, c, i, E, F, d, l, G, H, e, n, I int32
	var J, o, K, L, N, O, f, p, P, Q, g, q, R, S, r, T int32
	var s, h, U int64
	var t, u, v, w, j, V, W, x, y, X, k, z float64
	_, _, _, _, _, _ = E, G, K, N, P, T
	A = m.G0
	b = A - 16
	m.G0 = b
	if 127 < l1 {
		goto i
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(s+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = float64(0)
	i = base.F64_gt(t, u) | base.F64_lt(t, u) ^ 1
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.B2i32(l1 == 36) | base.B2i32(l1 == 95) | base.B2i32(uint32(l1|32+-97) < 26) | base.B2i32(uint32(l1+-48) < 10)&i)
c:
	m.G0 = b + 16
	return
i:
	V = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(V, float64(0)) != 0 {
		goto k
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[84]))
	d = *(*int32)(unsafe.Add(a, _consts[125]))
	l = Fn1098(m, 32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	if l < 1 {
		goto d
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*float64)(unsafe.Add(a, _consts[93]))
	e = H + (base.I32_trunc_sat_f64_u(W) + d<<3)
	n = d
l:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if l1 < I {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if J < l1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
d:
	K = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = F
	*(*int32)(unsafe.Add(a, _consts[125])) = d
	goto c
j:
	if base.B2i32(s == 0) != 0 {
		i = 1
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	if h != 1 {
		goto m
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)))
	w = float64(0)
	c = base.F64_gt(v, w) | base.F64_lt(v, w)
a:
	i = base.B2i32(c == 0)
	goto b
m:
	j = *(*float64)(unsafe.Add(a, uint32(b)))
	if h&-129 == 67 {
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[1]))
		D = *(*int32)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(j))))
		c = base.B2i32(D != B)
		goto a
	}
	if h == 4 {
		c = base.F64_ne(j, float64(0))
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(j) != 0)
	goto a
k:
	L = base.B2i32(l1&2147483646 == 8204)
	if L == 0 {
		goto n
	}
	if l1&2147483646 == 8204 {
		goto o
	}
	x = float64(0)
p:
	z = x
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	goto c
e:
	o = n + 1
	if o < l+d {
		e = e + 8
		n = o
		goto l
	}
	goto d
n:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[84]))
	f = *(*int32)(unsafe.Add(a, _consts[125]))
	y = float64(0)
	p = Fn1098(m, 31)
	a = m.M
	if p < 1 {
		k = y
		goto f
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*float64)(unsafe.Add(a, _consts[93]))
	g = Q + (base.I32_trunc_sat_f64_u(X) + f<<3)
	q = f
r:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if l1 < R {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if S < l1 {
		goto g
	}
	k = float64(1)
f:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = O
	*(*int32)(unsafe.Add(a, _consts[125])) = f
	z = k
	goto q
o:
	x = float64(1)
	goto p
h:
	k = y
	goto f
g:
	r = q + 1
	if r < p+f {
		g = g + 8
		q = r
		goto r
	}
	goto h
	goto h
}
func Fn1190(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, E, F, G int64
	var H, b, o, p, I, J, K, q, L, N, r, s, f, t, u, v int32
	var O, w, g, x, h, i, P, Q, y, z, A, R, c, j, B, C int32
	var D, S, T int32
	var U, V, d, W, e float64
	k = 0
	H = m.G0
	b = H - 48
	m.G0 = b
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	U = *(*float64)(unsafe.Add(a, uint32(l0)))
	E = *(*int64)(unsafe.Add(a, uint32(l0)))
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	o = Fn2088(m, b+16, b)
	a = m.M
	if o != 2 {
		q = o
		goto d
	}
	if n == 2 {
		goto b
	}
	if n&4294967167 != 67 {
		goto b
	}
	p = base.I32_trunc_sat_f64_u(U)
	if p != 0 {
		goto h
	}
	d = float64(0)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto f
	}
	f = base.I32_trunc_sat_f64_s(d)
i:
	if 1 <= f {
		goto j
	}
	D = 0
k:
	m.G0 = b + 48
	return D
b:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(V))))
	d = base.F64_convert_i32_s(N)
	goto e
d:
	if q != 0 {
		d = float64(0)
		goto e
	}
	goto b
h:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(J+p)))
	q = base.B2i32(K == I)
	goto d
f:
	if base.F64_lt(d, float64(0)) != 0 {
		goto l
	}
	r = 2147483647
m:
	if base.F64_ne(d, d) != 0 {
		goto n
	}
	s = r
o:
	f = s
	goto i
l:
	r = -2147483648
	goto m
n:
	s = 0
	goto o
p:
	Fn1983(m, 44, 7912)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn1983(m, 44, 7912)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	W = *(*float64)(unsafe.Add(a, uint32(l0)))
	t = base.I32_trunc_sat_f64_u(W)
	u = 2147483647
	if uint32(t) < uint32(u) {
		goto r
	}
	v = u
s:
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	w = v + O + 4
	g = 0
	x = f
	h = w
	i = w
t:
	if G != 67 {
		goto u
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	e = base.F64_convert_i32_u(P)
v:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto g
	}
	A = base.I32_trunc_sat_f64_s(e)
w:
	switch A + -100 {
	case 0:
		goto x
	default:
	case 3:
		c = 1
		goto a
	case 5:
		goto y
	case 9:
		goto z
	case 15:
		goto A
	case 17:
		goto B
	case 18:
		goto C
	case 21:
		goto D
	}
	Fn1983(m, 44, 7912)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	v = t
	goto s
E:
	C = 144
	if j&C == C {
		goto p
	}
	D = j
	goto k
u:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	e = base.F64_convert_i32_u(Q)
	goto v
g:
	if base.F64_lt(e, float64(0)) != 0 {
		goto F
	}
	y = 2147483647
G:
	if base.F64_ne(e, e) != 0 {
		goto H
	}
	z = y
I:
	A = z
	goto w
F:
	y = -2147483648
	goto G
H:
	z = 0
	goto I
a:
	if c&g != 0 {
		goto q
	}
	j = c | g
	B = x + -1
	if B != 0 {
		g = j
		x = B
		h = h + 2
		i = i + 1
		goto t
	}
	goto E
y:
	c = 2
	goto a
C:
	c = 128
	goto a
x:
	c = 64
	goto a
D:
	c = 32
	goto a
B:
	c = 16
	goto a
A:
	c = 8
	goto a
z:
	c = 4
	goto a
c:
	return 0
}
func Fn1192(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, j, k, z, A, c, l, B, C, D, n, E, F, G, H, I int64
	var J int64
	var K, b, o, p, L, N, O, q, r, s, t, e, P, f, u, d int32
	var Q, R, S, v, T, w, i, U int32
	var V, W, h, X, x, y float64
	g = 0
	K = m.G0
	b = K - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	o = Fn2088(m, b+80, b+64)
	a = m.M
	if o != 2 {
		q = o
		goto f
	}
	if k == 2 {
		goto d
	}
	if k&4294967167 != 67 {
		goto d
	}
	p = base.I32_trunc_sat_f64_u(V)
	if p == 0 {
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(N+p)))
	q = base.B2i32(O == L)
f:
	if q != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 72
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = base.I32_trunc_sat_f64_u(W)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(r)
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	e = t + r
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if P == s {
		goto a
	}
	f = s
	h = float64(0)
g:
	if -1 < f {
		d = f
		goto h
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto i
	}
	u = 0
j:
	d = u
h:
	if 2147483646 < uint32(d) {
		goto e
	}
	if base.F64_ne(h, base.F64_convert_i32_u(d)) != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(Q) <= uint32(d) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(R) <= uint32(d) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(t+S+d<<3)))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
c:
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
l:
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn1183(m, b+112, b+16, b)
	a = m.M
	X = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.F64_eq(X, float64(0)) != 0 {
		goto m
	}
	y = float64(1)
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 160
	return
a:
	y = float64(0)
	goto n
i:
	u = -1
	goto j
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	goto c
e:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = h
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn647(m, b+128, b+48, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto o
	}
	goto l
k:
	if c&4398046511104 != 0 {
		v = b + 112
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto c
o:
	return
m:
	w = f + 1
	if w < f {
		goto p
	}
	i = w
q:
	x = base.F64_convert_i32_s(i)
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(x, base.F64_convert_i32_u(U)) != 0 {
		f = i
		h = x
		goto g
	}
	goto a
p:
	i = 2147483647
	goto q
}
func Fn1193(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a float64
	switch l1 {
	case 0:
		a = float64(2584)
	case 1:
		a = float64(32336)
	case 2:
		a = float64(32320)
	default:
		a = float64(44320)
	case 5:
		a = float64(32472)
	case 6:
		a = float64(32288)
	case 7:
		a = float64(32232)
	case 9:
		a = float64(32376)
	case 10:
		a = float64(32368)
	case 11:
		a = float64(32400)
	case 12:
		a = float64(32392)
	case 13:
		a = float64(32504)
	case 14:
		a = float64(32520)
	case 28:
		a = float64(32440)
	case 31:
		a = float64(32408)
	case 32:
		a = float64(32456)
	case 33:
		a = float64(43520)
	case 34:
		a = float64(43536)
	case 35:
		a = float64(43560)
	case 37:
		a = float64(43592)
	case 40:
		a = float64(32304)
	case 41:
		a = float64(43672)
	case 42:
		a = float64(43696)
	case 43:
		a = float64(43712)
	case 44:
		a = float64(43736)
	case 45:
		a = float64(43752)
	case 47:
		a = float64(43784)
	case 53:
		a = float64(43896)
	case 54:
		a = float64(43928)
	case 55:
		a = float64(43960)
	case 56:
		a = float64(43992)
	case 67:
		a = float64(32352)
	case 72:
		a = float64(32248)
	case 81:
		a = float64(44112)
	case 195:
		a = float64(44304)
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(b, uint32(l0))) = a
	return
}
func Fn1224(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var av, b, K, aw, ax, ay, az, c, s, d, L, N, O, aA, e, h int32
	var aB, aC, aD, t, aE, P, u, j, aF, aG, Q, aH, aI, aJ, aK, R int32
	var S, v, k, aL, aM, aN, T, aO, f, i, aP, aQ, aR, w, aS, U int32
	var x, l, aT, aU, V, aV, aW, aX, aY, g, W, X, y, z, n, o int32
	var p, aZ, Y, a0, Z, a1, a2, A, B, aa, C, D, ab, a3, ac int32
	var a4, a5, a6 float64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, ad, E, bg, bh, ae, af, F int64
	var ag, G, ah, ai, q, aj, ak, al, bi, bj, bk, am, H, bl, bm, an int64
	var ao, I, ap, J, aq, ar, r, as, at, au, bn, bo, bp int64
	_, _, _, _, _, _ = aC, aH, aK, aQ, aV, aY
	av = m.G0
	b = av - 48
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch K {
	case 0:
		goto k
	case 1, 2, 3, 4, 5, 6:
		goto d
	case 7:
		goto l
	default:
	}
	if K == 67 {
		goto a
	}
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a7&4294967167 != 67 {
		goto m
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
n:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bd
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if az != 195 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(a5)
	d = *(*int32)(unsafe.Add(a, uint32(c+s)))
	L = d << 1
	N = L + 6
	if uint32(N) < 8193 {
		goto o
	}
	O = 67
	aA = m.G0
	e = aA - 32
	m.G0 = e
	h = N
e:
	aB = *(*int32)(unsafe.Add(a, _consts[11]))
	if aB != 0 {
		goto p
	}
	Fn1987(m)
	a = m.M
	goto e
a:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	Fn1139(m, b+32, b, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 56
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a6))
	m.G0 = b + 48
	return
l:
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(a4) != 0 {
		goto d
	}
	Fn1983(m, 42, 43176)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1983(m, 42, 43176)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
m:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	Fn566(m, b+32, b+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(c+g))) = d
	if d == 0 {
		goto f
	}
	W = d & 3
	if uint32(d) < 4 {
		B = 0
		goto q
	}
	X = 0
	y = g
	z = s
r:
	n = c + y
	o = 4
	p = c + z
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p+o))))
	*(*uint16)(unsafe.Add(a, uint32(n+o))) = uint16(aZ)
	Y = 6
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	*(*uint16)(unsafe.Add(a, uint32(n+Y))) = uint16(a0)
	Z = 8
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+Y))))
	*(*uint16)(unsafe.Add(a, uint32(n+Z))) = uint16(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	*(*uint16)(unsafe.Add(a, uint32(n+10))) = uint16(a2)
	A = X + o
	if d&-4 != A {
		X = A
		y = y + Z
		z = z + o
		goto r
	}
	if W == 0 {
		goto f
	}
	B = A
q:
	aa = 4
	C = B + s + c + aa
	D = g + B<<1 + c + aa
	ab = W
s:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(a3)
	ac = ab + -1
	if ac != 0 {
		C = C + 1
		D = D + 2
		ab = ac
		goto s
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(g)
	goto a
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+13)>>3))+uint32(_consts[58]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[3]))))
	v = R * 12
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	if uint32(aL) <= uint32(k) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4]))) = k + S
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	aN = 67
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(k)>>4)))) = uint8(aN)
	g = k
	goto c
u:
	g = Q
	goto c
v:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aI
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	bi = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bi) >> 20)
	aJ = *(*int32)(unsafe.Add(a, _consts[61]))
	aK = Fn1957(m, aJ, 33561946, e)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = e + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = j + P
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(j)>>4)))) = uint8(O)
	Q = j
	goto g
p:
	aC = 0
	be = *(*int64)(unsafe.Add(a, _consts[62]))
	bf = *(*int64)(unsafe.Add(a, _consts[63]))
	ad = be + bf
	E = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	bg = *(*int64)(unsafe.Add(a, _consts[65]))
	if bg < 51 {
		G = E
		goto x
	}
	bh = *(*int64)(unsafe.Add(a, _consts[66]))
	ae = bh << 1
	af = 134217728
	if ae < af {
		goto y
	}
	F = af
z:
	if E < F {
		goto A
	}
	ag = E
B:
	G = ag
x:
	ah = 134217728
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(ai) < uint64(ah) {
		goto C
	}
	q = 0
D:
	aj = 1048576
	if uint64(aj) < uint64(q) {
		goto E
	}
	ak = aj
F:
	if uint64(q) < uint64(G) {
		goto G
	}
	al = G
H:
	if ad < al {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn2006(m, ad)
	a = m.M
I:
	if uint32(h) < 8193 {
		goto J
	}
	aD = Fn2007(m, h, O)
	a = m.M
	Q = aD
	goto g
y:
	F = ae
	goto z
A:
	ag = F
	goto B
C:
	q = int64(uint64(ah-ai) >> 2)
	goto D
E:
	ak = q
	goto F
G:
	al = ak
	goto H
J:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[58]))))
	aE = Fn2005(m, t)
	a = m.M
	if aE == 0 {
		goto v
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[3]))))
	u = t * 12
	j = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if uint32(aF) <= uint32(j) {
		h = P
		goto e
	}
	goto w
t:
	T = 67
	aO = m.G0
	f = aO - 32
	m.G0 = f
	i = S
h:
	aP = *(*int32)(unsafe.Add(a, _consts[11]))
	if aP != 0 {
		goto K
	}
	Fn1987(m)
	a = m.M
	goto h
L:
	g = V
	goto c
M:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aW
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	bn = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bn) >> 20)
	aX = *(*int32)(unsafe.Add(a, _consts[61]))
	aY = Fn1957(m, aX, 33561946, f)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = f + 32
	goto L
j:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4]))) = l + U
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(l)>>4)))) = uint8(T)
	V = l
	goto i
K:
	aQ = 0
	bj = *(*int64)(unsafe.Add(a, _consts[62]))
	bk = *(*int64)(unsafe.Add(a, _consts[63]))
	am = bj + bk
	H = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	bl = *(*int64)(unsafe.Add(a, _consts[65]))
	if bl < 51 {
		J = H
		goto N
	}
	bm = *(*int64)(unsafe.Add(a, _consts[66]))
	an = bm << 1
	ao = 134217728
	if an < ao {
		goto O
	}
	I = ao
P:
	if H < I {
		goto Q
	}
	ap = H
R:
	J = ap
N:
	aq = 134217728
	ar = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(ar) < uint64(aq) {
		goto S
	}
	r = 0
T:
	as = 1048576
	if uint64(as) < uint64(r) {
		goto U
	}
	at = as
V:
	if uint64(r) < uint64(J) {
		goto W
	}
	au = J
X:
	if am < au {
		goto Y
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn2006(m, am)
	a = m.M
Y:
	if uint32(i) < 8193 {
		goto Z
	}
	aR = Fn2007(m, i, T)
	a = m.M
	V = aR
	goto i
O:
	I = an
	goto P
Q:
	ap = I
	goto R
S:
	r = int64(uint64(aq-ar) >> 2)
	goto T
U:
	at = r
	goto V
W:
	au = at
	goto X
Z:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[58]))))
	aS = Fn2005(m, w)
	a = m.M
	if aS == 0 {
		goto M
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[3]))))
	x = w * 12
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	if uint32(aT) <= uint32(l) {
		i = U
		goto h
	}
	goto j
	goto j
}
func Fn1300(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, s, t, f, g, u int32
	var v, w, d, x, y int32
	var e, z, A, B, C, D, E, F, G, H, I, J, K, L, N, c int64
	var O, P, Q, R int64
	var S float64
	_ = y
	h = m.G0
	b = h - 2336
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+224)) < 131073 {
		goto c
	}
	Fn465(m, b+224)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch k + -53 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	Fn2092(m, b+208, b+112, 4208, 1271592)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if r == 6 {
		goto i
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn1301(m, b+192, b+96, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
b:
	m.G0 = b + 2336
	return
a:
	return
j:
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	x = *(*int32)(unsafe.Add(a, _consts[61]))
	y = Fn1957(m, x, 33561788, d)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	Fn1176(m, l0, b+176)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
g:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	Fn1175(m, l0, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
f:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	Fn1174(m, l0, b+144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	Fn1171(m, l0, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
i:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*float64)(unsafe.Add(a, uint32(b)+208))
	f = base.I32_trunc_sat_f64_u(S)
	g = *(*int32)(unsafe.Add(a, uint32(t+f)))
	if 1422 <= uint32(g) {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	u = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[126])))
	m.T0[u].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+192, base.I64_extend_i32_u(f), b+64, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1307(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, f, l, n, o, p, q, r, g, h, s, t, u int32
	var d, v, w int32
	var e, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, c, O, P, Q, R, S, T int64
	var U float64
	_ = w
	i = m.G0
	b = i - 2336
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+240)) < 131073 {
		goto b
	}
	Fn465(m, b+240)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 195 {
		goto e
	}
	if f != 67 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	Fn567(m, l0, b+160, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.G0 = b + 2336
	return
a:
	return
g:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	v = *(*int32)(unsafe.Add(a, _consts[61]))
	w = Fn1957(m, v, 33561788, d)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn2092(m, b+224, b+128, 112048, 1272096)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if p == 6 {
		goto h
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn1290(m, b+208, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto c
e:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	Fn585(m, l0, b+192, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
h:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*float64)(unsafe.Add(a, uint32(b)+224))
	g = base.I32_trunc_sat_f64_u(U)
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	if 1422 <= uint32(h) {
		goto g
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[126])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+208, base.I64_extend_i32_u(g)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1311(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, f, g, r, s, t, d int32
	var u, v int32
	var e, w, x, y, z, A, B, C, D, E, F, G, H, c, I, J int64
	var K, L, N, O int64
	var P float64
	_ = v
	h = m.G0
	b = h - 2304
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+208)) < 131073 {
		goto b
	}
	Fn465(m, b+208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 11 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn1128(m, l0, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	m.G0 = b + 2304
	return
a:
	return
f:
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	u = *(*int32)(unsafe.Add(a, _consts[61]))
	v = Fn1957(m, u, 33561788, d)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	Fn2092(m, b+192, b+160, 33752, 1272384)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if o == 6 {
		goto g
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	Fn1290(m, b+176, b+144, b+128, b+112)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto e
g:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*float64)(unsafe.Add(a, uint32(b)+192))
	f = base.I32_trunc_sat_f64_u(P)
	g = *(*int32)(unsafe.Add(a, uint32(q+f)))
	if 1422 <= uint32(g) {
		goto f
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	r = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[126])))
	m.T0[r].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+176, base.I64_extend_i32_u(f)|4294967296, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1314(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, f, l, n, o, p, q, r, s, t, g, h, u int32
	var v, w, d, x, y int32
	var e, z, A, B, C, D, E, F, G, H, I, J, K, L, N, c int64
	var O, P, Q, R int64
	var S float64
	_ = y
	i = m.G0
	b = i - 2336
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+224)) < 131073 {
		goto c
	}
	Fn465(m, b+224)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch f + -11 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	switch f + -72 {
	case 0:
		goto g
	default:
	case 9:
		goto h
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	Fn2092(m, b+208, b+112, 112104, 1272600)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if r == 6 {
		goto i
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn1301(m, b+192, b+96, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
b:
	m.G0 = b + 2336
	return
a:
	return
j:
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	x = *(*int32)(unsafe.Add(a, _consts[61]))
	y = Fn1957(m, x, 33561788, d)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	Fn1235(m, l0, b+176)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
g:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	Fn1140(m, l0, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
f:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	Fn1157(m, l0, b+144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	Fn1220(m, l0, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
i:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*float64)(unsafe.Add(a, uint32(b)+208))
	g = base.I32_trunc_sat_f64_u(S)
	h = *(*int32)(unsafe.Add(a, uint32(t+g)))
	if 1422 <= uint32(h) {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	u = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[126])))
	m.T0[u].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+192, base.I64_extend_i32_u(g), b+64, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1317(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, f, l, n, o, p, q, r, g, h, s, t, u int32
	var d, v, w int32
	var e, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, c, O, P, Q, R, S, T int64
	var U float64
	_ = w
	i = m.G0
	b = i - 2336
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+240)) < 131073 {
		goto b
	}
	Fn465(m, b+240)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 195 {
		goto e
	}
	if f != 67 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	Fn1045(m, l0, b+160, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.G0 = b + 2336
	return
a:
	return
g:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	v = *(*int32)(unsafe.Add(a, _consts[61]))
	w = Fn1957(m, v, 33561788, d)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn2092(m, b+224, b+128, 112136, 1272816)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if p == 6 {
		goto h
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn1290(m, b+208, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto c
e:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	Fn1141(m, l0, b+192, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
h:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*float64)(unsafe.Add(a, uint32(b)+224))
	g = base.I32_trunc_sat_f64_u(U)
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	if 1422 <= uint32(h) {
		goto g
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[126])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+208, base.I64_extend_i32_u(g)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1326(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Y, b, Z, q, aa, h, r, s, ab, t, ac, i, u, v, ad, w int32
	var ae, j, x, y, af, z, ag, k, A, B, ah int32
	var c, d, e, f float64
	var C, D, E, F, G, l, H, I, J, K, L, n, N, O, P, Q int64
	var R, o, S, T, U, V, W, p, X, g, ai, aj, ak int64
	Y = m.G0
	b = Y - 112
	m.G0 = b
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	D = C + -1
	if 3 < uint64(D) {
		goto a
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto m
	}
	E = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(E) {
		goto n
	}
	F = E
o:
	l = F
e:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	I = H + -1
	if 3 < uint64(I) {
		goto b
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto p
	}
	J = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(J) {
		goto q
	}
	K = J
r:
	n = K
f:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	e = *(*float64)(unsafe.Add(a, uint32(l5)))
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	O = N + -1
	if 3 < uint64(O) {
		goto c
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto s
	}
	P = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(P) {
		goto t
	}
	Q = P
u:
	o = Q
g:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	f = *(*float64)(unsafe.Add(a, uint32(l6)))
	S = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	T = S + -1
	if 3 < uint64(T) {
		goto d
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto v
	}
	U = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(U) {
		goto w
	}
	V = U
x:
	p = V
h:
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(l1))
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	ai = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	Fn1327(m, l0, b+32, b+16, b, base.I32_wrap_i64(int64(uint64(l1)>>32)), b+80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto y
	}
	m.G0 = b + 112
	return
a:
	l = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
m:
	if base.F64_ge(c, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
z:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
A:
	l = base.I64_extend_i32_u(s) | -2212217395085312
	goto e
n:
	F = 9221120237041090560
	goto o
i:
	Z = 0
	q = Fn1963(m, Z, 4)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	h = q + aa
	G = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h))) = base.F64_lt(c, float64(0))
	if uint64(G) < 4294967296 {
		goto B
	}
	r = 2
C:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	s = q
	goto A
B:
	r = 1
	goto C
b:
	n = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
p:
	if base.F64_ge(d, float64(0)) == 0 {
		goto D
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
D:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	v = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
E:
	n = base.I64_extend_i32_u(v) | -2212217395085312
	goto f
q:
	K = 9221120237041090560
	goto r
j:
	ab = 0
	t = Fn1963(m, ab, 4)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	i = t + ac
	L = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(d, float64(0))
	if uint64(L) < 4294967296 {
		goto F
	}
	u = 2
G:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	v = t
	goto E
F:
	u = 1
	goto G
c:
	o = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto g
s:
	if base.F64_ge(e, float64(0)) == 0 {
		goto H
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
H:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	y = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
I:
	o = base.I64_extend_i32_u(y) | -2212217395085312
	goto g
t:
	Q = 9221120237041090560
	goto u
k:
	ad = 0
	w = Fn1963(m, ad, 4)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	j = w + ae
	R = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(e, float64(0))
	if uint64(R) < 4294967296 {
		goto J
	}
	x = 2
K:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	y = w
	goto I
J:
	x = 1
	goto K
d:
	p = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto h
v:
	if base.F64_ge(f, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
L:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	B = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
M:
	p = base.I64_extend_i32_u(B) | -2212217395085312
	goto h
w:
	V = 9221120237041090560
	goto x
l:
	af = 0
	z = Fn1963(m, af, 4)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	k = z + ag
	W = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(f, float64(0))
	if uint64(W) < 4294967296 {
		goto N
	}
	A = 2
O:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	B = z
	goto M
N:
	A = 1
	goto O
y:
	return
}
func Fn1920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var X, b, Y, Z, q, aa, h, r, s, ab, t, ac, i, u, v, ad int32
	var w, ae, j, x, y, af, z, ag, k, A, B, ah, ai int32
	var c, d, e, f float64
	var C, D, E, F, G, l, H, I, J, K, L, n, N, O, P, Q int64
	var R, o, S, T, U, V, W, p, g, aj, ak, al, am int64
	X = m.G0
	b = X - 96
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y != 33 {
		goto n
	}
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	D = C + -1
	if 3 < uint64(D) {
		goto a
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto o
	}
	E = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(E) {
		goto p
	}
	F = E
q:
	l = F
e:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	I = H + -1
	if 3 < uint64(I) {
		goto b
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	J = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(J) {
		goto s
	}
	K = J
t:
	n = K
f:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	e = *(*float64)(unsafe.Add(a, uint32(l5)))
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	O = N + -1
	if 3 < uint64(O) {
		goto c
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	P = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(P) {
		goto v
	}
	Q = P
w:
	o = Q
g:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	f = *(*float64)(unsafe.Add(a, uint32(l6)))
	S = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	T = S + -1
	if 3 < uint64(T) {
		goto d
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	U = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(U) {
		goto y
	}
	V = U
z:
	p = V
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn1327(m, l0, b+32, b+16, b, 4, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto i
	}
	m.G0 = b + 96
	return
n:
	Fn1983(m, 42, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto A
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
A:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
B:
	l = base.I64_extend_i32_u(s) | -2212217395085312
	goto e
p:
	F = 9221120237041090560
	goto q
j:
	Z = 0
	q = Fn1963(m, Z, 4)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	h = q + aa
	G = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h))) = base.F64_lt(c, float64(0))
	if uint64(G) < 4294967296 {
		goto C
	}
	r = 2
D:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	s = q
	goto B
C:
	r = 1
	goto D
b:
	n = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
r:
	if base.F64_ge(d, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
E:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	v = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
F:
	n = base.I64_extend_i32_u(v) | -2212217395085312
	goto f
s:
	K = 9221120237041090560
	goto t
k:
	ab = 0
	t = Fn1963(m, ab, 4)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	i = t + ac
	L = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(d, float64(0))
	if uint64(L) < 4294967296 {
		goto G
	}
	u = 2
H:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	v = t
	goto F
G:
	u = 1
	goto H
c:
	o = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto g
u:
	if base.F64_ge(e, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
I:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	y = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
J:
	o = base.I64_extend_i32_u(y) | -2212217395085312
	goto g
v:
	Q = 9221120237041090560
	goto w
l:
	ad = 0
	w = Fn1963(m, ad, 4)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	j = w + ae
	R = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(e, float64(0))
	if uint64(R) < 4294967296 {
		goto K
	}
	x = 2
L:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	y = w
	goto J
K:
	x = 1
	goto L
d:
	p = S<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto h
x:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	B = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
N:
	p = base.I64_extend_i32_u(B) | -2212217395085312
	goto h
y:
	V = 9221120237041090560
	goto z
m:
	af = 0
	z = Fn1963(m, af, 4)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	k = z + ag
	W = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(f, float64(0))
	if uint64(W) < 4294967296 {
		goto O
	}
	A = 2
P:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	B = z
	goto N
O:
	A = 1
	goto P
i:
	return
}
func Fn1944(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, c, h, D, i, j, k, l, E, n, o, p, q, r, F, s int32
	var t, G, u, H, v, w, x, I, y, J, d, z, K, g int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, A int64
	var b, B, ab, ac, e, f, ad, ae, af, ag int64
	var ah float64
	C = m.G0
	c = C - 16
	m.G0 = c
	switch l1 + -9 {
	case 0:
		h = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = h + 4
		D = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = D
	case 1:
		i = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = i + 4
		L = int64(*(*int32)(unsafe.Add(a, uint32(i))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = L
	case 2:
		j = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = j + 4
		N = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = N
	case 3:
		E = *(*int32)(unsafe.Add(a, uint32(l2)))
		n = (E + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = n + 8
		Q = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	case 4:
		k = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = k + 4
		O = int64(*(*int32)(unsafe.Add(a, uint32(k))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = O
	case 5:
		l = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = l + 4
		P = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = P
	case 6:
		o = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = o + 4
		R = int64(*(*int16)(unsafe.Add(a, uint32(o))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = R
	case 7:
		p = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = p + 4
		S = int64(*(*uint16)(unsafe.Add(a, uint32(p))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = S
	case 8:
		q = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = q + 4
		T = int64(*(*int8)(unsafe.Add(a, uint32(q))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = T
	case 9:
		r = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = r + 4
		U = int64(*(*uint8)(unsafe.Add(a, uint32(r))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = U
	case 10:
		F = *(*int32)(unsafe.Add(a, uint32(l2)))
		s = (F + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = s + 8
		V = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = V
	case 11:
		t = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = t + 4
		W = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = W
	case 12:
		G = *(*int32)(unsafe.Add(a, uint32(l2)))
		u = (G + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = u + 8
		X = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = X
	case 13:
		H = *(*int32)(unsafe.Add(a, uint32(l2)))
		v = (H + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = v + 8
		Y = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	case 14:
		w = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = w + 4
		Z = int64(*(*int32)(unsafe.Add(a, uint32(w))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	case 15:
		x = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = x + 4
		aa = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	case 16:
		I = *(*int32)(unsafe.Add(a, uint32(l2)))
		y = (I + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = y + 8
		ah = *(*float64)(unsafe.Add(a, uint32(y)))
		J = m.G0
		d = J - 16
		m.G0 = d
		A = base.I64_reinterpret_f64(ah)
		b = A & 9223372036854775807
		if 9214364837600034815 < uint64(b+-4503599627370496) {
			if uint64(b) < 9218868437227405312 {
				if base.B2i32(b == 0) == 0 {
					z = base.I32_wrap_i64(base.I64_clz(b))
					Fn2150(m, d, b, 0, z+49)
					a = m.M
					ab = *(*int64)(unsafe.Add(a, uint32(d)+8))
					ac = *(*int64)(unsafe.Add(a, uint32(d)))
					e = base.I64_extend_i32_u(15361-(z+117)&127)<<48 | (ab ^ 281474976710656)
					f = ac
				} else {
					B = 0
					e = B
					f = B
				}
			} else {
				e = int64(uint64(b)>>4) | 9223090561878065152
				f = b << 60
			}
		} else {
			e = int64(uint64(b)>>4) + 4323455642275676160
			f = b << 60
		}
		*(*int64)(unsafe.Add(a, uint32(c))) = f
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = e | A&int64(-9223372036854775807-1)
		m.G0 = d + 16
		ad = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
		ae = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	case 17:
		K = *(*int32)(unsafe.Add(a, uint32(l2)))
		g = (K + 15) & -16
		*(*int32)(unsafe.Add(a, uint32(l2))) = g + 16
		af = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = af
		ag = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	default:
	}
	m.G0 = c + 16
	return
}
func Fn1977(m *base.Module, l0 float64, l1 int32) float64 {
	a := m.M
	var aC, aD, b, aE, aF, aG, c, S, z, o, aH, T, g, A, aI, U int32
	var aJ, V, W, X, aK, p, Y, aL, aM, aN, aO, B, aP, aQ, aR, h int32
	var C, Z, aS, aT, aa, ab, D, q, aU, ac, ad, r, aV, aW, aX, d int32
	var ae, E, s, aY, af, i, F, aZ, ag, a0, ah, ai, aj, a1, t, ak int32
	var a2, a3, a4, a5, G, a6, a7, a8, j, H, al, a9, ba, am, bb, bc int32
	var bd, e, an, I, u, be, ao, k, J, bf, ap, bg, aq, ar, as, bh int32
	var v, at, bi, bj, bk, bl, K, bm, bn, bo, l, L, au, bp, bq, av int32
	var aw, N, w, br, ax, ay, x, bs, bt int32
	var bu, bv, bw, az, y, n, aA, O, aB, f float64
	var bx, by, bz, bA, P, bB, Q, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var R, bL int64
	_, _, _, _, _, _, _ = aF, aK, aQ, a1, a7, bh, bn
	aC = 0
	aD = m.G0
	b = aD - 96
	m.G0 = b
	bu = *(*float64)(unsafe.Add(a, _consts[127]))
	if base.F64_ge(l0, bu) == aC {
		goto h
	}
	aE = 0
	bv = *(*float64)(unsafe.Add(a, _consts[129]))
	if base.F64_lt(l0, bv) == aE {
		goto h
	}
	if l1 == 0 {
		goto j
	}
	aF = 0
	bx = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bA
j:
	bw = *(*float64)(unsafe.Add(a, _consts[134]))
	f = bw
a:
	m.G0 = b + 96
	return f
h:
	az = float64(3.6e+06)
	y = base.F64_mul(base.F64_floor(base.F64_div(l0, az)), az)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(y, float64(1000))))
	aG = m.G0
	c = aG - 1040
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, _consts[128]))
	if -1 < S {
		h = S
		goto b
	}
	z = 1
	o = Fn1933(m, 33561726)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = z
	if o == aH {
		h = z
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if T == 0 {
		h = z
		goto b
	}
	if T != 58 {
		g = o
		goto k
	}
	g = o + 1
k:
	A = Fn1933(m, 33561729)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aI == 47 {
		goto l
	}
	U = 33561493
m:
	if A != 0 {
		goto n
	}
	W = 33561501
o:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	X = c + 16
	aK = Fn1948(m, X, 1024, U, c)
	a = m.M
	p = Fn1262(m, X, 33561703)
	a = m.M
	if p == 0 {
		goto e
	}
	Y = 4
	aL = Fn1949(m, c+12, 1, Y, p)
	a = m.M
	if aL != Y {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aM != 1718180436 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = 1
p:
	aQ = Fn1281(m, p)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, _consts[128]))
	h = aR
b:
	m.G0 = c + 1040
	if h == 0 {
		goto q
	}
	C = b + 40
	P = *(*int64)(unsafe.Add(a, uint32(b+88)))
	if uint64(P+-67908586878892801) < 18310926899920143615 {
		goto r
	}
	Z = 0
	Fn1950(m, P, Z, b+72, b+76, Z, b+80)
	a = m.M
	bB = int64(*(*int32)(unsafe.Add(a, uint32(C)+36)))
	aS = Fn1951(m, P+bB, C)
	a = m.M
	if -1 < aS {
		aa = C
		goto s
	}
r:
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = 61
	aa = aT
s:
	if aa != 0 {
		goto t
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = 4412501
	n = float64(0)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_add(y, float64(3.599e+06)), float64(1000))))
	aA = float64(0)
	aX = m.G0
	d = aX - 1040
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, _consts[128]))
	if -1 < ae {
		j = ae
		goto c
	}
	E = 1
	s = Fn1933(m, 33561726)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = E
	if s == aY {
		j = E
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if af == 0 {
		j = E
		goto c
	}
	if af != 58 {
		i = s
		goto v
	}
	i = s + 1
v:
	F = Fn1933(m, 33561729)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aZ == 47 {
		goto w
	}
	ag = 33561493
x:
	if F != 0 {
		goto y
	}
	ai = 33561501
z:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	aj = d + 16
	a1 = Fn1948(m, aj, 1024, ag, d)
	a = m.M
	t = Fn1262(m, aj, 33561703)
	a = m.M
	if t == 0 {
		goto f
	}
	ak = 4
	a2 = Fn1949(m, d+12, 1, ak, t)
	a = m.M
	if a2 != ak {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a3 != 1718180436 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = 1
A:
	a7 = Fn1281(m, t)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, _consts[128]))
	j = a8
c:
	m.G0 = d + 1040
	if j == 0 {
		O = aA
		goto i
	}
	H = b + 40
	Q = *(*int64)(unsafe.Add(a, uint32(b+88)))
	if uint64(Q+-67908586878892801) < 18310926899920143615 {
		goto B
	}
	al = 0
	Fn1950(m, Q, al, b+72, b+76, al, b+80)
	a = m.M
	bC = int64(*(*int32)(unsafe.Add(a, uint32(H)+36)))
	a9 = Fn1951(m, Q+bC, H)
	a = m.M
	if -1 < a9 {
		am = H
		goto C
	}
B:
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = 61
	am = ba
C:
	if am == 0 {
		O = aA
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = base.F64_mul(base.F64_convert_i32_s(bb), float64(1000))
i:
	if base.F64_ne(O, n) != 0 {
		goto D
	}
	bc = 0
	*(*float64)(unsafe.Add(a, _consts[127])) = y
	*(*float64)(unsafe.Add(a, _consts[134])) = n
	bD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, _consts[133])) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, _consts[132])) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[131])) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[130])) = bG
	*(*float64)(unsafe.Add(a, _consts[129])) = base.F64_add(y, float64(3.6e+06))
	if l1 == bc {
		f = n
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bK
	f = n
	goto a
t:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab != 0 {
		goto E
	}
	D = 33562119
F:
	q = 0
G:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(D+q))))
	if aU != 0 {
		q = q + 1
		goto G
	}
	ac = q + 0
	ad = 31
	if uint32(ac) < uint32(ad) {
		goto H
	}
	r = ad
I:
	if r == 0 {
		goto J
	}
	base.MemoryCopy(m, b, D, r)
J:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(b+r))) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = base.F64_mul(base.F64_convert_i32_s(aW), float64(1000))
	goto u
l:
	U = 33561477
	goto m
n:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aJ != 0 {
		goto K
	}
	V = 33561501
L:
	W = V
	goto o
K:
	V = A
	goto L
e:
	aN = Fn439(m, g, 44)
	a = m.M
	if aN != 0 {
		B = 0
		goto M
	}
	aO = Fn439(m, g, 47)
	a = m.M
	B = base.B2i32(aO == 0)
M:
	aP = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = B
	if p == aP {
		h = B
		goto b
	}
	goto p
E:
	D = ab
	goto F
H:
	r = ac
	goto I
w:
	ag = 33561477
	goto x
y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a0 != 0 {
		goto N
	}
	ah = 33561501
O:
	ai = ah
	goto z
N:
	ah = F
	goto O
f:
	a4 = Fn439(m, i, 44)
	a = m.M
	if a4 != 0 {
		G = 0
		goto P
	}
	a5 = Fn439(m, i, 47)
	a = m.M
	G = base.B2i32(a5 == 0)
P:
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = G
	if t == a6 {
		j = G
		goto c
	}
	goto A
D:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(l0, float64(1000))))
	bd = m.G0
	e = bd - 1040
	m.G0 = e
	an = *(*int32)(unsafe.Add(a, _consts[128]))
	if -1 < an {
		l = an
		goto d
	}
	I = 1
	u = Fn1933(m, 33561726)
	a = m.M
	be = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = I
	if u == be {
		l = I
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ao == 0 {
		l = I
		goto d
	}
	if ao != 58 {
		k = u
		goto Q
	}
	k = u + 1
Q:
	J = Fn1933(m, 33561729)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bf == 47 {
		goto R
	}
	ap = 33561493
S:
	if J != 0 {
		goto T
	}
	ar = 33561501
U:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	as = e + 16
	bh = Fn1948(m, as, 1024, ap, e)
	a = m.M
	v = Fn1262(m, as, 33561703)
	a = m.M
	if v == 0 {
		goto g
	}
	at = 4
	bi = Fn1949(m, e+12, 1, at, v)
	a = m.M
	if bi != at {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bj != 1718180436 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = 1
V:
	bn = Fn1281(m, v)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, _consts[128]))
	l = bo
d:
	m.G0 = e + 1040
	if l == 0 {
		goto W
	}
	L = b + 40
	R = *(*int64)(unsafe.Add(a, uint32(b+88)))
	if uint64(R+-67908586878892801) < 18310926899920143615 {
		goto X
	}
	au = 0
	Fn1950(m, R, au, b+72, b+76, au, b+80)
	a = m.M
	bL = int64(*(*int32)(unsafe.Add(a, uint32(L)+36)))
	bp = Fn1951(m, R+bL, L)
	a = m.M
	if -1 < bp {
		av = L
		goto Y
	}
X:
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = 61
	av = bq
Y:
	if av != 0 {
		goto Z
	}
W:
	aB = float64(0)
	if l1 == 0 {
		f = aB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 4412501
	f = aB
	goto a
Z:
	if l1 == 0 {
		goto aa
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw != 0 {
		goto ab
	}
	N = 33562119
ac:
	w = 0
ad:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(N+w))))
	if br != 0 {
		w = w + 1
		goto ad
	}
	ax = w + 0
	ay = 31
	if uint32(ax) < uint32(ay) {
		goto ae
	}
	x = ay
af:
	if x == 0 {
		goto ag
	}
	base.MemoryCopy(m, l1, N, x)
ag:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+x))) = uint8(bs)
aa:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = base.F64_mul(base.F64_convert_i32_s(bt), float64(1000))
	goto a
R:
	ap = 33561477
	goto S
T:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bg != 0 {
		goto ah
	}
	aq = 33561501
ai:
	ar = aq
	goto U
ah:
	aq = J
	goto ai
g:
	bk = Fn439(m, k, 44)
	a = m.M
	if bk != 0 {
		K = 0
		goto aj
	}
	bl = Fn439(m, k, 47)
	a = m.M
	K = base.B2i32(bl == 0)
aj:
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = K
	if v == bm {
		l = K
		goto d
	}
	goto V
ab:
	N = aw
	goto ac
ae:
	x = ax
	goto af
}
func Fn1978(m *base.Module, l0 float64, l1 int32) float64 {
	a := m.M
	var aT, b, aU, aV, aW, d, ae, D, v, aX, af, l, E, aY, ag, aZ int32
	var ah, ai, aj, a0, w, ak, a1, a2, a3, a4, F, a5, a6, a7, n, G int32
	var al, a8, a9, am, ba, bb, e, an, H, x, bc, ao, o, I, bd, ap int32
	var be, aq, ar, as, bf, y, at, bg, bh, bi, bj, J, bk, bl, bm, p int32
	var K, au, bn, bo, av, bp, bq, br, f, aw, L, z, bs, ax, q, N int32
	var bt, ay, bu, az, aA, aB, bv, A, aC, bw, bx, by, bz, O, bA, bB int32
	var bC, r, P, aD, bD, bE, aE, bF, bG, g, aF, Q, B, bH, aG, s int32
	var R, bI, aH, bJ, aI, aJ, aK, bK, C, aL, bL, bM, bN, bO, S, bP int32
	var bQ, bR, t, T, aM, bS, bT, aN, bU, bV, j, bW, bX, bY, bZ, k int32
	var b0, b1, b2 int32
	var b3, b4, b5, b6, aO, U, V, u, aP, W, X, c, h, Y, Z, aQ float64
	var aR, aS, i float64
	var aa, b7, ab, b8, ac, b9, ad, ca int64
	_, _, _, _, _, _, _, _, _ = a0, a6, bf, bl, bq, bv, bB, bK, bQ
	aT = m.G0
	b = aT - 64
	m.G0 = b
	if 9218868437227405311 < base.I64_reinterpret_f64(l0)&9223372036854775807 {
		i = float64(0)
		goto a
	}
	if l1 == 0 {
		goto o
	}
	b3 = Fn1977(m, l0, 0)
	a = m.M
	i = b3
a:
	m.G0 = b + 64
	return i
o:
	aU = 0
	b4 = *(*float64)(unsafe.Add(a, _consts[135]))
	if base.F64_ge(l0, b4) == aU {
		goto p
	}
	aV = 0
	b5 = *(*float64)(unsafe.Add(a, _consts[136]))
	if base.F64_lt(l0, b5) != aV {
		b6 = *(*float64)(unsafe.Add(a, _consts[137]))
		i = b6
		goto a
	}
p:
	aO = float64(3.6e+06)
	U = base.F64_mul(base.F64_floor(base.F64_div(l0, aO)), aO)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_add(U, float64(-5.76e+07)), float64(1000))))
	V = float64(0)
	aW = m.G0
	d = aW - 1040
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, _consts[128]))
	if -1 < ae {
		n = ae
		goto b
	}
	D = 1
	v = Fn1933(m, 33561726)
	a = m.M
	aX = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = D
	if v == aX {
		n = D
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if af == 0 {
		n = D
		goto b
	}
	if af != 58 {
		l = v
		goto q
	}
	l = v + 1
q:
	E = Fn1933(m, 33561729)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aY == 47 {
		goto r
	}
	ag = 33561493
s:
	if E != 0 {
		goto t
	}
	ai = 33561501
u:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	aj = d + 16
	a0 = Fn1948(m, aj, 1024, ag, d)
	a = m.M
	w = Fn1262(m, aj, 33561703)
	a = m.M
	if w == 0 {
		goto f
	}
	ak = 4
	a1 = Fn1949(m, d+12, 1, ak, w)
	a = m.M
	if a1 != ak {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a2 != 1718180436 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = 1
v:
	a6 = Fn1281(m, w)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, _consts[128]))
	n = a7
b:
	m.G0 = d + 1040
	if n == 0 {
		u = V
		goto j
	}
	G = b + 8
	aa = *(*int64)(unsafe.Add(a, uint32(b+56)))
	if uint64(aa+-67908586878892801) < 18310926899920143615 {
		goto w
	}
	al = 0
	Fn1950(m, aa, al, b+40, b+44, al, b+48)
	a = m.M
	b7 = int64(*(*int32)(unsafe.Add(a, uint32(G)+36)))
	a8 = Fn1951(m, aa+b7, G)
	a = m.M
	if -1 < a8 {
		am = G
		goto x
	}
w:
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = 61
	am = a9
x:
	if am == 0 {
		u = float64(0)
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = base.F64_mul(base.F64_convert_i32_s(ba), float64(1000))
j:
	aP = base.F64_add(U, float64(3.6e+06))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_add(aP, float64(5.76e+07)), float64(1000))))
	bb = m.G0
	e = bb - 1040
	m.G0 = e
	an = *(*int32)(unsafe.Add(a, _consts[128]))
	if -1 < an {
		p = an
		goto c
	}
	H = 1
	x = Fn1933(m, 33561726)
	a = m.M
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = H
	if x == bc {
		p = H
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ao == 0 {
		p = H
		goto c
	}
	if ao != 58 {
		o = x
		goto y
	}
	o = x + 1
y:
	I = Fn1933(m, 33561729)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bd == 47 {
		goto z
	}
	ap = 33561493
A:
	if I != 0 {
		goto B
	}
	ar = 33561501
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	as = e + 16
	bf = Fn1948(m, as, 1024, ap, e)
	a = m.M
	y = Fn1262(m, as, 33561703)
	a = m.M
	if y == 0 {
		goto g
	}
	at = 4
	bg = Fn1949(m, e+12, 1, at, y)
	a = m.M
	if bg != at {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bh != 1718180436 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = 1
D:
	bl = Fn1281(m, y)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, _consts[128]))
	p = bm
c:
	m.G0 = e + 1040
	if p == 0 {
		W = V
		goto k
	}
	K = b + 8
	ab = *(*int64)(unsafe.Add(a, uint32(b+56)))
	if uint64(ab+-67908586878892801) < 18310926899920143615 {
		goto E
	}
	au = 0
	Fn1950(m, ab, au, b+40, b+44, au, b+48)
	a = m.M
	b8 = int64(*(*int32)(unsafe.Add(a, uint32(K)+36)))
	bn = Fn1951(m, ab+b8, K)
	a = m.M
	if -1 < bn {
		av = K
		goto F
	}
E:
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = 61
	av = bo
F:
	if av == 0 {
		W = V
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = base.F64_mul(base.F64_convert_i32_s(bp), float64(1000))
k:
	if base.F64_ne(u, W) != 0 {
		goto G
	}
	bq = 0
	*(*float64)(unsafe.Add(a, _consts[136])) = aP
	*(*float64)(unsafe.Add(a, _consts[135])) = U
	*(*float64)(unsafe.Add(a, _consts[137])) = u
	i = u
	goto a
r:
	ag = 33561477
	goto s
t:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aZ != 0 {
		goto H
	}
	ah = 33561501
I:
	ai = ah
	goto u
H:
	ah = E
	goto I
f:
	a3 = Fn439(m, l, 44)
	a = m.M
	if a3 != 0 {
		F = 0
		goto J
	}
	a4 = Fn439(m, l, 47)
	a = m.M
	F = base.B2i32(a4 == 0)
J:
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = F
	if w == a5 {
		n = F
		goto b
	}
	goto v
z:
	ap = 33561477
	goto A
B:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if be != 0 {
		goto K
	}
	aq = 33561501
L:
	ar = aq
	goto C
K:
	aq = I
	goto L
g:
	bi = Fn439(m, o, 44)
	a = m.M
	if bi != 0 {
		J = 0
		goto M
	}
	bj = Fn439(m, o, 47)
	a = m.M
	J = base.B2i32(bj == 0)
M:
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = J
	if y == bk {
		p = J
		goto c
	}
	goto D
G:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_add(l0, float64(-5.76e+07)), float64(1000))))
	X = float64(0)
	br = m.G0
	f = br - 1040
	m.G0 = f
	aw = *(*int32)(unsafe.Add(a, _consts[128]))
	if -1 < aw {
		r = aw
		goto d
	}
	L = 1
	z = Fn1933(m, 33561726)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = L
	if z == bs {
		r = L
		goto d
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ax == 0 {
		r = L
		goto d
	}
	if ax != 58 {
		q = z
		goto N
	}
	q = z + 1
N:
	N = Fn1933(m, 33561729)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bt == 47 {
		goto O
	}
	ay = 33561493
P:
	if N != 0 {
		goto Q
	}
	aA = 33561501
R:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	aB = f + 16
	bv = Fn1948(m, aB, 1024, ay, f)
	a = m.M
	A = Fn1262(m, aB, 33561703)
	a = m.M
	if A == 0 {
		goto h
	}
	aC = 4
	bw = Fn1949(m, f+12, 1, aC, A)
	a = m.M
	if bw != aC {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bx != 1718180436 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = 1
S:
	bB = Fn1281(m, A)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, _consts[128]))
	r = bC
d:
	m.G0 = f + 1040
	if r == 0 {
		c = X
		goto l
	}
	P = b + 8
	ac = *(*int64)(unsafe.Add(a, uint32(b+56)))
	if uint64(ac+-67908586878892801) < 18310926899920143615 {
		goto T
	}
	aD = 0
	Fn1950(m, ac, aD, b+40, b+44, aD, b+48)
	a = m.M
	b9 = int64(*(*int32)(unsafe.Add(a, uint32(P)+36)))
	bD = Fn1951(m, ac+b9, P)
	a = m.M
	if -1 < bD {
		aE = P
		goto U
	}
T:
	bE = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = 61
	aE = bE
U:
	if aE == 0 {
		c = float64(0)
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = base.F64_mul(base.F64_convert_i32_s(bF), float64(1000))
l:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_add(l0, float64(5.76e+07)), float64(1000))))
	bG = m.G0
	g = bG - 1040
	m.G0 = g
	aF = *(*int32)(unsafe.Add(a, _consts[128]))
	if -1 < aF {
		t = aF
		goto e
	}
	Q = 1
	B = Fn1933(m, 33561726)
	a = m.M
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = Q
	if B == bH {
		t = Q
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aG == 0 {
		t = Q
		goto e
	}
	if aG != 58 {
		s = B
		goto V
	}
	s = B + 1
V:
	R = Fn1933(m, 33561729)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bI == 47 {
		goto W
	}
	aH = 33561493
X:
	if R != 0 {
		goto Y
	}
	aJ = 33561501
Z:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	aK = g + 16
	bK = Fn1948(m, aK, 1024, aH, g)
	a = m.M
	C = Fn1262(m, aK, 33561703)
	a = m.M
	if C == 0 {
		goto i
	}
	aL = 4
	bL = Fn1949(m, g+12, 1, aL, C)
	a = m.M
	if bL != aL {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bM != 1718180436 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = 1
aa:
	bQ = Fn1281(m, C)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, _consts[128]))
	t = bR
e:
	m.G0 = g + 1040
	if t == 0 {
		h = X
		goto m
	}
	T = b + 8
	ad = *(*int64)(unsafe.Add(a, uint32(b+56)))
	if uint64(ad+-67908586878892801) < 18310926899920143615 {
		goto ab
	}
	aM = 0
	Fn1950(m, ad, aM, b+40, b+44, aM, b+48)
	a = m.M
	ca = int64(*(*int32)(unsafe.Add(a, uint32(T)+36)))
	bS = Fn1951(m, ad+ca, T)
	a = m.M
	if -1 < bS {
		aN = T
		goto ac
	}
ab:
	bT = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = 61
	aN = bT
ac:
	if aN == 0 {
		h = X
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = base.F64_mul(base.F64_convert_i32_s(bU), float64(1000))
m:
	if base.F64_eq(c, h) != 0 {
		i = c
		goto a
	}
	bV = m.G0
	j = bV - 64
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_sub(l0, c), float64(1000))))
	bW = Fn1975(m)
	a = m.M
	if bW == 0 {
		goto ad
	}
	bX = Fn1952(m, j+56, j+8)
	a = m.M
	if bX != 0 {
		goto ae
	}
ad:
	Y = float64(0)
af:
	m.G0 = j + 64
	bZ = m.G0
	k = bZ - 64
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_sub(l0, h), float64(1000))))
	b0 = Fn1975(m)
	a = m.M
	if b0 == 0 {
		goto ag
	}
	b1 = Fn1952(m, k+56, k+8)
	a = m.M
	if b1 != 0 {
		goto ah
	}
ag:
	Z = float64(0)
ai:
	m.G0 = k + 64
	if base.F64_ne(Y, c) != 0 {
		goto n
	}
	if base.F64_ne(Z, h) != 0 {
		goto n
	}
	if base.F64_gt(c, h) != 0 {
		goto aj
	}
	aQ = h
ak:
	i = aQ
	goto a
O:
	ay = 33561477
	goto P
Q:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bu != 0 {
		goto al
	}
	az = 33561501
am:
	aA = az
	goto R
al:
	az = N
	goto am
h:
	by = Fn439(m, q, 44)
	a = m.M
	if by != 0 {
		O = 0
		goto an
	}
	bz = Fn439(m, q, 47)
	a = m.M
	O = base.B2i32(bz == 0)
an:
	bA = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = O
	if A == bA {
		r = O
		goto d
	}
	goto S
W:
	aH = 33561477
	goto X
Y:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bJ != 0 {
		goto ao
	}
	aI = 33561501
ap:
	aJ = aI
	goto Z
ao:
	aI = R
	goto ap
i:
	bN = Fn439(m, s, 44)
	a = m.M
	if bN != 0 {
		S = 0
		goto aq
	}
	bO = Fn439(m, s, 47)
	a = m.M
	S = base.B2i32(bO == 0)
aq:
	bP = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = S
	if C == bP {
		t = S
		goto e
	}
	goto aa
ae:
	bY = *(*int32)(unsafe.Add(a, uint32(j)+44))
	Y = base.F64_mul(base.F64_convert_i32_s(bY), float64(1000))
	goto af
ah:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	Z = base.F64_mul(base.F64_convert_i32_s(b2), float64(1000))
	goto ai
n:
	if base.F64_eq(Y, c) != 0 {
		goto ar
	}
	aR = h
as:
	if base.F64_eq(Z, h) != 0 {
		goto at
	}
	aS = c
au:
	i = aS
	goto a
aj:
	aQ = c
	goto ak
ar:
	aR = c
	goto as
at:
	aS = aR
	goto au
}
func Fn2007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, c, j, e, b, k, l, I, J, K, g, s, h, f, L, N int32
	var t, O, P, u, Q, v, w, R, S, x, T, U, V, W, d, X int32
	var n, y, z, A, Y, Z, aa, B, C, ab, ac, D, i, ad, o, ae int32
	var p, af, E, q, ag, ah, ai, aj, F, r, ak int32
	var al, am, G, an, ao int64
	_, _, _, _, _ = L, R, ac, ag, ak
	H = m.G0
	c = H - 16
	m.G0 = c
	j = l0 + 8191
	e = int32(uint32(j) >> 13)
	b = Fn1992(m, e)
	a = m.M
	if b == 0 {
		goto d
	}
	k = 0
	al = *(*int64)(unsafe.Add(a, _consts[62]))
	l = j & -8192
	*(*int64)(unsafe.Add(a, _consts[62])) = al + base.I64_extend_i32_u(l)
	I = *(*int32)(unsafe.Add(a, _consts[69]))
	J = 2
	*(*uint8)(unsafe.Add(a, uint32(I+b))) = uint8(J)
	K = *(*int32)(unsafe.Add(a, _consts[70]))
	g = K + b*12
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(k)
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(k)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(k)
	if uint32(j) < 16384 {
		goto a
	}
	if e == 2 {
		w = 1
		goto e
	}
	s = e + -1
	h = b*12 + 32
	f = 0
f:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[69]))
	t = 3
	*(*uint8)(unsafe.Add(a, uint32(N+b+f+1))) = uint8(t)
	O = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(O+h+-12))) = b
	P = *(*int32)(unsafe.Add(a, _consts[69]))
	u = 2
	*(*uint8)(unsafe.Add(a, uint32(P+b+f+u))) = uint8(t)
	Q = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(Q+h))) = b
	v = f + u
	if s&-2 != v {
		h = h + 24
		f = v
		goto f
	}
	if s&1 == 0 {
		goto a
	}
	w = f + 3
e:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[69]))
	x = w + b
	T = 3
	*(*uint8)(unsafe.Add(a, uint32(S+x))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(U+x*12)+8)) = b
a:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[13]))
	d = W + b<<8&134217472
	am = *(*int64)(unsafe.Add(a, uint32(d)))
	G = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = am | G
	an = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = an | G
	ao = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ao & -2
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	n = b << 13
	if l1 == 250 {
		goto g
	}
	y = V
h:
	if uint32(l1) < 196 {
		goto i
	}
	z = y
j:
	if l1 != 0 {
		goto k
	}
	A = -2
l:
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(n)>>4)))) = uint8(A)
	if l1 != 0 {
		goto b
	}
	if l == 0 {
		goto b
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, Z+n, Y, l)
b:
	aa = *(*int32)(unsafe.Add(a, _consts[70]))
	B = aa + b*12
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if C&1 != 0 {
		goto m
	}
	ab = C | 1
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(ab)
	ac = 0
	D = *(*int32)(unsafe.Add(a, _consts[138]))
	i = *(*int32)(unsafe.Add(a, _consts[139]))
	ad = *(*int32)(unsafe.Add(a, _consts[140]))
	if i != ad {
		E = D
		q = i
		goto n
	}
	if i != 0 {
		goto o
	}
	o = 64
p:
	*(*int32)(unsafe.Add(a, _consts[140])) = o
	ae = 0
	p = Fn461(m, D, o<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[138])) = p
	if p == ae {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, _consts[139]))
	E = p
	q = af
n:
	*(*int32)(unsafe.Add(a, _consts[139])) = q + 1
	*(*int32)(unsafe.Add(a, uint32(E+q<<2))) = b
m:
	m.G0 = c + 16
	return n
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[61]))
	aj = m.G0
	F = 16
	r = aj - F
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	ak = Fn1942(m, ai, 33562018, c)
	a = m.M
	m.G0 = r + F
	goto c
g:
	y = l1
	goto h
i:
	z = l1
	goto j
k:
	A = z
	goto l
o:
	o = i << 1
	goto p
}
func Fn2032(m *base.Module, l0 int32) {
	a := m.M
	var Q, ah, b, ai, c, aj, p, R, ak, al, am, an, ao, z, ap, aq int32
	var ar, A, as, at, S, au, av, aw, ax, ay, h, az, aA, aB, B, aC int32
	var aD, aE, C, aF, aG, T, aH, aI, aJ, aK, U, D, E, V, W, g int32
	var d, aL, q, aM, aN, e, f, i, aO, r, X, aP, F, G, k, aQ int32
	var aR, aS, H, aT, aU, aV, s, Y, I, j, aW, t, Z, aX, J, K int32
	var l, aY, aZ, a0, L, aa, a1, ab, u, a2, N, a3, O, a4, ac, P int32
	var a5, v, a6, ad, a7, w, a8, ae, n, a9, af, o, ba, ag int64
	var x, bb, y, bc float64
	_, _, _ = aP, aX, a1
	Q = 0
	ah = m.G0
	b = ah - 16
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	c = *(*int32)(unsafe.Add(a, uint32(ai+l0)))
	if c == Q {
		goto a
	}
	if c < 1 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[13]))
	p = aj + int32(uint32(c)>>5)&67108832
	a5 = *(*int64)(unsafe.Add(a, uint32(p)))
	R = int32(uint32(c) >> 4)
	v = int64(1) << (uint(base.I64_extend_i32_u(R)) % 64)
	if a5&v == 0 {
		goto f
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[141]))
	if al == ak {
		goto k
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if a6&v == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[142])) = 1
k:
	ad = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if ad&v != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ad | v
f:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[11]))
	if an == am {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, _consts[69]))
	z = int32(uint32(c) >> 13)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+z))))
	switch ap + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
c:
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(ay+c)+4))
	if h == c+16 {
		goto a
	}
	if h < 1 {
		goto a
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[11]))
	if aA == az {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[69]))
	B = int32(uint32(h) >> 13)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+B))))
	switch aC + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	U = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if c == U {
		e = Q
		f = U
		goto b
	}
	E = D + c
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	W = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(V) < uint32(W) {
		goto p
	}
	g = W
q:
	d = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if d == c+16 {
		e = g
		f = d
		goto b
	}
	if d < 1 {
		e = g
		f = d
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, _consts[13]))
	q = aL + int32(uint32(d)>>5)&67108832
	a7 = *(*int64)(unsafe.Add(a, uint32(q)))
	w = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(d)>>4))) % 64)
	if a7&w == 0 {
		e = g
		f = d
		goto b
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[141]))
	if aN == aM {
		goto r
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if a8&w == 0 {
		e = g
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[142])) = 1
r:
	ae = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if ae&w != 0 {
		e = g
		f = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ae | w
	e = g
	f = d
b:
	n = *(*int64)(unsafe.Add(a, uint32(D+f)))
	if uint64(n) < 18444492273895866368 {
		goto d
	}
	if n&4398046511104 == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	af = a9
t:
	i = base.I32_wrap_i64(af)
	if uint32(i) < 3 {
		goto d
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)))
	aO = *(*int32)(unsafe.Add(a, _consts[143]))
	if aO != 0 {
		goto u
	}
	Fn1998(m, x, i)
	a = m.M
d:
	aT = *(*int32)(unsafe.Add(a, _consts[141]))
	if aT != 0 {
		goto v
	}
	s = 1
w:
	if uint32(e) <= uint32(s) {
		goto x
	}
	Y = s
	I = f + s<<3 + D + 8
y:
	o = *(*int64)(unsafe.Add(a, uint32(I)))
	if uint64(o) < 18444492273895866368 {
		goto e
	}
	if o&4398046511104 == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ag = ba
A:
	j = base.I32_wrap_i64(ag)
	if uint32(j) < 3 {
		goto e
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)))
	aW = *(*int32)(unsafe.Add(a, _consts[143]))
	if aW != 0 {
		goto B
	}
	Fn1998(m, y, j)
	a = m.M
e:
	aa = Y + 3
	if uint32(aa) < uint32(e) {
		Y = aa
		I = I + 24
		goto y
	}
x:
	a1 = 0
	ab = *(*int32)(unsafe.Add(a, _consts[144]))
	u = *(*int32)(unsafe.Add(a, _consts[145]))
	a2 = *(*int32)(unsafe.Add(a, _consts[146]))
	if u != a2 {
		ac = ab
		P = u
		goto C
	}
	if u != 0 {
		goto D
	}
	N = 64
E:
	*(*int32)(unsafe.Add(a, _consts[146])) = N
	a3 = 0
	O = Fn461(m, ab, N<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[144])) = O
	if O == a3 {
		goto F
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[145]))
	ac = O
	P = a4
C:
	*(*int32)(unsafe.Add(a, _consts[145])) = P + 1
	*(*int32)(unsafe.Add(a, uint32(ac+P<<2))) = l0
	m.G0 = b + 16
	return
i:
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = 246
	*(*uint8)(unsafe.Add(a, uint32(aw+R))) = uint8(ax)
	goto c
m:
	if c&8191 != 0 {
		goto c
	}
	goto i
l:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[70]))
	A = ar + z*12
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if as&8 == aq {
		S = z
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)+8))
	S = at
G:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	av = base.I32_rem_u_s(c-S<<13, au)
	if av == 0 {
		goto i
	}
	goto c
j:
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
	aK = 246
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(h)>>4)))) = uint8(aK)
	goto a
o:
	if h&8191 != 0 {
		goto a
	}
	goto j
n:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[70]))
	C = aE + B*12
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if aF&8 == aD {
		T = B
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	T = aG
H:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	aI = base.I32_rem_u_s(h-T<<13, aH)
	if aI == 0 {
		goto j
	}
	goto a
p:
	g = V
	goto q
s:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	af = int64(uint64(n)>>43) & 255
	goto t
u:
	r = base.I32_trunc_sat_f64_s(x)
	if r != 0 {
		goto I
	}
	if i != 4 {
		goto g
	}
I:
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	if i&-129 != 67 {
		goto J
	}
	if uint32(r) < uint32(X) {
		goto g
	}
J:
	if r < 1 {
		goto K
	}
	if !(uint32(r) < uint32(X)) {
	}
K:
	aP = 0
	F = *(*int32)(unsafe.Add(a, _consts[147]))
	G = *(*int32)(unsafe.Add(a, _consts[148]))
	if G != 16 {
		goto L
	}
	k = F << 4
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149]))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150]))) = i
	bb = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[151])))
	*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[151]))) = x
	*(*int32)(unsafe.Add(a, _consts[147])) = (F + 1) & 15
	Fn1998(m, bb, aR)
	a = m.M
	goto d
g:
	goto d
L:
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[148])) = G + 1
	H = (F + G) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[149]))) = aS
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[150]))) = i
	*(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[151]))) = x
	goto g
v:
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+l0)+4))
	s = aV
	goto w
z:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	ag = int64(uint64(o)>>43) & 255
	goto A
B:
	t = base.I32_trunc_sat_f64_s(y)
	if t != 0 {
		goto M
	}
	if j != 4 {
		goto h
	}
M:
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	if j&-129 != 67 {
		goto N
	}
	if uint32(t) < uint32(Z) {
		goto h
	}
N:
	if t < 1 {
		goto O
	}
	if !(uint32(t) < uint32(Z)) {
	}
O:
	aX = 0
	J = *(*int32)(unsafe.Add(a, _consts[147]))
	K = *(*int32)(unsafe.Add(a, _consts[148]))
	if K != 16 {
		goto P
	}
	l = J << 4
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149]))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150]))) = j
	bc = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	*(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[151]))) = y
	*(*int32)(unsafe.Add(a, _consts[147])) = (J + 1) & 15
	Fn1998(m, bc, aZ)
	a = m.M
	goto e
h:
	goto e
P:
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[148])) = K + 1
	L = (J + K) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[149]))) = a0
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[150]))) = j
	*(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[151]))) = y
	goto h
F:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	N = u << 1
	goto E
}
func Fn2058(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, w, n, aK, U, V, o, h, W, aL, d, i, aM, aN, aO, x int32
	var aP, X, y, p, aQ, aR, Y, aS, aT, aU, aV, Z, aa, z, q, aW int32
	var aX, aY, ab, aZ, e, j, a0, a1, a2, A, a3, ac, B, r, a4, a5 int32
	var ad, a6, a7, a8, a9, b, ba, C, D, k, bb, bc, bd, E, be, bf int32
	var bg, bh, bi, s, ae, f, af, bj, bk, c, bl, l, bm, F, bn, bo int32
	var bp, G, bq, br, ag, bs, bt, bu, bv, bw, bx, g, by, H, bz, bA int32
	var bB, I, bC, bD, ah, bE, bF, bG, bH, bI, ai, aj, ak, bJ, al, bK int32
	var am, an, bL, bM, bN, J, bO, bP int32
	var K, L, ao, ap, aq, t, N, bQ, bR, ar, O, bS, bT, as, at, P int64
	var au, Q, av, aw, u, ax, ay, az, bU, bV, bW, aA, R, bX, bY, aB int64
	var aC, S, aD, T, aE, aF, v, aG, aH, aI, bZ, b0, b1 int64
	_, _, _, _, _, _, _, _ = aN, aS, aV, a1, a6, a9, bu, bP
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	w = aJ + l0
	n = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if !(uint32(n) < uint32(l1)) {
		aK = *(*int32)(unsafe.Add(a, uint32(w)+4))
		return aK
	}
	K = base.I64_extend_i32_u(l1)
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	L = base.I64_extend_i32_u(n)
m:
	ao = int64(uint64(L) >> 1)
	ap = 4
	if uint64(ap) < uint64(ao) {
		goto n
	}
	aq = ap
o:
	t = aq + L
	if uint64(t) < uint64(K) {
		L = t
		goto m
	}
	if uint64(t) < 16777217 {
		N = t
		goto p
	}
	if 16777217 <= uint32(l1) {
		goto q
	}
	N = K
p:
	if uint32(U) < uint32(n) {
		goto r
	}
	V = n
s:
	o = base.I32_wrap_i64(N)
	h = o << 3
	if uint64(N) < 1025 {
		goto t
	}
	W = 250
	aL = m.G0
	d = aL - 32
	m.G0 = d
	i = h
d:
	aM = *(*int32)(unsafe.Add(a, _consts[11]))
	if aM != 0 {
		goto u
	}
	Fn1987(m)
	a = m.M
	goto d
n:
	aq = ao
	goto o
q:
	bN = m.G0
	J = bN - 16
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J))) = K
	bO = *(*int32)(unsafe.Add(a, _consts[61]))
	bP = Fn1957(m, bO, 33562071, J)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	V = U
	goto s
c:
	ba = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(C+l0)+4))
	k = V << 3
	if k == ba {
		goto v
	}
	base.MemoryCopy(m, C+b, C+D, k)
v:
	bb = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(b) <= uint32(bb+-1) {
		f = h
		goto w
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[69]))
	E = int32(uint32(b) >> 13)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+E))))
	switch be + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		s = bc
	}
e:
	if uint32(h) < uint32(s) {
		goto z
	}
	ae = h
A:
	f = ae
w:
	if uint32(f) <= uint32(k) {
		goto f
	}
	af = f - k
	if af == 0 {
		goto f
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bk+b+k, bj, af)
f:
	if D == l0+16 {
		goto B
	}
	c = D
C:
	bl = 0
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	if l == bl {
		goto a
	}
	if b < 1 {
		g = l
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, _consts[69]))
	F = int32(uint32(b) >> 13)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+F))))
	switch bn + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
		g = l
	}
b:
	if uint32(c) < uint32(g) {
		goto a
	}
	if c < 1 {
		goto a
	}
	if g == 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[69]))
	H = int32(uint32(c) >> 13)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by+H))))
	switch bz + -1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
a:
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = bI + l0
	if uint32(f) < 134217736 {
		goto H
	}
	aj = o
I:
	if uint32(h) < uint32(f) {
		goto J
	}
	ak = o
K:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = b
	bJ = 0
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	if al == bJ {
		goto g
	}
	if uint32(l0) < uint32(al) {
		goto L
	}
	bK = *(*int32)(unsafe.Add(a, _consts[13]))
	am = int32(uint32(l0) >> 5)
	an = bK + am&134217472 + am&224
	b0 = *(*int64)(unsafe.Add(a, uint32(an)))
	b1 = *(*int64)(unsafe.Add(a, uint32(an)+16))
	if b0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&(b1^-1) == 0 {
		goto g
	}
L:
	bL = *(*int32)(unsafe.Add(a, _consts[12]))
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(l0)>>9)))) = uint8(bM)
g:
	return b
t:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[58]))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[3]))))
	z = Z * 12
	q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4])))
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	if uint32(aW) <= uint32(q) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[4]))) = q + aa
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	aY = 250
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(q)>>4)))) = uint8(aY)
	b = q
	goto c
N:
	b = Y
	goto c
O:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aT
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	bU = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(bU) >> 20)
	aU = *(*int32)(unsafe.Add(a, _consts[61]))
	aV = Fn1957(m, aU, 33561946, d)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4]))) = p + X
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(p)>>4)))) = uint8(W)
	Y = p
	goto h
u:
	aN = 0
	bQ = *(*int64)(unsafe.Add(a, _consts[62]))
	bR = *(*int64)(unsafe.Add(a, _consts[63]))
	ar = bQ + bR
	O = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	bS = *(*int64)(unsafe.Add(a, _consts[65]))
	if bS < 51 {
		Q = O
		goto Q
	}
	bT = *(*int64)(unsafe.Add(a, _consts[66]))
	as = bT << 1
	at = 134217728
	if as < at {
		goto R
	}
	P = at
S:
	if O < P {
		goto T
	}
	au = O
U:
	Q = au
Q:
	av = 134217728
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(aw) < uint64(av) {
		goto V
	}
	u = 0
W:
	ax = 1048576
	if uint64(ax) < uint64(u) {
		goto X
	}
	ay = ax
Y:
	if uint64(u) < uint64(Q) {
		goto Z
	}
	az = Q
aa:
	if ar < az {
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn2006(m, ar)
	a = m.M
ab:
	if uint32(i) < 8193 {
		goto ac
	}
	aO = Fn2007(m, i, W)
	a = m.M
	Y = aO
	goto h
R:
	P = as
	goto S
T:
	au = P
	goto U
V:
	u = int64(uint64(av-aw) >> 2)
	goto W
X:
	ay = u
	goto Y
Z:
	az = ay
	goto aa
ac:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[58]))))
	aP = Fn2005(m, x)
	a = m.M
	if aP == 0 {
		goto O
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[3]))))
	y = x * 12
	p = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	if uint32(aQ) <= uint32(p) {
		i = X
		goto d
	}
	goto P
M:
	ab = 250
	aZ = m.G0
	e = aZ - 32
	m.G0 = e
	j = aa
i:
	a0 = *(*int32)(unsafe.Add(a, _consts[11]))
	if a0 != 0 {
		goto ad
	}
	Fn1987(m)
	a = m.M
	goto i
ae:
	b = ad
	goto c
af:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = a7
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	bZ = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bZ) >> 20)
	a8 = *(*int32)(unsafe.Add(a, _consts[61]))
	a9 = Fn1957(m, a8, 33561946, e)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = e + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4]))) = r + ac
	a5 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(r)>>4)))) = uint8(ab)
	ad = r
	goto j
ad:
	a1 = 0
	bV = *(*int64)(unsafe.Add(a, _consts[62]))
	bW = *(*int64)(unsafe.Add(a, _consts[63]))
	aA = bV + bW
	R = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	bX = *(*int64)(unsafe.Add(a, _consts[65]))
	if bX < 51 {
		T = R
		goto ah
	}
	bY = *(*int64)(unsafe.Add(a, _consts[66]))
	aB = bY << 1
	aC = 134217728
	if aB < aC {
		goto ai
	}
	S = aC
aj:
	if R < S {
		goto ak
	}
	aD = R
al:
	T = aD
ah:
	aE = 134217728
	aF = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if uint64(aF) < uint64(aE) {
		goto am
	}
	v = 0
an:
	aG = 1048576
	if uint64(aG) < uint64(v) {
		goto ao
	}
	aH = aG
ap:
	if uint64(v) < uint64(T) {
		goto aq
	}
	aI = T
ar:
	if aA < aI {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	Fn2006(m, aA)
	a = m.M
as:
	if uint32(j) < 8193 {
		goto at
	}
	a2 = Fn2007(m, j, ab)
	a = m.M
	ad = a2
	goto j
ai:
	S = aB
	goto aj
ak:
	aD = S
	goto al
am:
	v = int64(uint64(aE-aF) >> 2)
	goto an
ao:
	aH = v
	goto ap
aq:
	aI = aH
	goto ar
at:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[58]))))
	a3 = Fn2005(m, A)
	a = m.M
	if a3 == 0 {
		goto af
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[3]))))
	B = A * 12
	r = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	if uint32(a4) <= uint32(r) {
		j = ac
		goto i
	}
	goto ag
y:
	bh = *(*int32)(unsafe.Add(a, _consts[70]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+E*12)+8))
	s = bi << 13
	goto e
x:
	bf = *(*int32)(unsafe.Add(a, _consts[70]))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf+E*12))))
	s = bg
	goto e
z:
	ae = s
	goto A
B:
	c = 0
	goto C
k:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[6]))
	bw = 250
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(b)>>4)))) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, _consts[11]))
	g = bx
	goto b
E:
	if b&8191 != 0 {
		g = l
		goto b
	}
	goto k
D:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[70]))
	G = bp + F*12
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if bq&8 == bo {
		ag = F
		goto au
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ag = br
au:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	bt = base.I32_rem_u_s(b-ag<<13, bs)
	if bt == 0 {
		goto k
	}
	g = l
	goto b
l:
	bG = *(*int32)(unsafe.Add(a, _consts[6]))
	bH = 254
	*(*uint8)(unsafe.Add(a, uint32(bG+int32(uint32(c)>>4)))) = uint8(bH)
	goto a
G:
	if c&8191 != 0 {
		goto a
	}
	goto l
F:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[70]))
	I = bB + H*12
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	if bC&8 == bA {
		ah = H
		goto av
	}
	bD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ah = bD
av:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	bF = base.I32_rem_u_s(c-ah<<13, bE)
	if bF == 0 {
		goto l
	}
	goto a
H:
	aj = int32(uint32(f) >> 3)
	goto I
J:
	ak = aj
	goto K
}
func Fn2088(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, f, y, z, c, d, A, t, n, B, C, L, u, o, v, D int32
	var q, E, w, x, b int32
	var F, G, N, O, g, p, i, l, P, Q, R, j, k int64
	var S, T, e, h, H, I, J, r, s, U, V float64
	K = m.G0
	f = K - 32
	m.G0 = f
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	y = base.I32_wrap_i64(F)
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	z = base.I32_wrap_i64(G)
	if z != 1 {
		goto f
	}
	if y == 1 {
		goto d
	}
f:
	N = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = F
	c = y
	p = G
	d = z
	i = N
	l = O
	e = S
	h = T
e:
	A = 1
	if d == 0 {
		t = A
		goto g
	}
	t = base.B2i32(d == 7) & base.B2i32(base.I32_trunc_sat_f64_u(h) == 0)
g:
	if c == 0 {
		C = A
		goto h
	}
	n = base.I32_trunc_sat_f64_u(e)
	B = base.B2i32(c == 7) & base.B2i32(n == 0)
	if t|B != 1 {
		goto i
	}
	C = B
h:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l1))) = e
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	b = t & C
a:
	m.G0 = f + 32
	return b
d:
	U = *(*float64)(unsafe.Add(a, uint32(l0)))
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.F64_eq(U, V)
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l1))) = r
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	goto d
i:
	if d&-129 != 67 {
		goto k
	}
	if c&-129 == 67 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
		*(*float64)(unsafe.Add(a, uint32(l1))) = e
		*(*float64)(unsafe.Add(a, uint32(l0))) = h
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = i
		P = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = P
		Q = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(f))) = Q
		R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = R
		L = Fn2075(m, f+16, f)
		a = m.M
		b = L
		goto a
	}
k:
	if d != 2 {
		goto l
	}
	j = 1
	k = l
	r = e
	s = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(h))
m:
	w = base.I32_wrap_i64(k)
	x = base.I32_wrap_i64(j)
	if x != 1 {
		g = k
		c = w
		p = j
		d = x
		i = j
		l = k
		e = r
		h = s
		goto e
	}
	if w != 1 {
		g = k
		c = w
		p = j
		d = x
		i = j
		l = k
		e = r
		h = s
		goto e
	}
	goto j
l:
	if c == 2 {
		j = i
		k = 1
		r = base.F64_convert_i32_u(n)
		s = h
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l1))) = e
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	u = 1
	if 5 < uint32(d) {
		goto n
	}
	if int32(1)<<(uint(d)%32)&51 != 0 {
		o = u
		goto c
	}
n:
	if d == 67 {
		o = u
		goto c
	}
	if d == 195 {
		o = u
		goto c
	}
	o = 0
c:
	v = 1
	if 4 < uint32(c) {
		goto o
	}
	if int32(1)<<(uint(c)%32)&22 != 0 {
		q = v
		goto b
	}
o:
	if c == 67 {
		q = v
		goto b
	}
	if c == 195 {
		q = v
		goto b
	}
	D = base.B2i32(c == 5)
	if o|D != 0 {
		q = D
		goto b
	}
	if p != g {
		b = 0
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(l0)))
	if g == 1 {
		b = base.F64_eq(H, e)
		goto a
	}
	b = base.B2i32(base.I32_trunc_sat_f64_u(H) == n)
	goto a
b:
	E = 2
	if o&q != 1 {
		b = E
		goto a
	}
	if d == 5 {
		goto p
	}
	if c != 5 {
		goto q
	}
p:
	if p != g {
		b = 0
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(l0)))
	if g != 1 {
		goto r
	}
	b = base.F64_eq(I, e)
	goto a
q:
	if d != c {
		b = E
		goto a
	}
	if p != g {
		b = 0
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(l0)))
	if g != 1 {
		goto s
	}
	b = base.F64_eq(J, e)
	goto a
r:
	b = base.B2i32(base.I32_trunc_sat_f64_u(I) == n)
	goto a
s:
	b = base.B2i32(base.I32_trunc_sat_f64_u(J) == n)
	goto a
}
func Fn2095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, I, d, J, K, L, N, O, P, q, b, g, Q, r, s, h int32
	var R, S, T, i, t, j, u, v, w, k, e, U, l, V, W, X int32
	var x, y, Y, z, A, Z, aa, ab, B, ac, ad, n, ae, af, ag, o int32
	var ah, ai, C, aj, ak, al int32
	var am, D, E, F, G, H, p, an, ao, ap int64
	var c float64
	_, _ = I, Q
	f = int32(*(*uint16)(unsafe.Add(a, _consts[152])))
	I = 24
	d = *(*int32)(unsafe.Add(a, _consts[153]))
	J = *(*int32)(unsafe.Add(a, _consts[154]))
	if uint32(J) <= uint32(d) {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = d + f
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = -2
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(d)>>4)))) = uint8(L)
	if f == 0 {
		q = d
		goto c
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, O+d, N, f)
	b = d
h:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+116)))
	*(*int64)(unsafe.Add(a, uint32(b+g))) = am
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	E = D + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto i
	}
	F = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(F) {
		goto j
	}
	G = F
k:
	k = g
	p = G
d:
	e = k + b
	U = 11
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l2
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*uint8)(unsafe.Add(a, uint32(V+b)+33)) = uint8(l)
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(W+b)+40)) = an
	if b == l {
		goto a
	}
	X = 0
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	if x == X {
		goto a
	}
	y = int32(uint32(b) >> 4)
	if uint32(b) < uint32(x) {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, _consts[13]))
	z = int32(uint32(b) >> 5)
	A = Y + z&134217472 + z&224
	ao = *(*int64)(unsafe.Add(a, uint32(A)))
	ap = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if ao&(int64(1)<<(uint(base.I64_extend_i32_u(y))%64))&(ap^-1) == 0 {
		goto m
	}
l:
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(b)>>9)))) = uint8(aa)
m:
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	B = ab + y
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch ac + -246 {
	case 0, 2:
		goto a
	default:
	}
	ad = *(*int32)(unsafe.Add(a, _consts[69]))
	n = int32(uint32(b) >> 13)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+n))))
	switch ae + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	return b
c:
	b = q
	goto h
g:
	P = Fn1985(m, f, 0)
	a = m.M
	q = P
	goto c
b:
	k = g
	p = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
i:
	if base.F64_ge(c, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	v = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
	w = g
q:
	k = w
	p = base.I64_extend_i32_u(v) | -2212217395085312
	goto d
j:
	G = 9221120237041090560
	goto k
e:
	Q = 0
	r = 4
	s = int32(*(*uint16)(unsafe.Add(a, _consts[3])))
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(R) <= uint32(h) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = h + s
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(h)>>4)))) = uint8(r)
	i = h
s:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	j = i + t
	H = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(c, float64(0))
	if uint64(H) < 4294967296 {
		goto t
	}
	u = 2
u:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	v = i
	w = t
	goto q
r:
	T = Fn1985(m, s, r)
	a = m.M
	i = T
	goto s
t:
	u = 1
	goto u
f:
	al = 248
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(al)
	goto a
o:
	if b&8191 != 0 {
		goto a
	}
	goto f
n:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[70]))
	o = ag + n*12
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if ah&8 == af {
		C = n
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	C = ai
v:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	ak = base.I32_rem_u_s(b-C<<13, aj)
	if ak == 0 {
		goto f
	}
	goto a
	goto a
}
func Fn2122(m *base.Module, l0 float64) float64 {
	i := m.M
	var s, g, t int32
	var h int64
	var b, c, a, e, f, j, k, l, n, o, p, q, r, d float64
	s = m.G0
	g = s - 16
	m.G0 = g
	h = int64(uint64(base.I64_reinterpret_f64(l0))>>32) & 2147483647
	if 1072243195 < uint64(h) {
		if 2146435071 < uint64(h) {
			d = base.F64_sub(l0, l0)
		} else {
			t = Fn2121(m, l0, g)
			i = m.M
			c = *(*float64)(unsafe.Add(i, uint32(g)))
			a = base.F64_mul(c, c)
			e = base.F64_mul(a, a)
			f = *(*float64)(unsafe.Add(i, uint32(g)+8))
			switch t & 3 {
			default:
				j = base.F64_mul(c, a)
				d = base.F64_sub(c, base.F64_add(base.F64_mul(j, float64(0.16666666666666632)), base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(f, float64(0.5)), base.F64_mul(j, base.F64_add(base.F64_mul(base.F64_mul(a, e), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), f)))
			case 1:
				k = float64(1)
				l = base.F64_mul(a, float64(0.5))
				n = base.F64_sub(k, l)
				d = base.F64_add(n, base.F64_add(base.F64_sub(base.F64_sub(k, n), l), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(c, f))))
			case 2:
				o = base.F64_mul(c, a)
				d = base.F64_neg(base.F64_sub(c, base.F64_add(base.F64_mul(o, float64(0.16666666666666632)), base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(f, float64(0.5)), base.F64_mul(o, base.F64_add(base.F64_mul(base.F64_mul(a, e), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), f))))
			case 3:
				p = float64(1)
				q = base.F64_mul(a, float64(0.5))
				r = base.F64_sub(p, q)
				d = base.F64_neg(base.F64_add(r, base.F64_add(base.F64_sub(base.F64_sub(p, r), q), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(c, f)))))
			}
		}
	} else {
		if uint64(h) < 1045430272 {
			d = l0
		} else {
			b = base.F64_mul(l0, l0)
			d = base.F64_add(l0, base.F64_mul(base.F64_mul(l0, b), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(base.F64_mul(b, base.F64_mul(b, b)), base.F64_add(base.F64_mul(b, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))))
		}
	}
	m.G0 = g + 16
	return d
}
func Fn2125(m *base.Module, l0 float64) float64 {
	h := m.M
	var b, n, i, j int64
	var o, a, p, d, q, r, s, e, f, k, x, t, u, y, z, A float64
	var c, v, l float64
	var g, w int32
	b = base.I64_reinterpret_f64(l0)
	if 854320534781951 < uint64(b+-4606619468846596096) {
		goto c
	}
	if b != 4607182418800017408 {
		goto d
	}
	return float64(0)
b:
	j = i + -4604367669032910848
	g = base.I32_wrap_i64(int64(uint64(j)>>45)) & 127 << 4
	x = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[155])))
	w = 20
	t = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(j)>>52)) << (uint(w) % 32) >> (uint(w) % 32))
	u = base.F64_add(x, base.F64_mul(t, float64(0.6931471805598903)))
	y = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[156])))
	z = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[157])))
	A = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[158])))
	c = base.F64_mul(y, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(i-j&-4503599627370496), z), A))
	v = base.F64_add(u, c)
	l = base.F64_mul(c, c)
	return base.F64_add(v, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(t, float64(5.497923018708371e-14)), base.F64_add(c, base.F64_sub(u, v))), base.F64_mul(l, float64(-0.5000000000000001))), base.F64_mul(base.F64_mul(c, l), base.F64_add(base.F64_add(base.F64_mul(c, float64(-0.2499999999622955)), float64(0.33333333331825593)), base.F64_mul(l, base.F64_add(base.F64_mul(c, float64(-0.16667054827627667)), float64(0.20000304511814496)))))))
a:
	return k
d:
	a = base.F64_add(l0, float64(-1))
	p = base.F64_mul(a, float64(1.34217728e+08))
	d = base.F64_sub(base.F64_add(a, p), p)
	q = float64(-0.5)
	r = base.F64_mul(base.F64_mul(d, d), q)
	s = base.F64_add(a, r)
	e = base.F64_mul(a, a)
	f = base.F64_mul(a, e)
	k = base.F64_add(s, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(-0.24999999999998432)), float64(0.3333333333333352)), base.F64_mul(e, float64(0.19999999999320328))), base.F64_mul(f, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(0.14285715076560868)), float64(-0.16666666669929706)), base.F64_mul(e, float64(-0.12499997863982555))), base.F64_mul(f, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(-0.10000486757818193)), float64(0.11110712032936046)), base.F64_mul(e, float64(0.09181994006195467))), base.F64_mul(f, float64(-0.08328363062289341)))))))), base.F64_add(base.F64_add(r, base.F64_sub(a, s)), base.F64_mul(base.F64_add(a, d), base.F64_mul(base.F64_sub(a, d), q)))))
	goto a
c:
	if 9232379236109516800 <= uint64(b+-9218868437227405312) {
		i = b
		goto b
	}
	if base.F64_ne(l0, float64(0)) == 0 {
		return math.Float64frombits(uint64(0xfff0000000000000))
	}
	if b == 9218868437227405312 {
		return l0
	}
	o = math.Float64frombits(uint64(0x7ff8000000000000))
	if b < 0 {
		k = o
		goto a
	}
	n = 9218868437227405312
	if b&n == n {
		k = o
		goto a
	}
	i = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) + -234187180623265792
	goto b
}
