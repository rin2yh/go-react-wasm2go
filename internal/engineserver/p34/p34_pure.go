package p34

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p33"
	"math"
	"unsafe"
)

func Fn23(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, E, h, e, n, F, G, c, o, i, H, I, J, p int32
	var q, r, s, j, K, k, l, L, N, O, P, Q, R, f, S, t int32
	var T, U int32
	var u, v, V, W, w, d, x, y, X, Y, Z, aa, ab, z, A, ac int64
	var ad, ae int64
	var af, ag, ah, B, ai, aj, ak, g float64
	C = m.G0
	b = C - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+112)) < 131073 {
		goto d
	}
	Fn390(m, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
d:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = base.I32_wrap_i64(v)
	if h != 33 {
		goto i
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	e = b + 80
	n = 48
	F = 0
	G = m.G0
	c = G - n
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*float64)(unsafe.Add(a, uint32(b+n)))
	i = o + base.I32_trunc_sat_f64_u(af)
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if H == F {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if I != 0 {
		goto k
	}
j:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
a:
	y = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	X = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = X
	p = base.I32_wrap_i64(y)
	if p == 33 {
		goto l
	}
	if p != 6 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
f:
	m.G0 = c + 48
	aa = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	q = b + 32
	r = 7664
	s = 6
	z = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if z&-129 == 67 {
		goto n
	}
	f = 0
b:
	if f != 0 {
		goto g
	}
	g = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2160
	return
e:
	return
g:
	if v&4294967295 != 7 {
		goto h
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ai) != 0 {
		goto h
	}
	g = float64(0)
	goto c
i:
	B = float64(0)
	if uint32(h&-5) < 3 {
		g = B
		goto c
	}
	if h&-129 == 67 {
		g = B
		goto c
	}
	goto g
k:
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = *(*int64)(unsafe.Add(a, uint32(o+J)))
	if d == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = x
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		Fn1739(m, c+32, d)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto f
l:
	Y = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Z
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	ag = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ag))
	goto f
n:
	ah = *(*float64)(unsafe.Add(a, uint32(q)))
	j = base.I32_trunc_sat_f64_u(ah)
	if r == j {
		f = 1
		goto b
	}
	K = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = k + j
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if L != s {
		goto o
	}
	if z == 195 {
		goto p
	}
	N = Fn1848(m, r, j, s)
	a = m.M
	f = N
	goto b
o:
	f = K
	goto b
p:
	O = *(*int32)(unsafe.Add(a, uint32(l+4)))
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	Q = *(*int32)(unsafe.Add(a, uint32(l+6)))
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	f = base.B2i32(O == P) & base.B2i32(Q == R)
	goto b
h:
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	t = S + l1
	aj = *(*float64)(unsafe.Add(a, uint32(t)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = aj
	A = int64(*(*uint8)(unsafe.Add(a, uint32(t)+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	Fn1160(m, b+64, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+64))
	g = base.F64_convert_i32_u(base.B2i32(U == 2) & base.B2i32(base.I32_trunc_sat_f64_u(ak) == 1))
	goto c
}
func Fn37(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, i, t, K, u, L, v, w, j, f, N, O, P int32
	var Q, g, R, S, h, x, y, z, d, T, A, U, V, c, W, e int32
	var k, B, l, X, Y, Z, n, o, p, aa, ab, C, D, ac, ad, q int32
	var r, s int32
	var ae, af, ag, ah float64
	var ai, E, F, aj, G, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	H = m.G0
	b = H - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+112)) < 131073 {
		goto a
	}
	Fn390(m, b+112)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	t = i + l1
	ae = *(*float64)(unsafe.Add(a, uint32(t)+328))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+336)))
	af = *(*float64)(unsafe.Add(a, uint32(l4)))
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	u = b + 96
	L = 2
	v = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[5]))))
	j = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if uint32(N) <= uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = f + w
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	P = 7
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(f)>>4)))) = uint8(P)
	g = f
e:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(g)
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	h = S + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(L)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(R)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	x = g + 16
	y = 2147483647
	if uint32(x) < uint32(y) {
		goto f
	}
	z = y
g:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	ag = *(*float64)(unsafe.Add(a, uint32(b)+96))
	d = i + base.I32_trunc_sat_f64_u(ag)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ai)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = af
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ae
	T = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(T)
	A = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	if A != 0 {
		goto h
	}
	U = 0
	V = m.G0
	c = V - 32
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[10])))
	k = Fn1828(m, e, e)
	a = m.M
	B = e << 3
	if B == U {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, uint32(l+k)+4))
	base.MemoryCopy(m, l+X, l+69536, B)
i:
	if e < 1 {
		goto j
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	n = 69536
	o = Y
	p = Z
k:
	E = *(*int64)(unsafe.Add(a, uint32(p+n)))
	if E&-8796093022208 != -1618481116086272 {
		C = p
		goto l
	}
	aa = Fn1837(m, base.I32_wrap_i64(E))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(aa)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	aj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	Fn1834(m, k, o, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	C = ab
l:
	D = o + 1
	if e != D {
		n = n + 8
		o = D
		p = C
		goto k
	}
j:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(k)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	ak = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	Fn721(m, b+64, b+48, 1053624, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto n
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	q = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto c
	}
	if r&2147483519 == 67 {
		goto c
	}
	ah = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ah) != 0) != 0 {
		s = q
		goto o
	}
c:
	s = b
o:
	ar = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
p:
	m.G0 = b + 2160
	return
b:
	return
d:
	Q = Fn1760(m, w, 7)
	a = m.M
	g = Q
	goto e
f:
	z = x
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(A)
	goto m
n:
	at = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto p
}
func Fn40(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K int64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+192)) < 131073 {
		goto b
	}
	Fn390(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn1867(m, b+160, b+112, 67488, 1074504)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn1867(m, b+144, b+96, 69920, 1074576)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1166(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
f:
	m.G0 = b + 2240
	return
a:
	return
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto f
}
func Fn41(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	h = m.G0
	b = h - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+160)) < 131073 {
		goto b
	}
	Fn390(m, b+160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	Fn1867(m, b+128, b+80, 67488, 1075152)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	Fn1867(m, b+112, b+64, 69984, 1075224)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn1170(m, b+96, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
f:
	m.G0 = b + 2208
	return
a:
	return
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto f
}
func Fn42(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N int64
	h = m.G0
	b = h - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+208)) < 131073 {
		goto b
	}
	Fn390(m, b+208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn1867(m, b+176, b+128, 67488, 1076448)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	Fn1867(m, b+160, b+112, 70112, 1076520)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn1696(m, b+144, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	J = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
f:
	m.G0 = b + 2256
	return
a:
	return
d:
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto f
}
func Fn43(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I int64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+176)) < 131073 {
		goto b
	}
	Fn390(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn1867(m, b+144, b+96, 67488, 1076880)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	Fn1867(m, b+128, b+80, 70144, 1076952)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1159(m, b+112, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto f
}
func Fn44(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o int32
	var c, p, e, q, r, s, t, u, v, w, x, y, z, A, f int64
	var B float64
	g = m.G0
	b = g - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+144)) < 131073 {
		goto b
	}
	Fn390(m, b+144)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if p&4294967167 != 67 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	d = j + l1
	B = *(*float64)(unsafe.Add(a, uint32(d)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = B
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn1867(m, b+112, b+64, 70752, 1079112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	Fn1867(m, b+96, b+48, 70616, 1079184)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn1159(m, b+80, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
e:
	m.G0 = b + 2192
	return
a:
	return
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto e
}
func Fn62(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, b, af, ag, C, ah, D, E, q, g, ai, aj, ak, al, h, am int32
	var an, i, F, G, H, j, k, ao, I, ap, aq, c, ar, e, r, J int32
	var s, as, at, au, t, u, v, av, aw, K, L, ax, ay, N, O, w int32
	var l, az, aA, aB, aC, n, aD, aE, o, P, Q, R, p, aF, S, aG int32
	var aH, d, aI, f, x, T, y, aJ, aK, aL, z, A, B, aM, aN, U int32
	var V, aO int32
	var W, aP, X, Y, aQ, Z, aR, aS, aT, aU, aa, ab, aV, ac, aW, aX int64
	var aY int64
	var aZ, ad, a0 float64
	ae = m.G0
	b = ae - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(b+128)) < 131073 {
		goto b
	}
	Fn390(m, b+128)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	aZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = b + 112
	ah = 2
	D = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[5]))))
	q = D * 12
	g = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	if uint32(ai) <= uint32(g) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6]))) = g + E
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	ak = 7
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(g)>>4)))) = uint8(ak)
	h = g
d:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(h)
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	i = an + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(ah)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	F = h + 16
	G = 2147483647
	if uint32(F) < uint32(G) {
		goto e
	}
	H = G
f:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+112))
	k = j + base.I32_trunc_sat_f64_u(ad)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(aP)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = aZ
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ao)
	I = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	if I != 0 {
		goto g
	}
	ap = 0
	aq = m.G0
	c = aq - 32
	m.G0 = c
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[14])))
	r = Fn1828(m, e, e)
	a = m.M
	J = e << 3
	if J == ap {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	as = *(*int32)(unsafe.Add(a, uint32(s+r)+4))
	base.MemoryCopy(m, s+as, s+100528, J)
h:
	if e < 1 {
		goto i
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	t = 100528
	u = at
	v = au
j:
	X = *(*int64)(unsafe.Add(a, uint32(v+t)))
	if X&-8796093022208 != -1618481116086272 {
		K = v
		goto k
	}
	av = Fn1837(m, base.I32_wrap_i64(X))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(av)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aQ
	Fn1834(m, r, u, c)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	K = aw
k:
	L = u + 1
	if e != L {
		t = t + 8
		u = L
		v = K
		goto j
	}
i:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(r)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aR = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	Fn721(m, b+80, b+48, 1062696, b+32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
l:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	ay = 2
	N = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[5]))))
	w = N * 12
	l = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	if uint32(az) <= uint32(l) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6]))) = l + O
	aA = *(*int32)(unsafe.Add(a, _consts[8]))
	aB = 7
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(l)>>4)))) = uint8(aB)
	n = l
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	o = aE + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(ay)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aD)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	P = n + 16
	Q = 2147483647
	if uint32(P) < uint32(Q) {
		goto o
	}
	R = Q
p:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = R
	a0 = *(*float64)(unsafe.Add(a, uint32(l0)))
	p = j + base.I32_trunc_sat_f64_u(a0)
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(aU)
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = ad
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aF)
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	if S != 0 {
		goto q
	}
	aG = 0
	aH = m.G0
	d = aH - 32
	m.G0 = d
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[13])))
	x = Fn1828(m, f, f)
	a = m.M
	T = f << 3
	if T == aG {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+aJ, y+100552, T)
r:
	if f < 1 {
		goto s
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	z = 100552
	A = aK
	B = aL
t:
	aa = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if aa&-8796093022208 != -1618481116086272 {
		U = B
		goto u
	}
	aM = Fn1837(m, base.I32_wrap_i64(aa))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aM)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
	aV = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aV
	Fn1834(m, x, A, d)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	U = aN
u:
	V = A + 1
	if f != V {
		z = z + 8
		A = V
		B = U
		goto t
	}
s:
	m.G0 = d + 32
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(x)
	aW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn721(m, b+80, b+16, 1062768, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
v:
	m.G0 = b + 2176
	return
a:
	return
c:
	al = Fn1760(m, E, 7)
	a = m.M
	h = al
	goto d
e:
	H = F
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(I)
	goto l
m:
	aC = Fn1760(m, O, 7)
	a = m.M
	n = aC
	goto n
o:
	R = P
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(S)
	goto v
}
func Fn63(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, l, n, o int32
	var p, q, e, c, f, g, r, s, d, t, u, v, w, h int64
	i = m.G0
	a = i - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(j-(a+240)) < 131073 {
		goto b
	}
	Fn390(m, a+240)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	p = *(*int64)(unsafe.Add(b, _consts[15]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = p
	q = *(*int64)(unsafe.Add(b, _consts[16]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = q
	Fn1867(m, a+224, a+112, 67584, 1253136)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 4678098719768313856
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	Fn471(m, a+208, a+96, a+80, a+64, a+48)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	t = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	Fn1159(m, a+128, a+32, a+16, a)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		h = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(b, uint32(l0))) = h
		m.G0 = a + 2288
		return
	}
a:
	return
}
func Fn64(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o int32
	var c, p, q, r, s, t, u, v, w, e, x, d, y, z, A, B int64
	var f int64
	var C float64
	g = m.G0
	b = g - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+176)) < 131073 {
		goto b
	}
	Fn390(m, b+176)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 28 {
		goto e
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn1101(m, b+160, b+48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	e = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	if e == 0 {
		goto d
	}
	if e != 7 {
		goto f
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.I32_trunc_sat_f64_u(C) == 0 {
		goto d
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn1159(m, b+128, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2224
	return
a:
	return
e:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn1867(m, b+144, b+96, 100800, 1285536)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	Fn1170(m, b+160, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn73(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I int64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+176)) < 131073 {
		goto b
	}
	Fn390(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn1867(m, b+144, b+96, 67488, 1074216)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	Fn1867(m, b+128, b+80, 69880, 1074288)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1159(m, b+112, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto f
}
func Fn74(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K int64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+192)) < 131073 {
		goto b
	}
	Fn390(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn1867(m, b+160, b+112, 67488, 1074720)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn1867(m, b+144, b+96, 69944, 1074792)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1166(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
f:
	m.G0 = b + 2240
	return
a:
	return
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto f
}
func Fn82(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, h, i, j, g, f, B, C, D, E, c, F, k int32
	var G, l, H, e, I, J, n, K, o, p, L, N, O, q, P, Q int32
	var R, r, S, s, T, d, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak int32
	var al, am, t, an, u, v, ao, ap, aq, ar, as, w int64
	var at, au, x float64
	y = m.G0
	b = y - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+128)) < 131073 {
		goto b
	}
	Fn390(m, b+128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[5]))))
	g = i * 12
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	if uint32(B) <= uint32(f) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))) = f + j
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = 37
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(f)>>4)))) = uint8(D)
	c = f
g:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(F+c))) = l1
	k = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	l = G + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(H+c)+4)) = 1
	e = h + c
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	J = 0
	n = *(*int32)(unsafe.Add(a, _consts[18]))
	if n == J {
		goto c
	}
	if uint32(c) < uint32(n) {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, _consts[20]))
	o = int32(uint32(c) >> 5)
	p = K + o&134217472 + o&224
	al = *(*int64)(unsafe.Add(a, uint32(p)))
	am = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if al&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(am^-1) == 0 {
		goto c
	}
h:
	L = *(*int32)(unsafe.Add(a, _consts[19]))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(c)>>9)))) = uint8(N)
c:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	q = h + O
	at = *(*float64)(unsafe.Add(a, uint32(q)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = at
	t = int64(*(*uint8)(unsafe.Add(a, uint32(q)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	an = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	Fn1867(m, b+96, b+48, 68688, 1169832)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto d
	}
	if u != 7 {
		goto i
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.I32_trunc_sat_f64_u(au) == 0 {
		goto d
	}
i:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[21]))
	r = Fn1738(m, Q, 6)
	a = m.M
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	s = r + S
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = R + 124
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(r)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	Fn1180(m, b+64, b+32, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(e)+8))
	w = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if w&127 != 67 {
		goto e
	}
	d = base.I32_trunc_sat_f64_u(x)
	U = *(*int32)(unsafe.Add(a, _consts[22]))
	if U != d {
		goto j
	}
	V = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = V
j:
	W = *(*int32)(unsafe.Add(a, _consts[24]))
	if W != d {
		goto k
	}
	X = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = X
k:
	Y = *(*int32)(unsafe.Add(a, _consts[26]))
	if Y != d {
		goto l
	}
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = Z
l:
	aa = *(*int32)(unsafe.Add(a, _consts[28]))
	if aa != d {
		goto m
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = ab
m:
	ac = *(*int32)(unsafe.Add(a, _consts[30]))
	if ac != d {
		goto n
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = ad
n:
	ae = *(*int32)(unsafe.Add(a, _consts[32]))
	if ae != d {
		goto o
	}
	af = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = af
o:
	ag = *(*int32)(unsafe.Add(a, _consts[34]))
	if ag != d {
		goto p
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = ah
p:
	ai = *(*int32)(unsafe.Add(a, _consts[36]))
	if ai != d {
		goto e
	}
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = aj
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2176
	return
a:
	return
f:
	E = Fn1760(m, j, 37)
	a = m.M
	c = E
	goto g
d:
	Fn1758(m, 42, 68032)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn86(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, l, c, n, o, p, q int32
	var r, s, d, t, u, v, w, x, y, z, e, f, A, B, g int64
	var C float64
	h = m.G0
	b = h - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+144)) < 131073 {
		goto b
	}
	Fn390(m, b+144)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	Fn1867(m, b+128, b+80, 82560, 1118064)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	C = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = C
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn1180(m, b+96, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	Fn1867(m, b+96, b+16, 82560, 1119072)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Fn1181(m, b+96, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
d:
	m.G0 = b + 2192
	return
a:
	return
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto d
}
func Fn88(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v int32
	var w, x float64
	var y, z, A, B, k, l, C, D, E, F, n int64
	o = m.G0
	b = o - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+80)) < 131073 {
		goto b
	}
	Fn390(m, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if y == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[38])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	x = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = x
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn1179(m, b+48, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto h
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
i:
	m.G0 = b + 2128
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(w)
	goto e
c:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	Fn525(m, b+48, b+32, 82544, 1095816)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto g
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto i
}
func Fn91(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, d, v, h, i, j, e, w, f, g, x, y int32
	var z, A, B, C, c, D, E, F, G int32
	var H, I, J float64
	var k, K, L, N, l, n, o, p, O, P, Q, R, S, T, U, V int64
	var q int64
	r = m.G0
	b = r - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+176)) < 131073 {
		goto c
	}
	Fn390(m, b+176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	d = u + l1
	H = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = H
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	Fn1867(m, b+144, b+80, 68192, 1147440)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	h = b + 64
	i = 68256
	j = 7
	l = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if l&-129 == 67 {
		goto d
	}
	c = 0
b:
	if c == 0 {
		goto e
	}
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	J = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = J
	if n == 0 {
		goto f
	}
	o = 4679423631279783936
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	O = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	Fn529(m, b+112, b+48, 68192, b+32, 1147512, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn529(m, b+112, b+16, 4392, b, 1147584, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto g
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
h:
	m.G0 = b + 2224
	return
a:
	return
f:
	Fn1758(m, 42, 67216)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = *(*float64)(unsafe.Add(a, uint32(h)))
	e = base.I32_trunc_sat_f64_u(I)
	if i == e {
		c = 1
		goto b
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = f + e
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x != j {
		goto i
	}
	if l == 195 {
		goto j
	}
	y = Fn1848(m, i, e, j)
	a = m.M
	c = y
	goto b
i:
	c = w
	goto b
j:
	z = *(*int32)(unsafe.Add(a, uint32(g+4)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	B = *(*int32)(unsafe.Add(a, uint32(g+7)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	c = base.B2i32(z == A) & base.B2i32(B == C)
	goto b
g:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto h
}
func Fn119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	h = m.G0
	b = h - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+160)) < 131073 {
		goto b
	}
	Fn390(m, b+160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	Fn1867(m, b+128, b+80, 67488, 1073424)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	Fn1867(m, b+112, b+64, 69808, 1073496)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn1170(m, b+96, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
f:
	m.G0 = b + 2208
	return
a:
	return
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto f
}
func Fn120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I int64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+176)) < 131073 {
		goto b
	}
	Fn390(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn1867(m, b+144, b+96, 67488, 1076664)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	Fn1867(m, b+128, b+80, 70128, 1076736)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1159(m, b+112, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto f
}
func Fn122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N int64
	h = m.G0
	b = h - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+208)) < 131073 {
		goto b
	}
	Fn390(m, b+208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn1867(m, b+176, b+128, 67488, 1084584)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	Fn1867(m, b+160, b+112, 71832, 1084656)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn1696(m, b+144, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	J = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
f:
	m.G0 = b + 2256
	return
a:
	return
d:
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto f
}
func Fn127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, d, v, h, i, j, e, w, f, g, x, y int32
	var z, A, B, C, c, D, E, F, G int32
	var H, I, J float64
	var k, K, L, N, l, n, o, p, O, P, Q, R, S, T, U, V int64
	var q int64
	r = m.G0
	b = r - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+176)) < 131073 {
		goto c
	}
	Fn390(m, b+176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	d = u + l1
	H = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = H
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	Fn1867(m, b+144, b+80, 68192, 1147656)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	h = b + 64
	i = 68256
	j = 7
	l = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if l&-129 == 67 {
		goto d
	}
	c = 0
b:
	if c == 0 {
		goto e
	}
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	J = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = J
	if n == 0 {
		goto f
	}
	o = 4679424730791411712
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	O = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	Fn529(m, b+112, b+48, 68192, b+32, 1147728, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn529(m, b+112, b+16, 68240, b, 1147800, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto g
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
h:
	m.G0 = b + 2224
	return
a:
	return
f:
	Fn1758(m, 42, 67216)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = *(*float64)(unsafe.Add(a, uint32(h)))
	e = base.I32_trunc_sat_f64_u(I)
	if i == e {
		c = 1
		goto b
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = f + e
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x != j {
		goto i
	}
	if l == 195 {
		goto j
	}
	y = Fn1848(m, i, e, j)
	a = m.M
	c = y
	goto b
i:
	c = w
	goto b
j:
	z = *(*int32)(unsafe.Add(a, uint32(g+4)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	B = *(*int32)(unsafe.Add(a, uint32(g+7)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	c = base.B2i32(z == A) & base.B2i32(B == C)
	goto b
g:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto h
}
func Fn136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, n, d, o, p, q, h, r, s, t, e, f int32
	var g int32
	var u, c, v, w, x, y, z, A, B, C, D, E, F, G, H, I int64
	var J, K float64
	i = m.G0
	b = i - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+192)) < 131073 {
		goto a
	}
	Fn390(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	d = n + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	J = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = J
	o = *(*int32)(unsafe.Add(a, _consts[21]))
	p = Fn1738(m, l, 6)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	h = p + q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 280
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn135(m, b+144, b+96, r, b+80, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	K = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(K) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	F = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 2240
	return
b:
	return
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto f
}
func Fn137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, p, d, q, h, r, i, s, t, u, e, f int32
	var g int32
	var v, w, j, c, x, y, z, A, B, C, D, E, F, G, H, I int64
	var J, K, L int64
	var N, O, P float64
	k = m.G0
	b = k - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+224)) < 131073 {
		goto a
	}
	Fn390(m, b+224)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	d = p + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	N = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = N
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	O = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = O
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	h = Fn1738(m, o, 6)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 282
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(h)
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn27(m, b+160, b+112, s, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	P = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(P) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	I = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
f:
	m.G0 = b + 2272
	return
b:
	return
d:
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto f
}
func Fn138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, n, d, o, p, q, h, r, s, t, e, f int32
	var g int32
	var u, c, v, w, x, y, z, A, B, C, D, E, F, G, H, I int64
	var J, K float64
	i = m.G0
	b = i - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+192)) < 131073 {
		goto a
	}
	Fn390(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	d = n + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	J = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = J
	o = *(*int32)(unsafe.Add(a, _consts[21]))
	p = Fn1738(m, l, 6)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	h = p + q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 280
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn135(m, b+144, b+96, r, b+80, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	K = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(K) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	F = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 2240
	return
b:
	return
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto f
}
func Fn140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var f, a, g, h, i, c, j, k, l int32
	var n, o float64
	var p, e, q, r, s, t, u, v, w, x, y, d, z, A, B, C int64
	var D, E int64
	f = m.G0
	a = f - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(g-(a+224)) < 131073 {
		goto b
	}
	Fn390(m, a+224)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	c = i + l1
	n = *(*float64)(unsafe.Add(b, uint32(c)+200))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = n
	p = int64(*(*uint8)(unsafe.Add(b, uint32(c)+240)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = p
	o = *(*float64)(unsafe.Add(b, uint32(c)+232))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = o
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+208)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	q = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = q
	Fn1867(m, a+176, a+128, 70112, 1253496)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = y
	Fn1166(m, a+160, a+112, a+96, a+80, a+64)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn1166(m, l0, a+48, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, v, w, x, i, j, h, e, y, z, A, B, c int32
	var C, k, f, l, D, E int32
	var d, n, o, F, G, H, I, p, J, K, L, g, q, N, O, P int64
	var Q, R int64
	var S, r float64
	s = m.G0
	b = s - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+208)) < 131073 {
		goto b
	}
	Fn390(m, b+208)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if n == d {
		goto d
	}
	if n != 7 {
		goto c
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto c
	}
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
e:
	m.G0 = b + 2256
	return
a:
	return
c:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn1160(m, b+192, b+112, b+96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[5]))))
	h = i * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	if uint32(y) <= uint32(e) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6]))) = e + j
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	A = 72
	*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(e)>>4)))) = uint8(A)
	c = e
g:
	C = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	l = c + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	base.MemoryFill(m, k+l, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(x+c))) = 0
	r = base.F64_convert_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = r
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	Fn611(m, b+160, b+80, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = r
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn1703(m, l0, b+48, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
f:
	B = Fn1760(m, j, 72)
	a = m.M
	c = B
	goto g
}
func Fn154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I int64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+176)) < 131073 {
		goto b
	}
	Fn390(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn1867(m, b+144, b+96, 67488, 1068744)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	Fn1867(m, b+128, b+80, 68936, 1068816)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1159(m, b+112, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto f
}
func Fn156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K int64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+192)) < 131073 {
		goto b
	}
	Fn390(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn1867(m, b+160, b+112, 67488, 1075800)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn1867(m, b+144, b+96, 70048, 1075872)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1166(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
f:
	m.G0 = b + 2240
	return
a:
	return
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto f
}
func Fn164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, g, c, d, r, e, f, s, h, i, j, t, u int32
	var v int32
	var w, x float64
	var y, z, A, B, k, l, C, D, E, F, n int64
	o = m.G0
	b = o - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+80)) < 131073 {
		goto b
	}
	Fn390(m, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if y == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[42])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + s
	i = f & 65535
	j = i << 3
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	x = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = x
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn1179(m, b+48, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto h
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
i:
	m.G0 = b + 2128
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(w)
	goto e
c:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	Fn525(m, b+48, b+32, 83064, 1095960)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto g
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto i
}
func Fn176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, p, d, q, h, r, i, s, t, u, e, f int32
	var g int32
	var v, w, j, c, x, y, z, A, B, C, D, E, F, G, H, I int64
	var J, K, L int64
	var N, O, P float64
	k = m.G0
	b = k - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+224)) < 131073 {
		goto a
	}
	Fn390(m, b+224)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	d = p + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	N = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = N
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	O = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = O
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	h = Fn1738(m, o, 6)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 282
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(h)
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn27(m, b+160, b+112, s, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	P = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(P) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	I = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
f:
	m.G0 = b + 2272
	return
b:
	return
d:
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto f
}
func Fn208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, H, I, p, J, q, r, i, f, K, L, N, O int32
	var g, P, Q, h, s, t, u, v, d, R, S, w, T, U, c, V int32
	var e, j, x, k, W, X, Y, l, n, o, Z, aa, y, z, ab int32
	var A, ac, ad, ae, B, C, af, D, ag, ah, ai, aj, ak int64
	var al, am, an float64
	E = m.G0
	b = E - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+96)) < 131073 {
		goto b
	}
	Fn390(m, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H != 7 {
		goto c
	}
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(al) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 2144
	return
a:
	return
c:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	Fn1867(m, b+64, b+32, 94000, 1202952)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+64))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+72))
	p = b + 80
	J = 2
	q = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[5]))))
	i = q * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	K = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	if uint32(K) <= uint32(f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6]))) = f + r
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	N = 7
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(f)>>4)))) = uint8(N)
	g = f
f:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(g)
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Q + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(J)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(P)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	s = g + 16
	t = 2147483647
	if uint32(s) < uint32(t) {
		goto g
	}
	u = t
h:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+80))
	d = v + base.I32_trunc_sat_f64_u(an)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ae)
	R = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4681417045860941824
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = am
	S = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(S)
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[43])))
	if w != 0 {
		goto i
	}
	T = 0
	U = m.G0
	c = U - 32
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[44])))
	j = Fn1828(m, e, e)
	a = m.M
	x = e << 3
	if x == T {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(k+j)+4))
	base.MemoryCopy(m, k+W, k+97288, x)
j:
	if e < 1 {
		goto k
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	l = 97288
	n = X
	o = Y
l:
	B = *(*int64)(unsafe.Add(a, uint32(o+l)))
	if B&-8796093022208 != -1618481116086272 {
		y = o
		goto m
	}
	Z = Fn1837(m, base.I32_wrap_i64(B))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(Z)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	af = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = af
	Fn1834(m, j, n, c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	y = aa
m:
	z = n + 1
	if e != z {
		l = l + 8
		n = z
		o = y
		goto l
	}
k:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(j)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	ag = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	Fn721(m, b+64, b+16, 1059672, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
n:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto d
e:
	O = Fn1760(m, r, 7)
	a = m.M
	g = O
	goto f
g:
	u = s
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(w)
	goto n
}
func Fn227(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, d, p, e, q, f, r, g, s int32
	var c, t, u, h, v, i, w, x, y, z, A int64
	var B, C float64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn390(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	Fn835(m, b+160, b+80, b+64, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if h == 0 {
		goto d
	}
	if h != 7 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.I32_trunc_sat_f64_u(B) != 0 {
		goto c
	}
d:
	Fn1758(m, 42, 68032)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	d = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	e = p + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	C = *(*float64)(unsafe.Add(a, uint32(e)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = C
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	f = Fn1738(m, d, 6)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	g = f + r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 144
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(f)
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn1171(m, l0, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = b + 2224
	return
}
func Fn248(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, o int32
	var c, p, q, d, r, s, e, f, t, u, v, w, g int64
	var h float64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+128)) < 131073 {
		goto b
	}
	Fn390(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn1867(m, b+96, b+64, 91168, 1136352)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+96))
	d = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l1))) = h
	if base.I32_wrap_i64(d) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		goto d
	}
c:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	Fn1867(m, b+112, b+48, 91200, 1136424)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	f = 4681004729000525824
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	Fn1159(m, b+96, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2176
	return
a:
	return
}
func Fn259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var w, b, x, y, h, i, j, f, d, z, A, B, C, c, D, k int32
	var E, l, F, g, G, n, H, o, p, I, J, K, q, L, N, r int32
	var O, s, P, Q int32
	var R, S float64
	var t, T, U, V, u, e, W, X, Y, Z, aa, ab, ac, ad, ae, v int64
	w = m.G0
	b = w - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+144)) < 131073 {
		goto b
	}
	Fn390(m, b+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[5]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	if uint32(z) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6]))) = d + j
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = 37
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(B)
	c = d
e:
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(D+c))) = l1
	k = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	l = E + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(F+c)+4)) = 1
	g = h + c
	R = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = R
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto a
	}
	G = 0
	n = *(*int32)(unsafe.Add(a, _consts[18]))
	if n == G {
		goto a
	}
	if uint32(c) < uint32(n) {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[20]))
	o = int32(uint32(c) >> 5)
	p = H + o&134217472 + o&224
	T = *(*int64)(unsafe.Add(a, uint32(p)))
	U = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if T&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(U^-1) == 0 {
		goto a
	}
f:
	I = *(*int32)(unsafe.Add(a, _consts[19]))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(c)>>9)))) = uint8(J)
a:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	q = h + K
	V = int64(*(*uint8)(unsafe.Add(a, uint32(q)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	S = *(*float64)(unsafe.Add(a, uint32(q)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = S
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[21]))
	r = Fn1738(m, L, 6)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	s = r + O
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 39
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(r)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	W = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	aa = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn1696(m, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto g
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
h:
	m.G0 = b + 2192
	return
c:
	return
d:
	C = Fn1760(m, j, 37)
	a = m.M
	c = C
	goto e
g:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto h
}
func Fn261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N int64
	h = m.G0
	b = h - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+208)) < 131073 {
		goto b
	}
	Fn390(m, b+208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn1867(m, b+176, b+128, 67488, 1073784)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	Fn1867(m, b+160, b+112, 69840, 1073856)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn1696(m, b+144, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	J = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
f:
	m.G0 = b + 2256
	return
a:
	return
d:
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto f
}
func Fn262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K int64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+192)) < 131073 {
		goto b
	}
	Fn390(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn1867(m, b+160, b+112, 67488, 1076016)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn1867(m, b+144, b+96, 70072, 1076088)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1166(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
f:
	m.G0 = b + 2240
	return
a:
	return
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto f
}
func Fn263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K int64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+192)) < 131073 {
		goto b
	}
	Fn390(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn1867(m, b+160, b+112, 67488, 1076232)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn1867(m, b+144, b+96, 70088, 1076304)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1166(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
f:
	m.G0 = b + 2240
	return
a:
	return
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto f
}
func Fn280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, p, d, q, h, r, i, s, t, u, e, f int32
	var g int32
	var v, w, j, c, x, y, z, A, B, C, D, E, F, G, H, I int64
	var J, K, L int64
	var N, O, P float64
	k = m.G0
	b = k - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+224)) < 131073 {
		goto a
	}
	Fn390(m, b+224)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	d = p + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	N = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = N
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	O = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = O
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	h = Fn1738(m, o, 6)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 282
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(h)
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn27(m, b+160, b+112, s, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	P = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(P) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	I = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
f:
	m.G0 = b + 2272
	return
b:
	return
d:
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto f
}
func Fn290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, q, i, r, N, O, s, t, j, f, P, Q int32
	var R, S, g, T, U, h, u, v, w, c, x, y, V, z, W, X int32
	var d, Y, e, k, A, l, Z, aa, ab, n, o, p, ac, ad, B, C int32
	var ae int32
	var af, ag, ah, ai, aj, D, E, ak, F, al, am, an int64
	var G, ao, ap, aq, ar, as, H float64
	I = m.G0
	b = I - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+80)) < 131073 {
		goto b
	}
	Fn390(m, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	Fn1867(m, b+64, b+32, 68096, 1065936)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = *(*float64)(unsafe.Add(a, uint32(b)+64))
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	r = i + l1
	ao = *(*float64)(unsafe.Add(a, uint32(r)+56))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+64)))
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	aq = *(*float64)(unsafe.Add(a, uint32(l3)))
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	O = 5
	s = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[5]))))
	j = s * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if uint32(P) <= uint32(f) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = f + t
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	R = 7
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(f)>>4)))) = uint8(R)
	g = f
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	h = U + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(O)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(T)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	u = g + 16
	v = 2147483647
	if uint32(u) < uint32(v) {
		goto e
	}
	w = v
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	as = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = i + base.I32_trunc_sat_f64_u(as)
	x = q | base.I32_trunc_sat_f64_u(G)
	if x != 0 {
		goto g
	}
	y = 7
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ar
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ao
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aq
	if x != 0 {
		goto i
	}
	H = float64(0)
j:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = H
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = ap
	V = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(V)
	z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	if z != 0 {
		goto k
	}
	W = 0
	X = m.G0
	d = X - 32
	m.G0 = d
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[47])))
	k = Fn1828(m, e, e)
	a = m.M
	A = e << 3
	if A == W {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(l+k)+4))
	base.MemoryCopy(m, l+Z, l+68128, A)
l:
	if e < 1 {
		goto m
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	n = 68128
	o = aa
	p = ab
n:
	D = *(*int64)(unsafe.Add(a, uint32(p+n)))
	if D&-8796093022208 != -1618481116086272 {
		B = p
		goto o
	}
	ac = Fn1837(m, base.I32_wrap_i64(D))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(ac)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	ak = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = ak
	Fn1834(m, k, o, d)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	B = ad
o:
	C = o + 1
	if e != C {
		n = n + 8
		o = C
		p = B
		goto n
	}
m:
	m.G0 = d + 32
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(k)
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn721(m, b+64, b+16, 1052760, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
p:
	m.G0 = b + 2128
	return
a:
	return
c:
	S = Fn1760(m, t, 7)
	a = m.M
	g = S
	goto d
e:
	w = u
	goto f
g:
	y = q
	goto h
i:
	H = G
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
	goto p
}
func Fn298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, w, k, l, n, g, e, x, y, z, A, c, B, o int32
	var C, p, D, d, E, F, q, G, H, r, I, s, J, K, h, i int32
	var j int32
	var L, t, f, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa int64
	var ab, ac, ad float64
	u = m.G0
	b = u - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+160)) < 131073 {
		goto a
	}
	Fn390(m, b+160)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[5]))))
	g = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	if uint32(x) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))) = e + n
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = 37
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(e)>>4)))) = uint8(z)
	c = e
e:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(B+c))) = l1
	o = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	p = C + c + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(o)
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(D+c)+4)) = 1
	d = k + c
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	q = k + F
	L = int64(*(*uint8)(unsafe.Add(a, uint32(q)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	ab = *(*float64)(unsafe.Add(a, uint32(q)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ab
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	r = Fn1738(m, G, 6)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	s = r + I
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 41
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(r)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	N = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	R = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	Fn1166(m, b+144, b+80, b+64, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	ac = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ac
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto f
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto c
	}
	if i&2147483519 == 67 {
		goto c
	}
	ad = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ad) != 0) != 0 {
		j = h
		goto g
	}
c:
	j = b
g:
	X = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
h:
	m.G0 = b + 2208
	return
b:
	return
d:
	A = Fn1760(m, n, 37)
	a = m.M
	c = A
	goto e
f:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto h
}
func Fn303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N int64
	h = m.G0
	b = h - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+208)) < 131073 {
		goto b
	}
	Fn390(m, b+208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn1867(m, b+176, b+128, 67488, 1075368)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	Fn1867(m, b+160, b+112, 70000, 1075440)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn1696(m, b+144, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	J = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
f:
	m.G0 = b + 2256
	return
a:
	return
d:
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto f
}
func Fn304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K int64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+192)) < 131073 {
		goto b
	}
	Fn390(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn1867(m, b+160, b+112, 67488, 1075584)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn1867(m, b+144, b+96, 70024, 1075656)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1166(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
f:
	m.G0 = b + 2240
	return
a:
	return
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto f
}
func Fn305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N int64
	h = m.G0
	b = h - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+208)) < 131073 {
		goto b
	}
	Fn390(m, b+208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn1867(m, b+176, b+128, 67488, 1077096)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	Fn1867(m, b+160, b+112, 70160, 1077168)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn1696(m, b+144, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	J = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
f:
	m.G0 = b + 2256
	return
a:
	return
d:
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto f
}
func Fn308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	h = m.G0
	b = h - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+160)) < 131073 {
		goto b
	}
	Fn390(m, b+160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	Fn1867(m, b+128, b+80, 67488, 1084800)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	Fn1867(m, b+112, b+64, 71872, 1084872)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn1170(m, b+96, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
f:
	m.G0 = b + 2208
	return
a:
	return
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto f
}
func Fn309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, A, i, j, h, e, B, C, D, E, c, F, k int32
	var G, l, H, I, n, J, o, K, p, d, L, q, N, r, s, O int32
	var P, Q, R, t, S, T, U, V int32
	var W, X, f, u, Y, g, Z, aa, v, ab, ac, ad, ae, af, w int64
	var ag, ah float64
	x = m.G0
	b = x - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+192)) < 131073 {
		goto b
	}
	Fn390(m, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, _consts[21]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[5]))))
	h = i * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	if uint32(B) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6]))) = e + j
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = 37
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(e)>>4)))) = uint8(D)
	c = e
e:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(F+c))) = l1
	k = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	l = G + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(H+c)+4)) = 1
	I = 0
	n = Fn1738(m, I, 6)
	a = m.M
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	o = n + J
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 97
	K = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + p
	L = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_convert_i32_u(n)
	q = *(*int32)(unsafe.Add(a, _consts[18]))
	if q == K {
		goto c
	}
	if uint32(c) < uint32(q) {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, _consts[20]))
	r = int32(uint32(c) >> 5)
	s = N + r&134217472 + r&224
	W = *(*int64)(unsafe.Add(a, uint32(s)))
	X = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if W&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(X^-1) == 0 {
		goto c
	}
f:
	O = *(*int32)(unsafe.Add(a, _consts[19]))
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(c)>>9)))) = uint8(P)
c:
	ag = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ag
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn1170(m, b+160, b+80, b+64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	t = p + R
	ah = *(*float64)(unsafe.Add(a, uint32(t)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ah
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	v = int64(*(*uint8)(unsafe.Add(a, uint32(t)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	ab = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	Fn1170(m, b+144, b+48, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if T != 0 {
		goto g
	}
	Fn1758(m, 42, 67216)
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
d:
	E = Fn1760(m, j, 37)
	a = m.M
	c = E
	goto e
g:
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn529(m, b+96, b+16, 66616, b, 1085376, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2240
	return
}
func Fn315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, p, e, F, G, c, q, h, H, I, J, r, s int32
	var t, u, i, K, j, k, L, N, f, O, P, l, n, o int32
	var v, Q, R, w, d, x, y, S, T, U, V, W, z, X, Y, Z int64
	var aa, g, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, A, B, as float64
	C = m.G0
	b = C - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+160)) < 131073 {
		goto c
	}
	Fn390(m, b+160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
c:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	p = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if p != 33 {
		goto g
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	e = b + 128
	F = 0
	G = m.G0
	c = G - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = *(*float64)(unsafe.Add(a, uint32(b+96)))
	h = q + base.I32_trunc_sat_f64_u(ap)
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if H == F {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if I != 0 {
		goto i
	}
h:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
a:
	y = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	S = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	r = base.I32_wrap_i64(y)
	if r == 33 {
		goto j
	}
	if r != 6 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
e:
	m.G0 = c + 48
	V = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	s = b + 80
	t = 7648
	u = 8
	z = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if z&-129 == 67 {
		goto l
	}
	f = 0
b:
	B = base.F64_convert_i32_s(f)
m:
	if base.F64_eq(B, float64(0)) != 0 {
		goto n
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn1159(m, b+144, b+64, b+48, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		goto p
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	l = b + 16
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n < 6 {
		goto f
	}
	if n&2147483519 == 67 {
		goto f
	}
	as = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(as) != 0) != 0 {
		o = l
		goto q
	}
f:
	o = b
q:
	al = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
r:
	m.G0 = b + 2208
	return
d:
	return
g:
	if p == 6 {
		goto s
	}
	A = float64(0)
t:
	B = A
	goto m
i:
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = *(*int64)(unsafe.Add(a, uint32(q+J)))
	if d == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = x
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		Fn1739(m, c+32, d)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto e
j:
	T = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = U
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	aq = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aq))
	goto e
l:
	ar = *(*float64)(unsafe.Add(a, uint32(s)))
	i = base.I32_trunc_sat_f64_u(ar)
	if t == i {
		f = 1
		goto b
	}
	K = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = j + i
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if L != u {
		goto u
	}
	if z == 195 {
		goto v
	}
	N = Fn1848(m, t, i, u)
	a = m.M
	f = N
	goto b
u:
	f = K
	goto b
v:
	X = *(*int64)(unsafe.Add(a, uint32(k+4)))
	Y = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	Z = *(*int64)(unsafe.Add(a, uint32(k+4)))
	aa = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	f = base.B2i32(X == Y) & base.B2i32(Z == aa)
	goto b
s:
	A = float64(1)
	goto t
n:
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	goto o
p:
	an = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto r
}
func Fn321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var f, a, g, h, i, c, j, k, l int32
	var n, o float64
	var p, e, q, r, s, t, u, v, w, d, x, y, z, A, B, C int64
	f = m.G0
	a = f - 2256
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(g-(a+208)) < 131073 {
		goto b
	}
	Fn390(m, a+208)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	c = i + l1
	n = *(*float64)(unsafe.Add(b, uint32(c)+200))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = n
	p = int64(*(*uint8)(unsafe.Add(b, uint32(c)+240)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = p
	o = *(*float64)(unsafe.Add(b, uint32(c)+232))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = o
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+208)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	q = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = q
	Fn1867(m, a+160, a+112, 70144, 1253424)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = w
	Fn1159(m, a+144, a+96, a+80, a+64)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	x = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = B
	C = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	Fn1166(m, l0, a+48, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K int64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+192)) < 131073 {
		goto b
	}
	Fn390(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn1867(m, b+160, b+112, 67488, 1074000)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn1867(m, b+144, b+96, 69864, 1074072)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1166(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
f:
	m.G0 = b + 2240
	return
a:
	return
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto f
}
func Fn330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I int64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+176)) < 131073 {
		goto b
	}
	Fn390(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn1867(m, b+144, b+96, 67488, 1074936)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	Fn1867(m, b+128, b+80, 69960, 1075008)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1159(m, b+112, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto f
}
func Fn331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	h = m.G0
	b = h - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+160)) < 131073 {
		goto b
	}
	Fn390(m, b+160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	Fn1867(m, b+128, b+80, 67488, 1077312)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	Fn1867(m, b+112, b+64, 70184, 1077384)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn1170(m, b+96, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
f:
	m.G0 = b + 2208
	return
a:
	return
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto f
}
func Fn332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, i, t, K, u, L, v, w, j, f, N, O, P int32
	var Q, g, R, S, h, x, y, z, d, T, A, U, V, c, W, e int32
	var k, B, l, X, Y, Z, n, o, p, aa, ab, C, D, ac, ad, q int32
	var r, s int32
	var ae, af, ag, ah float64
	var ai, E, F, aj, G, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	H = m.G0
	b = H - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+112)) < 131073 {
		goto a
	}
	Fn390(m, b+112)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	t = i + l1
	ae = *(*float64)(unsafe.Add(a, uint32(t)+56))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+64)))
	af = *(*float64)(unsafe.Add(a, uint32(l4)))
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	u = b + 96
	L = 2
	v = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[5]))))
	j = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if uint32(N) <= uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = f + w
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	P = 7
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(f)>>4)))) = uint8(P)
	g = f
e:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(g)
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	h = S + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(L)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(R)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	x = g + 16
	y = 2147483647
	if uint32(x) < uint32(y) {
		goto f
	}
	z = y
g:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	ag = *(*float64)(unsafe.Add(a, uint32(b)+96))
	d = i + base.I32_trunc_sat_f64_u(ag)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ai)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = af
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ae
	T = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(T)
	A = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	if A != 0 {
		goto h
	}
	U = 0
	V = m.G0
	c = V - 32
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[50])))
	k = Fn1828(m, e, e)
	a = m.M
	B = e << 3
	if B == U {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, uint32(l+k)+4))
	base.MemoryCopy(m, l+X, l+70984, B)
i:
	if e < 1 {
		goto j
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	n = 70984
	o = Y
	p = Z
k:
	E = *(*int64)(unsafe.Add(a, uint32(p+n)))
	if E&-8796093022208 != -1618481116086272 {
		C = p
		goto l
	}
	aa = Fn1837(m, base.I32_wrap_i64(E))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(aa)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	aj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	Fn1834(m, k, o, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	C = ab
l:
	D = o + 1
	if e != D {
		n = n + 8
		o = D
		p = C
		goto k
	}
j:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(k)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	ak = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	Fn721(m, b+64, b+48, 1054200, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto n
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	q = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto c
	}
	if r&2147483519 == 67 {
		goto c
	}
	ah = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ah) != 0) != 0 {
		s = q
		goto o
	}
c:
	s = b
o:
	ar = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
p:
	m.G0 = b + 2160
	return
b:
	return
d:
	Q = Fn1760(m, w, 7)
	a = m.M
	g = Q
	goto e
f:
	z = x
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(A)
	goto m
n:
	at = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto p
}
func Fn337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, o, p, q, c, e, r, s, t, f, u, g, h, v, w int32
	var x int32
	var d, y, z, A, B, C, D, E, F, i, G, H, I, J, j int64
	var k, l, K float64
	n = m.G0
	b = n - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+96)) < 131073 {
		goto c
	}
	Fn390(m, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
c:
	d = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if d == 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(l4)))
	if d != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		goto a
	}
e:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	c = q + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = l
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(e)
	if e&127 != 67 {
		goto f
	}
	if d&4294967167 != 67 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn1843(m, b+64, b+16, b)
	a = m.M
g:
	K = *(*float64)(unsafe.Add(a, uint32(b)+64))
	i = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = K
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto a
	}
	t = 0
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	if f == t {
		goto a
	}
	if uint32(l1) < uint32(f) {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, _consts[20]))
	g = int32(uint32(l1) >> 5)
	h = u + g&134217472 + g&224
	G = *(*int64)(unsafe.Add(a, uint32(h)))
	H = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if G&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(H^-1) == 0 {
		goto a
	}
h:
	v = *(*int32)(unsafe.Add(a, _consts[19]))
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(v+int32(uint32(l1)>>9)))) = uint8(w)
a:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto i
	}
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
j:
	m.G0 = b + 2144
	return
d:
	return
b:
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	Fn845(m, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	goto g
f:
	if d != 1 {
		goto b
	}
	if e != 1 {
		goto b
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(k, l)
	goto a
i:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto j
}
func Fn344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, k, l, n, f, d, C, D, E, F, c, G, o int32
	var H, p, I, g, J, q, K, r, s, L, N, O, t, P, Q, u int32
	var R, v, S, T, h, i, j int32
	var w, x, U, V, W, y, e, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj int64
	var ak, al, am float64
	z = m.G0
	b = z - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+160)) < 131073 {
		goto b
	}
	Fn390(m, b+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
b:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[5]))))
	f = l * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	if uint32(C) <= uint32(d) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6]))) = d + n
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = 37
	*(*uint8)(unsafe.Add(a, uint32(D+int32(uint32(d)>>4)))) = uint8(E)
	c = d
f:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(G+c))) = l1
	o = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	p = H + c + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(o)
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(I+c)+4)) = 1
	g = k + c
	ak = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = ak
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto a
	}
	J = 0
	q = *(*int32)(unsafe.Add(a, _consts[18]))
	if q == J {
		goto a
	}
	if uint32(c) < uint32(q) {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[20]))
	r = int32(uint32(c) >> 5)
	s = K + r&134217472 + r&224
	U = *(*int64)(unsafe.Add(a, uint32(s)))
	V = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if U&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(V^-1) == 0 {
		goto a
	}
g:
	L = *(*int32)(unsafe.Add(a, _consts[19]))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(c)>>9)))) = uint8(N)
a:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	t = k + O
	W = int64(*(*uint8)(unsafe.Add(a, uint32(t)+1472)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	al = *(*float64)(unsafe.Add(a, uint32(t)+1464))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = al
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[21]))
	u = Fn1738(m, P, 6)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	v = u + R
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 221
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(u)
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	Fn1166(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto h
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto d
	}
	if i&2147483519 == 67 {
		goto d
	}
	am = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(am) != 0) != 0 {
		j = h
		goto i
	}
d:
	j = b
i:
	ag = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
j:
	m.G0 = b + 2208
	return
c:
	return
e:
	F = Fn1760(m, n, 37)
	a = m.M
	c = F
	goto f
h:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto j
}
func Fn369(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, c, d, t, l, n, b, u, e, v, o, h, w, x, y, z int32
	var i, f, W, g, X, A, B, Y, C, Z, D, E, aa, F, ab, G int32
	var H, ac, I, ad, p, J, j, K, L, ae, N, af, O int32
	var k, P, Q, R, q, r, ag, s, S, T, U int64
	V = m.G0
	c = V - 16
	m.G0 = c
	d = l1 - l0
	if uint32(d) <= 7 {
		goto a
	}
	t = 1
	l = int32(uint32(d)>>(uint(t)%32))&2147483646 + l0
	n = l + -1
	if uint32(l+t) < uint32(n) {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = 1
	P = 0
	Q = base.I64_extend_i32_u(d)
	e = (64 - base.I32_wrap_i64(base.I64_clz(Q+-1))) & 65535
	if e <= 63 {
		goto c
	}
	q = 0
	r = k << (uint(base.I64_extend_i32_u(e)) % 64)
b:
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	if b == 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(c)))
	v = b & 3
	o = n
	s = Q
	h = u + b*n
d:
	w = 0
	S = s<<13 ^ s
	T = int64(uint64(S)>>7) ^ S
	U = T<<17 ^ T
	x = base.I32_wrap_i64(U & (ag + 4294967295))
	if uint32(x) < uint32(d) {
		goto e
	}
	y = d
f:
	z = u + (l0+x-y)*b
	if uint32(b) < 4 {
		J = w
		goto g
	}
	i = 0
h:
	f = h + i
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = z + i
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(W)
	A = 1
	B = f + A
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = g + A
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(Y)
	D = 2
	E = f + D
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	F = g + D
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aa)
	G = 3
	H = f + G
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = g + G
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ac)
	p = i + 4
	if b&-4 != p {
		i = p
		goto h
	}
	if v == 0 {
		goto i
	}
	J = p
g:
	j = J
	K = v
j:
	L = h + j
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = z + j
	af = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ae)
	O = K + -1
	if O != 0 {
		j = j + 1
		K = O
		goto j
	}
i:
	if base.B2i32(uint32(l) < uint32(o)) == 0 {
		o = o + 1
		s = U
		h = h + b
		goto d
	}
a:
	m.G0 = c + 16
	return
c:
	if e == 0 {
		q = k
		r = P
		goto b
	}
	R = base.I64_extend_i32_u(e)
	q = k << (uint(R) % 64)
	r = int64(uint64(k)>>(uint(base.I64_extend_i32_u(0-e))%64)) | P<<(uint(R)%64)
	goto b
e:
	y = w
	goto f
}
func Fn375(m *base.Module, l0 float64, l1 float64) float64 {
	var n, i, j, q, a, b, o, g, k, y, c, r, z, s, A, B float64
	var p, h, l, C, d, t, D, u, E, F, G, e, v, H, w, I float64
	var J, f float64
	var x int32
	n = math.Float64frombits(uint64(0x7ff0000000000000))
	i = base.F64_abs(l0)
	if base.F64_eq(i, n) != 0 {
		f = n
		goto a
	}
	j = base.F64_abs(l1)
	if base.F64_eq(j, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		f = n
		goto a
	}
	q = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_ne(l0, l0) != 0 {
		f = q
		goto a
	}
	if base.F64_ne(l1, l1) != 0 {
		f = q
		goto a
	}
	x = base.F64_gt(j, i)
	if x != 0 {
		goto b
	}
	a = i
c:
	if x != 0 {
		goto d
	}
	b = j
e:
	if base.F64_eq(b, float64(0)) != 0 {
		f = a
		goto a
	}
	if base.F64_eq(base.F64_sub(a, b), a) != 0 {
		f = a
		goto a
	}
	if base.F64_gt(a, float64(9.480751908109176e+153)) == 0 {
		goto f
	}
	o = float64(4.6841138145405905e-170)
	g = base.F64_mul(a, o)
	k = base.F64_mul(b, o)
	y = Fn358(m, g, g, base.F64_mul(k, k))
	c = base.F64_sqrt(y)
	r = base.F64_mul(c, c)
	z = Fn358(m, c, c, base.F64_neg(r))
	s = base.F64_mul(g, g)
	A = Fn358(m, base.F64_neg(k), k, base.F64_sub(r, s))
	B = Fn358(m, g, g, base.F64_neg(s))
	return base.F64_div(base.F64_sub(c, base.F64_div(base.F64_sub(base.F64_add(z, A), B), base.F64_add(c, c))), o)
a:
	return f
b:
	a = j
	goto c
d:
	b = i
	goto e
f:
	if base.F64_lt(b, float64(1.4916681462400413e-154)) != 0 {
		p = float64(4.6841138145405905e-170)
		h = base.F64_div(a, p)
		l = base.F64_div(b, p)
		C = Fn358(m, h, h, base.F64_mul(l, l))
		d = base.F64_sqrt(C)
		t = base.F64_mul(d, d)
		D = Fn358(m, d, d, base.F64_neg(t))
		u = base.F64_mul(h, h)
		E = Fn358(m, base.F64_neg(l), l, base.F64_sub(t, u))
		F = Fn358(m, h, h, base.F64_neg(u))
		return base.F64_mul(base.F64_sub(d, base.F64_div(base.F64_sub(base.F64_add(D, E), F), base.F64_add(d, d))), p)
	}
	G = Fn358(m, a, a, base.F64_mul(b, b))
	e = base.F64_sqrt(G)
	v = base.F64_mul(e, e)
	H = Fn358(m, e, e, base.F64_neg(v))
	w = base.F64_mul(a, a)
	I = Fn358(m, base.F64_neg(b), b, base.F64_sub(v, w))
	J = Fn358(m, a, a, base.F64_neg(w))
	f = base.F64_sub(e, base.F64_div(base.F64_sub(base.F64_add(H, I), J), base.F64_add(e, e)))
	goto a
}
func Fn384(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, d, n, o, p, q, r, s, e, z, t, u, f, b int32
	var g, A, h, v, i, B, w, x, j, y int32
	k = l0 + 4
	if uint32(k) < uint32(l0) {
		goto a
	}
	c = k
b:
	l = int32(1) << (uint(l1) % 32)
	if uint32(l) < uint32(c) {
		goto c
	}
	d = l
d:
	n = base.I32_clz(d + -1)
	if n != 0 {
		goto e
	}
	y = 0
f:
	return y
e:
	o = 32 - n
	p = o&65535 + -3
	if uint32(p) < 13 {
		goto g
	}
	q = 32 - base.I32_clz(int32(uint32(d+65539)>>16)+-1)
	r = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(q)&65535) % 64))
	s = q & 65535 << 2
	e = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
	if e == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(r<<16+e+-4)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53]))) = z
	return e
a:
	c = -1
	goto b
c:
	d = c
	goto d
g:
	f = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(o)&65535) % 64))
	b = p << 2
	g = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if g == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(f+g+-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = A
	return g
h:
	t = base.MemoryGrow(m, r)
	a = m.M
	if t == -1 {
		goto j
	}
	u = t << 16
k:
	return u
j:
	u = 0
	goto k
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if h&65535 != 0 {
		goto l
	}
	v = 0
	i = *(*int32)(unsafe.Add(a, _consts[53]))
	if i == v {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, _consts[53])) = B
	j = i
n:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = j + f
	return j
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = h + f
	return h
m:
	w = 1
	x = base.MemoryGrow(m, w)
	a = m.M
	if uint32(x+w) < 2 {
		y = v
		goto f
	}
	j = x << 16
	goto n
}
func Fn402(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, w, g, x, h, y, i, z, A, B, C, c int32
	var D, j, E, F int32
	var G, H, I, J, K, L, N, O, k, d, P, Q, R, l, e, S int64
	var n int64
	var T, o, p, q, r, f float64
	s = m.G0
	b = s - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+176)) < 131073 {
		goto d
	}
	Fn390(m, b+176)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	Fn789(m, b+160, b+96, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+160))
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	Fn1034(m, b+144, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	g = 0
	x = *(*int32)(unsafe.Add(a, _consts[57]))
	h = Fn1738(m, g, 6)
	a = m.M
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i))) = x + 20
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(h)
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	Fn593(m, b+128, b+48, b+32, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(l+-1) {
		goto f
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+128))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto b
	}
e:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2224
	return
a:
	return
b:
	D = *(*int32)(unsafe.Add(a, _consts[58]))
	j = D + base.I32_trunc_sat_f64_u(T)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	F = E & 254
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(F)
	goto e
f:
	if l == 0 {
		goto b
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	S = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	if e != 1 {
		goto g
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)))
	r = float64(0)
	c = base.F64_gt(q, r) | base.F64_lt(q, r)
c:
	if c != 0 {
		goto e
	}
	goto b
g:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if e&-129 == 67 {
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[1]))
		C = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(f))))
		c = base.B2i32(C != A)
		goto c
	}
	if e == 4 {
		c = base.F64_ne(f, float64(0))
		goto c
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(f) != 0)
	goto c
}
func Fn408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, v, k, l, n, o, g, d, w, x, y, z, c int32
	var A, p, e, q, B, C, D, h, i, j int32
	var E, F, G, r, H, I, J, K, L, f, N, O, P, Q, R, S int64
	var T, U, V, W, X, Y int64
	var Z, aa float64
	s = m.G0
	b = s - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+224)) < 131073 {
		goto b
	}
	Fn390(m, b+224)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = 0
	E = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	F = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = k + l1
	G = int64(*(*uint8)(unsafe.Add(a, uint32(l)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	Z = *(*float64)(unsafe.Add(a, uint32(l)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = Z
	n = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[5]))))
	g = n * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	w = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	if uint32(w) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))) = d + o
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = 72
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(d)>>4)))) = uint8(y)
	c = d
e:
	A = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	e = p + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	q = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	base.MemoryFill(m, p+q, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(k+c))) = 0
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(c)
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	Fn954(m, b+160, b+112, b+96, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	Fn1159(m, b+144, b+64, b+48, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto c
	}
	if i&2147483519 == 67 {
		goto c
	}
	aa = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aa) != 0) != 0 {
		j = h
		goto g
	}
c:
	j = b
g:
	V = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
h:
	m.G0 = b + 2272
	return
a:
	return
d:
	z = Fn1760(m, o, 72)
	a = m.M
	c = z
	goto e
f:
	X = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto h
}
func Fn409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, b, K, L, N, O, l, n, g, e, P, Q, R, S, c, T int32
	var f, o, p, U, q, V, r, h, W, X, s, Y, d, Z, t, aa int32
	var u, v, ab, ac, ad, w, ae, x, y, af, ag, ah, z, ai, A, B int32
	var aj, ak, al, am, C, an, D, ao, i, j, k int32
	var E, F, G, ap, aq, H, ar, as, I, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC int64
	var aD, aE, aF, aG float64
	J = m.G0
	b = J - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+48)) < 131073 {
		goto d
	}
	Fn390(m, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto f
	}
d:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[5]))))
	g = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	if uint32(P) <= uint32(e) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))) = e + n
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	R = 37
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(e)>>4)))) = uint8(R)
	c = e
h:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(T+c))) = N
	f = c + 32
	o = 0
i:
	p = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	q = U + f
	*(*uint8)(unsafe.Add(a, uint32(q+-16))) = uint8(p)
	F = 0
	*(*int64)(unsafe.Add(a, uint32(q+-24))) = F
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	r = V + f
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(r+-8))) = F
	h = o + 2
	if 2 != h {
		f = f + 32
		o = h
		goto i
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	s = X + c + h<<4
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(W)
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Y+c)+4)) = 3
	d = O + c
	aD = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aD
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(G)
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto a
	}
	Z = 0
	t = *(*int32)(unsafe.Add(a, _consts[18]))
	if t == Z {
		goto a
	}
	if uint32(c) < uint32(t) {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, _consts[20]))
	u = int32(uint32(c) >> 5)
	v = aa + u&134217472 + u&224
	ap = *(*int64)(unsafe.Add(a, uint32(v)))
	aq = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if ap&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aq^-1) == 0 {
		goto a
	}
j:
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(c)>>9)))) = uint8(ac)
a:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(H)
	aE = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aE
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto b
	}
	ad = 0
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	if w == ad {
		goto b
	}
	if uint32(c) < uint32(w) {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, _consts[20]))
	x = int32(uint32(c) >> 5)
	y = ae + x&134217472 + x&224
	ar = *(*int64)(unsafe.Add(a, uint32(y)))
	as = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if ar&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(as^-1) == 0 {
		goto b
	}
k:
	af = *(*int32)(unsafe.Add(a, _consts[19]))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(c)>>9)))) = uint8(ag)
b:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(I)
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aF
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto c
	}
	ah = 0
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	if z == ah {
		goto c
	}
	if uint32(c) < uint32(z) {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, _consts[20]))
	A = int32(uint32(c) >> 5)
	B = ai + A&134217472 + A&224
	at = *(*int64)(unsafe.Add(a, uint32(B)))
	au = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if at&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(au^-1) == 0 {
		goto c
	}
l:
	aj = *(*int32)(unsafe.Add(a, _consts[19]))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(c)>>9)))) = uint8(ak)
c:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[57]))
	C = Fn1738(m, al, 6)
	a = m.M
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	D = C + an
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(D))) = am + 27
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(C)
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ao == 0 {
		goto m
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto e
	}
	if j&2147483519 == 67 {
		goto e
	}
	aG = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aG) != 0) != 0 {
		k = i
		goto n
	}
e:
	k = b
n:
	az = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
o:
	m.G0 = b + 2096
	return
f:
	return
g:
	S = Fn1760(m, n, 37)
	a = m.M
	c = S
	goto h
m:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	goto o
}
func Fn410(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, i, c, j, k, g, e, w, x, y, z, d int32
	var A, l, f, n, B, C, D int32
	var E, F, o, p, G, H, q, I, J, K, r, L, N, O, P, Q int64
	var R, S, h, T float64
	s = m.G0
	b = s - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+224)) < 131073 {
		goto b
	}
	Fn390(m, b+224)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	c = i + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	R = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = R
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	S = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = S
	j = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[5]))))
	g = j * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	w = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	if uint32(w) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))) = e + k
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = 72
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(e)>>4)))) = uint8(y)
	d = e
d:
	A = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	f = l + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	n = d + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	base.MemoryFill(m, l+n, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(i+d))) = 0
	h = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = h
	T = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = T
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	Fn611(m, b+176, b+96, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = h
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	Fn611(m, b+112, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = h
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	Fn954(m, l0, b+32, b+16, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
c:
	z = Fn1760(m, k, 72)
	a = m.M
	d = z
	goto d
}
func Fn414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j int32
	var k, l, n, o, p, q, r, s, c, t, u, v, w, x, y, z int64
	var A, B, C int64
	_, _ = g, h
	d = m.G0
	b = d - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+192)) < 131073 {
		goto a
	}
	Fn390(m, b+192)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	k = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	h = 8
	l = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	n = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	o = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	r = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	Fn789(m, b+144, b+112, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn1697(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 2240
		return
	}
b:
	return
}
func Fn415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, e, f, g, h, i, j int32
	var k, l, n, o, p, q, r, s, c, t, u, v, w, x, y, z int64
	var A int64
	_, _ = g, h
	d = m.G0
	a = d - 2256
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+208)) < 131073 {
		goto a
	}
	Fn390(m, a+208)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	k = *(*int64)(unsafe.Add(b, _consts[62]))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = k
	h = 8
	l = *(*int64)(unsafe.Add(b, _consts[63]))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l
	n = *(*int64)(unsafe.Add(b, _consts[66]))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = n
	o = *(*int64)(unsafe.Add(b, _consts[67]))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	r = *(*int64)(unsafe.Add(b, _consts[55]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, _consts[56]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = p
	Fn789(m, a+160, a+112, a+96)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	z = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	Fn1697(m, l0, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2256
		return
	}
b:
	return
}
func Fn425(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, i, q, H, I, J, K, r, s, j, f, L, N int32
	var O, P, g, Q, R, h, t, u, v, d, S, w, T, U, c, V int32
	var e, k, x, l, W, X, Y, n, o, p, Z, aa, y, z, ab int32
	var ac, ad, ae, af float64
	var A, ag, ah, ai, aj, ak, al, am, B, C, an, D, ao, ap, aq int64
	E = m.G0
	b = E - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+144)) < 131073 {
		goto b
	}
	Fn390(m, b+144)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	q = i + l1
	ac = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = ac
	A = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	ag = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	Fn1168(m, b+128, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	Fn1867(m, b+96, b+48, 4392, 1050808)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	ad = *(*float64)(unsafe.Add(a, uint32(b)+96))
	al = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Fn1867(m, b+96, b+32, 4384, 1050880)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+96))
	am = *(*int64)(unsafe.Add(a, uint32(b)+104))
	K = 2
	r = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[5]))))
	j = r * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if uint32(L) <= uint32(f) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = f + s
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	O = 7
	*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(f)>>4)))) = uint8(O)
	g = f
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	h = R + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(K)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(Q)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	t = g + 16
	u = 2147483647
	if uint32(t) < uint32(u) {
		goto e
	}
	v = u
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	af = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = i + base.I32_trunc_sat_f64_u(af)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ae
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ad
	S = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(S)
	w = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	if w != 0 {
		goto g
	}
	T = 0
	U = m.G0
	c = U - 32
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[69])))
	k = Fn1828(m, e, e)
	a = m.M
	x = e << 3
	if x == T {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(l+k)+4))
	base.MemoryCopy(m, l+W, l+64528, x)
h:
	if e < 1 {
		goto i
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	n = 64528
	o = X
	p = Y
j:
	B = *(*int64)(unsafe.Add(a, uint32(p+n)))
	if B&-8796093022208 != -1618481116086272 {
		y = p
		goto k
	}
	Z = Fn1837(m, base.I32_wrap_i64(B))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(Z)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = an
	Fn1834(m, k, o, c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	y = aa
k:
	z = o + 1
	if e != z {
		n = n + 8
		o = z
		p = y
		goto j
	}
i:
	m.G0 = c + 32
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(k)
	ao = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn721(m, b+96, b+16, 1050160, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
l:
	m.G0 = b + 2192
	return
a:
	return
c:
	P = Fn1760(m, s, 7)
	a = m.M
	g = P
	goto d
e:
	v = t
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(w)
	goto l
}
func Fn436(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, h, p, q, r, s, t, u, v, w, x, y, z, A, e int32
	var B, C, D, c, E int32
	var d, F, G, i, H, I, f, J, K int64
	var L, N, j, k, l, n, g float64
	_ = v
	o = m.G0
	b = o - 4160
	m.G0 = b
	h = 33030144
	if uint32(h) <= uint32(b+64) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+64)) < 131073 {
		goto c
	}
	Fn390(m, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	r = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = r
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn432(m, b+2112, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	if uint32(h) <= uint32(b+2112) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+2112)) < 131073 {
		goto d
	}
	Fn390(m, b+2112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	*(*float64)(unsafe.Add(a, _consts[71])) = L
	v = 0
	*(*int64)(unsafe.Add(a, _consts[72])) = 3
	N = *(*float64)(unsafe.Add(a, _consts[73]))
	if 33030144 <= uint32(b+2112) {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+2112)) < 131073 {
		goto e
	}
	Fn390(m, b+2112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(N), int32(1))
	a = m.M
	y = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = y
	Fn433(m, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn433(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if 1 < uint64(i+-1) {
		goto h
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+48))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto f
	}
g:
	m.G0 = b + 4160
	return
a:
	return
f:
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn1756(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if i == 0 {
		goto g
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	e = b + 16
	f = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if f != 1 {
		goto i
	}
	l = *(*float64)(unsafe.Add(a, uint32(e)))
	n = float64(0)
	c = base.F64_gt(l, n) | base.F64_lt(l, n)
b:
	if c == 0 {
		goto g
	}
	goto f
i:
	g = *(*float64)(unsafe.Add(a, uint32(e)))
	if f&-129 == 67 {
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[1]))
		D = *(*int32)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(g))))
		c = base.B2i32(D != B)
		goto b
	}
	if f == 4 {
		c = base.F64_ne(g, float64(0))
		goto b
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(g) != 0)
	goto b
}
func Fn456(m *base.Module, l0 int64) {
	a := m.M
	var Z, b, t, u, v, aa, ab, w, x, y, z, A, ac, ad, B, C int32
	var D, E, F, G, ae, af, H, ag, c, I, J, e, K, ah, ai, aj int32
	var ak, d, f, al, L, am, an, N, o, ao, ap, O, P, aq, g, p int32
	var ar, h, as, at, Q, R, au, S, q int32
	var r, i, T, j, U, k, V, av, aw, l, s float64
	var n, ax, W, ay, az, aA, X, aB, Y int64
	_, _, _, _ = an, ap, ar, at
	Z = m.G0
	b = Z - 80
	m.G0 = b
	if uint64(l0) < 18444492273895866368 {
		goto i
	}
	if l0&4398046511104 != 0 {
		goto j
	}
	r = base.F64_convert_i32_u(base.I32_wrap_i64(l0))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = r
	n = int64(uint64(l0)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	ax = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	i = *(*float64)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 4 {
		T = i
		goto k
	}
	if base.F64_lt(i, float64(2.251799813685248e+15)) != 0 {
		goto c
	}
	T = base.F64_add(i, float64(-2.251799813685248e+15))
k:
	u = 1
	v = base.I32_trunc_sat_f64_s(T)
	if v < u {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(v) < uint32(aa) {
		w = u
		goto l
	}
c:
	ab = Fn1796(m, i, t)
	a = m.M
	w = ab
l:
	if w == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = r
	l = r
	Y = n
m:
	if Y != 4 {
		s = l
		goto d
	}
	if base.F64_lt(l, float64(2.251799813685248e+15)) != 0 {
		e = 0
		goto n
	}
	s = base.F64_add(l, float64(-2.251799813685248e+15))
d:
	e = base.I32_trunc_sat_f64_s(s)
n:
	K = 0
	ah = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(e) < uint32(ah) {
		d = K
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(ai) <= uint32(e) {
		d = K
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[76]))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj+int32(uint32(e)>>3)&536870910))))
	d = ak
e:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[77]))
	if d == f {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[78]))
	L = al + d<<2
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if am == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = f
	an = 0
	N = *(*int32)(unsafe.Add(a, _consts[79]))
	o = *(*int32)(unsafe.Add(a, _consts[80]))
	ao = *(*int32)(unsafe.Add(a, _consts[81]))
	if o != ao {
		g = N
		p = o
		goto o
	}
	ap = 0
	O = o<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[81])) = O
	P = Fn386(m, N, O<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[79])) = P
	aq = *(*int32)(unsafe.Add(a, _consts[80]))
	g = P
	p = aq
o:
	ar = 0
	h = p + 1
	*(*int32)(unsafe.Add(a, _consts[80])) = h
	*(*int32)(unsafe.Add(a, uint32(g+p<<2))) = f
	as = *(*int32)(unsafe.Add(a, _consts[81]))
	if h != as {
		S = g
		q = h
		goto p
	}
	at = 0
	Q = h<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[81])) = Q
	R = Fn386(m, g, Q<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[79])) = R
	au = *(*int32)(unsafe.Add(a, _consts[80]))
	S = R
	q = au
p:
	*(*int32)(unsafe.Add(a, _consts[80])) = q + 1
	*(*int32)(unsafe.Add(a, uint32(S+q<<2))) = d
a:
	m.G0 = b + 80
	return
q:
	J = b + 48
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l0)), float64(2.251799813685248e+15))
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+56)))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+48))
	l = aw
	Y = aB
	goto m
b:
	ag = m.G0
	c = ag - 16
	m.G0 = c
	if uint64(l0) < 18444492273895866368 {
		goto f
	}
	if l0&4398046511104 == 0 {
		goto r
	}
	Fn1739(m, c, l0)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	X = aA
s:
	I = base.I32_wrap_i64(X)
	if uint32(I) < 3 {
		goto f
	}
	av = *(*float64)(unsafe.Add(a, uint32(c)))
	Fn1770(m, av, I)
	a = m.M
f:
	m.G0 = c + 16
	goto a
j:
	C = b + 64
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l0)), float64(2.251799813685248e+15))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	D = b + 16
	k = *(*float64)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E != 4 {
		V = k
		goto t
	}
	if base.F64_lt(k, float64(2.251799813685248e+15)) != 0 {
		goto g
	}
	V = base.F64_add(k, float64(-2.251799813685248e+15))
t:
	F = 1
	G = base.I32_trunc_sat_f64_s(V)
	if G < F {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(G) < uint32(ae) {
		H = F
		goto u
	}
g:
	af = Fn1796(m, k, E)
	a = m.M
	H = af
u:
	if H != 0 {
		goto q
	}
	goto b
i:
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	x = b + 32
	j = *(*float64)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y != 4 {
		U = j
		goto v
	}
	if base.F64_lt(j, float64(2.251799813685248e+15)) != 0 {
		goto h
	}
	U = base.F64_add(j, float64(-2.251799813685248e+15))
v:
	z = 1
	A = base.I32_trunc_sat_f64_s(U)
	if A < z {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(A) < uint32(ac) {
		B = z
		goto w
	}
h:
	ad = Fn1796(m, j, y)
	a = m.M
	B = ad
w:
	if B == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l0
	s = base.F64_reinterpret_i64(l0)
	goto d
r:
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(l0))
	X = int64(uint64(l0)>>43) & 255
	goto s
}
func Fn460(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, q, r, e, f, g, h, s, t, u, v, w int32
	var i, x, y, z int32
	var c, j, k, d, A, B, C, D, E, F int64
	_, _, _ = s, v, x
	l = m.G0
	b = l - 608
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[82]))
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = p + 1
	*(*int32)(unsafe.Add(a, _consts[84])) = o
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[85]))
	if r == q {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = 1
	*(*int32)(unsafe.Add(a, _consts[87])) = l1
	*(*int32)(unsafe.Add(a, _consts[85])) = e
	f = b + 48
	g = 33800064
	h = 512
	base.MemoryCopy(m, f, g, h)
	Fn1768(m, e)
	a = m.M
	base.MemoryCopy(m, g, f, h)
	*(*int32)(unsafe.Add(a, _consts[86])) = e
a:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = t + 1
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_convert_i32_u(l1)
	j = base.I64_reinterpret_f64(base.F64_convert_i32_s(l0))
	if 18444492273895866367 < uint64(j) {
		goto c
	}
	k = j
d:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	A = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	Fn1195(m, b+560, b+32, b+16, b, 2, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[82]))
	i = w + -1
	*(*int32)(unsafe.Add(a, _consts[82])) = i
	if i != 0 {
		goto e
	}
	x = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = 1
	C = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn848(m, b+592)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = 0
	E = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, _consts[72])) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, _consts[71])) = F
	*(*int32)(unsafe.Add(a, _consts[82])) = z
e:
	m.G0 = b + 608
	return
c:
	k = 9221120237041090560
	goto d
b:
	return
}
func Fn496(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, l, d, z, h, i, e, n, o, p, q, f, j, g, A, r int32
	var c, s, t, B, u, v, C, w, k, D, E int32
	var F, b float64
	var x int64
	y = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = l + base.I32_trunc_sat_f64_u(F)
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = l + z
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	e = i & 31
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(1) << (uint(i) % 32)
	if o < 16 {
		f = y
		goto b
	}
	if 15 < uint32(e) {
		goto d
	}
	b = base.F64_convert_i32_u(int32(5) << (uint(e) % 32))
e:
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto c
	}
	f = base.I32_trunc_sat_f64_s(b)
b:
	j = int32(int64(h) + int64(int32(20)<<(uint(i)%32)))
	if f == 0 {
		goto f
	}
	base.MemoryFill(m, j, int32(0), f)
f:
	if n < 1 {
		goto g
	}
	g = 0
h:
	A = *(*int32)(unsafe.Add(a, uint32(h+g*20)))
	r = A
i:
	c = r & int32(int64(int32(2)<<(uint(e)%32))+int64(int32(-1)))
	if o < 32769 {
		goto j
	}
	s = 2
	t = j + int32(uint32(c)>>(uint(s)%32))*20 + c<<(uint(s)%32)&12
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B != 0 {
		goto a
	}
	u = g + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	k = u
k:
	if k != n {
		g = k
		goto h
	}
g:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = D & 223
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(E)
	return
c:
	if base.F64_lt(b, float64(0)) != 0 {
		goto l
	}
	p = 2147483647
m:
	if base.F64_ne(b, b) != 0 {
		goto n
	}
	q = p
o:
	f = q
	goto b
d:
	b = base.F64_convert_i32_s(int32(10) << (uint(e) % 32))
	goto e
l:
	p = -2147483648
	goto m
n:
	q = 0
	goto o
p:
	w = g + 1
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(w)
	k = w
	goto k
a:
	r = c + 1
	goto i
j:
	v = j + c>>3*20 + c<<1&14
	C = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if C == 0 {
		goto p
	}
	goto a
	goto a
}
func Fn497(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, u, l, n, o, p, g, v, c, h, q, d float64
	var w, b, i, r, x, j, y, z, A, e, B, C, D, E int32
	var s, F, G, H, t, I, J, k, K, L int64
	f = float64(0)
	w = m.G0
	b = w - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i&-129 == 67 {
		d = f
		goto b
	}
	if i < 6 {
		d = f
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(u) == 0) != 0 {
		d = f
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	r = base.I32_wrap_i64(s)
	if r == 7 {
		goto d
	}
	if r != 33 {
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn501(m, b+64, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if 1 < uint64(t+-1) {
		goto g
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+64))
	n = float64(0)
	c = base.F64_convert_i32_u(base.F64_gt(l, n) | base.F64_lt(l, n) ^ 1)
a:
	h = float64(0)
	if base.F64_gt(c, h)|base.F64_lt(c, h) != 0 {
		goto h
	}
	q = float64(1)
i:
	d = q
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 80
	return
d:
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*float64)(unsafe.Add(a, uint32(b)+48))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(v))+4)))
	c = base.F64_convert_i32_u(E & 1)
	goto a
f:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	Fn797(m, b+48, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C != 7 {
		c = float64(0)
		goto a
	}
	goto d
e:
	return
g:
	if base.B2i32(t == 0) != 0 {
		c = base.F64_convert_i32_u(int32(1))
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	j = b + 16
	k = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if k != 1 {
		goto j
	}
	o = *(*float64)(unsafe.Add(a, uint32(j)))
	p = float64(0)
	e = base.F64_gt(o, p) | base.F64_lt(o, p)
c:
	c = base.F64_convert_i32_u(base.B2i32(e == 0))
	goto a
j:
	g = *(*float64)(unsafe.Add(a, uint32(j)))
	if k&-129 == 67 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[1]))
		A = *(*int32)(unsafe.Add(a, uint32(z+base.I32_trunc_sat_f64_u(g))))
		e = base.B2i32(A != y)
		goto c
	}
	if k == 4 {
		e = base.F64_ne(g, float64(0))
		goto c
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(g) != 0)
	goto c
h:
	q = h
	goto i
}
func Fn527(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, q, r, s, t, j, u, v, w, x, y, z, k, A, B, e int64
	var C, D, E, F int64
	var G, b, c, H, I, f, J, K, L, d, g, N, O, P int32
	var Q, R, l, n, o, p, h float64
	i = 0
	G = m.G0
	b = G - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c&-129 == 67 {
		goto b
	}
	if c < 6 {
		goto b
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Q) == 0) != 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn789(m, b+144, b+112, b+96)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if j == 0 {
		goto d
	}
	if j != 7 {
		goto f
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.I32_trunc_sat_f64_u(R) == 0 {
		goto d
	}
f:
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	Fn1159(m, b+128, b+80, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(k+-1) {
		goto g
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+128))
	n = float64(0)
	g = base.F64_gt(l, n) | base.F64_lt(l, n)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(g)
h:
	m.G0 = b + 160
	return
i:
	Fn1758(m, 42, 5584)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1758(m, 42, 5536)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	if c != 6 {
		goto i
	}
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn528(m, l0, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
g:
	if base.B2i32(k == 0) != 0 {
		g = 0
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	f = b + 32
	e = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if e != 1 {
		goto j
	}
	o = *(*float64)(unsafe.Add(a, uint32(f)))
	p = float64(0)
	d = base.F64_gt(o, p) | base.F64_lt(o, p)
c:
	g = d
	goto e
j:
	h = *(*float64)(unsafe.Add(a, uint32(f)))
	if e&-129 == 67 {
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[1]))
		L = *(*int32)(unsafe.Add(a, uint32(K+base.I32_trunc_sat_f64_u(h))))
		d = base.B2i32(L != J)
		goto c
	}
	if e == 4 {
		d = base.F64_ne(h, float64(0))
		goto c
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(h) != 0)
	goto c
}
func Fn531(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, i, j, v, e, w, c, k, x, l, f, y, z, A int32
	var B, C, D, E, F int32
	var n, o, G, H, g, I, J, K, L, h, N, O, P, p, d, q int64
	var r, s, Q, R int64
	var S, T, U, V, W float64
	t = m.G0
	b = t - 128
	m.G0 = b
	n = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn807(m, b+112, b+64, b+48, -1793307432)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+112))
	i = base.I32_trunc_sat_f64_u(S)
	g = int64(*(*uint32)(unsafe.Add(a, uint32(b)+120)))
	if g != 0 {
		goto d
	}
	if i != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4678105316838080512
e:
	m.G0 = b + 128
	return
a:
	return
h:
	Fn1758(m, 42, 31664)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1758(m, 42, 31624)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = base.I32_wrap_i64(g)
	if j&-129 == 67 {
		goto c
	}
	if j < 6 {
		goto c
	}
	if base.B2i32(g == 7)&base.B2i32(i == 0) != 0 {
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	Fn789(m, b+80, b+32, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	N = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	if h == 0 {
		goto i
	}
	if h != 7 {
		goto f
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.I32_trunc_sat_f64_u(T) != 0 {
		goto f
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4678105316838080512
	goto e
f:
	O = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	e = b + 80
	w = m.G0
	c = w - 48
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 6 {
		goto j
	}
	if k != 33 {
		goto k
	}
	x = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*float64)(unsafe.Add(a, uint32(b)))
	f = l + base.I32_trunc_sat_f64_u(U)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y == x {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if z != 0 {
		goto m
	}
l:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
b:
	r = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	Fn726(m, e, c)
	a = m.M
g:
	m.G0 = c + 48
	W = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_eq(W, float64(0)) != 0 {
		goto h
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto e
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(V))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[94]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(D)>>4) & 1)
	goto g
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto g
m:
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(l+A)))
	if d == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn1739(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
}
func Fn534(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, c, p, q, d, r, e, f, s, t int32
	var g, h, i, u, v, w, x, j int64
	var y, k, z, l, n float64
	o = m.G0
	b = o - 48
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = base.I32_wrap_i64(g)
	if c != 9 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(y))+4)))
	if l2&q != 0 {
		goto e
	}
	k = float64(0)
f:
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
g:
	m.G0 = b + 48
	return
a:
	Fn1758(m, 42, 38144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = 0
	if base.B2i32(g&4294967295 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(z) != d) == d {
		goto a
	}
	Fn714(m, b+32, 9)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = *(*int64)(unsafe.Add(a, uint32(b)+40))
	n = *(*float64)(unsafe.Add(a, uint32(b)+32))
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if i != 1 {
		goto h
	}
	if h != 1 {
		goto a
	}
	if base.F64_ne(l, n) != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto g
e:
	k = float64(1)
	goto f
c:
	return
h:
	e = base.I32_wrap_i64(h)
	f = base.I32_wrap_i64(i)
	if f&-129 != 67 {
		goto i
	}
	if e&-129 == 67 {
		goto j
	}
i:
	if f != e {
		goto a
	}
	if base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(n) {
		goto b
	}
	goto a
j:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	s = Fn1850(m, b+16, b)
	a = m.M
	if s == 0 {
		goto a
	}
	goto b
	goto b
}
func Fn538(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, h, l, n, c, t, i, u, v, w, d, x, y int32
	var z, A, e, o, p, q, j, r, f float64
	var B, C, D, E, g, F, G, k, H, I, J, K, L, N, O int64
	s = m.G0
	b = s - 80
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = h & -129
	if l == 67 {
		goto a
	}
	if h < 6 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = 0
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(z) != n) == n {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(A) == 0) != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn832(m, b+64, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+64))
	g = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if base.I32_wrap_i64(g) != 0 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(e) == 0 {
		goto g
	}
f:
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	if 1 < uint64(g+-1) {
		goto h
	}
	o = float64(0)
	f = base.F64_convert_i32_s(base.F64_gt(e, o) | base.F64_lt(e, o))
c:
	if base.F64_ne(f, float64(0)) != 0 {
		goto i
	}
a:
	if l != 67 {
		goto j
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
d:
	m.G0 = b + 80
	return
i:
	Fn1758(m, 42, 5408)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
g:
	if c == 9 {
		goto k
	}
	r = float64(0)
l:
	f = r
	goto c
h:
	if base.B2i32(g == 0) != 0 {
		f = base.F64_convert_i32_s(int32(0))
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	i = b + 16
	k = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if k != 1 {
		goto m
	}
	p = *(*float64)(unsafe.Add(a, uint32(i)))
	q = float64(0)
	d = base.F64_gt(p, q) | base.F64_lt(p, q)
e:
	f = base.F64_convert_i32_s(d)
	goto c
m:
	j = *(*float64)(unsafe.Add(a, uint32(i)))
	if k&-129 == 67 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[1]))
		w = *(*int32)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(j))))
		d = base.B2i32(w != u)
		goto e
	}
	if k == 4 {
		d = base.F64_ne(j, float64(0))
		goto e
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(j) != 0)
	goto e
k:
	r = float64(1)
	goto l
j:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J&4294967167 == 67 {
		K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
		L = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = L
		goto d
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	Fn694(m, l0, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn555(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, c, e, f, p, g, h, q, r, i, s, t, u int32
	var v, w, j, k, d float64
	var x, y, l, z, A, B, C, D int64
	n = m.G0
	b = n - 96
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 31 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c&-129 == 67 {
		goto b
	}
	if c < 5 {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = 0
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(v) == e) == e {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
f:
	m.G0 = b + 96
	return
d:
	Fn1758(m, 42, 3928)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 12
	f = base.I32_trunc_sat_f64_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(f)
	j = float64(0)
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+f)+8))
	if h == p {
		d = j
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	q = Fn699(m, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_s(q)
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	i = Fn700(m, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i == -1 {
		d = j
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(g+h+i<<2)))
	if t != 0 {
		goto g
	}
	k = float64(0)
h:
	d = k
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto f
a:
	return
g:
	k = float64(1)
	goto h
}
func Fn581(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, I, J, K, as, d, g, at, au, av, r, aw, L, s, i int32
	var ax, ay, N, az, aA, aB, aC, O, P, t, j, aD, aE, aF, Q, aG int32
	var e, h, aH, aI, aJ, u, aK, R, v, k, aL, aM, S, aN, aO, aP int32
	var aQ, f, T, U, w, x, l, n, o, aR, V, aS, W, aT, aU, y int32
	var z, X, A, B, Y, aV, Z int32
	var aW, aX, aa, C, aY, aZ, ab, ac, D, ad, E, ae, af, p, ag, ah int64
	var ai, a0, a1, a2, aj, F, a3, a4, ak, al, G, am, H, an, ao, q int64
	var ap, aq, ar, a5 int64
	_, _, _, _, _, _ = au, az, aC, aI, aN, aQ
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	c = *(*int32)(unsafe.Add(a, uint32(b+l1)))
	I = c << 1
	J = I + 6
	if uint32(J) < 8193 {
		goto h
	}
	K = 67
	as = m.G0
	d = as - 32
	m.G0 = d
	g = J
b:
	at = *(*int32)(unsafe.Add(a, _consts[18]))
	if at != 0 {
		goto i
	}
	Fn1762(m)
	a = m.M
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(b+f))) = c
	if c == 0 {
		goto c
	}
	T = c & 3
	if uint32(c) < 4 {
		z = 0
		goto j
	}
	U = 0
	w = f
	x = l1
k:
	l = b + w
	n = 4
	o = b + x
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o+n))))
	*(*uint16)(unsafe.Add(a, uint32(l+n))) = uint16(aR)
	V = 6
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	*(*uint16)(unsafe.Add(a, uint32(l+V))) = uint16(aS)
	W = 8
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o+V))))
	*(*uint16)(unsafe.Add(a, uint32(l+W))) = uint16(aT)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(o+7))))
	*(*uint16)(unsafe.Add(a, uint32(l+10))) = uint16(aU)
	y = U + n
	if c&-4 != y {
		U = y
		w = w + W
		x = x + n
		goto k
	}
	if T == 0 {
		goto c
	}
	z = y
j:
	X = 4
	A = z + l1 + b + X
	B = f + z<<1 + b + X
	Y = T
l:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(aV)
	Z = Y + -1
	if Z != 0 {
		A = A + 1
		B = B + 2
		Y = Z
		goto l
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	return
h:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+13)>>3))+uint32(_consts[97]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[5]))))
	t = O * 12
	j = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	if uint32(aD) <= uint32(j) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6]))) = j + P
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	aF = 67
	*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(j)>>4)))) = uint8(aF)
	f = j
	goto a
n:
	f = N
	goto a
o:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aA
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	a0 = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(a0) >> 20)
	aB = *(*int32)(unsafe.Add(a, _consts[99]))
	aC = Fn1732(m, aB, 33561946, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = d + 32
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6]))) = i + L
	ay = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(i)>>4)))) = uint8(K)
	N = i
	goto d
i:
	au = 0
	aW = *(*int64)(unsafe.Add(a, _consts[100]))
	aX = *(*int64)(unsafe.Add(a, _consts[101]))
	aa = aW + aX
	C = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	aY = *(*int64)(unsafe.Add(a, _consts[103]))
	if aY < 51 {
		E = C
		goto q
	}
	aZ = *(*int64)(unsafe.Add(a, _consts[104]))
	ab = aZ << 1
	ac = 134217728
	if ab < ac {
		goto r
	}
	D = ac
s:
	if C < D {
		goto t
	}
	ad = C
u:
	E = ad
q:
	ae = 134217728
	af = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	if uint64(af) < uint64(ae) {
		goto v
	}
	p = 0
w:
	ag = 1048576
	if uint64(ag) < uint64(p) {
		goto x
	}
	ah = ag
y:
	if uint64(p) < uint64(E) {
		goto z
	}
	ai = E
A:
	if aa < ai {
		goto B
	}
	*(*int64)(unsafe.Add(a, _consts[100])) = 0
	Fn1781(m, aa)
	a = m.M
B:
	if uint32(g) < 8193 {
		goto C
	}
	av = Fn1782(m, g, K)
	a = m.M
	N = av
	goto d
r:
	D = ab
	goto s
t:
	ad = D
	goto u
v:
	p = int64(uint64(ae-af) >> 2)
	goto w
x:
	ah = p
	goto y
z:
	ai = ah
	goto A
C:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[97]))))
	aw = Fn1780(m, r)
	a = m.M
	if aw == 0 {
		goto o
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[5]))))
	s = r * 12
	i = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	if uint32(ax) <= uint32(i) {
		g = L
		goto b
	}
	goto p
m:
	Q = 67
	aG = m.G0
	e = aG - 32
	m.G0 = e
	h = P
e:
	aH = *(*int32)(unsafe.Add(a, _consts[18]))
	if aH != 0 {
		goto D
	}
	Fn1762(m)
	a = m.M
	goto e
E:
	f = S
	goto a
F:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aO
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	a5 = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a5) >> 20)
	aP = *(*int32)(unsafe.Add(a, _consts[99]))
	aQ = Fn1732(m, aP, 33561946, e)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = e + 32
	goto E
g:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6]))) = k + R
	aM = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(k)>>4)))) = uint8(Q)
	S = k
	goto f
D:
	aI = 0
	a1 = *(*int64)(unsafe.Add(a, _consts[100]))
	a2 = *(*int64)(unsafe.Add(a, _consts[101]))
	aj = a1 + a2
	F = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	a3 = *(*int64)(unsafe.Add(a, _consts[103]))
	if a3 < 51 {
		H = F
		goto G
	}
	a4 = *(*int64)(unsafe.Add(a, _consts[104]))
	ak = a4 << 1
	al = 134217728
	if ak < al {
		goto H
	}
	G = al
I:
	if F < G {
		goto J
	}
	am = F
K:
	H = am
G:
	an = 134217728
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	if uint64(ao) < uint64(an) {
		goto L
	}
	q = 0
M:
	ap = 1048576
	if uint64(ap) < uint64(q) {
		goto N
	}
	aq = ap
O:
	if uint64(q) < uint64(H) {
		goto P
	}
	ar = H
Q:
	if aj < ar {
		goto R
	}
	*(*int64)(unsafe.Add(a, _consts[100])) = 0
	Fn1781(m, aj)
	a = m.M
R:
	if uint32(h) < 8193 {
		goto S
	}
	aJ = Fn1782(m, h, Q)
	a = m.M
	S = aJ
	goto f
H:
	G = ak
	goto I
J:
	am = G
	goto K
L:
	q = int64(uint64(an-ao) >> 2)
	goto M
N:
	aq = q
	goto O
P:
	ar = aq
	goto Q
S:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[97]))))
	aK = Fn1780(m, u)
	a = m.M
	if aK == 0 {
		goto F
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[5]))))
	v = u * 12
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	if uint32(aL) <= uint32(k) {
		h = R
		goto e
	}
	goto g
	goto g
}
func Fn584(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, g, o, u, v, J, w, h, K, i, j, x, e, y, z int32
	var f, p, L, q, r, N, A, B, O, P, Q, R, S, C, D, E int32
	var s, k, T, U, V, t, F, W int32
	var d, X, l, Y, n, c, Z, aa, G float64
	var ab, ac, ad, H, ae, af, ag, ah, ai, aj, ak, al int64
	I = m.G0
	b = I - 80
	m.G0 = b
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = base.I32_trunc_sat_f64_u(X)
	u = *(*int32)(unsafe.Add(a, uint32(g+o)))
	if u != -1 {
		B = u
		goto g
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	v = b + 48
	l = float64(0)
	J = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*float64)(unsafe.Add(a, uint32(v)))
	h = w + base.I32_trunc_sat_f64_u(Y)
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(w+(K-i)+-4)))
	if j < J {
		c = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if -1 < x {
		r = x
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(v)+8))
	e = base.I32_wrap_i64(ad)
	if 83 <= e {
		goto h
	}
	f = 1
b:
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < p {
		goto i
	}
	if j < i {
		c = l
		goto a
	}
	n = base.F64_floor(base.F64_div(base.F64_convert_i32_s(j-i), base.F64_convert_i32_u(f)))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto d
	}
	q = base.I32_trunc_sat_f64_s(n)
j:
	if q < 0 {
		c = l
		goto a
	}
	r = q
c:
	c = base.F64_convert_i32_u(r)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	A = base.I32_trunc_sat_f64_s(c)
k:
	B = A
g:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H != 1 {
		goto l
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = Z
m:
	if (base.F64_lt(d, float64(0))|base.F64_ge(d, base.F64_convert_i32_s(B))^-1)&base.F64_eq(base.F64_trunc(G), d) != 0 {
		goto n
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn789(m, l0, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto o
	}
f:
	m.G0 = b + 80
	return
h:
	if !(85 <= uint32(e)) {
		f = 2
		goto b
	}
	if !(87 <= uint32(e)) {
		f = 4
		goto b
	}
	if e == 90 {
		goto p
	}
	y = 8
q:
	if e == 89 {
		goto r
	}
	z = y
s:
	f = z
	goto b
p:
	y = 4
	goto q
r:
	z = 2
	goto s
d:
	L = Fn1747(m, n)
	a = m.M
	q = L
	goto j
i:
	if p*f+i <= j {
		r = p
		goto c
	}
	c = l
	goto a
e:
	N = Fn1747(m, c)
	a = m.M
	A = N
	goto k
l:
	if base.I32_wrap_i64(H) != 1 {
		goto t
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
u:
	aa = *(*float64)(unsafe.Add(a, uint32(b)+64))
	G = aa
	goto m
t:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn477(m, b+64, b+32)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto u
	}
o:
	return
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q == 195 {
		R = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(d, base.F64_convert_i32_u(o))))+4)))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(R<<3 + 376)
		goto f
	}
	S = 1
	C = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	D = 67
	E = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(S)%32))+uint32(_consts[5]))))
	s = C * 12
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	T = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	if uint32(T) <= uint32(k) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6]))) = k + E
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(k)>>4)))) = uint8(D)
	t = k
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	F = g + t
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(t)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(d, d), base.F64_convert_i32_u(o))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(F)+4)) = uint16(W)
	goto f
v:
	V = Fn1760(m, E, D)
	a = m.M
	t = V
	goto w
}
func Fn600(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aw, u, k, J, b, K, L, N, c, v, O, l, w, P, d, e int32
	var x, n, f, Q, R, ax, g, i, ay, az, aA, y, aB, S, z, o int32
	var aC, aD, T, aE, aF, aG, aH, U, V, A, p, aI, aJ, aK, W, aL int32
	var h, j, aM, aN, aO, B, aP, X, C, q, aQ, aR, Y, aS, aT, aU int32
	var aV, r, Z, aa, ab, ac, ad int32
	var aW float64
	var aX, aY, ae, D, aZ, a0, af, ag, E, ah, F, ai, aj, s, ak, al int64
	var am, a1, a2, a3, an, G, a4, a5, ao, ap, H, aq, I, ar, as, t int64
	var at, au, av, a6 int64
	_, _, _, _, _, _ = az, aE, aH, aN, aS, aV
	aw = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = base.I32_trunc_sat_f64_u(aW)
	J = u + k
	b = *(*int32)(unsafe.Add(a, uint32(J)))
	if b < 1 {
		d = b
		e = aw
		goto a
	}
	K = 2147483647
	if uint32(k) < uint32(K) {
		goto k
	}
	L = K
l:
	N = L + u
	c = 0
m:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(N+4+c))))
	if uint32(v+-9) < 5 {
		goto b
	}
	if v == 32 {
		goto b
	}
	if v == 160 {
		goto b
	}
	if c < b {
		goto n
	}
	d = b
	e = c
a:
	if e != 0 {
		x = d
		n = e
		goto d
	}
	if d == b {
		ad = k
		goto e
	}
	x = d
	n = e
d:
	f = x - n
	Q = f + 6
	if uint32(Q) < 8193 {
		goto o
	}
	R = 195
	ax = m.G0
	g = ax - 32
	m.G0 = g
	i = Q
f:
	ay = *(*int32)(unsafe.Add(a, _consts[18]))
	if ay != 0 {
		goto p
	}
	Fn1762(m)
	a = m.M
	goto f
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ad)
	return
k:
	L = k
	goto l
n:
	l = b
q:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(N+3+l))))
	if uint32(w+-9) < 5 {
		goto g
	}
	if w == 160 {
		goto g
	}
	if w != 32 {
		d = l
		e = c
		goto a
	}
g:
	P = l + -1
	if c < P {
		l = P
		goto q
	}
	d = c
	e = c
	goto a
r:
	x = b
	n = b
	goto d
b:
	O = c + 1
	if b != O {
		c = O
		goto m
	}
	goto r
c:
	Z = u + r
	if f == 0 {
		goto s
	}
	aa = 4
	base.MemoryCopy(m, Z+aa, J+n+aa, f)
s:
	ab = 0
	if ab < f {
		goto t
	}
	ac = ab
u:
	*(*int32)(unsafe.Add(a, uint32(Z))) = ac
	ad = r
	goto e
o:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[97]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[5]))))
	A = U * 12
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	aI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	if uint32(aI) <= uint32(p) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6]))) = p + V
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	aK = 195
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(p)>>4)))) = uint8(aK)
	r = p
	goto c
w:
	r = T
	goto c
x:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aF
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	a1 = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a1) >> 20)
	aG = *(*int32)(unsafe.Add(a, _consts[99]))
	aH = Fn1732(m, aG, 33561946, g)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = g + 32
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))) = o + S
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(o)>>4)))) = uint8(R)
	T = o
	goto h
p:
	az = 0
	aX = *(*int64)(unsafe.Add(a, _consts[100]))
	aY = *(*int64)(unsafe.Add(a, _consts[101]))
	ae = aX + aY
	D = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	aZ = *(*int64)(unsafe.Add(a, _consts[103]))
	if aZ < 51 {
		F = D
		goto z
	}
	a0 = *(*int64)(unsafe.Add(a, _consts[104]))
	af = a0 << 1
	ag = 134217728
	if af < ag {
		goto A
	}
	E = ag
B:
	if D < E {
		goto C
	}
	ah = D
D:
	F = ah
z:
	ai = 134217728
	aj = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	if uint64(aj) < uint64(ai) {
		goto E
	}
	s = 0
F:
	ak = 1048576
	if uint64(ak) < uint64(s) {
		goto G
	}
	al = ak
H:
	if uint64(s) < uint64(F) {
		goto I
	}
	am = F
J:
	if ae < am {
		goto K
	}
	*(*int64)(unsafe.Add(a, _consts[100])) = 0
	Fn1781(m, ae)
	a = m.M
K:
	if uint32(i) < 8193 {
		goto L
	}
	aA = Fn1782(m, i, R)
	a = m.M
	T = aA
	goto h
A:
	E = af
	goto B
C:
	ah = E
	goto D
E:
	s = int64(uint64(ai-aj) >> 2)
	goto F
G:
	al = s
	goto H
I:
	am = al
	goto J
L:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[97]))))
	aB = Fn1780(m, y)
	a = m.M
	if aB == 0 {
		goto x
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[5]))))
	z = y * 12
	o = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	aC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	if uint32(aC) <= uint32(o) {
		i = S
		goto f
	}
	goto y
v:
	W = 195
	aL = m.G0
	h = aL - 32
	m.G0 = h
	j = V
i:
	aM = *(*int32)(unsafe.Add(a, _consts[18]))
	if aM != 0 {
		goto M
	}
	Fn1762(m)
	a = m.M
	goto i
N:
	r = Y
	goto c
O:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = aT
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	a6 = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(a6) >> 20)
	aU = *(*int32)(unsafe.Add(a, _consts[99]))
	aV = Fn1732(m, aU, 33561946, h)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = h + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6]))) = q + X
	aR = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(q)>>4)))) = uint8(W)
	Y = q
	goto j
M:
	aN = 0
	a2 = *(*int64)(unsafe.Add(a, _consts[100]))
	a3 = *(*int64)(unsafe.Add(a, _consts[101]))
	an = a2 + a3
	G = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	a4 = *(*int64)(unsafe.Add(a, _consts[103]))
	if a4 < 51 {
		I = G
		goto Q
	}
	a5 = *(*int64)(unsafe.Add(a, _consts[104]))
	ao = a5 << 1
	ap = 134217728
	if ao < ap {
		goto R
	}
	H = ap
S:
	if G < H {
		goto T
	}
	aq = G
U:
	I = aq
Q:
	ar = 134217728
	as = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	if uint64(as) < uint64(ar) {
		goto V
	}
	t = 0
W:
	at = 1048576
	if uint64(at) < uint64(t) {
		goto X
	}
	au = at
Y:
	if uint64(t) < uint64(I) {
		goto Z
	}
	av = I
aa:
	if an < av {
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[100])) = 0
	Fn1781(m, an)
	a = m.M
ab:
	if uint32(j) < 8193 {
		goto ac
	}
	aO = Fn1782(m, j, W)
	a = m.M
	Y = aO
	goto j
R:
	H = ao
	goto S
T:
	aq = H
	goto U
V:
	t = int64(uint64(ar-as) >> 2)
	goto W
X:
	au = t
	goto Y
Z:
	av = au
	goto aa
ac:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[97]))))
	aP = Fn1780(m, B)
	a = m.M
	if aP == 0 {
		goto O
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[5]))))
	C = B * 12
	q = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	if uint32(aQ) <= uint32(q) {
		j = X
		goto i
	}
	goto P
t:
	ac = f
	goto u
}
func Fn643(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[106]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[106])) = 1
	d = 4678094321721802752
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn797(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	l = Fn644(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn498(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[107]))
	if p != 0 {
		goto c
	}
	q = Fn645(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4678098719768313856
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn816(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 57200
a:
	return 0
}
func Fn645(m *base.Module) int32 {
	b := m.M
	var k, a, l, n, o, p, q, r int32
	var c, d, e, f, g, h, i, s, t, j, u, v, w, x, y int64
	k = m.G0
	a = k - 224
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	l = *(*int32)(unsafe.Add(b, _consts[107]))
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[107])) = 1
	d = 4678098719768313856
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	Fn797(m, a+208, a+96)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	g = 4676069021303439360
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	h = 4678172387047374848
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i
	s = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = t
	Fn498(m, a+144, a+80, a+64, a+48, 10)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 4644477853214179328
	p = Fn647(m)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = base.F64_convert_i32_u(p)
	j = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = j
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = y
	Fn498(m, a+144, a+32, a+16, a, 0)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = a + 224
	return 57232
a:
	return 0
}
func Fn657(m *base.Module) int32 {
	b := m.M
	var j, a, k, l, n, o, p, q int32
	var d, e, f, g, h, c, r, s, t, u, i, v, w, x, y, z int64
	j = m.G0
	a = j - 240
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	k = *(*int32)(unsafe.Add(b, _consts[108]))
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[108])) = 1
	e = 4678102018303197184
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	Fn797(m, a+224, a+112)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	h = 4678194377279930368
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	r = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	t = *(*int64)(unsafe.Add(b, _consts[92]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, _consts[93]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	Fn649(m, a+160, a+96, a+80, a+64, a+48, 3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	o = Fn658(m)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(o)
	i = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	Fn498(m, a+160, a+32, a+16, a, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = a + 240
	return 57256
a:
	return 0
}
func Fn666(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[109]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[109])) = 1
	d = 4678107515861336064
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn797(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	l = Fn667(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn498(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[107]))
	if p != 0 {
		goto c
	}
	q = Fn645(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4678098719768313856
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn816(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 57296
a:
	return 0
}
func Fn668(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[110]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[110])) = 1
	d = 4678108615372963840
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn797(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	l = Fn669(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn498(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[107]))
	if p != 0 {
		goto c
	}
	q = Fn645(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4678098719768313856
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn816(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 57304
a:
	return 0
}
func Fn671(m *base.Module) int32 {
	b := m.M
	var j, a, k, l, n, o, p, q int32
	var d, e, f, g, h, c, r, s, t, u, i, v, w, x, y, z int64
	j = m.G0
	a = j - 240
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	k = *(*int32)(unsafe.Add(b, _consts[111]))
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[111])) = 1
	e = 4678110814396219392
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	Fn797(m, a+224, a+112)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	h = 4678844188651945984
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	r = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	t = *(*int64)(unsafe.Add(b, _consts[92]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, _consts[93]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	Fn649(m, a+160, a+96, a+80, a+64, a+48, 3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	o = Fn672(m)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(o)
	i = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	Fn498(m, a+160, a+32, a+16, a, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = a + 240
	return 57320
a:
	return 0
}
func Fn673(m *base.Module) int32 {
	b := m.M
	var k, a, l, n, o, p, q, r int32
	var c, d, e, f, g, h, i, s, t, j, u, v, w, x, y int64
	k = m.G0
	a = k - 224
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	l = *(*int32)(unsafe.Add(b, _consts[112]))
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[112])) = 1
	d = 4678111913907847168
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	Fn797(m, a+208, a+96)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	g = 4676374685535961088
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	h = 4678855183768223744
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i
	s = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = t
	Fn498(m, a+144, a+80, a+64, a+48, 10)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 4644477853214179328
	p = Fn674(m)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = base.F64_convert_i32_u(p)
	j = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = j
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = y
	Fn498(m, a+144, a+32, a+16, a, 0)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = a + 224
	return 57328
a:
	return 0
}
func Fn677(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[113]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[113])) = 1
	d = 4678114112931102720
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn797(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	l = Fn678(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn498(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[107]))
	if p != 0 {
		goto c
	}
	q = Fn645(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4678098719768313856
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn816(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 57344
a:
	return 0
}
func Fn679(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[114]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[114])) = 1
	d = 4678115212442730496
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn797(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	l = Fn680(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn498(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[107]))
	if p != 0 {
		goto c
	}
	q = Fn645(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4678098719768313856
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn816(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 57352
a:
	return 0
}
func Fn681(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[115]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[115])) = 1
	d = 4678116311954358272
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn797(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	l = Fn682(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn498(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[107]))
	if p != 0 {
		goto c
	}
	q = Fn645(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4678098719768313856
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn816(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 57360
a:
	return 0
}
func Fn698(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, e, n, o, f, p, g, q, r int32
	var s, c float64
	var t, u, h, v, w, x, y, z, i, A, B, C, D, E int64
	j = m.G0
	b = j - 144
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 12 {
		goto c
	}
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(s))+8))
	if e == l {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	n = Fn699(m, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(n)
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	f = Fn700(m, b+80, b+64, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f != -1 {
		goto e
	}
d:
	c = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 144
	return
c:
	Fn1758(m, 42, 37848)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(d+e+f<<2)))
	if g != 0 {
		goto f
	}
	c = float64(0)
	goto b
a:
	return
f:
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(g + -1)
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn701(m, b+128, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = float64(1)
	goto b
}
func Fn718(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, g, d, h, i, s, t, u, j, v, w, x, k, y, z int32
	var A, l int32
	var B, C, n, D, E, o, c float64
	var p, F, G, H, I, J, K, L, e, f, q int64
	_ = t
	r = m.G0
	b = r - 64
	m.G0 = b
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = B
d:
	d = base.I32_trunc_sat_f64_u(n)
	h = g + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if i&16 != 0 {
		goto e
	}
	s = i | 16
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(s)
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = u + 1
e:
	if d == base.I32_trunc_sat_f64_u(C) {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	j = base.I32_wrap_i64(p)
	if j == 7 {
		goto c
	}
	if j != 33 {
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	Fn799(m, b+32, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+40))
	D = *(*float64)(unsafe.Add(a, uint32(b)+32))
	o = D
	e = I
g:
	if base.I32_wrap_i64(e) != 0 {
		c = o
		f = e
		goto h
	}
i:
	z = Fn663(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = base.F64_convert_i32_u(z)
	f = 7
h:
	l = base.I32_trunc_sat_f64_u(c)
	if l == d {
		goto a
	}
	if f&4294967295 != 7 {
		goto a
	}
	if l == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l1))) = c
	n = c
	goto d
j:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 64
	return
a:
	goto j
c:
	E = *(*float64)(unsafe.Add(a, uint32(b)+48))
	k = g + base.I32_trunc_sat_f64_u(E)
	L = int64(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	o = base.F64_convert_i32_s(y)
	e = L
	goto g
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn797(m, b+48, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x != 7 {
		goto i
	}
	goto c
b:
	return
}
func Fn735(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, e, n, o, f, p, g, q, r int32
	var s, c float64
	var t, u, h, v, w, x, y, z, i, A, B, C, D, E int64
	j = m.G0
	b = j - 144
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 11 {
		goto c
	}
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(s))+8))
	if e == l {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	n = Fn699(m, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(n)
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	f = Fn700(m, b+80, b+64, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f != -1 {
		goto e
	}
d:
	c = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 144
	return
c:
	Fn1758(m, 42, 37792)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(d+e+f<<2)))
	if g != 0 {
		goto f
	}
	c = float64(0)
	goto b
a:
	return
f:
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(g + -1)
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn701(m, b+128, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = float64(1)
	goto b
}
func Fn737(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, h, f, d, s, t, u, i, v, w, x, j, y, z int32
	var A, B, k, l float64
	var e, C, g, n, c, o, p, q int64
	r = m.G0
	b = r - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 33 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = f + base.I32_trunc_sat_f64_u(A)
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(s) < 2 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(t) < 2 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int64)(unsafe.Add(a, uint32(f+u)+8))
	if e == 0 {
		goto a
	}
	if uint64(e) <= 18444492273895866367 {
		goto c
	}
	if e&4398046511104 == 0 {
		goto f
	}
	i = b + 32
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	C = *(*int64)(unsafe.Add(a, uint32(b)+40))
	B = *(*float64)(unsafe.Add(a, uint32(b)+32))
	g = C
	k = B
g:
	if g == 0 {
		goto a
	}
	if g != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w != 0 {
		goto i
	}
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
b:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn737(m, l0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
j:
	m.G0 = b + 48
	return
a:
	Fn1758(m, 42, 7248)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if h == 72 {
		goto k
	}
	l = float64(0)
l:
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	goto j
f:
	g = int64(uint64(e)>>43) & 255
	k = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto g
i:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int64)(unsafe.Add(a, uint32(f+x)))
	if c == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		j = b + 32
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
d:
	return
k:
	l = float64(1)
	goto l
}
func Fn738(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, q, b, g, d, h, e, f, r, s, t, i, u, v, j int32
	var w, x, c, k, l, n, y, o, z, A, B, C, D, E, F, G int64
	var H int64
	var I float64
	p = 0
	q = m.G0
	b = q - 112
	m.G0 = b
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = g + base.I32_trunc_sat_f64_u(I)
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h < 1 {
		goto d
	}
	e = p
	f = g
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(r) <= uint32(e) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(s) <= uint32(e) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int64)(unsafe.Add(a, uint32(f+t)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
b:
	l = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	if o&4294967167 == 67 {
		goto g
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	Fn694(m, b+80, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
g:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if B&4294967167 == 67 {
		goto h
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn694(m, b+96, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
h:
	E = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn739(m, l0, b+16, b)
	a = m.M
	j = e + 1
	if h != j {
		e = j
		f = f + 8
		goto e
	}
d:
	m.G0 = b + 112
	return
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	goto b
f:
	if c&4398046511104 != 0 {
		i = b + 96
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	return
}
func Fn750(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, I, b, l, n, f, J, K, L, o, p, q, j, r, N, O int32
	var c, s, t, g, P, Q, R, u, v, w, k, x, y, z, A int32
	var S, B, C, T, D, E, F, U, V, d, G, W, X, e float64
	var h, Y, Z, i, aa, ab int64
	_, _ = H, N
	H = 0
	I = m.G0
	b = I - 64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*float64)(unsafe.Add(a, _consts[117]))
	n = l1
c:
	B = float64(0)
	f = l + base.I32_trunc_sat_f64_u(S) + n*24
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch J + -4 {
	case 0:
		goto d
	default:
		e = B
	case 2, 5:
		goto e
	case 4:
		goto f
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 64
	return
g:
	e = B
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A != -1 {
		n = A
		goto c
	}
	goto g
f:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q != -1 {
		goto h
	}
	e = float64(1)
	goto a
d:
	K = *(*int32)(unsafe.Add(a, _consts[118]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(L)
	if K&4 != 0 {
		goto i
	}
	C = float64(0)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	o = Fn1863(m, b+16, b)
	a = m.M
	if o == 2 {
		goto k
	}
	p = o
l:
	e = base.F64_convert_i32_s(p)
	goto a
i:
	C = float64(16)
	goto j
k:
	p = 0
	goto l
h:
	j = q
m:
	r = b + 48
	N = 0
	O = m.G0
	c = O - 64
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*float64)(unsafe.Add(a, _consts[117]))
	t = j
n:
	D = float64(0)
	g = s + base.I32_trunc_sat_f64_u(T) + t*24
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch P + -4 {
	case 0:
		goto o
	default:
		d = D
	case 2, 5:
		goto p
	case 4:
		goto q
	}
b:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(r))) = d
	m.G0 = c + 64
	G = float64(0)
	W = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_eq(W, G) != 0 {
		e = G
		goto a
	}
	X = *(*float64)(unsafe.Add(a, _consts[117]))
	z = *(*int32)(unsafe.Add(a, uint32(l+j*24+base.I32_trunc_sat_f64_u(X))+16))
	if z != -1 {
		j = z
		goto m
	}
	e = float64(1)
	goto a
r:
	d = D
	goto b
p:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y != -1 {
		t = y
		goto n
	}
	goto r
q:
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w != -1 {
		goto s
	}
	d = float64(1)
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, _consts[118]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(R)
	if Q&4 != 0 {
		goto t
	}
	E = float64(0)
u:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = E
	i = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	aa = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c))) = ab
	u = Fn1863(m, c+16, c)
	a = m.M
	if u == 2 {
		goto v
	}
	v = u
w:
	d = base.F64_convert_i32_s(v)
	goto b
t:
	E = float64(16)
	goto u
v:
	v = 0
	goto w
s:
	k = w
x:
	Fn750(m, c+48, k)
	a = m.M
	F = float64(0)
	U = *(*float64)(unsafe.Add(a, uint32(c)+48))
	if base.F64_eq(U, F) != 0 {
		d = F
		goto b
	}
	V = *(*float64)(unsafe.Add(a, _consts[117]))
	x = *(*int32)(unsafe.Add(a, uint32(s+k*24+base.I32_trunc_sat_f64_u(V))+16))
	if x != -1 {
		k = x
		goto x
	}
	d = float64(1)
	goto b
}
func Fn756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, ao, d, q, ap, C, k, r, s, D, E, F, aq, ar, G, t int32
	var as, H, b, at, I, l, u, e, au, av, aw, ax, ay, az, aA, g int32
	var J, v, aB, aC, K, L, aD, aE, aF, N, O, P, Q, R, aG, aH int32
	var S, n, T, U, w, o, x, aI, aJ, V, y, aK, W, c, aL, X int32
	var p, z, f, aM, aN, aO, aP, aQ, aR, aS, h, Y, A, aT, aU, Z int32
	var aa, aV, aW, aX, aY, ab, ac, ad, ae, aZ, a0, af, ag int32
	var a1, B, i, ah, ai, aj, j, ak, a2 float64
	var al, am int64
	_, _, _, _, _, _, _, _ = aq, aD, aE, aG, aI, aV, aW, aZ
	an = 0
	ao = m.G0
	d = ao - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, _consts[119]))
	if l1 < 1 {
		o = an
		x = q
		goto c
	}
	ap = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = *(*float64)(unsafe.Add(a, _consts[120]))
	k = C + l0<<3
	r = l0 + 1
	s = ap
	D = q
	B = a1
h:
	E = base.I32_trunc_sat_f64_u(B)
	F = *(*int32)(unsafe.Add(a, uint32(k+E)))
	if F <= s {
		n = D
		aj = B
		T = E
		goto i
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[119]))
	G = (ar + 1) << 3
	t = *(*int32)(unsafe.Add(a, _consts[121]))
	if G <= t {
		goto j
	}
	if t != 0 {
		goto k
	}
	i = float64(4096)
l:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto d
	}
	H = base.I32_trunc_sat_f64_s(i)
m:
	b = H
n:
	if b < G {
		b = b << 1
		goto n
	}
	if uint32(b) < 8193 {
		goto o
	}
	at = Fn1760(m, b, 0)
	a = m.M
	g = at
a:
	J = 2147483647
	if uint32(g) < uint32(J) {
		goto p
	}
	v = J
q:
	ah = *(*float64)(unsafe.Add(a, _consts[120]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto e
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[119]))
	K = aC << 3
	if K == aB {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, L+v, L+base.I32_trunc_sat_f64_u(ah), K)
e:
	*(*int64)(unsafe.Add(a, _consts[122])) = 195
	aD = 0
	*(*float64)(unsafe.Add(a, _consts[120])) = base.F64_convert_i32_u(v)
	*(*int32)(unsafe.Add(a, _consts[121])) = b
j:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(d))) = al
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[119]))
	ai = *(*float64)(unsafe.Add(a, _consts[120]))
	N = base.I32_trunc_sat_f64_u(ai)
	O = aF<<3 + N
	P = 2147483647
	if uint32(O) < uint32(P) {
		goto r
	}
	Q = P
s:
	R = C + Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = F + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = s
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[119]))
	S = aH + 1
	*(*int32)(unsafe.Add(a, _consts[119])) = S
	n = S
	aj = ai
	T = N
i:
	U = *(*int32)(unsafe.Add(a, uint32(k+T+4)))
	w = U + 1
	if l2 <= U {
		o = w
		x = n
		goto c
	}
	if r < l1+l0 {
		k = k + 8
		r = r + 1
		s = w
		D = n
		B = aj
		goto h
	}
	o = w
	x = n
c:
	if l2 < o {
		ag = x
		goto t
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[119]))
	V = (aJ + 1) << 3
	y = *(*int32)(unsafe.Add(a, _consts[121]))
	if V <= y {
		goto u
	}
	if y != 0 {
		goto v
	}
	j = float64(4096)
w:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto f
	}
	W = base.I32_trunc_sat_f64_s(j)
x:
	c = W
y:
	if c < V {
		c = c << 1
		goto y
	}
	if uint32(c) < 8193 {
		goto z
	}
	aL = Fn1760(m, c, 0)
	a = m.M
	h = aL
b:
	Y = 2147483647
	if uint32(h) < uint32(Y) {
		goto A
	}
	A = Y
B:
	ak = *(*float64)(unsafe.Add(a, _consts[120]))
	if base.F64_eq(ak, float64(0)) != 0 {
		goto g
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[119]))
	Z = aU << 3
	if Z == aT {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aa+A, aa+base.I32_trunc_sat_f64_u(ak), Z)
g:
	*(*int64)(unsafe.Add(a, _consts[122])) = 195
	aV = 0
	*(*float64)(unsafe.Add(a, _consts[120])) = base.F64_convert_i32_u(A)
	*(*int32)(unsafe.Add(a, _consts[121])) = c
u:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(d))) = am
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*int32)(unsafe.Add(a, _consts[119]))
	a2 = *(*float64)(unsafe.Add(a, _consts[120]))
	ab = aY<<3 + base.I32_trunc_sat_f64_u(a2)
	ac = 2147483647
	if uint32(ab) < uint32(ac) {
		goto C
	}
	ad = ac
D:
	ae = aX + ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(ae))) = o
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[119]))
	af = a0 + 1
	*(*int32)(unsafe.Add(a, _consts[119])) = af
	ag = af
t:
	m.G0 = d + 16
	return ag - q
d:
	as = Fn1747(m, i)
	a = m.M
	H = as
	goto m
k:
	i = base.F64_convert_i32_s(t)
	goto l
o:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[97]))))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[5]))))
	u = I * 12
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	au = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	if uint32(au) <= uint32(e) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6]))) = e + l
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	ax = 254
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(e)>>4)))) = uint8(ax)
	if l == av {
		g = e
		goto a
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, az+e, ay, l)
	g = e
	goto a
E:
	aA = Fn1760(m, l, 0)
	a = m.M
	g = aA
	goto a
p:
	v = g
	goto q
r:
	Q = O
	goto s
f:
	aK = Fn1747(m, j)
	a = m.M
	W = aK
	goto x
v:
	j = base.F64_convert_i32_s(y)
	goto w
z:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+7)>>3))+uint32(_consts[97]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[5]))))
	z = X * 12
	f = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	if uint32(aM) <= uint32(f) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))) = f + p
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[8]))
	aP = 254
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(f)>>4)))) = uint8(aP)
	if p == aN {
		h = f
		goto b
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aR+f, aQ, p)
	h = f
	goto b
F:
	aS = Fn1760(m, p, 0)
	a = m.M
	h = aS
	goto b
A:
	A = h
	goto B
C:
	ad = ab
	goto D
}
func Fn764(m *base.Module, l0 int32) int32 {
	a := m.M
	var a3, r, c, s, a4, U, a5, a6, a7, V, W, D, E, a8, t, d int32
	var u, a9, X, ba, bb, bc, Y, Z, F, G, aa, v, ab, bd, ac, H int32
	var ad, be, ae, af, I, ag, ah, ai, bf, bg, aj, ak, al, j, b, w int32
	var am, an, ao, ap, J, aq, bh, x, e, y, bi, ar, bj, bk, bl, as int32
	var at, K, L, au, z, av, bm, aw, N, ax, bn, ay, az, O, aA, aB int32
	var aC, bo, bp, aD, aE, aF, k, f, aG, aH, P, aI, aJ, aK, bq, br int32
	var A, g, B, bs, aL, bt, bu, bv, aM, aN, Q, R, aO, C, aP, bw int32
	var aQ, S, aR, bx, aS, aT, T, aU, aV, aW, by, bz, aX, aY, aZ, l int32
	var h, a0, a1, a2, n int32
	var bA, bB, bC, bD, bE, o, bF, bG, i, bH, bI, bJ, p, bK, bL, bM float64
	var bN, bO, q, bP float64
	_, _, _, _ = a3, a8, bh, br
	a3 = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	bA = *(*float64)(unsafe.Add(a, _consts[117]))
	c = r + l0*24 + base.I32_trunc_sat_f64_u(bA)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch s + -1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		n = 1
		goto d
	default:
	}
	if s&251 != 0 {
		goto r
	}
	return 0
d:
	return n
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 != 0 {
		goto s
	}
	return 65535
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 65535 < a4 {
		goto t
	}
	U = 1
u:
	return U
t:
	U = 2
	goto u
s:
	bB = *(*float64)(unsafe.Add(a, _consts[120]))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(r+base.I32_trunc_sat_f64_u(bB)+a6<<3)))
	if 65535 < a7 {
		goto v
	}
	V = 1
w:
	return V
v:
	V = 2
	goto w
r:
	if s&253 == 5 {
		return 0
	}
	switch s + -6 {
	case 0, 3:
		goto x
	default:
		n = 0
		goto d
	case 2:
		goto y
	case 4:
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aK == aJ {
		n = aJ
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	bM = *(*float64)(unsafe.Add(a, _consts[117]))
	g = A + bq*24 + base.I32_trunc_sat_f64_u(bM)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch B + -1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		l = 1
		goto e
	default:
	}
	if B&251 != 0 {
		goto B
	}
	h = 0
a:
	a0 = h * aK
	a1 = 65535
	if a0 < a1 {
		goto C
	}
	a2 = a1
D:
	n = a2
	goto d
x:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap == -1 {
		n = 0
		goto d
	}
	J = ap
	aq = 0
E:
	bh = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*float64)(unsafe.Add(a, _consts[117]))
	e = x + J*24 + base.I32_trunc_sat_f64_u(bH)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch y + -1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		k = 1
		goto f
	default:
	}
	if y&251 != 0 {
		goto H
	}
	f = 0
b:
	aG = f + aq
	aH = 65535
	if aG < aH {
		goto I
	}
	P = aH
J:
	bL = *(*float64)(unsafe.Add(a, _consts[117]))
	aI = *(*int32)(unsafe.Add(a, uint32(r+J*24+base.I32_trunc_sat_f64_u(bL))+16))
	if aI != -1 {
		J = aI
		aq = P
		goto E
	}
	n = P
	goto d
y:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W == -1 {
		goto h
	}
	D = W
	E = 65535
K:
	a8 = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = *(*float64)(unsafe.Add(a, _consts[117]))
	d = t + D*24 + base.I32_trunc_sat_f64_u(bC)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch u + -1 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		j = 1
		goto g
	default:
	}
	if u&251 != 0 {
		goto N
	}
	b = 0
c:
	if b < E {
		goto O
	}
	w = E
P:
	bG = *(*float64)(unsafe.Add(a, _consts[117]))
	am = *(*int32)(unsafe.Add(a, uint32(r+D*24+base.I32_trunc_sat_f64_u(bG))+16))
	if am != -1 {
		D = am
		E = w
		goto K
	}
	if w == 65535 {
		goto h
	}
	i = base.F64_convert_i32_s(w)
Q:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto i
	}
	return base.I32_trunc_sat_f64_s(i)
h:
	i = float64(0)
	goto Q
g:
	b = j
	goto c
M:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ba != 0 {
		goto R
	}
	b = 65535
	goto c
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 65535 < a9 {
		goto S
	}
	X = 1
T:
	b = X
	goto c
S:
	X = 2
	goto T
R:
	bD = *(*float64)(unsafe.Add(a, _consts[120]))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(t+base.I32_trunc_sat_f64_u(bD)+bb<<3)))
	if 65535 < bc {
		goto U
	}
	Y = 1
V:
	b = Y
	goto c
U:
	Y = 2
	goto V
N:
	if u&253 == 5 {
		b = 0
		goto c
	}
	switch u + -6 {
	case 0, 3:
		goto W
	default:
		j = 0
		goto g
	case 2:
		goto X
	case 4:
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ai == ah {
		j = ah
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = Fn764(m, bf)
	a = m.M
	aj = bg * ai
	ak = 65535
	if aj < ak {
		goto Y
	}
	al = ak
Z:
	j = al
	goto g
W:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ac == -1 {
		j = 0
		goto g
	}
	H = ac
	ad = 0
aa:
	be = Fn764(m, H)
	a = m.M
	ae = be + ad
	af = 65535
	if ae < af {
		goto ab
	}
	I = af
ac:
	bF = *(*float64)(unsafe.Add(a, _consts[117]))
	ag = *(*int32)(unsafe.Add(a, uint32(t+H*24+base.I32_trunc_sat_f64_u(bF))+16))
	if ag != -1 {
		H = ag
		ad = I
		goto aa
	}
	j = I
	goto g
X:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z == -1 {
		goto j
	}
	F = Z
	G = 65535
ad:
	aa = Fn764(m, F)
	a = m.M
	if aa < G {
		goto ae
	}
	v = G
af:
	bE = *(*float64)(unsafe.Add(a, _consts[117]))
	ab = *(*int32)(unsafe.Add(a, uint32(t+F*24+base.I32_trunc_sat_f64_u(bE))+16))
	if ab != -1 {
		F = ab
		G = v
		goto ad
	}
	if v == 65535 {
		goto j
	}
	o = base.F64_convert_i32_s(v)
ag:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto k
	}
	b = base.I32_trunc_sat_f64_s(o)
	goto c
j:
	o = float64(0)
	goto ag
ae:
	v = aa
	goto af
k:
	bd = Fn1747(m, o)
	a = m.M
	b = bd
	goto c
ab:
	I = ae
	goto ac
Y:
	al = aj
	goto Z
O:
	w = b
	goto P
i:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ah
	}
	an = 2147483647
ai:
	if base.F64_ne(i, i) != 0 {
		goto aj
	}
	ao = an
ak:
	return ao
ah:
	an = -2147483648
	goto ai
aj:
	ao = 0
	goto ak
f:
	f = k
	goto b
G:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bj != 0 {
		goto al
	}
	f = 65535
	goto b
F:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 65535 < bi {
		goto am
	}
	ar = 1
an:
	f = ar
	goto b
am:
	ar = 2
	goto an
al:
	bI = *(*float64)(unsafe.Add(a, _consts[120]))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(x+base.I32_trunc_sat_f64_u(bI)+bk<<3)))
	if 65535 < bl {
		goto ao
	}
	as = 1
ap:
	f = as
	goto b
ao:
	as = 2
	goto ap
H:
	if y&253 == 5 {
		f = 0
		goto b
	}
	switch y + -6 {
	case 0, 3:
		goto aq
	default:
		k = 0
		goto f
	case 2:
		goto ar
	case 4:
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aC == aB {
		k = aB
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bp = Fn764(m, bo)
	a = m.M
	aD = bp * aC
	aE = 65535
	if aD < aE {
		goto as
	}
	aF = aE
at:
	k = aF
	goto f
aq:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aw == -1 {
		k = 0
		goto f
	}
	N = aw
	ax = 0
au:
	bn = Fn764(m, N)
	a = m.M
	ay = bn + ax
	az = 65535
	if ay < az {
		goto av
	}
	O = az
aw:
	bK = *(*float64)(unsafe.Add(a, _consts[117]))
	aA = *(*int32)(unsafe.Add(a, uint32(x+N*24+base.I32_trunc_sat_f64_u(bK))+16))
	if aA != -1 {
		N = aA
		ax = O
		goto au
	}
	k = O
	goto f
ar:
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if at == -1 {
		goto l
	}
	K = at
	L = 65535
ax:
	au = Fn764(m, K)
	a = m.M
	if au < L {
		goto ay
	}
	z = L
az:
	bJ = *(*float64)(unsafe.Add(a, _consts[117]))
	av = *(*int32)(unsafe.Add(a, uint32(x+K*24+base.I32_trunc_sat_f64_u(bJ))+16))
	if av != -1 {
		K = av
		L = z
		goto ax
	}
	if z == 65535 {
		goto l
	}
	p = base.F64_convert_i32_s(z)
aA:
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto m
	}
	f = base.I32_trunc_sat_f64_s(p)
	goto b
l:
	p = float64(0)
	goto aA
ay:
	z = au
	goto az
m:
	bm = Fn1747(m, p)
	a = m.M
	f = bm
	goto b
av:
	O = ay
	goto aw
as:
	aF = aD
	goto at
I:
	P = aG
	goto J
e:
	h = l
	goto a
A:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bt != 0 {
		goto aB
	}
	h = 65535
	goto a
z:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 65535 < bs {
		goto aC
	}
	aL = 1
aD:
	h = aL
	goto a
aC:
	aL = 2
	goto aD
aB:
	bN = *(*float64)(unsafe.Add(a, _consts[120]))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(bN)+bu<<3)))
	if 65535 < bv {
		goto aE
	}
	aM = 1
aF:
	h = aM
	goto a
aE:
	aM = 2
	goto aF
B:
	if B&253 == 5 {
		h = 0
		goto a
	}
	switch B + -6 {
	case 0, 3:
		goto aG
	default:
		l = 0
		goto e
	case 2:
		goto aH
	case 4:
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aW == aV {
		l = aV
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bz = Fn764(m, by)
	a = m.M
	aX = bz * aW
	aY = 65535
	if aX < aY {
		goto aI
	}
	aZ = aY
aJ:
	l = aZ
	goto e
aG:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aQ == -1 {
		l = 0
		goto e
	}
	S = aQ
	aR = 0
aK:
	bx = Fn764(m, S)
	a = m.M
	aS = bx + aR
	aT = 65535
	if aS < aT {
		goto aL
	}
	T = aT
aM:
	bP = *(*float64)(unsafe.Add(a, _consts[117]))
	aU = *(*int32)(unsafe.Add(a, uint32(A+S*24+base.I32_trunc_sat_f64_u(bP))+16))
	if aU != -1 {
		S = aU
		aR = T
		goto aK
	}
	l = T
	goto e
aH:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aN == -1 {
		goto n
	}
	Q = aN
	R = 65535
aN:
	aO = Fn764(m, Q)
	a = m.M
	if aO < R {
		goto aO
	}
	C = R
aP:
	bO = *(*float64)(unsafe.Add(a, _consts[117]))
	aP = *(*int32)(unsafe.Add(a, uint32(A+Q*24+base.I32_trunc_sat_f64_u(bO))+16))
	if aP != -1 {
		Q = aP
		R = C
		goto aN
	}
	if C == 65535 {
		goto n
	}
	q = base.F64_convert_i32_s(C)
aQ:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto o
	}
	h = base.I32_trunc_sat_f64_s(q)
	goto a
n:
	q = float64(0)
	goto aQ
aO:
	C = aO
	goto aP
o:
	bw = Fn1747(m, q)
	a = m.M
	h = bw
	goto a
aL:
	T = aS
	goto aM
aI:
	aZ = aX
	goto aJ
C:
	a2 = a0
	goto D
}
func Fn787(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, j, d, g, k, l, h, n, o int64
	var p, b, q, r, i, s int32
	var t, u float64
	e = 0
	p = m.G0
	b = p - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q != 5 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*int64)(unsafe.Add(a, uint32(r+base.I32_trunc_sat_f64_u(t))))
	if 18444492273895866367 < uint64(c) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
a:
	f = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	if base.I32_wrap_i64(f) != 0 {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.I32_trunc_sat_f64_u(u) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4662316329863217152
e:
	m.G0 = b + 144
	return
c:
	Fn1758(m, 42, 4952)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c&4398046511104 != 0 {
		i = b + 96
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
b:
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	g = 4662333922049261568
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	k = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn739(m, b+112, b+48, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	h = 4662351514235305984
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	n = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	Fn739(m, l0, b+16, b)
	a = m.M
	goto e
f:
	return
}
func Fn824(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f int32
	var g, h, c, d, i, j, k int64
	var l float64
	e = m.G0
	b = e - 80
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	Fn802(m, b+64, b+32)
	a = m.M
	l = *(*float64)(unsafe.Add(a, uint32(b)+64))
	if base.F64_eq(l, float64(0)) != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
b:
	m.G0 = b + 80
	return
a:
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_s(l2)
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn789(m, l0, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
	return
}
func Fn844(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, A, B, c, p, i, C, D, E, j, F, G int64
	var H, b, q, r, k, f, I, J, K, L, d, N, s, g, t, u int32
	var l, O, P, Q, R, v, n, S, T, U, h int32
	var V, w, x, y, z, o float64
	e = 0
	H = m.G0
	b = H - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	q = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[5]))))
	k = q * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	I = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[7])))
	if uint32(I) <= uint32(f) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6]))) = f + r
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	K = 72
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(f)>>4)))) = uint8(K)
	d = f
g:
	N = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	g = s + d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	t = d + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	base.MemoryFill(m, s+t, int32(0), int32(32))
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = u + base.I32_trunc_sat_f64_u(V)
h:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	Fn613(m, b+64, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(P) < 3 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(Q) <= 2 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = *(*int64)(unsafe.Add(a, uint32(u+R)+16))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
b:
	i = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	if 1 < uint64(i+-1) {
		goto k
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+48))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto d
	}
e:
	F = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn1842(m, b+80, d, b)
	a = m.M
	goto h
f:
	L = Fn1760(m, r, 72)
	a = m.M
	d = L
	goto g
i:
	return
a:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	goto b
j:
	if c&4398046511104 != 0 {
		v = b + 80
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 96
	return
k:
	if i == 0 {
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	n = b + 16
	j = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if j != 1 {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(n)))
	z = float64(0)
	h = base.F64_gt(y, z) | base.F64_lt(y, z)
c:
	if h == 0 {
		goto e
	}
	goto d
l:
	o = *(*float64)(unsafe.Add(a, uint32(n)))
	if j&-129 == 67 {
		S = 0
		T = *(*int32)(unsafe.Add(a, _consts[1]))
		U = *(*int32)(unsafe.Add(a, uint32(T+base.I32_trunc_sat_f64_u(o))))
		h = base.B2i32(U != S)
		goto c
	}
	if j == 4 {
		h = base.F64_ne(o, float64(0))
		goto c
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(o) != 0)
	goto c
}
func Fn850(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, ak, G, r, H, I, J, b, al, d, i, am, an, ao, s, ap int32
	var l, t, e, aq, ar, as, at, au, u, av, aw, ax, ay, K, n, v int32
	var f, az, aA, aB, aC, aD, aE, aF, g, j, aG, aH, aI, w, aJ, o int32
	var x, h, aK, aL, aM, aN, aO, y, aP, aQ, aR, aS, k, L, z, aT int32
	var N, O, aU int32
	var c, P float64
	var aV, aW, Q, A, aX, aY, R, S, B, T, C, U, V, p, W, X int64
	var Y, aZ, a0, a1, Z, D, a2, a3, aa, ab, E, ac, F, ad, ae, q int64
	var af, ag, ah, a4, ai int64
	_, _, _, _, _, _, _, _ = aj, an, av, ay, aH, aP, aS, aU
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[123]))
	G = ak + l1
	r = *(*int32)(unsafe.Add(a, _consts[124]))
	if G <= r {
		goto d
	}
	if r != 0 {
		goto i
	}
	c = float64(4096)
j:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	J = base.I32_trunc_sat_f64_s(c)
k:
	b = J
l:
	if b < G {
		b = b << 1
		goto l
	}
	if uint32(b) < 8193 {
		goto m
	}
	al = m.G0
	d = al - 32
	m.G0 = d
	i = b
f:
	am = *(*int32)(unsafe.Add(a, _consts[18]))
	if am != 0 {
		goto n
	}
	Fn1762(m)
	a = m.M
	goto f
d:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	return
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto o
	}
	H = 2147483647
p:
	if base.F64_ne(c, c) != 0 {
		goto q
	}
	I = H
r:
	J = I
	goto k
i:
	c = base.F64_convert_i32_s(r)
	goto j
o:
	H = -2147483648
	goto p
q:
	I = 0
	goto r
a:
	L = 2147483647
	if uint32(k) < uint32(L) {
		goto s
	}
	z = L
t:
	P = *(*float64)(unsafe.Add(a, _consts[125]))
	if base.F64_eq(P, float64(0)) != 0 {
		goto g
	}
	aT = 0
	N = *(*int32)(unsafe.Add(a, _consts[123]))
	if N == aT {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, O+z, O+base.I32_trunc_sat_f64_u(P), N)
g:
	*(*int64)(unsafe.Add(a, _consts[126])) = 195
	aU = 0
	*(*float64)(unsafe.Add(a, _consts[125])) = base.F64_convert_i32_u(z)
	*(*int32)(unsafe.Add(a, _consts[124])) = b
	goto d
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[97]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[5]))))
	v = K * 12
	f = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	if uint32(az) <= uint32(f) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6]))) = f + n
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[8]))
	aC = 254
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(f)>>4)))) = uint8(aC)
	if n == aA {
		k = f
		goto a
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aE+f, aD, n)
	k = f
	goto a
v:
	k = u
	goto a
w:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aw
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	aZ = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aZ) >> 20)
	ax = *(*int32)(unsafe.Add(a, _consts[99]))
	ay = Fn1732(m, ax, 33561946, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6]))) = e + l
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
	as = -2
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(e)>>4)))) = uint8(as)
	if l == 0 {
		u = e
		goto b
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, au+e, at, l)
	u = e
	goto b
n:
	an = 0
	aV = *(*int64)(unsafe.Add(a, _consts[100]))
	aW = *(*int64)(unsafe.Add(a, _consts[101]))
	Q = aV + aW
	A = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	aX = *(*int64)(unsafe.Add(a, _consts[103]))
	if aX < 51 {
		C = A
		goto y
	}
	aY = *(*int64)(unsafe.Add(a, _consts[104]))
	R = aY << 1
	S = 134217728
	if R < S {
		goto z
	}
	B = S
A:
	if A < B {
		goto B
	}
	T = A
C:
	C = T
y:
	U = 134217728
	V = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	if uint64(V) < uint64(U) {
		goto D
	}
	p = 0
E:
	W = 1048576
	if uint64(W) < uint64(p) {
		goto F
	}
	X = W
G:
	if uint64(p) < uint64(C) {
		goto H
	}
	Y = C
I:
	if Q < Y {
		goto J
	}
	*(*int64)(unsafe.Add(a, _consts[100])) = 0
	Fn1781(m, Q)
	a = m.M
J:
	if uint32(i) < 8193 {
		goto K
	}
	ao = Fn1782(m, i, 0)
	a = m.M
	u = ao
	goto b
z:
	B = R
	goto A
B:
	T = B
	goto C
D:
	p = int64(uint64(U-V) >> 2)
	goto E
F:
	X = p
	goto G
H:
	Y = X
	goto I
K:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[97]))))
	ap = Fn1780(m, s)
	a = m.M
	if ap == 0 {
		goto w
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[5]))))
	t = s * 12
	e = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	if uint32(aq) <= uint32(e) {
		i = l
		goto f
	}
	goto x
u:
	aF = m.G0
	g = aF - 32
	m.G0 = g
	j = n
h:
	aG = *(*int32)(unsafe.Add(a, _consts[18]))
	if aG != 0 {
		goto L
	}
	Fn1762(m)
	a = m.M
	goto h
M:
	k = y
	goto a
N:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aQ
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	a4 = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a4) >> 20)
	aR = *(*int32)(unsafe.Add(a, _consts[99]))
	aS = Fn1732(m, aR, 33561946, g)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = h + o
	aL = *(*int32)(unsafe.Add(a, _consts[8]))
	aM = -2
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(h)>>4)))) = uint8(aM)
	if o == 0 {
		y = h
		goto c
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aO+h, aN, o)
	y = h
	goto c
L:
	aH = 0
	a0 = *(*int64)(unsafe.Add(a, _consts[100]))
	a1 = *(*int64)(unsafe.Add(a, _consts[101]))
	Z = a0 + a1
	D = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	a2 = *(*int64)(unsafe.Add(a, _consts[103]))
	if a2 < 51 {
		F = D
		goto P
	}
	a3 = *(*int64)(unsafe.Add(a, _consts[104]))
	aa = a3 << 1
	ab = 134217728
	if aa < ab {
		goto Q
	}
	E = ab
R:
	if D < E {
		goto S
	}
	ac = D
T:
	F = ac
P:
	ad = 134217728
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	if uint64(ae) < uint64(ad) {
		goto U
	}
	q = 0
V:
	af = 1048576
	if uint64(af) < uint64(q) {
		goto W
	}
	ag = af
X:
	if uint64(q) < uint64(F) {
		goto Y
	}
	ah = F
Z:
	if Z < ah {
		goto aa
	}
	*(*int64)(unsafe.Add(a, _consts[100])) = 0
	Fn1781(m, Z)
	a = m.M
aa:
	if uint32(j) < 8193 {
		goto ab
	}
	aI = Fn1782(m, j, 0)
	a = m.M
	y = aI
	goto c
Q:
	E = aa
	goto R
S:
	ac = E
	goto T
U:
	q = int64(uint64(ad-ae) >> 2)
	goto V
W:
	ag = q
	goto X
Y:
	ah = ag
	goto Z
ab:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[97]))))
	aJ = Fn1780(m, w)
	a = m.M
	if aJ == 0 {
		goto N
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[5]))))
	x = w * 12
	h = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if uint32(aK) <= uint32(h) {
		j = o
		goto h
	}
	goto O
s:
	z = k
	goto t
}
func Fn851(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, r, I, s, J, K, L, b, ak, d, i, al, am, an, t, ao int32
	var l, u, e, ap, aq, ar, as, at, v, au, av, aw, ax, N, n, w int32
	var f, ay, az, aA, aB, aC, aD, aE, g, j, aF, aG, aH, x, aI, o int32
	var y, h, aJ, aK, aL, aM, aN, z, aO, aP, aQ, aR, k, O, A, P int32
	var aS, aT int32
	var c, Q float64
	var aU, aV, R, B, aW, aX, S, T, C, U, D, V, W, p, X, Y int64
	var Z, aY, aZ, a0, aa, E, a1, a2, ab, ac, F, ad, G, ae, af, q int64
	var ag, ah, ai, a3, aj int64
	_, _, _, _, _, _, _ = am, au, ax, aG, aO, aR, aS
	H = 20
	r = l1 * H
	I = r + H
	s = *(*int32)(unsafe.Add(a, _consts[127]))
	if I <= s {
		goto d
	}
	if s != 0 {
		goto i
	}
	c = float64(8192)
j:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	L = base.I32_trunc_sat_f64_s(c)
k:
	b = L
l:
	if b < I {
		b = b << 1
		goto l
	}
	if 67108865 <= b {
		goto m
	}
	if uint32(b) < 8193 {
		goto n
	}
	ak = m.G0
	d = ak - 32
	m.G0 = d
	i = b
f:
	al = *(*int32)(unsafe.Add(a, _consts[18]))
	if al != 0 {
		goto o
	}
	Fn1762(m)
	a = m.M
	goto f
m:
	Fn1758(m, 45, 30904)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	return
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto q
	}
	J = 2147483647
r:
	if base.F64_ne(c, c) != 0 {
		goto s
	}
	K = J
t:
	L = K
	goto k
i:
	c = base.F64_convert_i32_s(s)
	goto j
q:
	J = -2147483648
	goto r
s:
	K = 0
	goto t
a:
	O = 2147483647
	if uint32(k) < uint32(O) {
		goto u
	}
	A = O
v:
	Q = *(*float64)(unsafe.Add(a, _consts[128]))
	if base.F64_eq(Q, float64(0)) != 0 {
		goto g
	}
	if r == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, P+A, P+base.I32_trunc_sat_f64_u(Q), r)
g:
	*(*int64)(unsafe.Add(a, _consts[129])) = 195
	aS = 0
	*(*float64)(unsafe.Add(a, _consts[128])) = base.F64_convert_i32_u(A)
	*(*int32)(unsafe.Add(a, _consts[127])) = b
	goto d
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[97]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[5]))))
	w = N * 12
	f = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	if uint32(ay) <= uint32(f) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6]))) = f + n
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[8]))
	aB = 254
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(f)>>4)))) = uint8(aB)
	if n == az {
		k = f
		goto a
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aD+f, aC, n)
	k = f
	goto a
x:
	k = v
	goto a
y:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = av
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	aY = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aY) >> 20)
	aw = *(*int32)(unsafe.Add(a, _consts[99]))
	ax = Fn1732(m, aw, 33561946, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6]))) = e + l
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	ar = -2
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(e)>>4)))) = uint8(ar)
	if l == 0 {
		v = e
		goto b
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, at+e, as, l)
	v = e
	goto b
o:
	am = 0
	aU = *(*int64)(unsafe.Add(a, _consts[100]))
	aV = *(*int64)(unsafe.Add(a, _consts[101]))
	R = aU + aV
	B = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	aW = *(*int64)(unsafe.Add(a, _consts[103]))
	if aW < 51 {
		D = B
		goto A
	}
	aX = *(*int64)(unsafe.Add(a, _consts[104]))
	S = aX << 1
	T = 134217728
	if S < T {
		goto B
	}
	C = T
C:
	if B < C {
		goto D
	}
	U = B
E:
	D = U
A:
	V = 134217728
	W = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	if uint64(W) < uint64(V) {
		goto F
	}
	p = 0
G:
	X = 1048576
	if uint64(X) < uint64(p) {
		goto H
	}
	Y = X
I:
	if uint64(p) < uint64(D) {
		goto J
	}
	Z = D
K:
	if R < Z {
		goto L
	}
	*(*int64)(unsafe.Add(a, _consts[100])) = 0
	Fn1781(m, R)
	a = m.M
L:
	if uint32(i) < 8193 {
		goto M
	}
	an = Fn1782(m, i, 0)
	a = m.M
	v = an
	goto b
B:
	C = S
	goto C
D:
	U = C
	goto E
F:
	p = int64(uint64(V-W) >> 2)
	goto G
H:
	Y = p
	goto I
J:
	Z = Y
	goto K
M:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[97]))))
	ao = Fn1780(m, t)
	a = m.M
	if ao == 0 {
		goto y
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[5]))))
	u = t * 12
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	if uint32(ap) <= uint32(e) {
		i = l
		goto f
	}
	goto z
w:
	aE = m.G0
	g = aE - 32
	m.G0 = g
	j = n
h:
	aF = *(*int32)(unsafe.Add(a, _consts[18]))
	if aF != 0 {
		goto N
	}
	Fn1762(m)
	a = m.M
	goto h
O:
	k = z
	goto a
P:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aP
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	a3 = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a3) >> 20)
	aQ = *(*int32)(unsafe.Add(a, _consts[99]))
	aR = Fn1732(m, aQ, 33561946, g)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6]))) = h + o
	aK = *(*int32)(unsafe.Add(a, _consts[8]))
	aL = -2
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(h)>>4)))) = uint8(aL)
	if o == 0 {
		z = h
		goto c
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aN+h, aM, o)
	z = h
	goto c
N:
	aG = 0
	aZ = *(*int64)(unsafe.Add(a, _consts[100]))
	a0 = *(*int64)(unsafe.Add(a, _consts[101]))
	aa = aZ + a0
	E = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	a1 = *(*int64)(unsafe.Add(a, _consts[103]))
	if a1 < 51 {
		G = E
		goto R
	}
	a2 = *(*int64)(unsafe.Add(a, _consts[104]))
	ab = a2 << 1
	ac = 134217728
	if ab < ac {
		goto S
	}
	F = ac
T:
	if E < F {
		goto U
	}
	ad = E
V:
	G = ad
R:
	ae = 134217728
	af = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	if uint64(af) < uint64(ae) {
		goto W
	}
	q = 0
X:
	ag = 1048576
	if uint64(ag) < uint64(q) {
		goto Y
	}
	ah = ag
Z:
	if uint64(q) < uint64(G) {
		goto aa
	}
	ai = G
ab:
	if aa < ai {
		goto ac
	}
	*(*int64)(unsafe.Add(a, _consts[100])) = 0
	Fn1781(m, aa)
	a = m.M
ac:
	if uint32(j) < 8193 {
		goto ad
	}
	aH = Fn1782(m, j, 0)
	a = m.M
	z = aH
	goto c
S:
	F = ab
	goto T
U:
	ad = F
	goto V
W:
	q = int64(uint64(ae-af) >> 2)
	goto X
Y:
	ah = q
	goto Z
aa:
	ai = ah
	goto ab
ad:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[97]))))
	aI = Fn1780(m, x)
	a = m.M
	if aI == 0 {
		goto P
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[5]))))
	y = x * 12
	h = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	if uint32(aJ) <= uint32(h) {
		j = o
		goto h
	}
	goto Q
u:
	A = k
	goto v
p:
	return
}
func Fn861(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, ak, G, r, H, I, J, b, al, d, i, am, an, ao, s, ap int32
	var l, t, e, aq, ar, as, at, au, u, av, aw, ax, ay, K, n, v int32
	var f, az, aA, aB, aC, aD, aE, aF, g, j, aG, aH, aI, w, aJ, o int32
	var x, h, aK, aL, aM, aN, aO, y, aP, aQ, aR, aS, k, L, z, aT int32
	var aU, N, O, aV int32
	var c, P float64
	var aW, aX, Q, A, aY, aZ, R, S, B, T, C, U, V, p, W, X int64
	var Y, a0, a1, a2, Z, D, a3, a4, aa, ab, E, ac, F, ad, ae, q int64
	var af, ag, ah, a5, ai int64
	_, _, _, _, _, _, _, _ = aj, an, av, ay, aH, aP, aS, aV
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[119]))
	G = (ak + l1) << 3
	r = *(*int32)(unsafe.Add(a, _consts[121]))
	if G <= r {
		goto d
	}
	if r != 0 {
		goto i
	}
	c = float64(4096)
j:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	J = base.I32_trunc_sat_f64_s(c)
k:
	b = J
l:
	if b < G {
		b = b << 1
		goto l
	}
	if uint32(b) < 8193 {
		goto m
	}
	al = m.G0
	d = al - 32
	m.G0 = d
	i = b
f:
	am = *(*int32)(unsafe.Add(a, _consts[18]))
	if am != 0 {
		goto n
	}
	Fn1762(m)
	a = m.M
	goto f
d:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	return
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto o
	}
	H = 2147483647
p:
	if base.F64_ne(c, c) != 0 {
		goto q
	}
	I = H
r:
	J = I
	goto k
i:
	c = base.F64_convert_i32_s(r)
	goto j
o:
	H = -2147483648
	goto p
q:
	I = 0
	goto r
a:
	L = 2147483647
	if uint32(k) < uint32(L) {
		goto s
	}
	z = L
t:
	P = *(*float64)(unsafe.Add(a, _consts[120]))
	if base.F64_eq(P, float64(0)) != 0 {
		goto g
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[119]))
	N = aU << 3
	if N == aT {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, O+z, O+base.I32_trunc_sat_f64_u(P), N)
g:
	*(*int64)(unsafe.Add(a, _consts[122])) = 195
	aV = 0
	*(*float64)(unsafe.Add(a, _consts[120])) = base.F64_convert_i32_u(z)
	*(*int32)(unsafe.Add(a, _consts[121])) = b
	goto d
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[97]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[5]))))
	v = K * 12
	f = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	if uint32(az) <= uint32(f) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6]))) = f + n
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[8]))
	aC = 254
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(f)>>4)))) = uint8(aC)
	if n == aA {
		k = f
		goto a
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aE+f, aD, n)
	k = f
	goto a
v:
	k = u
	goto a
w:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aw
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	a0 = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(a0) >> 20)
	ax = *(*int32)(unsafe.Add(a, _consts[99]))
	ay = Fn1732(m, ax, 33561946, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6]))) = e + l
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
	as = -2
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(e)>>4)))) = uint8(as)
	if l == 0 {
		u = e
		goto b
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, au+e, at, l)
	u = e
	goto b
n:
	an = 0
	aW = *(*int64)(unsafe.Add(a, _consts[100]))
	aX = *(*int64)(unsafe.Add(a, _consts[101]))
	Q = aW + aX
	A = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	aY = *(*int64)(unsafe.Add(a, _consts[103]))
	if aY < 51 {
		C = A
		goto y
	}
	aZ = *(*int64)(unsafe.Add(a, _consts[104]))
	R = aZ << 1
	S = 134217728
	if R < S {
		goto z
	}
	B = S
A:
	if A < B {
		goto B
	}
	T = A
C:
	C = T
y:
	U = 134217728
	V = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	if uint64(V) < uint64(U) {
		goto D
	}
	p = 0
E:
	W = 1048576
	if uint64(W) < uint64(p) {
		goto F
	}
	X = W
G:
	if uint64(p) < uint64(C) {
		goto H
	}
	Y = C
I:
	if Q < Y {
		goto J
	}
	*(*int64)(unsafe.Add(a, _consts[100])) = 0
	Fn1781(m, Q)
	a = m.M
J:
	if uint32(i) < 8193 {
		goto K
	}
	ao = Fn1782(m, i, 0)
	a = m.M
	u = ao
	goto b
z:
	B = R
	goto A
B:
	T = B
	goto C
D:
	p = int64(uint64(U-V) >> 2)
	goto E
F:
	X = p
	goto G
H:
	Y = X
	goto I
K:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[97]))))
	ap = Fn1780(m, s)
	a = m.M
	if ap == 0 {
		goto w
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[5]))))
	t = s * 12
	e = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	if uint32(aq) <= uint32(e) {
		i = l
		goto f
	}
	goto x
u:
	aF = m.G0
	g = aF - 32
	m.G0 = g
	j = n
h:
	aG = *(*int32)(unsafe.Add(a, _consts[18]))
	if aG != 0 {
		goto L
	}
	Fn1762(m)
	a = m.M
	goto h
M:
	k = y
	goto a
N:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aQ
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	a5 = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a5) >> 20)
	aR = *(*int32)(unsafe.Add(a, _consts[99]))
	aS = Fn1732(m, aR, 33561946, g)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = h + o
	aL = *(*int32)(unsafe.Add(a, _consts[8]))
	aM = -2
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(h)>>4)))) = uint8(aM)
	if o == 0 {
		y = h
		goto c
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aO+h, aN, o)
	y = h
	goto c
L:
	aH = 0
	a1 = *(*int64)(unsafe.Add(a, _consts[100]))
	a2 = *(*int64)(unsafe.Add(a, _consts[101]))
	Z = a1 + a2
	D = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	a3 = *(*int64)(unsafe.Add(a, _consts[103]))
	if a3 < 51 {
		F = D
		goto P
	}
	a4 = *(*int64)(unsafe.Add(a, _consts[104]))
	aa = a4 << 1
	ab = 134217728
	if aa < ab {
		goto Q
	}
	E = ab
R:
	if D < E {
		goto S
	}
	ac = D
T:
	F = ac
P:
	ad = 134217728
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	if uint64(ae) < uint64(ad) {
		goto U
	}
	q = 0
V:
	af = 1048576
	if uint64(af) < uint64(q) {
		goto W
	}
	ag = af
X:
	if uint64(q) < uint64(F) {
		goto Y
	}
	ah = F
Z:
	if Z < ah {
		goto aa
	}
	*(*int64)(unsafe.Add(a, _consts[100])) = 0
	Fn1781(m, Z)
	a = m.M
aa:
	if uint32(j) < 8193 {
		goto ab
	}
	aI = Fn1782(m, j, 0)
	a = m.M
	y = aI
	goto c
Q:
	E = aa
	goto R
S:
	ac = E
	goto T
U:
	q = int64(uint64(ad-ae) >> 2)
	goto V
W:
	ag = q
	goto X
Y:
	ah = ag
	goto Z
ab:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[97]))))
	aJ = Fn1780(m, w)
	a = m.M
	if aJ == 0 {
		goto N
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[5]))))
	x = w * 12
	h = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if uint32(aK) <= uint32(h) {
		j = o
		goto h
	}
	goto O
s:
	z = k
	goto t
}
func Fn869(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, H, s, I, J, K, b, aj, d, i, ak, al, am, t, an, l int32
	var u, e, ao, ap, aq, ar, as, v, at, au, av, aw, L, n, w, f int32
	var ax, ay, az, aA, aB, aC, aD, g, j, aE, aF, aG, x, aH, o, y int32
	var h, aI, aJ, aK, aL, aM, z, aN, aO, aP, aQ, k, N, A, O, aR int32
	var c, P float64
	var aS, aT, Q, B, aU, aV, R, S, C, T, D, U, V, p, W, X int64
	var Y, aW, aX, aY, Z, E, aZ, a0, aa, ab, F, ac, G, ad, ae, q int64
	var af, ag, ah, a1, ai int64
	_, _, _, _, _, _, _ = al, at, aw, aF, aN, aQ, aR
	r = l1 << 3
	H = r + 8
	s = *(*int32)(unsafe.Add(a, _consts[130]))
	if H <= s {
		goto d
	}
	if s != 0 {
		goto i
	}
	c = float64(4096)
j:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	K = base.I32_trunc_sat_f64_s(c)
k:
	b = K
l:
	if b < H {
		b = b << 1
		goto l
	}
	if uint32(b) < 8193 {
		goto m
	}
	aj = m.G0
	d = aj - 32
	m.G0 = d
	i = b
f:
	ak = *(*int32)(unsafe.Add(a, _consts[18]))
	if ak != 0 {
		goto n
	}
	Fn1762(m)
	a = m.M
	goto f
d:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	return
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto o
	}
	I = 2147483647
p:
	if base.F64_ne(c, c) != 0 {
		goto q
	}
	J = I
r:
	K = J
	goto k
i:
	c = base.F64_convert_i32_s(s)
	goto j
o:
	I = -2147483648
	goto p
q:
	J = 0
	goto r
a:
	N = 2147483647
	if uint32(k) < uint32(N) {
		goto s
	}
	A = N
t:
	P = *(*float64)(unsafe.Add(a, _consts[131]))
	if base.F64_eq(P, float64(0)) != 0 {
		goto g
	}
	if r == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, O+A, O+base.I32_trunc_sat_f64_u(P), r)
g:
	*(*int64)(unsafe.Add(a, _consts[132])) = 195
	aR = 0
	*(*float64)(unsafe.Add(a, _consts[131])) = base.F64_convert_i32_u(A)
	*(*int32)(unsafe.Add(a, _consts[130])) = b
	goto d
m:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[97]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[5]))))
	w = L * 12
	f = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	if uint32(ax) <= uint32(f) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6]))) = f + n
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = 254
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(f)>>4)))) = uint8(aA)
	if n == ay {
		k = f
		goto a
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aC+f, aB, n)
	k = f
	goto a
v:
	k = v
	goto a
w:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = au
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	aW = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aW) >> 20)
	av = *(*int32)(unsafe.Add(a, _consts[99]))
	aw = Fn1732(m, av, 33561946, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6]))) = e + l
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = -2
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(e)>>4)))) = uint8(aq)
	if l == 0 {
		v = e
		goto b
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, as+e, ar, l)
	v = e
	goto b
n:
	al = 0
	aS = *(*int64)(unsafe.Add(a, _consts[100]))
	aT = *(*int64)(unsafe.Add(a, _consts[101]))
	Q = aS + aT
	B = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	aU = *(*int64)(unsafe.Add(a, _consts[103]))
	if aU < 51 {
		D = B
		goto y
	}
	aV = *(*int64)(unsafe.Add(a, _consts[104]))
	R = aV << 1
	S = 134217728
	if R < S {
		goto z
	}
	C = S
A:
	if B < C {
		goto B
	}
	T = B
C:
	D = T
y:
	U = 134217728
	V = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	if uint64(V) < uint64(U) {
		goto D
	}
	p = 0
E:
	W = 1048576
	if uint64(W) < uint64(p) {
		goto F
	}
	X = W
G:
	if uint64(p) < uint64(D) {
		goto H
	}
	Y = D
I:
	if Q < Y {
		goto J
	}
	*(*int64)(unsafe.Add(a, _consts[100])) = 0
	Fn1781(m, Q)
	a = m.M
J:
	if uint32(i) < 8193 {
		goto K
	}
	am = Fn1782(m, i, 0)
	a = m.M
	v = am
	goto b
z:
	C = R
	goto A
B:
	T = C
	goto C
D:
	p = int64(uint64(U-V) >> 2)
	goto E
F:
	X = p
	goto G
H:
	Y = X
	goto I
K:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[97]))))
	an = Fn1780(m, t)
	a = m.M
	if an == 0 {
		goto w
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[5]))))
	u = t * 12
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	if uint32(ao) <= uint32(e) {
		i = l
		goto f
	}
	goto x
u:
	aD = m.G0
	g = aD - 32
	m.G0 = g
	j = n
h:
	aE = *(*int32)(unsafe.Add(a, _consts[18]))
	if aE != 0 {
		goto L
	}
	Fn1762(m)
	a = m.M
	goto h
M:
	k = z
	goto a
N:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aO
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	a1 = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a1) >> 20)
	aP = *(*int32)(unsafe.Add(a, _consts[99]))
	aQ = Fn1732(m, aP, 33561946, g)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6]))) = h + o
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	aK = -2
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(h)>>4)))) = uint8(aK)
	if o == 0 {
		z = h
		goto c
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aM+h, aL, o)
	z = h
	goto c
L:
	aF = 0
	aX = *(*int64)(unsafe.Add(a, _consts[100]))
	aY = *(*int64)(unsafe.Add(a, _consts[101]))
	Z = aX + aY
	E = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	aZ = *(*int64)(unsafe.Add(a, _consts[103]))
	if aZ < 51 {
		G = E
		goto P
	}
	a0 = *(*int64)(unsafe.Add(a, _consts[104]))
	aa = a0 << 1
	ab = 134217728
	if aa < ab {
		goto Q
	}
	F = ab
R:
	if E < F {
		goto S
	}
	ac = E
T:
	G = ac
P:
	ad = 134217728
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	if uint64(ae) < uint64(ad) {
		goto U
	}
	q = 0
V:
	af = 1048576
	if uint64(af) < uint64(q) {
		goto W
	}
	ag = af
X:
	if uint64(q) < uint64(G) {
		goto Y
	}
	ah = G
Z:
	if Z < ah {
		goto aa
	}
	*(*int64)(unsafe.Add(a, _consts[100])) = 0
	Fn1781(m, Z)
	a = m.M
aa:
	if uint32(j) < 8193 {
		goto ab
	}
	aG = Fn1782(m, j, 0)
	a = m.M
	z = aG
	goto c
Q:
	F = aa
	goto R
S:
	ac = F
	goto T
U:
	q = int64(uint64(ad-ae) >> 2)
	goto V
W:
	ag = q
	goto X
Y:
	ah = ag
	goto Z
ab:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[97]))))
	aH = Fn1780(m, x)
	a = m.M
	if aH == 0 {
		goto N
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[5]))))
	y = x * 12
	h = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	aI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	if uint32(aI) <= uint32(h) {
		j = o
		goto h
	}
	goto O
s:
	A = k
	goto t
}
func Fn871(m *base.Module, l0 int32) int32 {
	a := m.M
	var ag, c, A, B, C, D, ah, ai, aj, E, d, ak, al, F, i, p int32
	var e, am, an, ao, ap, aq, ar, G, q, H, r, b, j, I, J, as int32
	var s, at, K, au, L, N, O, P, Q, R, S, T, av, U, t, u int32
	var V, v, w, aw, k, x, ax, ay, W, X, l, Y, y, az, z, aA int32
	var aB, f, Z, aa int32
	var n, ab, ac, aC int64
	var g, aD, ad, ae, aE, af, o, h float64
	_, _, _ = at, au, aw
	ag = m.G0
	c = ag - 64
	m.G0 = c
	if l0 != 0 {
		goto e
	}
	A = 33731488
f:
	n = *(*int64)(unsafe.Add(a, uint32(A)))
	if l0 != 0 {
		goto g
	}
	B = 33731480
h:
	g = *(*float64)(unsafe.Add(a, uint32(B)))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = g
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = ab
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ab
	aC = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aC
	C = Fn1863(m, c+16, c)
	a = m.M
	if C != 2 {
		E = C
		goto i
	}
	if base.I32_wrap_i64(n) == 2 {
		h = g
		goto a
	}
	if n&4294967167 != 67 {
		h = g
		goto a
	}
	D = base.I32_trunc_sat_f64_u(g)
	if D == 0 {
		goto j
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+D)))
	E = base.B2i32(aj == ah)
i:
	if E == 0 {
		h = g
		goto a
	}
j:
	if l0 != 0 {
		goto k
	}
	d = 3
l:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[5]))))
	p = F * 12
	e = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	if uint32(am) <= uint32(e) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6]))) = e + i
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	ao = -2
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(e)>>4)))) = uint8(ao)
	if i == 0 {
		G = e
		goto c
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aq+e, ap, i)
	q = e
n:
	H = 2147483647
	if uint32(q) < uint32(H) {
		goto o
	}
	r = H
p:
	b = 0
	j = al + r
q:
	if 127 < uint32(b) {
		goto r
	}
	if l0 != 0 {
		goto s
	}
	if uint32(b+-65) < 26 {
		goto t
	}
	I = b
u:
	aa = I
v:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aa)
w:
	b = b + 1
	j = j + 2
	goto q
e:
	A = 33731472
	goto f
g:
	B = 33731464
	goto h
a:
	m.G0 = c + 64
	return base.I32_trunc_sat_f64_u(h)
k:
	d = 2
	goto l
c:
	q = G
	goto n
m:
	ar = Fn1760(m, i, ak)
	a = m.M
	G = ar
	goto c
o:
	r = q
	goto p
r:
	as = m.G0
	s = as - 16
	m.G0 = s
	Fn868(m, s, d)
	a = m.M
	at = base.B2i32(d == 2)
	if d == 2 {
		goto x
	}
	K = 33731176
y:
	au = base.B2i32(d == 1)
	if d == 1 {
		goto z
	}
	L = K
A:
	if d != 0 {
		goto B
	}
	N = 33731128
C:
	aD = *(*float64)(unsafe.Add(a, uint32(N)))
	O = base.I32_trunc_sat_f64_u(aD)
	if d == 2 {
		goto D
	}
	P = 33732012
E:
	if d == 1 {
		goto F
	}
	Q = P
G:
	if d != 0 {
		goto H
	}
	R = 33732000
I:
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = S + -1
	if T < 1 {
		goto J
	}
	av = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	t = av
	u = T
K:
	V = 1
	v = int32(uint32(u+t+V) >> (uint(V) % 32))
	w = *(*int32)(unsafe.Add(a, uint32(U+O+v<<4)))
	aw = base.B2i32(b < w)
	if b < w {
		goto L
	}
	k = v
M:
	if b < w {
		goto N
	}
	x = u
O:
	if k < x {
		t = k
		u = x
		goto K
	}
	W = k << 4
	X = U
P:
	l = X + O + W
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if b < Y {
		f = b
		goto b
	}
	y = b - Y
	ad = base.F64_convert_i32_s(y)
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ae = base.F64_convert_i32_s(z)
	if y < 1 {
		goto d
	}
	if z < 1 {
		goto d
	}
	aA = base.I32_rem_u_s(y, z)
	af = base.F64_convert_i32_u(aA)
Q:
	if base.F64_ne(af, float64(0)) != 0 {
		f = b
		goto b
	}
	if base.F64_ge(base.F64_div(ad, ae), base.F64_convert_i32_s(az)) != 0 {
		f = b
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	f = aB + b
b:
	m.G0 = s + 16
	if 1114111 < f {
		goto R
	}
	Z = f
S:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(Z)
	if b != 1535 {
		goto w
	}
	o = base.F64_convert_i32_u(r)
	if l0 == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, _consts[134])) = 195
	*(*float64)(unsafe.Add(a, _consts[135])) = o
	h = o
	goto a
s:
	if uint32(b+-97) < 26 {
		goto U
	}
	J = b
V:
	aa = J
	goto v
t:
	I = b + 32
	goto u
U:
	J = b + -32
	goto V
x:
	K = 33731160
	goto y
z:
	L = 33731144
	goto A
B:
	N = L
	goto C
J:
	if S == 0 {
		f = b
		goto b
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	W = ax
	X = ay
	goto P
D:
	P = 33732008
	goto E
F:
	Q = 33732004
	goto G
H:
	R = Q
	goto I
L:
	k = t
	goto M
N:
	x = v + -1
	goto O
d:
	aE = Fn1903(m, ad, ae)
	a = m.M
	af = aE
	goto Q
R:
	Z = 0
	goto S
T:
	*(*int64)(unsafe.Add(a, _consts[136])) = 195
	*(*float64)(unsafe.Add(a, _consts[137])) = o
	h = o
	goto a
}
func Fn873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aq, b, ar, k, as, at, r, s, c, n, d, au, t, u, av, v int32
	var w, aw, ax, ay, az, aA, x, y, aB, z, A, aC, aD, aE, B, C int32
	var D, e, o, f, aF, E, F, aG, G, H, aH, aI, aJ, aK, aL, I int32
	var J, aM, K, L, aN, aO, aP, N, O, P, Q, aQ, aR, aS, R, S int32
	var aT, T, U, aU, aV, aW, aX, V, W, aY, aZ, a0, X, Y, a1, Z int32
	var aa, a2, a3, a4, a5 int32
	var a6, a7, a8, i, j float64
	var a9, ba, bb, bc, bd, be, ab, bf, bg, bh, bi, bj, bk, ac, g, ad int64
	var ae, af, ag, ah, ai, bl, p, bm, bn, aj, h, l, ak, al, am, an int64
	var bo, q, bp, bq, ao, ap int64
	aq = m.G0
	b = aq - 96
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = ar + base.I32_trunc_sat_f64_u(a6)
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+34)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	switch at {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	h = *(*int64)(unsafe.Add(a, uint32(k)))
	if 18444492273895866367 < uint64(h) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
i:
	l = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	ak = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	W = b + 64
	j = *(*float64)(unsafe.Add(a, uint32(b)))
	al = l + -1
	if 3 < uint64(al) {
		goto c
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto q
	}
	am = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(am) {
		goto r
	}
	an = am
s:
	q = an
j:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(aZ+l3)+16)) = q
	if l3 == aY {
		goto d
	}
	a0 = 0
	X = *(*int32)(unsafe.Add(a, _consts[18]))
	if X == a0 {
		goto d
	}
	Y = int32(uint32(l3) >> 4)
	if uint32(l3) < uint32(X) {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[20]))
	Z = int32(uint32(l3) >> 5)
	aa = a1 + Z&134217472 + Z&224
	bp = *(*int64)(unsafe.Add(a, uint32(aa)))
	bq = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if bp&(int64(1)<<(uint(base.I64_extend_i32_u(Y))%64))&(bq^-1) == 0 {
		goto u
	}
t:
	a2 = *(*int32)(unsafe.Add(a, _consts[19]))
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(l3)>>9)))) = uint8(a3)
u:
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+Y))))
	switch a5 + -246 {
	case 0, 2:
		goto d
	default:
	}
	Fn1783(m, l3, 248)
	a = m.M
d:
	Fn1741(m, l3)
	a = m.M
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(W))) = ao
k:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	m.G0 = b + 96
	return
o:
	g = *(*int64)(unsafe.Add(a, uint32(k)))
	if 18444492273895866367 < uint64(g) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
l:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	P = b + 64
	Q = b + 48
	i = *(*float64)(unsafe.Add(a, uint32(Q)))
	af = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	ag = af + -1
	if 3 < uint64(ag) {
		goto e
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto w
	}
	ah = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ah) {
		goto x
	}
	ai = ah
y:
	p = ai
m:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(aR+l2)+16)) = p
	if l2 == aQ {
		goto f
	}
	aS = 0
	R = *(*int32)(unsafe.Add(a, _consts[18]))
	if R == aS {
		goto f
	}
	S = int32(uint32(l2) >> 4)
	if uint32(l2) < uint32(R) {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, _consts[20]))
	T = int32(uint32(l2) >> 5)
	U = aT + T&134217472 + T&224
	bm = *(*int64)(unsafe.Add(a, uint32(U)))
	bn = *(*int64)(unsafe.Add(a, uint32(U)+16))
	if bm&(int64(1)<<(uint(base.I64_extend_i32_u(S))%64))&(bn^-1) == 0 {
		goto A
	}
z:
	aU = *(*int32)(unsafe.Add(a, _consts[19]))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(l2)>>9)))) = uint8(aV)
A:
	aW = *(*int32)(unsafe.Add(a, _consts[8]))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+S))))
	switch aX + -246 {
	case 0, 2:
		goto f
	default:
	}
	Fn1783(m, l2, 248)
	a = m.M
f:
	Fn1741(m, l2)
	a = m.M
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(P))) = aj
	goto k
n:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	r = b + 80
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*float64)(unsafe.Add(a, uint32(b+32)))
	c = base.I32_trunc_sat_f64_u(a7)
	n = s + c
	d = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if d != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l2
g:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l2
	if c == 0 {
		goto a
	}
	aA = 0
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	if x == aA {
		goto a
	}
	y = int32(uint32(c) >> 4)
	if uint32(c) < uint32(x) {
		goto C
	}
	aB = *(*int32)(unsafe.Add(a, _consts[20]))
	z = int32(uint32(c) >> 5)
	A = aB + z&134217472 + z&224
	bd = *(*int64)(unsafe.Add(a, uint32(A)))
	be = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if bd&(int64(1)<<(uint(base.I64_extend_i32_u(y))%64))&(be^-1) == 0 {
		goto D
	}
C:
	aC = *(*int32)(unsafe.Add(a, _consts[19]))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(c)>>9)))) = uint8(aD)
D:
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(aE+y))))
	if B == 32 {
		goto a
	}
	if B == 246 {
		goto a
	}
	Fn1783(m, c, 32)
	a = m.M
a:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(r))) = ab
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	C = b + 80
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = *(*float64)(unsafe.Add(a, uint32(b+16)))
	e = base.I32_trunc_sat_f64_u(a8)
	o = D + e
	f = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if f != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l3
h:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = l3
	if e == 0 {
		goto b
	}
	aL = 0
	I = *(*int32)(unsafe.Add(a, _consts[18]))
	if I == aL {
		goto b
	}
	J = int32(uint32(e) >> 4)
	if uint32(e) < uint32(I) {
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, _consts[20]))
	K = int32(uint32(e) >> 5)
	L = aM + K&134217472 + K&224
	bj = *(*int64)(unsafe.Add(a, uint32(L)))
	bk = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if bj&(int64(1)<<(uint(base.I64_extend_i32_u(J))%64))&(bk^-1) == 0 {
		goto G
	}
F:
	aN = *(*int32)(unsafe.Add(a, _consts[19]))
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(e)>>9)))) = uint8(aO)
G:
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aP+J))))
	if N == 32 {
		goto b
	}
	if N == 246 {
		goto b
	}
	Fn1783(m, e, 32)
	a = m.M
b:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(C))) = ac
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(s+d)+24)) = l2
	au = 0
	t = *(*int32)(unsafe.Add(a, _consts[18]))
	if t == au {
		goto g
	}
	u = int32(uint32(d) >> 4)
	if uint32(d) < uint32(t) {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, _consts[20]))
	v = int32(uint32(d) >> 5)
	w = av + v&134217472 + v&224
	bb = *(*int64)(unsafe.Add(a, uint32(w)))
	bc = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if bb&(int64(1)<<(uint(base.I64_extend_i32_u(u))%64))&(bc^-1) == 0 {
		goto I
	}
H:
	aw = *(*int32)(unsafe.Add(a, _consts[19]))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(d)>>9)))) = uint8(ax)
I:
	ay = *(*int32)(unsafe.Add(a, _consts[8]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+u))))
	switch az + -246 {
	case 0, 2:
		goto g
	default:
	}
	Fn1783(m, d, 248)
	a = m.M
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(D+f)+24)) = l3
	aF = 0
	E = *(*int32)(unsafe.Add(a, _consts[18]))
	if E == aF {
		goto h
	}
	F = int32(uint32(f) >> 4)
	if uint32(f) < uint32(E) {
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, _consts[20]))
	G = int32(uint32(f) >> 5)
	H = aG + G&134217472 + G&224
	bh = *(*int64)(unsafe.Add(a, uint32(H)))
	bi = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if bh&(int64(1)<<(uint(base.I64_extend_i32_u(F))%64))&(bi^-1) == 0 {
		goto K
	}
J:
	aH = *(*int32)(unsafe.Add(a, _consts[19]))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(f)>>9)))) = uint8(aI)
K:
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+F))))
	switch aK + -246 {
	case 0, 2:
		goto h
	default:
	}
	Fn1783(m, f, 248)
	a = m.M
	goto h
v:
	if g&4398046511104 != 0 {
		O = b + 64
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto l
e:
	p = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto m
w:
	if base.F64_ge(i, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
L:
	bl = Fn1859(m, i)
	a = m.M
	p = bl
	goto m
x:
	ai = 9221120237041090560
	goto y
p:
	if h&4398046511104 != 0 {
		V = b + 64
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
c:
	q = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto j
q:
	if base.F64_ge(j, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	bo = Fn1859(m, j)
	a = m.M
	q = bo
	goto j
r:
	an = 9221120237041090560
	goto s
}
func Fn880(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	if u == Y {
		goto a
	}
	v = int32(uint32(b) >> 4)
	if uint32(b) < uint32(u) {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, _consts[20]))
	w = int32(uint32(b) >> 5)
	x = Z + w&134217472 + w&224
	aw = *(*int64)(unsafe.Add(a, uint32(x)))
	ax = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if aw&(int64(1)<<(uint(base.I64_extend_i32_u(v))%64))&(ax^-1) == 0 {
		goto n
	}
m:
	aa = *(*int32)(unsafe.Add(a, _consts[19]))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(b)>>9)))) = uint8(ab)
n:
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ac+v))))
	if y == 32 {
		goto a
	}
	if y == 246 {
		goto a
	}
	ad = 32
	ae = *(*int32)(unsafe.Add(a, _consts[138]))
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
	D = *(*int32)(unsafe.Add(a, _consts[18]))
	if D == ap {
		goto d
	}
	E = int32(uint32(c) >> 4)
	if uint32(c) < uint32(D) {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, _consts[20]))
	F = int32(uint32(c) >> 5)
	G = aq + F&134217472 + F&224
	aA = *(*int64)(unsafe.Add(a, uint32(G)))
	aB = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if aA&(int64(1)<<(uint(base.I64_extend_i32_u(E))%64))&(aB^-1) == 0 {
		goto v
	}
u:
	ar = *(*int32)(unsafe.Add(a, _consts[19]))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(c)>>9)))) = uint8(as)
v:
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+E))))
	switch au + -246 {
	case 0, 2:
		goto d
	default:
	}
	Fn1783(m, c, 248)
	a = m.M
d:
	Fn1741(m, c)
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
	r = Fn1738(m, V, 4)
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
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(b)>>4)))) = uint8(ad)
	goto a
p:
	if b&8191 != 0 {
		goto a
	}
	goto i
o:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[139]))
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
	az = Fn1859(m, g)
	a = m.M
	n = az
	goto g
s:
	Q = 9221120237041090560
	goto t
}
func Fn884(m *base.Module, l0 float64, l1 float64) float64 {
	j := m.M
	var C, t, u, v int64
	var w, D, U, x, f, k, E, F, r, l, s, V, y, g, n, G int32
	var H, I, h, a, z, b, J, K, W, X, L, N, o, Y, e, O float64
	var P, i, c, A, d, Q, R, Z, aa, S, T, p, q, ab, B float64
	if base.F64_eq(l1, l1)&base.F64_eq(l0, l0) == 0 {
		return base.F64_add(l0, l1)
	}
	C = base.I64_reinterpret_f64(l1)
	w = base.I32_wrap_i64(int64(uint64(C) >> 32))
	D = base.I32_wrap_i64(C)
	if w+-1072693248|D != 0 {
		goto f
	}
	U = m.G0
	x = U - 16
	m.G0 = x
	t = base.I64_reinterpret_f64(l0)
	f = base.I32_wrap_i64(int64(uint64(t)>>32)) & 2147483647
	if uint32(f) < 1141899264 {
		goto g
	}
	if -1 < t {
		goto h
	}
	H = float64(-1.5707963267948966)
i:
	if base.F64_ne(l0, l0) != 0 {
		goto j
	}
	I = H
k:
	o = I
a:
	m.G0 = x + 16
	return o
f:
	F = int32(uint32(w)>>30) & 2
	u = base.I64_reinterpret_f64(l0)
	r = F | base.I32_wrap_i64(int64(uint64(u)>>63))
	l = base.I32_wrap_i64(int64(uint64(u)>>32)) & 2147483647
	if l|base.I32_wrap_i64(u) != 0 {
		goto l
	}
	switch r {
	default:
		B = l0
	case 2:
		goto m
	case 3:
		goto n
	}
e:
	return B
g:
	if 1071382527 < uint32(f) {
		goto o
	}
	if uint32(f) < 1044381696 {
		goto p
	}
	a = l0
	k = 0
b:
	z = base.F64_mul(a, a)
	b = base.F64_mul(z, z)
	J = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	K = base.F64_mul(z, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(f) <= 1071382527 {
		goto q
	}
	E = k << 3
	W = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[140])))
	X = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[141])))
	L = base.F64_sub(W, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(J, K)), X), a))
	if -1 < t {
		goto r
	}
	N = base.F64_neg(L)
s:
	o = N
	goto a
h:
	H = float64(1.5707963267948966)
	goto i
j:
	I = l0
	goto k
o:
	h = base.F64_abs(l0)
	if uint32(f) < 1072889856 {
		goto t
	}
	if 1073971200 <= uint32(f) {
		goto u
	}
	a = base.F64_div(base.F64_add(h, float64(-1.5)), base.F64_add(base.F64_mul(h, float64(1.5)), float64(1)))
	k = 2
	goto b
p:
	if 1048575 < uint32(f) {
		o = l0
		goto a
	}
	*(*float32)(unsafe.Add(j, uint32(x)+12)) = base.F32_demote_f64(l0)
	o = l0
	goto a
v:
	a = base.F64_div(base.F64_add(base.F64_add(h, h), float64(-1)), base.F64_add(h, float64(2)))
	k = 0
	goto b
u:
	a = base.F64_div(float64(-1), h)
	k = 3
	goto b
t:
	if uint32(f) < 1072037888 {
		goto v
	}
	a = base.F64_div(base.F64_add(h, float64(-1)), base.F64_add(h, float64(1)))
	k = 1
	goto b
q:
	o = base.F64_sub(a, base.F64_mul(a, base.F64_add(J, K)))
	goto a
r:
	N = L
	goto s
l:
	s = w & 2147483647
	if s|D != 0 {
		goto w
	}
	return base.F64_copysign(float64(1.5707963267948966), l0)
n:
	return float64(-3.141592653589793)
m:
	return float64(3.141592653589793)
w:
	if s != 2146435072 {
		goto x
	}
	if l == 2146435072 {
		Y = *(*float64)(unsafe.Add(j, uint32(r<<3)+uint32(_consts[142])))
		return Y
	}
	ab = *(*float64)(unsafe.Add(j, uint32(r<<3)+uint32(_consts[143])))
	B = ab
	goto e
x:
	if l == 2146435072 {
		goto y
	}
	if uint32(l) <= uint32(s+67108864) {
		goto z
	}
y:
	return base.F64_copysign(float64(1.5707963267948966), l0)
z:
	if F == 0 {
		goto A
	}
	if uint32(l+67108864) < uint32(s) {
		q = float64(0)
		goto B
	}
A:
	e = base.F64_abs(base.F64_div(l0, l1))
	V = m.G0
	y = V - 16
	m.G0 = y
	v = base.I64_reinterpret_f64(e)
	g = base.I32_wrap_i64(int64(uint64(v)>>32)) & 2147483647
	if uint32(g) < 1141899264 {
		goto C
	}
	if -1 < v {
		goto D
	}
	O = float64(-1.5707963267948966)
E:
	if base.F64_ne(e, e) != 0 {
		goto F
	}
	P = O
G:
	p = P
c:
	m.G0 = y + 16
	q = p
B:
	switch r {
	default:
		B = q
		goto e
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	}
C:
	if 1071382527 < uint32(g) {
		goto K
	}
	if uint32(g) < 1044381696 {
		goto L
	}
	c = e
	n = 0
d:
	A = base.F64_mul(c, c)
	d = base.F64_mul(A, A)
	Q = base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	R = base.F64_mul(A, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(g) <= 1071382527 {
		goto M
	}
	G = n << 3
	Z = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[140])))
	aa = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[141])))
	S = base.F64_sub(Z, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(Q, R)), aa), c))
	if -1 < v {
		goto N
	}
	T = base.F64_neg(S)
O:
	p = T
	goto c
D:
	O = float64(1.5707963267948966)
	goto E
F:
	P = e
	goto G
K:
	i = base.F64_abs(e)
	if uint32(g) < 1072889856 {
		goto P
	}
	if 1073971200 <= uint32(g) {
		goto Q
	}
	c = base.F64_div(base.F64_add(i, float64(-1.5)), base.F64_add(base.F64_mul(i, float64(1.5)), float64(1)))
	n = 2
	goto d
L:
	if 1048575 < uint32(g) {
		p = e
		goto c
	}
	*(*float32)(unsafe.Add(j, uint32(y)+12)) = base.F32_demote_f64(e)
	p = e
	goto c
R:
	c = base.F64_div(base.F64_add(base.F64_add(i, i), float64(-1)), base.F64_add(i, float64(2)))
	n = 0
	goto d
Q:
	c = base.F64_div(float64(-1), i)
	n = 3
	goto d
P:
	if uint32(g) < 1072037888 {
		goto R
	}
	c = base.F64_div(base.F64_add(i, float64(-1)), base.F64_add(i, float64(1)))
	n = 1
	goto d
M:
	p = base.F64_sub(c, base.F64_mul(c, base.F64_add(Q, R)))
	goto c
N:
	T = S
	goto O
J:
	return base.F64_add(base.F64_add(q, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
I:
	return base.F64_sub(float64(3.141592653589793), base.F64_add(q, float64(-1.2246467991473532e-16)))
H:
	return base.F64_neg(q)
}
func Fn910(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, Y, c, B, b, e, f, Z, C, D, p, g, aa, ab, ac, ad int32
	var d, ae, E, h, F, af, i, j, q, r, s, G, H, ag, ah, t int32
	var I, J, K, u, k, l, v, w, x, L, N, ai, O, aj, y, ak int32
	var P, n, al, Q, R, am, an, ao, S, ap, z, aq, ar, as, A, at int32
	var au, T, av, aw, ax int32
	var ay, o float64
	var U, az, V, aA, aB, aC, W int64
	X = 0
	Y = m.G0
	c = Y - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(ay)
	e = B + b
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(B+f)))
	if Z == X {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[5]))))
	p = C * 12
	g = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	if uint32(aa) <= uint32(g) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6]))) = g + D
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = 72
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(g)>>4)))) = uint8(ac)
	d = g
f:
	ae = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	h = E + d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	F = d + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	base.MemoryFill(m, E+F, int32(0), int32(32))
	o = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = o
	U = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = U
	az = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = az
	af = 0
	Fn1834(m, f, af, c)
	a = m.M
	i = 1
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	q = j + f
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(r) <= uint32(i) {
		t = j
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(s) <= uint32(i) {
		t = j
		goto b
	}
	if uint32(r) < uint32(s) {
		goto g
	}
	G = s
h:
	H = (G - i) << 3
	if H == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)+4))
	base.MemoryFill(m, j+ag+8, int32(0), H)
i:
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	t = ah
b:
	*(*int32)(unsafe.Add(a, uint32(t+f))) = i
	if -1 < d {
		K = d
		goto j
	}
	if base.F64_lt(o, float64(0)) != 0 {
		goto k
	}
	I = 2147483647
l:
	if base.F64_ne(o, o) != 0 {
		goto m
	}
	J = I
n:
	K = J
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u == 0 {
		goto o
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	v = l + u
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(w) <= uint32(k) {
		y = l
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(x) <= uint32(k) {
		y = l
		goto c
	}
	if uint32(w) < uint32(x) {
		goto p
	}
	L = x
q:
	N = (L - k) << 3
	if N == 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)+4))
	O = 0
	base.MemoryFill(m, l+ai+O, O, N)
r:
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	y = aj
c:
	*(*int32)(unsafe.Add(a, uint32(y+u))) = k
o:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = V
	if b == 0 {
		goto a
	}
	ak = 0
	P = *(*int32)(unsafe.Add(a, _consts[18]))
	if P == ak {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	n = base.I32_wrap_i64(aA)
	if uint32(b) < uint32(P) {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, _consts[20]))
	Q = int32(uint32(b) >> 5)
	R = al + Q&134217472 + Q&224
	aB = *(*int64)(unsafe.Add(a, uint32(R)))
	aC = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if aB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(aC^-1) == 0 {
		goto t
	}
s:
	am = *(*int32)(unsafe.Add(a, _consts[19]))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(b)>>9)))) = uint8(an)
t:
	if n < 1 {
		goto a
	}
	if uint32(n+-196) < 52 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(b)>>4)))))
	if S == n&255 {
		goto a
	}
	if S == 246 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[138]))
	z = int32(uint32(b) >> 13)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+z))))
	switch aq + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
a:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = c + 32
	return
e:
	ad = Fn1760(m, D, 72)
	a = m.M
	d = ad
	goto f
g:
	G = r
	goto h
k:
	I = -2147483648
	goto l
m:
	J = 0
	goto n
p:
	L = w
	goto q
d:
	ax = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(b)>>4)))) = uint8(n)
	goto a
v:
	if b&8191 != 0 {
		goto a
	}
	goto d
u:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[139]))
	A = as + z*12
	at = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if at&8 == ar {
		T = z
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(A)+8))
	T = au
w:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	aw = base.I32_rem_u_s(b-T<<13, av)
	if aw == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn923(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, R, b, z, l, A, n, u, S, T, U, B, V, C, D int32
	var E, W, o, v, w, p, q, F, c, d, x, j, r, X, e, G float64
	var Y, H, Z, aa, y, k, s, ab, f, I, ac, J, ad, ae, af, g float64
	var K, ag, L, ah, ai, h, t, N float64
	var i, O, P, aj, ak, al, am, an int64
	Q = 0
	E = float64(0)
	R = m.G0
	b = R - 48
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = z + base.I32_trunc_sat_f64_u(W)
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if A < 1 {
		N = E
		goto e
	}
	n = Q
	o = E
	u = z
f:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(S) <= uint32(n) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(T) <= uint32(n) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i = *(*int64)(unsafe.Add(a, uint32(u+U)))
	if i == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	if base.I32_wrap_i64(P) != 1 {
		goto h
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
i:
	v = *(*float64)(unsafe.Add(a, uint32(b)+16))
	w = math.Float64frombits(uint64(0x7ff0000000000000))
	p = base.F64_abs(o)
	if base.F64_eq(p, w) != 0 {
		h = w
		goto a
	}
	q = base.F64_abs(v)
	if base.F64_eq(q, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		h = w
		goto a
	}
	F = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_ne(o, o) != 0 {
		h = F
		goto a
	}
	if base.F64_ne(v, v) != 0 {
		h = F
		goto a
	}
	C = base.F64_gt(q, p)
	if C != 0 {
		goto j
	}
	c = p
k:
	if C != 0 {
		goto l
	}
	d = q
m:
	if base.F64_eq(d, float64(0)) != 0 {
		h = c
		goto a
	}
	if base.F64_eq(base.F64_sub(c, d), c) != 0 {
		h = c
		goto a
	}
	if base.F64_gt(c, float64(9.480751908109176e+153)) == 0 {
		goto n
	}
	x = float64(4.6841138145405905e-170)
	j = base.F64_mul(c, x)
	r = base.F64_mul(d, x)
	X = Fn358(m, j, j, base.F64_mul(r, r))
	a = m.M
	e = base.F64_sqrt(X)
	G = base.F64_mul(e, e)
	Y = Fn358(m, e, e, base.F64_neg(G))
	a = m.M
	H = base.F64_mul(j, j)
	Z = Fn358(m, base.F64_neg(r), r, base.F64_sub(G, H))
	a = m.M
	aa = Fn358(m, j, j, base.F64_neg(H))
	a = m.M
	t = base.F64_div(base.F64_sub(e, base.F64_div(base.F64_sub(base.F64_add(Y, Z), aa), base.F64_add(e, e))), x)
d:
	D = n + 1
	if A != D {
		n = D
		o = t
		u = u + 8
		goto f
	}
	N = t
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 48
	return
b:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	goto c
g:
	if i&4398046511104 != 0 {
		B = b + 16
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
h:
	am = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	Fn477(m, b+16, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto i
	}
	return
a:
	t = h
	goto d
j:
	c = q
	goto k
l:
	d = p
	goto m
n:
	if base.F64_lt(d, float64(1.4916681462400413e-154)) != 0 {
		y = float64(4.6841138145405905e-170)
		k = base.F64_div(c, y)
		s = base.F64_div(d, y)
		ab = Fn358(m, k, k, base.F64_mul(s, s))
		a = m.M
		f = base.F64_sqrt(ab)
		I = base.F64_mul(f, f)
		ac = Fn358(m, f, f, base.F64_neg(I))
		a = m.M
		J = base.F64_mul(k, k)
		ad = Fn358(m, base.F64_neg(s), s, base.F64_sub(I, J))
		a = m.M
		ae = Fn358(m, k, k, base.F64_neg(J))
		a = m.M
		t = base.F64_mul(base.F64_sub(f, base.F64_div(base.F64_sub(base.F64_add(ac, ad), ae), base.F64_add(f, f))), y)
		goto d
	}
	af = Fn358(m, c, c, base.F64_mul(d, d))
	a = m.M
	g = base.F64_sqrt(af)
	K = base.F64_mul(g, g)
	ag = Fn358(m, g, g, base.F64_neg(K))
	a = m.M
	L = base.F64_mul(c, c)
	ah = Fn358(m, base.F64_neg(d), d, base.F64_sub(K, L))
	a = m.M
	ai = Fn358(m, c, c, base.F64_neg(L))
	a = m.M
	h = base.F64_sub(g, base.F64_div(base.F64_sub(base.F64_add(ag, ah), ai), base.F64_add(g, g)))
	goto a
}
func Fn943(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, d, c, w, j, k, x, l, n, y, z, A, B, C, D int32
	var e, E, F, G, f, H, I, o, J, K, L, N, p, q, O, r int32
	var s, P, Q, R, t, S, T, g, U, V, W, h, X, Y, u, Z int32
	var aa, ab int32
	var ac float64
	var ad, ae, af, ag, v int64
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(ac)
	d = i + b
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
b:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	if b == 0 {
		goto a
	}
	N = 0
	p = *(*int32)(unsafe.Add(a, _consts[18]))
	if p == N {
		goto a
	}
	q = int32(uint32(b) >> 4)
	if uint32(b) < uint32(p) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[20]))
	r = int32(uint32(b) >> 5)
	s = O + r&134217472 + r&224
	af = *(*int64)(unsafe.Add(a, uint32(s)))
	ag = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if af&(int64(1)<<(uint(base.I64_extend_i32_u(q))%64))&(ag^-1) == 0 {
		goto h
	}
g:
	P = *(*int32)(unsafe.Add(a, _consts[19]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(b)>>9)))) = uint8(Q)
h:
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(R+q))))
	if t == 32 {
		goto a
	}
	if t == 246 {
		goto a
	}
	S = 32
	T = *(*int32)(unsafe.Add(a, _consts[138]))
	g = int32(uint32(b) >> 13)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+g))))
	switch U + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
a:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	return
f:
	*(*int32)(unsafe.Add(a, uint32(i+c)+24)) = l2
	w = 0
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	if j == w {
		goto b
	}
	k = int32(uint32(c) >> 4)
	if uint32(c) < uint32(j) {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, _consts[20]))
	l = int32(uint32(c) >> 5)
	n = x + l&134217472 + l&224
	ad = *(*int64)(unsafe.Add(a, uint32(n)))
	ae = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if ad&(int64(1)<<(uint(base.I64_extend_i32_u(k))%64))&(ae^-1) == 0 {
		goto l
	}
k:
	y = *(*int32)(unsafe.Add(a, _consts[19]))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(c)>>9)))) = uint8(z)
l:
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+k))))
	switch B + -246 {
	case 0, 2:
		goto b
	default:
	}
	C = 248
	D = *(*int32)(unsafe.Add(a, _consts[138]))
	e = int32(uint32(c) >> 13)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+e))))
	switch E + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
c:
	goto b
d:
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(c)>>4)))) = uint8(C)
	goto c
n:
	if c&8191 != 0 {
		goto c
	}
	goto d
m:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[139]))
	f = G + e*12
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if H&8 == F {
		o = e
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = I
o:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	K = base.I32_rem_u_s(c-o<<13, J)
	if K == 0 {
		goto d
	}
	goto c
e:
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(b)>>4)))) = uint8(S)
	goto a
j:
	if b&8191 != 0 {
		goto a
	}
	goto e
i:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[139]))
	h = W + g*12
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if X&8 == V {
		u = g
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	u = Y
p:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	aa = base.I32_rem_u_s(b-u<<13, Z)
	if aa == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, q, aE, K, aF, L, N, O, P, Q, R, S, T, aG, U, r int32
	var s, V, t, u, aH, h, v, aI, aJ, W, X, i, Y, w, aK, x int32
	var aL, Z, j, y, aa, ab, ac, k, ad, ae, af, ag, z, l, n, ah int32
	var ai, A, aj, ak, o, aM, d int32
	var aN, b, e, al, am, f, an float64
	var g, B, c, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, C, D int64
	var E, F, az, aA, G, H, p, I, aB, J, aC int64
	_, _, _ = aE, aF, aH
	aD = m.G0
	q = aD - 16
	m.G0 = q
	Fn868(m, q, l0)
	a = m.M
	aE = base.B2i32(l0 == 2)
	if l0 == 2 {
		goto i
	}
	K = 33731176
j:
	aF = base.B2i32(l0 == 1)
	if l0 == 1 {
		goto k
	}
	L = K
l:
	if l0 != 0 {
		goto m
	}
	N = 33731128
n:
	aN = *(*float64)(unsafe.Add(a, uint32(N)))
	O = base.I32_trunc_sat_f64_u(aN)
	if l0 == 2 {
		goto o
	}
	P = 33732012
p:
	if l0 == 1 {
		goto q
	}
	Q = P
r:
	if l0 != 0 {
		goto s
	}
	R = 33732000
t:
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = S + -1
	if T < 1 {
		goto u
	}
	aG = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	r = aG
	s = T
v:
	V = 1
	t = int32(uint32(s+r+V) >> (uint(V) % 32))
	u = *(*int32)(unsafe.Add(a, uint32(U+O+t<<4)))
	aH = base.B2i32(l1 < u)
	if l1 < u {
		goto w
	}
	h = t
x:
	if l1 < u {
		goto y
	}
	v = s
z:
	if h < v {
		r = h
		s = v
		goto v
	}
	W = h << 4
	X = U
A:
	i = X + O + W
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if l1 < Y {
		d = l1
		goto a
	}
	w = l1 - Y
	b = base.F64_convert_i32_s(w)
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = base.F64_convert_i32_s(x)
	if w < 1 {
		goto c
	}
	if x < 1 {
		goto c
	}
	aL = base.I32_rem_u_s(w, x)
	an = base.F64_convert_i32_u(aL)
B:
	if base.F64_ne(an, float64(0)) != 0 {
		d = l1
		goto a
	}
	if base.F64_ge(base.F64_div(b, e), base.F64_convert_i32_s(aK)) != 0 {
		d = l1
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = aM + l1
a:
	m.G0 = q + 16
	return d
i:
	K = 33731160
	goto j
k:
	L = 33731144
	goto l
m:
	N = L
	goto n
u:
	if S == 0 {
		d = l1
		goto a
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	W = aI
	X = aJ
	goto A
o:
	P = 33732008
	goto p
q:
	Q = 33732004
	goto r
s:
	R = Q
	goto t
w:
	h = r
	goto x
y:
	v = t + -1
	goto z
c:
	g = base.I64_reinterpret_f64(e)
	B = g << 1
	if B == 0 {
		goto d
	}
	if base.F64_ne(e, e) != 0 {
		goto d
	}
	c = base.I64_reinterpret_f64(b)
	Z = 2047
	j = base.I32_wrap_i64(int64(uint64(c)>>52)) & Z
	if j != Z {
		goto C
	}
d:
	al = base.F64_mul(b, e)
	f = base.F64_div(al, al)
b:
	an = f
	goto B
C:
	ao = c << 1
	if uint64(B) < uint64(ao) {
		goto D
	}
	if ao == B {
		goto E
	}
	am = b
F:
	f = am
	goto b
D:
	y = base.I32_wrap_i64(int64(uint64(g)>>52)) & 2047
	if j != 0 {
		goto G
	}
	aa = 0
	ap = c << 12
	if ap < 0 {
		k = aa
		goto H
	}
	aq = ap
	ab = aa
I:
	ac = ab + -1
	ar = aq << 1
	if -1 < ar {
		aq = ar
		ab = ac
		goto I
	}
	k = ac
H:
	as = c << (uint(base.I64_extend_i32_u(1-k)) % 64)
	if y != 0 {
		au = as
		ad = k
		goto e
	}
	av = as
	ae = k
J:
	aw = g << 12
	if 0 <= aw {
		goto K
	}
	z = 0
L:
	C = g << (uint(base.I64_extend_i32_u(1-z)) % 64)
	D = av
	l = ae
	n = z
M:
	if l <= n {
		G = D
		A = l
		goto f
	}
	E = D
	ah = l
N:
	F = E - C
	if F <= -1 {
		az = E
		goto g
	}
	if F != 0 {
		az = F
		goto g
	}
	f = base.F64_mul(b, float64(0))
	goto b
E:
	am = base.F64_mul(b, float64(0))
	goto F
e:
	C = g&4503599627370495 | 4503599627370496
	D = au
	l = ad
	n = y
	goto M
G:
	at = c&4503599627370495 | 4503599627370496
	if y == 0 {
		av = at
		ae = j
		goto J
	}
	au = at
	ad = j
	goto e
K:
	ax = aw
	af = 0
O:
	ag = af + -1
	ay = ax << 1
	if -1 < ay {
		ax = ay
		af = ag
		goto O
	}
	z = ag
	goto L
f:
	H = G - C
	if H <= -1 {
		p = G
		goto h
	}
	if H != 0 {
		p = H
		goto h
	}
	f = base.F64_mul(b, float64(0))
	goto b
P:
	G = aA
	A = n
	goto f
g:
	aA = az << 1
	ai = ah + -1
	if n < ai {
		E = aA
		ah = ai
		goto N
	}
	goto P
h:
	if 4503599627370495 < uint64(p) {
		J = p
		o = A
		goto Q
	}
	I = p
	aj = A
R:
	ak = aj + -1
	aB = I << 1
	if uint64(I) < 2251799813685248 {
		I = aB
		aj = ak
		goto R
	}
	J = aB
	o = ak
Q:
	if o <= 0 {
		goto S
	}
	aC = J + -4503599627370496 | base.I64_extend_i32_u(o)<<52
T:
	f = base.F64_reinterpret_i64(aC | c&int64(-9223372036854775807-1))
	goto b
S:
	aC = int64(uint64(J) >> (uint(base.I64_extend_i32_u(1-o)) % 64))
	goto T
}
func Fn950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bf, d, S, bg, w, x, T, e, y, U, bh, V, i, W, X, Y int32
	var Z, aa, ab, ac, bi, ad, ae, z, af, ag, ah, ai, aj, A, bj, o int32
	var p, ak, q, f, al, B, C, am, an, ao, bk, ap, aq, ar, as, at int32
	var au, av, aw, r, ax, D, ay, az, bl, s, aA, bm, t, E, F, aB int32
	var aC, aD, bn, bo, aE, G, bp, aF, b, bq, aG, u, H, g, br, bs int32
	var bt, bu, bv, bw, bx, j, aH, I, by, bz, aI, aJ, bA, bB, bC, aK int32
	var aL, aM, aN, aO, bD, bE, aP, J, aQ, K, aR, aS, bF, bG, aT, L int32
	var bH, aU, c, bI, aV, v, N, h, bJ, bK, bL, bM, bN, bO, bP, k int32
	var aW, O, bQ, bR, aX, aY, bS, bT, bU, aZ, a0, a1, a2, a3, bV, bW int32
	var a4, a5, a6, P, a7, a8, a9 int32
	var bX, bY, bZ, Q, l, ba, bb, R, n, bc, b0 float64
	var bd, be int64
	_, _, _, _, _, _, _, _, _, _ = bg, bj, bn, bA, bB, bD, bF, bS, bT, bV
	bf = m.G0
	d = bf - 16
	m.G0 = d
	S = l1 + l0
	if l1 < 2 {
		goto k
	}
	bg = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	bX = *(*float64)(unsafe.Add(a, _consts[120]))
	x = base.I32_trunc_sat_f64_u(bX)
	T = w + x
	e = l0 + 1
l:
	y = e << 3
	U = T + y
	bh = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if e <= l0 {
		z = y
		goto c
	}
	i = y
	W = e + -1
m:
	X = T + i
	Y = *(*int32)(unsafe.Add(a, uint32(X+-8)))
	if Y <= V {
		z = i
		goto c
	}
	Z = x + i
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto n
	}
	ab = aa
o:
	ac = w + ab
	bi = *(*int32)(unsafe.Add(a, uint32(X+-4)))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	ad = i + -8
	ae = W + -1
	if l0 <= ae {
		i = ad
		W = ae
		goto m
	}
	z = ad
c:
	af = z + x
	ag = 2147483647
	if uint32(af) < uint32(ag) {
		goto p
	}
	ah = ag
q:
	ai = w + ah
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(ai))) = V
	aj = e + 1
	if aj < e {
		goto r
	}
	A = aj
s:
	if A < S {
		e = A
		goto l
	}
k:
	if l1 < 1 {
		D = l0
		goto t
	}
	bj = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	bY = *(*float64)(unsafe.Add(a, _consts[120]))
	p = base.I32_trunc_sat_f64_u(bY)
	ak = o + p
	q = o + (p + l0<<3)
	f = l0
	al = l0
u:
	B = f << 3
	C = *(*int32)(unsafe.Add(a, uint32(q+4)))
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if f <= l0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(ak+B+-4)))
	if an+1 < am {
		goto d
	}
	if C <= an {
		r = f
		goto e
	}
	ao = B + -8
	bk = *(*int32)(unsafe.Add(a, uint32(ak+ao)))
	ap = ao + p
	aq = 2147483647
	if uint32(ap) < uint32(aq) {
		goto v
	}
	ar = aq
w:
	as = o + ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(as))) = bk
	r = f
e:
	ax = al + 1
	if ax < S {
		q = q + 8
		f = r
		al = ax
		goto u
	}
	D = r
t:
	*(*int32)(unsafe.Add(a, _consts[119])) = D
	ay = D - l0
	az = ay + l0
	bl = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = *(*int32)(unsafe.Add(a, _consts[119]))
	if ay < 1 {
		aS = bl
		goto f
	}
	bm = 0
	bZ = *(*float64)(unsafe.Add(a, _consts[120]))
	t = s + l0<<3
	E = bm
	F = l0 + 1
	Q = bZ
	aB = aA
x:
	aC = base.I32_trunc_sat_f64_u(Q)
	aD = *(*int32)(unsafe.Add(a, uint32(t+aC)))
	if aD <= E {
		R = Q
		J = aB
		aQ = aC
		goto y
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[119]))
	aE = (bo + 1) << 3
	G = *(*int32)(unsafe.Add(a, _consts[121]))
	if aE <= G {
		goto z
	}
	if G != 0 {
		goto A
	}
	l = float64(4096)
B:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto g
	}
	aF = base.I32_trunc_sat_f64_s(l)
C:
	b = aF
D:
	if b < aE {
		b = b << 1
		goto D
	}
	if uint32(b) < 8193 {
		goto E
	}
	bq = Fn1760(m, b, 0)
	a = m.M
	j = bq
a:
	aH = 2147483647
	if uint32(j) < uint32(aH) {
		goto F
	}
	I = aH
G:
	ba = *(*float64)(unsafe.Add(a, _consts[120]))
	if base.F64_eq(ba, float64(0)) != 0 {
		goto h
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[119]))
	aI = bz << 3
	if aI == by {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aJ+I, aJ+base.I32_trunc_sat_f64_u(ba), aI)
h:
	*(*int64)(unsafe.Add(a, _consts[122])) = 195
	bA = 0
	*(*float64)(unsafe.Add(a, _consts[120])) = base.F64_convert_i32_u(I)
	*(*int32)(unsafe.Add(a, _consts[121])) = b
z:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(d))) = bd
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[119]))
	bb = *(*float64)(unsafe.Add(a, _consts[120]))
	aK = base.I32_trunc_sat_f64_u(bb)
	aL = bC<<3 + aK
	aM = 2147483647
	if uint32(aL) < uint32(aM) {
		goto H
	}
	aN = aM
I:
	aO = s + aN
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = E
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[119]))
	aP = bE + 1
	*(*int32)(unsafe.Add(a, _consts[119])) = aP
	R = bb
	J = aP
	aQ = aK
y:
	K = *(*int32)(unsafe.Add(a, uint32(t+aQ+4)))
	aR = K + 1
	if 1114110 < K {
		goto J
	}
	if F < az {
		t = t + 8
		E = aR
		F = F + 1
		Q = R
		aB = J
		goto x
	}
J:
	if K < 1114111 {
		aS = aR
		goto f
	}
	a5 = base.I32_trunc_sat_f64_u(R)
	a6 = J
K:
	P = a6 - aA
	a7 = P << 3
	if a7 == 0 {
		goto L
	}
	a8 = s + a5
	a9 = 3
	base.MemoryCopy(m, a8+l0<<(uint(a9)%32), a8+az<<(uint(a9)%32), a7)
L:
	*(*int32)(unsafe.Add(a, _consts[119])) = P + l0
	m.G0 = d + 16
	return P
n:
	ab = Z
	goto o
p:
	ah = af
	goto q
r:
	A = 2147483647
	goto s
d:
	at = B + p
	au = 2147483647
	if uint32(at) < uint32(au) {
		goto M
	}
	av = au
N:
	aw = o + av
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(aw))) = am
	r = f + 1
	goto e
v:
	ar = ap
	goto w
M:
	av = at
	goto N
f:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[119]))
	aT = (bG + 1) << 3
	L = *(*int32)(unsafe.Add(a, _consts[121]))
	if aT <= L {
		goto O
	}
	if L != 0 {
		goto P
	}
	n = float64(4096)
Q:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto i
	}
	aU = base.I32_trunc_sat_f64_s(n)
R:
	c = aU
S:
	if c < aT {
		c = c << 1
		goto S
	}
	if uint32(c) < 8193 {
		goto T
	}
	bI = Fn1760(m, c, 0)
	a = m.M
	k = bI
b:
	aW = 2147483647
	if uint32(k) < uint32(aW) {
		goto U
	}
	O = aW
V:
	bc = *(*float64)(unsafe.Add(a, _consts[120]))
	if base.F64_eq(bc, float64(0)) != 0 {
		goto j
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[119]))
	aX = bR << 3
	if aX == bQ {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aY+O, aY+base.I32_trunc_sat_f64_u(bc), aX)
j:
	*(*int64)(unsafe.Add(a, _consts[122])) = 195
	bS = 0
	*(*float64)(unsafe.Add(a, _consts[120])) = base.F64_convert_i32_u(O)
	*(*int32)(unsafe.Add(a, _consts[121])) = c
O:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(d))) = be
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[119]))
	b0 = *(*float64)(unsafe.Add(a, _consts[120]))
	aZ = base.I32_trunc_sat_f64_u(b0)
	a0 = bU<<3 + aZ
	a1 = 2147483647
	if uint32(a0) < uint32(a1) {
		goto W
	}
	a2 = a1
X:
	a3 = s + a2
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(a3))) = aS
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[119]))
	a4 = bW + 1
	*(*int32)(unsafe.Add(a, _consts[119])) = a4
	a5 = aZ
	a6 = a4
	goto K
g:
	bp = Fn1747(m, l)
	a = m.M
	aF = bp
	goto C
A:
	l = base.F64_convert_i32_s(G)
	goto B
E:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[97]))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[5]))))
	H = aG * 12
	g = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6])))
	br = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7])))
	if uint32(br) <= uint32(g) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6]))) = g + u
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	bu = 254
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(g)>>4)))) = uint8(bu)
	if u == bs {
		j = g
		goto a
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bw+g, bv, u)
	j = g
	goto a
Y:
	bx = Fn1760(m, u, 0)
	a = m.M
	j = bx
	goto a
F:
	I = j
	goto G
H:
	aN = aL
	goto I
i:
	bH = Fn1747(m, n)
	a = m.M
	aU = bH
	goto R
P:
	n = base.F64_convert_i32_s(L)
	goto Q
T:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+7)>>3))+uint32(_consts[97]))))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[5]))))
	N = aV * 12
	h = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6])))
	bJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[7])))
	if uint32(bJ) <= uint32(h) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6]))) = h + v
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[8]))
	bM = 254
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(h)>>4)))) = uint8(bM)
	if v == bK {
		k = h
		goto b
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bO+h, bN, v)
	k = h
	goto b
Z:
	bP = Fn1760(m, v, 0)
	a = m.M
	k = bP
	goto b
U:
	O = k
	goto V
W:
	a2 = a0
	goto X
}
func Fn955(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, n, c, e, o, p, f, g, h, i, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int64
	var I float64
	j = m.G0
	b = j - 96
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 9 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if s&4294967167 == 67 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if t&4294967167 != 67 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
e:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2))) = z
c:
	d = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = n + base.I32_trunc_sat_f64_u(I)
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if o == d {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn767(m, l0, b+48, b+32, 0, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
g:
	m.G0 = b + 96
	return
b:
	Fn1758(m, 42, 30840)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	Fn694(m, b+80, b+64)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto e
	}
a:
	return
f:
	if e&33 == 0 {
		i = d
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = 0
	if g < f {
		goto i
	}
	h = g
j:
	i = h
h:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn855(m, l0, b+16, b, 0, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
i:
	h = f
	goto j
}
func Fn996(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, c, j, f, k, v, l, n, w, x, y int32
	var z, b, o, g, p, A, B, d, h, q, r, e, s, t, i float64
	var C, D int64
	u = m.G0
	c = u - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = base.I32_trunc_sat_f64_u(z)
	k = *(*int32)(unsafe.Add(a, uint32(j+f)))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 1 {
		goto a
	}
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(b, float64(0)) == 0 {
		goto a
	}
	if base.F64_lt(b, base.F64_convert_i32_s(k)) == 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(b), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b))
e:
	t = base.F64_add(base.F64_convert_i32_u(f), base.F64_convert_i32_s(n))
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(t))+4)))
	i = base.F64_convert_i32_u(y)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = c + 32
	return
a:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w != 1 {
		goto g
	}
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = A
h:
	h = float64(0)
	if base.F64_gt(d, h)|base.F64_lt(d, h) != 1 {
		e = h
		goto b
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto i
	}
	e = d
b:
	s = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(e, float64(0)) != 0 {
		i = s
		goto c
	}
	if base.F64_ge(e, base.F64_convert_i32_s(k)) != 0 {
		i = s
		goto c
	}
	t = base.F64_add(e, base.F64_convert_i32_u(f))
	goto f
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(b)&9223372036854775807 {
		l = 0
		goto j
	}
	o = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), o)), b)
	if base.F64_lt(g, float64(0)) != 0 {
		goto k
	}
	p = g
l:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
j:
	n = l
	goto e
k:
	p = base.F64_add(g, o)
	goto l
g:
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	Fn477(m, c+16, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		B = *(*float64)(unsafe.Add(a, uint32(c)+16))
		d = B
		goto h
	}
	return
i:
	q = float64(0)
	r = base.F64_trunc(d)
	if base.F64_eq(r, q) != 0 {
		e = q
		goto b
	}
	e = r
	goto b
}
func Fn1002(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, q, f, F, G, aq, c, g, ar, as, at, r, au, H, s, j int32
	var av, aw, I, ax, ay, az, aA, J, K, t, k, aB, aC, aD, L, aE int32
	var d, h, aF, aG, aH, u, aI, N, v, l, aJ, aK, O, aL, aM, aN int32
	var aO, e, P, w, Q, R, x, n, b, S, T, U, y, V, W, X int32
	var aP float64
	var aQ, aR, Y, z, aS, aT, Z, aa, A, ab, B, ac, ad, o, ae, af int64
	var ag, aU, aV, aW, ah, C, aX, aY, ai, aj, D, ak, E, al, am, p int64
	var an, ao, ap, aZ int64
	_, _, _, _, _, _ = as, ax, aA, aG, aL, aO
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = base.I32_trunc_sat_f64_u(aP)
	f = *(*int32)(unsafe.Add(a, uint32(i+q)))
	F = f + 6
	if uint32(F) < 8193 {
		goto g
	}
	G = 195
	aq = m.G0
	c = aq - 32
	m.G0 = c
	g = F
b:
	ar = *(*int32)(unsafe.Add(a, _consts[18]))
	if ar != 0 {
		goto h
	}
	Fn1762(m)
	a = m.M
	goto b
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(i+e))) = f
	if f < 1 {
		goto i
	}
	P = 2147483647
	if uint32(q) < uint32(P) {
		goto j
	}
	w = P
k:
	Q = 2147483647
	if uint32(e) < uint32(Q) {
		goto l
	}
	R = Q
m:
	x = w
	n = R
n:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(i+4+x))))
	if 90 < uint32(b) {
		goto o
	}
	if 64 < uint32(b) {
		goto p
	}
	S = b
q:
	y = S
c:
	*(*uint8)(unsafe.Add(a, uint32(i+n)+4)) = uint8(y)
	V = n + 1
	if V < n {
		goto r
	}
	W = V
s:
	X = x + 1
	if X < w+f {
		x = X
		n = W
		goto n
	}
i:
	return
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[97]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[5]))))
	t = J * 12
	k = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	aB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	if uint32(aB) <= uint32(k) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6]))) = k + K
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	aD = 195
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(k)>>4)))) = uint8(aD)
	e = k
	goto a
u:
	e = I
	goto a
v:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ay
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	aU = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aU) >> 20)
	az = *(*int32)(unsafe.Add(a, _consts[99]))
	aA = Fn1732(m, az, 33561946, c)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6]))) = j + H
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(j)>>4)))) = uint8(G)
	I = j
	goto d
h:
	as = 0
	aQ = *(*int64)(unsafe.Add(a, _consts[100]))
	aR = *(*int64)(unsafe.Add(a, _consts[101]))
	Y = aQ + aR
	z = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	aS = *(*int64)(unsafe.Add(a, _consts[103]))
	if aS < 51 {
		B = z
		goto x
	}
	aT = *(*int64)(unsafe.Add(a, _consts[104]))
	Z = aT << 1
	aa = 134217728
	if Z < aa {
		goto y
	}
	A = aa
z:
	if z < A {
		goto A
	}
	ab = z
B:
	B = ab
x:
	ac = 134217728
	ad = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	if uint64(ad) < uint64(ac) {
		goto C
	}
	o = 0
D:
	ae = 1048576
	if uint64(ae) < uint64(o) {
		goto E
	}
	af = ae
F:
	if uint64(o) < uint64(B) {
		goto G
	}
	ag = B
H:
	if Y < ag {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[100])) = 0
	Fn1781(m, Y)
	a = m.M
I:
	if uint32(g) < 8193 {
		goto J
	}
	at = Fn1782(m, g, G)
	a = m.M
	I = at
	goto d
y:
	A = Z
	goto z
A:
	ab = A
	goto B
C:
	o = int64(uint64(ac-ad) >> 2)
	goto D
E:
	af = o
	goto F
G:
	ag = af
	goto H
J:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[97]))))
	au = Fn1780(m, r)
	a = m.M
	if au == 0 {
		goto v
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[5]))))
	s = r * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	av = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	if uint32(av) <= uint32(j) {
		g = H
		goto b
	}
	goto w
t:
	L = 195
	aE = m.G0
	d = aE - 32
	m.G0 = d
	h = K
e:
	aF = *(*int32)(unsafe.Add(a, _consts[18]))
	if aF != 0 {
		goto K
	}
	Fn1762(m)
	a = m.M
	goto e
L:
	e = O
	goto a
M:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aM
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	aZ = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aZ) >> 20)
	aN = *(*int32)(unsafe.Add(a, _consts[99]))
	aO = Fn1732(m, aN, 33561946, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = d + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6]))) = l + N
	aK = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(l)>>4)))) = uint8(L)
	O = l
	goto f
K:
	aG = 0
	aV = *(*int64)(unsafe.Add(a, _consts[100]))
	aW = *(*int64)(unsafe.Add(a, _consts[101]))
	ah = aV + aW
	C = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	aX = *(*int64)(unsafe.Add(a, _consts[103]))
	if aX < 51 {
		E = C
		goto O
	}
	aY = *(*int64)(unsafe.Add(a, _consts[104]))
	ai = aY << 1
	aj = 134217728
	if ai < aj {
		goto P
	}
	D = aj
Q:
	if C < D {
		goto R
	}
	ak = C
S:
	E = ak
O:
	al = 134217728
	am = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	if uint64(am) < uint64(al) {
		goto T
	}
	p = 0
U:
	an = 1048576
	if uint64(an) < uint64(p) {
		goto V
	}
	ao = an
W:
	if uint64(p) < uint64(E) {
		goto X
	}
	ap = E
Y:
	if ah < ap {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[100])) = 0
	Fn1781(m, ah)
	a = m.M
Z:
	if uint32(h) < 8193 {
		goto aa
	}
	aH = Fn1782(m, h, L)
	a = m.M
	O = aH
	goto f
P:
	D = ai
	goto Q
R:
	ak = D
	goto S
T:
	p = int64(uint64(al-am) >> 2)
	goto U
V:
	ao = p
	goto W
X:
	ap = ao
	goto Y
aa:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[97]))))
	aI = Fn1780(m, u)
	a = m.M
	if aI == 0 {
		goto M
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[5]))))
	v = u * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	if uint32(aJ) <= uint32(l) {
		h = N
		goto e
	}
	goto N
j:
	w = q
	goto k
l:
	R = e
	goto m
o:
	if uint32(b) < 192 {
		y = b
		goto c
	}
	if b != 215 {
		goto ab
	}
	T = b
ac:
	if uint32(b) < 223 {
		goto ad
	}
	U = b
ae:
	y = U
	goto c
p:
	S = b + 32
	goto q
ab:
	T = b + 32
	goto ac
ad:
	U = T
	goto ae
r:
	W = 2147483647
	goto s
}
func Fn1009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, j, k, g, e, E, F, G, H, d, I, l, f, n, J int32
	var o, p, q int32
	var K, L, N, O, r, s, h, t, P int64
	var i, u, v, w, x, y, z, c, A, B, C float64
	D = m.G0
	b = D - 96
	m.G0 = b
	j = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[5]))))
	g = j * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	if uint32(E) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))) = e + k
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = 72
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(e)>>4)))) = uint8(G)
	d = e
d:
	I = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	f = l + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 6
	n = d + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	base.MemoryFill(m, l+n, int32(0), int32(48))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn1834(m, d, 0, b+48)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	Fn1834(m, d, 1, b+32)
	a = m.M
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	Fn1834(m, d, 2, b+16)
	a = m.M
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch J + -53 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
		c = float64(0)
	}
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto b
	}
	q = base.I32_trunc_sat_f64_s(c)
h:
	A = base.F64_convert_i32_s(l3)
	if q&1 != 0 {
		goto i
	}
	B = A
j:
	if l3 != 1 {
		goto k
	}
	C = B
l:
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = C
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	P = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn1834(m, d, 3, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 96
	return
c:
	H = Fn1760(m, k, 72)
	a = m.M
	d = H
	goto d
e:
	if base.I32_trunc_sat_f64_u(i) == 58568 {
		goto m
	}
	y = float64(0)
n:
	if h == 6 {
		goto o
	}
	z = float64(0)
p:
	c = z
	goto a
g:
	if base.I32_trunc_sat_f64_u(i) == 58616 {
		goto q
	}
	w = float64(0)
r:
	if h == 6 {
		goto s
	}
	x = float64(0)
t:
	c = x
	goto a
f:
	if base.I32_trunc_sat_f64_u(i) == 58600 {
		goto u
	}
	u = float64(0)
v:
	if h == 6 {
		goto w
	}
	v = float64(0)
x:
	c = v
	goto a
u:
	u = float64(1)
	goto v
w:
	v = u
	goto x
q:
	w = float64(1)
	goto r
s:
	x = w
	goto t
m:
	y = float64(1)
	goto n
o:
	z = y
	goto p
b:
	if base.F64_lt(c, float64(0)) != 0 {
		goto y
	}
	o = 2147483647
z:
	if base.F64_ne(c, c) != 0 {
		goto A
	}
	p = o
B:
	q = p
	goto h
y:
	o = -2147483648
	goto z
A:
	p = 0
	goto B
i:
	B = float64(4)
	goto j
k:
	C = A
	goto l
}
func Fn1052(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, d, c, w, j, k, x, l, n, y, z, A, B, C, D int32
	var e, E, F, G, f, H, I, o, J, K, L, N, p, q, O, r int32
	var s, P, Q, R, t, S, T, g, U, V, W, h, X, Y, u, Z int32
	var aa, ab int32
	var ac float64
	var ad, ae, af, ag, v int64
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(ac)
	d = i + b
	c = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
b:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l2
	if b == 0 {
		goto a
	}
	N = 0
	p = *(*int32)(unsafe.Add(a, _consts[18]))
	if p == N {
		goto a
	}
	q = int32(uint32(b) >> 4)
	if uint32(b) < uint32(p) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[20]))
	r = int32(uint32(b) >> 5)
	s = O + r&134217472 + r&224
	af = *(*int64)(unsafe.Add(a, uint32(s)))
	ag = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if af&(int64(1)<<(uint(base.I64_extend_i32_u(q))%64))&(ag^-1) == 0 {
		goto h
	}
g:
	P = *(*int32)(unsafe.Add(a, _consts[19]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(b)>>9)))) = uint8(Q)
h:
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(R+q))))
	if t == 32 {
		goto a
	}
	if t == 246 {
		goto a
	}
	S = 32
	T = *(*int32)(unsafe.Add(a, _consts[138]))
	g = int32(uint32(b) >> 13)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+g))))
	switch U + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
a:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	return
f:
	*(*int32)(unsafe.Add(a, uint32(i+c)+24)) = l2
	w = 0
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	if j == w {
		goto b
	}
	k = int32(uint32(c) >> 4)
	if uint32(c) < uint32(j) {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, _consts[20]))
	l = int32(uint32(c) >> 5)
	n = x + l&134217472 + l&224
	ad = *(*int64)(unsafe.Add(a, uint32(n)))
	ae = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if ad&(int64(1)<<(uint(base.I64_extend_i32_u(k))%64))&(ae^-1) == 0 {
		goto l
	}
k:
	y = *(*int32)(unsafe.Add(a, _consts[19]))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(c)>>9)))) = uint8(z)
l:
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+k))))
	switch B + -246 {
	case 0, 2:
		goto b
	default:
	}
	C = 248
	D = *(*int32)(unsafe.Add(a, _consts[138]))
	e = int32(uint32(c) >> 13)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+e))))
	switch E + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
c:
	goto b
d:
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(c)>>4)))) = uint8(C)
	goto c
n:
	if c&8191 != 0 {
		goto c
	}
	goto d
m:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[139]))
	f = G + e*12
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if H&8 == F {
		o = e
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = I
o:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	K = base.I32_rem_u_s(c-o<<13, J)
	if K == 0 {
		goto d
	}
	goto c
e:
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(b)>>4)))) = uint8(S)
	goto a
j:
	if b&8191 != 0 {
		goto a
	}
	goto e
i:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[139]))
	h = W + g*12
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if X&8 == V {
		u = g
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	u = Y
p:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	aa = base.I32_rem_u_s(b-u<<13, Z)
	if aa == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn1064(m *base.Module, l0 int32) int32 {
	a := m.M
	var al, b, am, s, t, an, C, D, E, F, G, o, H, u, p, h int32
	var ao, ap, I, aq, ar, as, J, v, at, K, c, au, L, q, w, e int32
	var av, aw, ax, ay, az, aA, aB, i, N, x, aC, aD, O, P, aE, aF int32
	var aG, Q, R, S, T, aH, aI, U, j, f, V, aJ, aK, W, y, aL int32
	var X, d, aM, Y, r, z, g, aN, aO, aP, aQ, aR, aS, aT, k, Z int32
	var A, aU, aV, aa, ab, aW, aX, aY, aZ, ac, ad, ae, af, a0, a1, ag int32
	var B int32
	var a2, a3, l, ah, a4, n, ai, a5 float64
	var aj, ak int64
	_, _, _, _, _, _, _, _, _, _ = am, an, ar, aE, aF, aH, aJ, aW, aX, a0
	al = m.G0
	b = al - 16
	m.G0 = b
	a2 = *(*float64)(unsafe.Add(a, _consts[144]))
	if base.F64_ne(a2, float64(0)) != 0 {
		goto i
	}
	Fn867(m, b)
	a = m.M
i:
	am = 0
	s = *(*int32)(unsafe.Add(a, _consts[119]))
	t = *(*int32)(unsafe.Add(a, _consts[145]))
	if t < 1 {
		B = s
		goto d
	}
	an = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = *(*float64)(unsafe.Add(a, _consts[144]))
	D = base.I32_trunc_sat_f64_u(a3)
	E = 2147483647
	if uint32(D) < uint32(E) {
		goto j
	}
	F = E
k:
	G = C + F
	o = s
	H = t
	u = G + t<<2
	p = G
	h = -1
l:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if int32(uint32(l0)>>(uint(ao)%32))&1 == 0 {
		goto m
	}
	if h == -1 {
		goto n
	}
	j = o
	f = h
a:
	V = H + -1
	if V != 0 {
		o = j
		H = V
		u = u + 1
		p = p + 4
		h = f
		goto l
	}
	if f == -1 {
		B = j
		goto d
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[119]))
	W = (aK + 1) << 3
	y = *(*int32)(unsafe.Add(a, _consts[121]))
	if W <= y {
		goto o
	}
	if y != 0 {
		goto p
	}
	n = float64(4096)
q:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto e
	}
	X = base.I32_trunc_sat_f64_s(n)
r:
	d = X
s:
	if d < W {
		d = d << 1
		goto s
	}
	if uint32(d) < 8193 {
		goto t
	}
	aM = Fn1760(m, d, 0)
	a = m.M
	k = aM
b:
	Z = 2147483647
	if uint32(k) < uint32(Z) {
		goto u
	}
	A = Z
v:
	ai = *(*float64)(unsafe.Add(a, _consts[120]))
	if base.F64_eq(ai, float64(0)) != 0 {
		goto f
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[119]))
	aa = aV << 3
	if aa == aU {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ab+A, ab+base.I32_trunc_sat_f64_u(ai), aa)
f:
	*(*int64)(unsafe.Add(a, _consts[122])) = 195
	aW = 0
	*(*float64)(unsafe.Add(a, _consts[120])) = base.F64_convert_i32_u(A)
	*(*int32)(unsafe.Add(a, _consts[121])) = d
o:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = *(*int32)(unsafe.Add(a, _consts[119]))
	a5 = *(*float64)(unsafe.Add(a, _consts[120]))
	ac = aZ<<3 + base.I32_trunc_sat_f64_u(a5)
	ad = 2147483647
	if uint32(ac) < uint32(ad) {
		goto w
	}
	ae = ad
x:
	af = aY + ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(af))) = f
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[119]))
	ag = a1 + 1
	*(*int32)(unsafe.Add(a, _consts[119])) = ag
	B = ag
d:
	m.G0 = b + 16
	return B - s
j:
	F = D
	goto k
m:
	I = -1
	if h == I {
		j = o
		f = I
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[119]))
	J = (as + 1) << 3
	v = *(*int32)(unsafe.Add(a, _consts[121]))
	if J <= v {
		goto y
	}
	if v != 0 {
		goto z
	}
	l = float64(4096)
A:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto g
	}
	K = base.I32_trunc_sat_f64_s(l)
B:
	c = K
C:
	if c < J {
		c = c << 1
		goto C
	}
	if uint32(c) < 8193 {
		goto D
	}
	au = Fn1760(m, c, 0)
	a = m.M
	i = au
c:
	N = 2147483647
	if uint32(i) < uint32(N) {
		goto E
	}
	x = N
F:
	ah = *(*float64)(unsafe.Add(a, _consts[120]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto h
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[119]))
	O = aD << 3
	if O == aC {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, P+x, P+base.I32_trunc_sat_f64_u(ah), O)
h:
	*(*int64)(unsafe.Add(a, _consts[122])) = 195
	aE = 0
	*(*float64)(unsafe.Add(a, _consts[120])) = base.F64_convert_i32_u(x)
	*(*int32)(unsafe.Add(a, _consts[121])) = c
y:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[119]))
	a4 = *(*float64)(unsafe.Add(a, _consts[120]))
	Q = aG<<3 + base.I32_trunc_sat_f64_u(a4)
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto G
	}
	S = R
H:
	T = C + S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[119]))
	U = aI + 1
	*(*int32)(unsafe.Add(a, _consts[119])) = U
	j = U
	f = -1
	goto a
n:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	j = o
	f = ap
	goto a
g:
	at = Fn1747(m, l)
	a = m.M
	K = at
	goto B
z:
	l = base.F64_convert_i32_s(v)
	goto A
D:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+7)>>3))+uint32(_consts[97]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[5]))))
	w = L * 12
	e = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	av = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	if uint32(av) <= uint32(e) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6]))) = e + q
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[8]))
	ay = 254
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(e)>>4)))) = uint8(ay)
	if q == aw {
		i = e
		goto c
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aA+e, az, q)
	i = e
	goto c
I:
	aB = Fn1760(m, q, 0)
	a = m.M
	i = aB
	goto c
E:
	x = i
	goto F
G:
	S = Q
	goto H
e:
	aL = Fn1747(m, n)
	a = m.M
	X = aL
	goto r
p:
	n = base.F64_convert_i32_s(y)
	goto q
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[97]))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[5]))))
	z = Y * 12
	g = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	aN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	if uint32(aN) <= uint32(g) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))) = g + r
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	aQ = 254
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(g)>>4)))) = uint8(aQ)
	if r == aO {
		k = g
		goto b
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aS+g, aR, r)
	k = g
	goto b
J:
	aT = Fn1760(m, r, 0)
	a = m.M
	k = aT
	goto b
u:
	A = k
	goto v
w:
	ae = ac
	goto x
}
func Fn1067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, u, f, g, v, w, x, h, i, j, y, z, k, A, B, C int32
	var l, n, o, D, E, p, F, q, G, r, H, s, I, J, K, L int32
	var c, U, N, O, P, Q, d, e, R, S int32
	var b float64
	var T int64
	if l3 < 1 {
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	f = u + l1
	g = t
	v = t
c:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[146]))
	h = w
	i = x
	j = f + 2 + x
	y = w
d:
	z = 1
	k = i + z
	A = int32(*(*int8)(unsafe.Add(a, uint32(f+i))))
	B = int32(int64(A&127<<(uint(h)%32)) | int64(y))
	if A < 0 {
		h = h + 7
		i = k
		j = j + z
		y = B
		goto d
	}
	C = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = k
	l = k
	n = C
	o = j
	D = C
e:
	E = 1
	p = l + E
	F = int32(*(*int8)(unsafe.Add(a, uint32(f+l))))
	q = int32(int64(F&127<<(uint(n)%32)) | int64(D))
	if F < 0 {
		l = p
		n = n + 7
		o = o + E
		D = q
		goto e
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = p
	r = o
	H = p
	s = G
	I = G
f:
	J = 1
	K = H + J
	L = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	c = int32(int64(L&127<<(uint(s)%32)) | int64(I))
	if L < 0 {
		r = r + J
		H = K
		s = s + 7
		I = c
		goto f
	}
	U = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = K
	if c&1 == U {
		goto g
	}
	N = 1
	b = base.F64_neg(base.F64_convert_i32_s((c + N) >> (uint(N) % 32)))
h:
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto a
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto a
	}
	Q = base.I32_trunc_sat_f64_s(b)
i:
	d = u + l2 + g<<4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	e = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q&e + e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q >> (uint(e) % 32)
	R = B + v
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	S = g + e
	if S != l3 {
		g = S
		v = R
		goto c
	}
b:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	return
g:
	b = base.F64_convert_i32_s(c >> 1)
	goto h
a:
	if base.F64_lt(b, float64(0)) != 0 {
		goto j
	}
	O = 2147483647
k:
	if base.F64_ne(b, b) != 0 {
		goto l
	}
	P = O
m:
	Q = P
	goto i
j:
	O = -2147483648
	goto k
l:
	P = 0
	goto m
}
func Fn1073(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, n, N, O, P, Q, o, p, q, r, s, e, t, R, S int64
	var u, v, w, x, y, f, z, g, A, B, T, U, V, W int64
	var X, b, Y, Z, aa, h, C, ab, D, ac, i, E, F, G, H, ad int32
	var I, ae, j, J, K, L, af int32
	var c, d float64
	k = 0
	X = m.G0
	b = X - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	l = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	Fn789(m, b+192, b+112, b+96)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if Z == 6 {
		goto h
	}
	Fn1758(m, 42, 38880)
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
h:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147]))) = 2
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[148]))) = 4506417125916672
	P = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	C = b + 80
	c = *(*float64)(unsafe.Add(a, uint32(C)))
	o = *(*int64)(unsafe.Add(a, uint32(C)+8))
	p = o + -1
	if 3 < uint64(p) {
		goto b
	}
	switch base.I32_wrap_i64(p) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto i
	}
	q = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(q) {
		goto j
	}
	r = q
k:
	e = r
d:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[148]))) = 1
	if e == 0 {
		goto l
	}
	t = e
m:
	*(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[149]))) = t
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	H = b + 64
	d = *(*float64)(unsafe.Add(a, uint32(H)))
	u = *(*int64)(unsafe.Add(a, uint32(H)+8))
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
	w = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(w) {
		goto o
	}
	x = w
p:
	f = x
e:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[148]))) = 2
	if f == 0 {
		goto q
	}
	z = f
r:
	*(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[150]))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148]))) = 2
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	A = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn1703(m, l0, b+48, b+32, b+16, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.G0 = b + 208
	return
b:
	e = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
i:
	if base.F64_ge(c, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
s:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	F = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
t:
	e = base.I64_extend_i32_u(F) | -2212217395085312
	goto d
j:
	r = 9221120237041090560
	goto k
f:
	ab = 0
	D = Fn1738(m, ab, 4)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	i = D + ac
	s = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(c, float64(0))
	if uint64(s) < 4294967296 {
		goto u
	}
	E = 2
v:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	F = D
	goto t
u:
	E = 1
	goto v
l:
	t = -2243003720663040
	goto m
c:
	f = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
n:
	if base.F64_ge(d, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	K = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
x:
	f = base.I64_extend_i32_u(K) | -2212217395085312
	goto e
o:
	x = 9221120237041090560
	goto p
g:
	ad = 0
	I = Fn1738(m, ad, 4)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	j = I + ae
	y = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(d, float64(0))
	if uint64(y) < 4294967296 {
		goto y
	}
	J = 2
z:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	K = I
	goto x
y:
	J = 1
	goto z
q:
	z = -2243003720663040
	goto r
}
func Fn1103(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var f int64
	var d, a, g, h, i, j, e, b, k, l float64
	f = 0
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(c, uint32(l0))) = f
	d = *(*float64)(unsafe.Add(c, uint32(l1)))
	a = base.F64_add(base.F64_floor(base.F64_div(d, float64(3.1556952e+10))), float64(1970))
	g = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(a, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(a, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(a, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(a, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(g, d) == 0 {
		goto d
	}
	b = base.F64_add(a, float64(-1))
a:
	k = float64(400)
	if base.F64_eq(base.F64_sub(b, base.F64_mul(base.F64_floor(base.F64_div(b, k)), k)), float64(0)) != 0 {
		goto e
	}
	l = float64(100)
	if base.F64_eq(base.F64_sub(b, base.F64_mul(base.F64_floor(base.F64_div(b, l)), l)), float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(base.F64_add(b, base.F64_mul(base.F64_floor(base.F64_mul(b, float64(0.25))), float64(-4))), float64(0)) != 0 {
		goto b
	}
e:
	*(*int64)(unsafe.Add(c, uint32(l0))) = 4607182418800017408
b:
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = 1
	return
d:
	h = float64(366)
	i = float64(400)
	if base.F64_eq(base.F64_sub(a, base.F64_mul(base.F64_floor(base.F64_div(a, i)), i)), float64(0)) != 0 {
		e = h
		goto c
	}
	j = float64(100)
	if base.F64_eq(base.F64_sub(a, base.F64_mul(base.F64_floor(base.F64_div(a, j)), j)), float64(0)) != 0 {
		goto f
	}
	if base.F64_eq(base.F64_add(a, base.F64_mul(base.F64_floor(base.F64_mul(a, float64(0.25))), float64(-4))), float64(0)) != 0 {
		e = h
		goto c
	}
f:
	e = float64(365)
c:
	if base.F64_le(base.F64_add(base.F64_mul(e, float64(8.64e+07)), g), d) == 0 {
		b = a
		goto a
	}
	b = base.F64_add(a, float64(1))
	goto a
}
func Fn1129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, d, k, i, A, ag, B, C, ah, l, ai, b, D, n, E, o int32
	var aj, p, F, ak, G, q, r, s, t, H, u, al, v, I, am, J int32
	var w, K, an, f, L, ao, N, ap, O, aq, e, P, j, ar, Q, c int32
	var as, g, R, at, S, T, U, au, h, V, W, av, aw, x, ax, X int32
	var Y, y, z int32
	var Z, aa, ab, ac, ad, ae int64
	af = m.G0
	d = af - 32
	m.G0 = d
	k = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	i = 33561706
	A = 4
k:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ag == k&255 {
		goto l
	}
	B = A + -1
	if B == 0 {
		C = 0
		goto f
	}
	i = i + 1
	A = B
	goto k
d:
	m.G0 = d + 32
	return z
m:
	l = Fn384(m, 1160, 4)
	a = m.M
	if l == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(1144))<<5 | 4
	b = l + 16
o:
	if b != 0 {
		goto p
	}
	z = 0
	goto d
q:
	if C != 0 {
		goto m
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = 28
	z = ah
	goto d
f:
	goto q
l:
	C = i
	goto f
p:
	D = 0
	base.MemoryFill(m, b, D, int32(112))
	n = -1
r:
	E = 1
	o = n + E
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n+E))))
	if aj != 0 {
		n = o
		goto r
	}
	if o != 0 {
		goto s
	}
	q = 0
g:
	if q != 0 {
		s = D
		goto t
	}
	if k == 114 {
		goto u
	}
	r = 4
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = r
t:
	t = -1
w:
	H = 1
	u = t + H
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t+H))))
	if al != 0 {
		t = u
		goto w
	}
	if u != 0 {
		goto x
	}
	w = 0
h:
	if w == 0 {
		O = k
		goto y
	}
	K = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	an = m.G0
	f = an - 32
	m.G0 = f
	switch K {
	case 0:
		goto a
	case 1:
		goto a
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = 28
a:
	m.G0 = f + 32
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	O = ap
y:
	if O&255 != 97 {
		U = s
		goto B
	}
	aq = m.G0
	e = aq - 32
	m.G0 = e
	switch int32(2) {
	case 0:
		c = 3
		goto c
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = 28
i:
	c = -1
c:
	m.G0 = e + 32
	if c&1 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c | 1
	as = m.G0
	g = as - 32
	m.G0 = g
	switch int32(3) {
	case 0:
		goto b
	case 1:
		goto b
	case 2:
		goto G
	case 3:
		goto H
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = 28
b:
	m.G0 = g + 32
F:
	T = s | 128
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = T
B:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 120
	if U&8 != 0 {
		goto j
	}
	au = m.G0
	h = au - 32
	m.G0 = h
	V = Fn559(m, l0, h+8)
	a = m.M
	if V != 0 {
		x = V
		goto e
	}
	W = 59
	av = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if av != 2 {
		x = W
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aw&36 != 0 {
		x = W
		goto e
	}
	X = 1
I:
	m.G0 = h + 32
	if X == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 10
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6
	Y = Fn1126(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	if y == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = b
J:
	*(*int32)(unsafe.Add(a, uint32(Y))) = b
	Fn1127(m)
	a = m.M
	z = b
	goto d
n:
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = 48
	b = ai
	goto o
K:
	q = F
	goto g
s:
	p = 0
L:
	F = l1 + p
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ak == 43 {
		goto K
	}
	G = p + 1
	if o != G {
		p = G
		goto L
	}
	q = 0
	goto g
u:
	r = 8
	goto v
M:
	w = I
	goto h
x:
	v = 0
N:
	I = l1 + v
	am = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if am == 101 {
		goto M
	}
	J = v + 1
	if u != J {
		v = J
		goto N
	}
	w = 0
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d + 20
	ao = *(*int32)(unsafe.Add(a, uint32(d+16)))
	N = Fn560(m, l0, ao&4095)
	a = m.M
	if N != 0 {
		goto O
	}
	goto a
z:
	L = Fn559(m, l0, f+8)
	a = m.M
	if L != 0 {
		*(*int32)(unsafe.Add(a, _consts[151])) = L
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(f)+16))
	aa = Z & 64
	if Z&16386 == 0 {
		goto P
	}
	if aa == 0 {
		goto a
	}
	goto a
P:
	if aa == 0 {
		goto a
	}
	goto a
O:
	*(*int32)(unsafe.Add(a, _consts[151])) = N
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	ar = *(*int32)(unsafe.Add(a, 0))
	Q = Fn560(m, l0, ar&4095)
	a = m.M
	if Q != 0 {
		goto Q
	}
	c = 0
	goto c
D:
	P = Fn559(m, l0, e+8)
	a = m.M
	if P == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = P
	goto i
C:
	c = 0
	goto c
R:
	ab = *(*int64)(unsafe.Add(a, uint32(e)+16))
	ac = ab & 64
	j = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if ab&16386 == 0 {
		goto S
	}
	if ac == 0 {
		goto T
	}
	c = j | 335544320
	goto c
S:
	if ac == 0 {
		goto U
	}
	c = j | 268435456
	goto c
T:
	c = j | 67108864
	goto c
U:
	c = j | 134217728
	goto c
Q:
	*(*int32)(unsafe.Add(a, _consts[151])) = Q
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d + 4
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	S = Fn560(m, l0, at&4095)
	a = m.M
	if S != 0 {
		goto V
	}
	goto b
G:
	R = Fn559(m, l0, g+8)
	a = m.M
	if R != 0 {
		*(*int32)(unsafe.Add(a, _consts[151])) = R
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(g)+16))
	ae = ad & 64
	if ad&16386 == 0 {
		goto W
	}
	if ae == 0 {
		goto b
	}
	goto b
W:
	if ae == 0 {
		goto b
	}
	goto b
V:
	*(*int32)(unsafe.Add(a, _consts[151])) = S
	goto b
e:
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = x
	X = ax
	goto I
}
func Fn1131(m *base.Module) {
	a := m.M
	var f, b, u, v, g, w, x, h, i, y, j, z, c, A, B, k int32
	var C, D, l, n, E, F, d, G, H, o, I, J, p, q, K, L int32
	var e, N, O, r, P, Q, s, t, R int32
	var S, T, U, V int64
	_, _, _, _, _, _, _, _ = x, D, J, Q, S, T, U, V
	f = *(*int32)(unsafe.Add(a, _consts[152]))
	if f == 0 {
	} else {
		b = f
		for {
			u = *(*int32)(unsafe.Add(a, uint32(b)+20))
			v = *(*int32)(unsafe.Add(a, uint32(b)+24))
			if u == v {
			} else {
				g = 0
				w = *(*int32)(unsafe.Add(a, uint32(b)+32))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, b, g, g)
				a = m.M
			}
			h = *(*int32)(unsafe.Add(a, uint32(b)+4))
			i = *(*int32)(unsafe.Add(a, uint32(b)+8))
			if h == i {
			} else {
				y = *(*int32)(unsafe.Add(a, uint32(b)+36))
				S = m.T0[y].(func(*base.Module, int32, int64, int32) int64)(m, b, base.I64_extend_i32_s(h-i), 1)
				a = m.M
			}
			j = *(*int32)(unsafe.Add(a, uint32(b)+52))
			if j != 0 {
				b = j
				continue
			}
			break
			break
		}
	}
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[153]))
	if c == z {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(c)+20))
		B = *(*int32)(unsafe.Add(a, uint32(c)+24))
		if A == B {
		} else {
			k = 0
			C = *(*int32)(unsafe.Add(a, uint32(c)+32))
			D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, c, k, k)
			a = m.M
		}
		l = *(*int32)(unsafe.Add(a, uint32(c)+4))
		n = *(*int32)(unsafe.Add(a, uint32(c)+8))
		if l == n {
		} else {
			E = *(*int32)(unsafe.Add(a, uint32(c)+36))
			T = m.T0[E].(func(*base.Module, int32, int64, int32) int64)(m, c, base.I64_extend_i32_s(l-n), 1)
			a = m.M
		}
	}
	F = 0
	d = *(*int32)(unsafe.Add(a, _consts[153]))
	if d == F {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(d)+20))
		H = *(*int32)(unsafe.Add(a, uint32(d)+24))
		if G == H {
		} else {
			o = 0
			I = *(*int32)(unsafe.Add(a, uint32(d)+32))
			J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, d, o, o)
			a = m.M
		}
		p = *(*int32)(unsafe.Add(a, uint32(d)+4))
		q = *(*int32)(unsafe.Add(a, uint32(d)+8))
		if p == q {
		} else {
			K = *(*int32)(unsafe.Add(a, uint32(d)+36))
			U = m.T0[K].(func(*base.Module, int32, int64, int32) int64)(m, d, base.I64_extend_i32_s(p-q), 1)
			a = m.M
		}
	}
	L = 0
	e = *(*int32)(unsafe.Add(a, _consts[154]))
	if e == L {
	} else {
		N = *(*int32)(unsafe.Add(a, uint32(e)+20))
		O = *(*int32)(unsafe.Add(a, uint32(e)+24))
		if N == O {
		} else {
			r = 0
			P = *(*int32)(unsafe.Add(a, uint32(e)+32))
			Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, e, r, r)
			a = m.M
		}
		s = *(*int32)(unsafe.Add(a, uint32(e)+4))
		t = *(*int32)(unsafe.Add(a, uint32(e)+8))
		if s == t {
		} else {
			R = *(*int32)(unsafe.Add(a, uint32(e)+36))
			V = m.T0[R].(func(*base.Module, int32, int64, int32) int64)(m, e, base.I64_extend_i32_s(s-t), 1)
			a = m.M
		}
	}
	return
}
func Fn1141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, l, n, o, A, p, q, r, h, i, s, t, u int32
	var c, v, w, j, d, x, y, B, k, z int32
	if l3 != 0 {
		goto d
	}
	b = 33730016
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 != 0 {
		goto f
	}
	if e != 0 {
		goto a
	}
	return 0
d:
	b = l3
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	return -2
b:
	return k
a:
	B = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = 25
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	k = -1
	goto b
f:
	if l2 == 0 {
		k = -2
		goto b
	}
	if e == 0 {
		goto g
	}
	h = l1
	i = e
	s = l2
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(uint32(t) >> 3)
	if 7 < uint32(u+-16|(i>>26+u)) {
		goto a
	}
	c = s + -1
	v = i
	w = t
	j = h + 1
i:
	d = w&255 + -128 | v<<6
	if d < 0 {
		goto j
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if l0 == x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
k:
	return l2 - c
g:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = base.I32_extend8_s(f)
	if g < 0 {
		goto l
	}
	if l0 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
m:
	return base.B2i32(g != 0)
l:
	l = *(*int32)(unsafe.Add(a, _consts[155]))
	if l != 0 {
		o = l
		goto n
	}
	n = 33729988
	*(*int32)(unsafe.Add(a, _consts[155])) = n
	o = n
n:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if A != 0 {
		goto o
	}
	if l0 == 0 {
		k = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g & 57343
	return 1
o:
	p = f + -194
	if 50 < uint32(p) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[156])))
	r = l2 + -1
	if r == 0 {
		z = q
		goto c
	}
	h = l1 + 1
	i = q
	s = r
	goto h
j:
	if c == 0 {
		z = d
		goto c
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if y < -64 {
		c = c + -1
		v = d
		w = y
		j = j + 1
		goto i
	}
	goto a
	goto a
}
func Fn1159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, e, f, k, l, n, d, o, p int32
	var q, r, s, t, u, v, c, w, x, y, z int64
	var A float64
	_ = p
	g = m.G0
	b = g - 176
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 6 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	Fn1158(m, l0, b+112, b+96, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
c:
	m.G0 = b + 176
	return
d:
	n = m.G0
	d = n - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	o = *(*int32)(unsafe.Add(a, _consts[99]))
	p = Fn1732(m, o, 33561788, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(A)
	f = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if 1274 <= uint32(f) {
		goto d
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	k = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[157])))
	m.T0[k].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(e)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
}
func Fn1165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, B, C, j, D, f, k, l, E, n, F, g, o, p, G int32
	var H int32
	var c, d float64
	var q, r, s, t, u, h, v, w, x, y, z, i, e, I, J, K int64
	var L int64
	A = m.G0
	b = A - 80
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B != 33 {
		goto h
	}
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	r = q + -1
	if 3 < uint64(r) {
		goto a
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto i
	}
	s = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(s) {
		goto j
	}
	t = s
k:
	h = t
c:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	w = v + -1
	if 3 < uint64(w) {
		goto b
	}
	switch base.I32_wrap_i64(w) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto l
	}
	x = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(x) {
		goto m
	}
	y = x
n:
	i = y
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Fn1195(m, l0, b+32, b+16, b, 2, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	m.G0 = b + 80
	return
h:
	Fn1758(m, 42, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto c
i:
	if base.F64_ge(c, float64(0)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
o:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	l = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
p:
	h = base.I64_extend_i32_u(l) | -2212217395085312
	goto c
j:
	t = 9221120237041090560
	goto k
f:
	C = 0
	j = Fn1738(m, C, 4)
	a = m.M
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + D
	u = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f))) = base.F64_lt(c, float64(0))
	if uint64(u) < 4294967296 {
		goto q
	}
	k = 2
r:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	l = j
	goto p
q:
	k = 1
	goto r
b:
	i = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto d
l:
	if base.F64_ge(d, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
s:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	p = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
t:
	i = base.I64_extend_i32_u(p) | -2212217395085312
	goto d
m:
	y = 9221120237041090560
	goto n
g:
	E = 0
	n = Fn1738(m, E, 4)
	a = m.M
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	g = n + F
	z = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(g))) = base.F64_lt(d, float64(0))
	if uint64(z) < 4294967296 {
		goto u
	}
	o = 2
v:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	p = n
	goto t
u:
	o = 1
	goto v
e:
	return
}
func Fn1166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, e, f, k, l, n, d, o, p int32
	var q, r, s, t, u, v, w, x, c, y, z, A, B, C, D int64
	var E float64
	_ = p
	g = m.G0
	b = g - 176
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 6 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	Fn1165(m, l0, b+128, b+112, b+96, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
c:
	m.G0 = b + 176
	return
d:
	n = m.G0
	d = n - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	o = *(*int32)(unsafe.Add(a, _consts[99]))
	p = Fn1732(m, o, 33561788, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(E)
	f = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if 1274 <= uint32(f) {
		goto d
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	k = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[157])))
	m.T0[k].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(e)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
}
func Fn1191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, g, C, D, E, d, F, k, e, c, G, f, h int32
	var H, l, n, o, p, I, q, J, r, s, K, L, N, O, P int32
	var t, Q, R, i, S, u, T, U, V, W, X, Y, Z, aa int64
	var v, w, x, y, j, ab, ac float64
	z = m.G0
	b = z - 2112
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+48)) < 131073 {
		goto d
	}
	Fn390(m, b+48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
d:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(t+-1) {
		goto h
	}
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto e
	}
f:
	Fn1758(m, 42, 103560)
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
e:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto i
	}
	k = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if S == 7 {
		goto j
	}
	c = k
k:
	if c == 0 {
		f = k
		goto l
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e+c)+6)))
	f = G
l:
	if f == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+f<<2&28)+uint32(_consts[158])))
	if int32(uint32(h)>>16) != f {
		goto g
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e+c)+12))
	l = e + H
	n = h & 65535
	o = 3
	p = n << (uint(o) % 32)
	ac = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(l+p+h&65528)+8)) = ac
	*(*uint8)(unsafe.Add(a, uint32(l+n+p&524224))) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < uint32(o) {
		goto a
	}
	I = 0
	q = *(*int32)(unsafe.Add(a, _consts[18]))
	if q == I {
		goto a
	}
	if uint32(c) < uint32(q) {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, _consts[20]))
	r = int32(uint32(c) >> 5)
	s = J + r&134217472 + r&224
	T = *(*int64)(unsafe.Add(a, uint32(s)))
	U = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if T&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(U^-1) == 0 {
		goto a
	}
m:
	K = *(*int32)(unsafe.Add(a, _consts[19]))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(c)>>9)))) = uint8(L)
a:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.G0 = b + 2112
	return
h:
	if t == 0 {
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	g = b + 32
	i = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if i != 1 {
		goto n
	}
	x = *(*float64)(unsafe.Add(a, uint32(g)))
	y = float64(0)
	d = base.F64_gt(x, y) | base.F64_lt(x, y)
c:
	if d == 0 {
		goto f
	}
	goto e
n:
	j = *(*float64)(unsafe.Add(a, uint32(g)))
	if i&-129 == 67 {
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[1]))
		E = *(*int32)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(j))))
		d = base.B2i32(E != C)
		goto c
	}
	if i == 4 {
		d = base.F64_ne(j, float64(0))
		goto c
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(j) != 0)
	goto c
i:
	Fn1758(m, 42, 103520)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c = base.I32_trunc_sat_f64_u(ab)
	goto k
g:
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn529(m, b+2096, b+16, 103512, b, 1285680, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, g, C, D, E, d, F, k, e, c, G, f, h int32
	var H, l, n, o, p, I, q, J, r, s, K, L, N, O, P int32
	var t, Q, R, i, S, u, T, U, V, W, X, Y, Z, aa int64
	var v, w, x, y, j, ab, ac float64
	z = m.G0
	b = z - 2112
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+48)) < 131073 {
		goto d
	}
	Fn390(m, b+48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
d:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(t+-1) {
		goto h
	}
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto e
	}
f:
	Fn1758(m, 42, 103616)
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
e:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto i
	}
	k = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if S == 7 {
		goto j
	}
	c = k
k:
	if c == 0 {
		f = k
		goto l
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e+c)+6)))
	f = G
l:
	if f == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+f<<2&28)+uint32(_consts[159])))
	if int32(uint32(h)>>16) != f {
		goto g
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e+c)+12))
	l = e + H
	n = h & 65535
	o = 3
	p = n << (uint(o) % 32)
	ac = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(l+p+h&65528)+8)) = ac
	*(*uint8)(unsafe.Add(a, uint32(l+n+p&524224))) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < uint32(o) {
		goto a
	}
	I = 0
	q = *(*int32)(unsafe.Add(a, _consts[18]))
	if q == I {
		goto a
	}
	if uint32(c) < uint32(q) {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, _consts[20]))
	r = int32(uint32(c) >> 5)
	s = J + r&134217472 + r&224
	T = *(*int64)(unsafe.Add(a, uint32(s)))
	U = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if T&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(U^-1) == 0 {
		goto a
	}
m:
	K = *(*int32)(unsafe.Add(a, _consts[19]))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(c)>>9)))) = uint8(L)
a:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.G0 = b + 2112
	return
h:
	if t == 0 {
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	g = b + 32
	i = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if i != 1 {
		goto n
	}
	x = *(*float64)(unsafe.Add(a, uint32(g)))
	y = float64(0)
	d = base.F64_gt(x, y) | base.F64_lt(x, y)
c:
	if d == 0 {
		goto f
	}
	goto e
n:
	j = *(*float64)(unsafe.Add(a, uint32(g)))
	if i&-129 == 67 {
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[1]))
		E = *(*int32)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(j))))
		d = base.B2i32(E != C)
		goto c
	}
	if i == 4 {
		d = base.F64_ne(j, float64(0))
		goto c
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(j) != 0)
	goto c
i:
	Fn1758(m, 42, 103520)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c = base.I32_trunc_sat_f64_u(ab)
	goto k
g:
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn529(m, b+2096, b+16, 103608, b, 1285752, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, e, f, k, l, n, c, o, p int32
	var q, r, s, t, u, v, w, x, y, z, d, A, B, C, D, E int64
	var F, G, H int64
	var I float64
	_ = p
	g = m.G0
	b = g - 176
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 6 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn1694(m, l0, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
c:
	m.G0 = b + 176
	return
d:
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(c))) = 33561770
	o = *(*int32)(unsafe.Add(a, _consts[99]))
	p = Fn1732(m, o, 33561788, c)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(I)
	f = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if 1274 <= uint32(f) {
		goto d
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	k = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[157])))
	m.T0[k].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(e)|12884901888, b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
}
func Fn1697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, g, h, i, d, e, j, k, l, c, n, o int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I, J, K int64
	var L float64
	_ = o
	f = m.G0
	b = f - 176
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 6 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn1695(m, l0, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
c:
	m.G0 = b + 176
	return
d:
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(c))) = 33561770
	n = *(*int32)(unsafe.Add(a, _consts[99]))
	o = Fn1732(m, n, 33561788, c)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(L)
	e = *(*int32)(unsafe.Add(a, uint32(i+d)))
	if 1274 <= uint32(e) {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	j = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[157])))
	m.T0[j].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(d)|17179869184, b+64, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto c
	}
b:
	return
}
func Fn1705(m *base.Module) {
	a := m.M
	var aJ, b, g, p, ac, d, ad, aK, aL, aM, ae, aN, E, af, aO, F int32
	var c, q, h, r, i, ag, ah, G, H, e, aP, s, t, I, aQ, aR int32
	var ai, u, aj, ak, aS, al, J, K, L, am, j, aT, N, an, O, aU int32
	var P, aV, ao, aW, aX, v, k, w, l, ap, aq, Q, R, f, aY, x int32
	var y, S, aZ, a0, ar, z, as, at, a1, au, T, U, V, av, n, a2 int32
	var W, aw, a3, ax, A, a4, ay, X, B, az, a5, aA, C, aB, a6, D int32
	var a7, Y, a8, aC, aD, aE, a9, ba, bb, Z, bc, aF, aG, bd, be, aa int32
	var bf, bg, aH, aI int32
	var ab, o int64
	_, _, _, _ = aO, a3, ba, bf
	aJ = m.G0
	b = aJ - 4128
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, g+16, int32(33587216), int32(16368))
	base.MemoryCopy(m, g+114688, int32(33701888), int32(10672))
	p = int32(*(*int16)(unsafe.Add(a, _consts[160])))
	if p != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = 28
	d = -1
a:
	if d < 16385 {
		goto m
	}
	base.MemoryCopy(m, g+16384, int32(33603584), int32(98304))
e:
	Fn1193(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto n
	}
	m.G0 = b + 4128
	return
m:
	ad = 33561499
	aK = int32(*(*int8)(unsafe.Add(a, _consts[161])))
	aL = Fn366(m, 33561706, aK, 4)
	a = m.M
	if aL != 0 {
		goto o
	}
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = 28
	c = aM
p:
	if c == 0 {
		goto q
	}
	q = b + 32
	h = 4095
	r = q
r:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == ag {
		ai = h
		u = r
		goto i
	}
	ah = ag - i
	G = Fn366(m, i, 10, ah)
	a = m.M
	if G != 0 {
		goto s
	}
	H = ah
t:
	if uint32(H) < uint32(h) {
		goto u
	}
	e = h
v:
	if e == 0 {
		goto w
	}
	base.MemoryCopy(m, r, i, e)
w:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = aP + e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	t = r + e
	if G != 0 {
		j = t
		goto b
	}
	I = h - e
	if I == 0 {
		j = t
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == aQ {
		ai = I
		u = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	al = I
	J = t
	K = aR
x:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	L = J + 1
	if K&255 == 10 {
		j = L
		goto b
	}
	am = al + -1
	if am != 0 {
		h = am
		r = L
		goto r
	}
	j = L
b:
	if q != 0 {
		goto y
	}
	an = 0
z:
	if an == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	O = 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + O
	aU = m.G0
	P = aU - O
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b
	aV = Fn1144(m, b+32, 33561545, b)
	a = m.M
	m.G0 = P + O
	if aV < 3 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ao == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 33587200 < uint32(aW) {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 33587200 < uint32(aX) {
		goto C
	}
f:
	v = b + 32
	k = 4095
	w = v
D:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == ap {
		ar = k
		z = w
		goto j
	}
	aq = ap - l
	Q = Fn366(m, l, 10, aq)
	a = m.M
	if Q != 0 {
		goto E
	}
	R = aq
F:
	if uint32(R) < uint32(k) {
		goto G
	}
	f = k
H:
	if f == 0 {
		goto I
	}
	base.MemoryCopy(m, w, l, f)
I:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = aY + f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	y = w + f
	if Q != 0 {
		n = y
		goto c
	}
	S = k - f
	if S == 0 {
		n = y
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == aZ {
		ar = S
		z = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	au = S
	T = y
	U = a0
J:
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(U)
	V = T + 1
	if U&255 == 10 {
		n = V
		goto c
	}
	av = au + -1
	if av != 0 {
		k = av
		w = V
		goto D
	}
	n = V
c:
	if v != 0 {
		goto K
	}
	aw = 0
L:
	if aw != 0 {
		goto B
	}
A:
	a3 = Fn1149(m, c)
	a = m.M
q:
	base.MemoryCopy(m, g+16384, int32(33603584), int32(98304))
	goto e
l:
	if -2 < p {
		goto M
	}
	switch p&255 + -1 {
	case 0:
		ac = 200809
		goto N
	case 1:
		goto O
	default:
	case 3:
		goto P
	case 5, 6:
		goto Q
	case 9:
		goto R
	case 10:
		goto S
	}
M:
	ac = p
N:
	d = ac
	goto a
R:
	d = 0
	goto a
Q:
	d = 1
	goto a
S:
	d = 2147483647
	goto a
P:
	d = 65536
	goto a
O:
	d = 131072
	goto a
C:
	ax = b + 32 + ao
	A = 0
T:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+A))))
	if a4 != 0 {
		A = A + 1
		goto T
	}
	ay = A + 1
	if ay == 0 {
		goto U
	}
	base.MemoryCopy(m, b+32, ax, ay)
U:
	X = b + 32
	B = 0
V:
	az = B + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(X+B))))
	if a5 != 0 {
		B = az
		goto V
	}
	aH = 0
	aA = B + aH
	C = aH
W:
	aB = C + 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[162]))))
	if a6 != 0 {
		C = aB
		goto W
	}
	ab = 0
	if az == 1 {
		o = ab
		goto d
	}
	if aB == 1 {
		o = ab
		goto d
	}
	aI = 0
	D = aI
X:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(X+D))))
	Y = 0
Y:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[162]))))
	if a7&255 == a8 {
		goto Z
	}
	aC = Y + 1
	if C+aI == aC {
		goto aa
	}
	Y = aC
	goto Y
o:
	ae = 0
	aN = Fn1107(m, ad)
	a = m.M
	E = Fn1115(m, 33561461, aN)
	a = m.M
	if E < ae {
		F = ae
		goto k
	}
	af = Fn1129(m, E, ad)
	a = m.M
	if af != 0 {
		F = af
		goto k
	}
	aO = Fn388(m, E)
	a = m.M
	F = 0
k:
	c = F
	goto p
g:
	an = N
	goto z
y:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aT)
	N = q
	goto g
i:
	aj = Fn1133(m, c)
	a = m.M
	if -1 < aj {
		al = ai
		J = u
		K = aj
		goto x
	}
	ak = 0
	if u == q {
		N = ak
		goto g
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aS&16 == 0 {
		N = ak
		goto g
	}
	j = u
	goto b
s:
	H = G - i + 1
	goto t
u:
	e = H
	goto v
h:
	aw = W
	goto L
K:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(a2)
	W = v
	goto h
j:
	as = Fn1133(m, c)
	a = m.M
	if -1 < as {
		au = ar
		T = z
		U = as
		goto J
	}
	at = 0
	if z == v {
		W = at
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a1&16 == 0 {
		W = at
		goto h
	}
	n = z
	goto c
E:
	R = Q - l + 1
	goto F
G:
	f = R
	goto H
ab:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(X+aE))) = uint8(a9)
	ba = Fn1149(m, c)
	a = m.M
	bb = m.G0
	Z = bb - 16
	m.G0 = Z
	bc = *(*int32)(unsafe.Add(a, _consts[163]))
	aF = Fn1111(m, b+32, Z+12, 33729972, bc)
	a = m.M
	aG = -1
	if aF != aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = 44
	aa = aG
ad:
	m.G0 = Z + 16
	base.MemoryCopy(m, g+16384, int32(33603584), int32(98304))
	if aa < 0 {
		goto e
	}
	bf = Fn388(m, aa)
	a = m.M
	goto e
d:
	if o&4294967296 == 0 {
		goto ae
	}
	aE = base.I32_wrap_i64(o)
af:
	goto ab
ag:
	o = ab
	goto d
aa:
	aD = D + 1
	if aA != aD {
		D = aD
		goto X
	}
	goto ag
Z:
	o = base.I64_extend_i32_u(D) | 4294967296
	goto d
ae:
	aE = aA
	goto af
ac:
	bd = *(*int32)(unsafe.Add(a, _consts[164]))
	be = Fn1113(m, aF, bd, 67108864)
	a = m.M
	aa = be
	goto ad
n:
	return
}
func Fn1717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, w, b, x, j, y, z, k, A, e, l, n, o, f, B, p int32
	var q, C, g, h, d, D, E, F, r, s, t, u, v int32
	var c int64
	_ = E
	i = 0
	w = m.G0
	b = w - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = l2
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l2
	x = Fn1718(m, i, l1, b+280, b+80, b+240)
	a = m.M
	if i <= x {
		goto a
	}
	v = -1
b:
	m.G0 = b + 288
	return v
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j & -33
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 80
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	e = z
d:
	l = -1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = n + l | n
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o&8 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o | 32
	p = -1
f:
	if p != 0 {
		g = l
		h = e
		goto g
	}
	q = e
h:
	C = Fn1718(m, l0, l1, b+280, b+80, b+240)
	a = m.M
	g = C
	h = q
g:
	if h == 0 {
		s = g
		goto i
	}
	d = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	if F != 0 {
		goto j
	}
	r = -1
k:
	s = r
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t | j&32
	if t&32 != 0 {
		goto l
	}
	u = s
m:
	v = u
	goto b
c:
	k = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		q = k
		goto h
	}
	e = k
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f + B
	p = 0
	goto f
j:
	r = g
	goto k
l:
	u = -1
	goto m
}
func Fn1726(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var s, t, c, u, T, d, i, v, U, e, j, w, V, f, x, b int32
	var k, y, z, A, l, B, g, C, W, n, D, E, F, G, h, X int32
	var H, I, Y, J, o int32
	var K, L, N, p, O, q, P, Q, r, R, S int64
	s = -1
	if uint64(l0+-67908586878892801) < 18310926899920143615 {
		o = s
	} else {
		K = l0 + -951868800
		L = 86400
		N = base.I64_div_s(K, L)
		p = K - N*L
		O = 63
		q = p>>(uint(O)%64) + N
		P = 146097
		Q = base.I64_div_s(q, P)
		r = q - Q*P
		t = base.I32_wrap_i64(r)
		if r < 0 {
			c = t + 146097
		} else {
			c = t
		}
		u = 36524
		T = base.I32_div_u_s(c, u)
		if uint32(c+-146096) < uint32(u) {
			d = 3
		} else {
			d = T
		}
		i = d*-36524 + c
		v = 1461
		U = base.I32_div_s(i, v)
		if uint32(i+-36525) < uint32(v) {
			e = 24
		} else {
			e = U
		}
		j = e*-1461 + i
		w = 365
		V = base.I32_div_s(j, w)
		if uint32(j+-1460) < uint32(w) {
			f = 3
		} else {
			f = V
		}
		x = 31
		R = base.I64_rem_s(q+3, int64(7))
		b = f*-365 + j
		if b < x {
			g = 0
			C = b
		} else {
			k = 0
			y = x
			z = b
			for {
				A = k + 1
				l = z - y
				B = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[165]))))
				if B <= l {
					k = A
					y = B
					z = l
					continue
				}
				break
				break
			}
			g = A
			C = l
		}
		W = base.B2i32(9 < uint32(g))
		S = (r>>(uint(O)%64)+Q)*400 + base.I64_extend_i32_s(e<<2+d*100+f) + base.I64_extend_i32_u(W)
		if uint64(S+-2147483548) < 18446744069414584320 {
			o = s
		} else {
			n = 0
			if b < 306 {
				D = b + base.B2i32(f == n)&(base.B2i32(d == n)|base.B2i32(e != n)) + 59
			} else {
				D = b + -306
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+28)) = D
			E = base.I32_wrap_i64(R)
			if R < 0 {
				F = E + 7
			} else {
				F = E
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = F
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = C + 1
			G = base.I32_wrap_i64(p)
			if p < 0 {
				h = G + 86400
			} else {
				h = G
			}
			X = base.I32_div_u_s(h, int32(3600))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(S) + 100
			H = 60
			I = base.I32_div_u_s(h, H)
			Y = base.I32_rem_u_s(I, H)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Y
			if 9 < uint32(g) {
				J = -10
			} else {
				J = 2
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = J + g
			*(*int32)(unsafe.Add(a, uint32(l1))) = h - I*60
			o = 0
		}
	}
	return o
}
func Fn1741(m *base.Module, l0 int32) {
	a := m.M
	var N, b, s, O, P, Q, h, t, k, R, d, u, c, v, f, w int32
	var e, l, i, g, S, x, T, U, V, n, o, p, y, q, W, z int32
	var A, j, r, B, C, X, D, E, F, Y, G, Z, H, I, J, K int32
	var aa, ab int32
	var L int64
	_, _, _ = N, O, aa
	if l0 == 0 {
		goto c
	}
	N = 0
	b = *(*int32)(unsafe.Add(a, _consts[166]))
	s = *(*int32)(unsafe.Add(a, _consts[167]))
	if b == s {
		goto d
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[169]))
	Q = *(*int32)(unsafe.Add(a, _consts[168]))
	H = b
	I = s
	J = P
	K = Q
e:
	*(*int32)(unsafe.Add(a, uint32(K+(I+-1)&(H+J)<<2))) = l0
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = ab + 1
c:
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if b != 0 {
		goto g
	}
	h = 64
h:
	t = h << 2
	k = Fn384(m, t+16, 4)
	a = m.M
	if k == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(t)<<5 | 4
	d = k + 16
j:
	if d == 0 {
		goto f
	}
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[168]))
	if b == u {
		goto a
	}
	v = b & 3
	f = b + -1
	w = *(*int32)(unsafe.Add(a, _consts[169]))
	if uint32(b) < 4 {
		o = u
		goto k
	}
	e = d
	l = 0
l:
	i = w + l
	g = 2
	S = *(*int32)(unsafe.Add(a, uint32(c+i&f<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	x = 4
	T = *(*int32)(unsafe.Add(a, uint32(c+(i+1)&f<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, uint32(e+x))) = T
	U = *(*int32)(unsafe.Add(a, uint32(c+(i+g)&f<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = U
	V = *(*int32)(unsafe.Add(a, uint32(c+(i+3)&f<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = V
	n = l + x
	if b&-4 != n {
		e = e + 16
		l = n
		goto l
	}
	if v == 0 {
		goto a
	}
	o = n
k:
	p = o + w
	y = v
	q = d + o<<2
m:
	W = *(*int32)(unsafe.Add(a, uint32(c+p&f<<2)))
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	z = y + -1
	if z != 0 {
		p = p + 1
		y = z
		q = q + 4
		goto m
	}
a:
	if c == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(c+-8)))
	A = int32(1) << (uint(base.I32_wrap_i64(L)) % 32)
	j = c - A
	r = int32(int64(base.I32_wrap_i64(int64(uint64(L)>>5))) + int64(A))
	if 32768 < uint32(r+4) {
		goto n
	}
	B = 32 - base.I32_clz(r+3)
	C = B & 65535 << 2
	X = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(B)&65535)%64))+-4))) = X
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[170]))) = j
o:
	G = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = h
	*(*int32)(unsafe.Add(a, _consts[168])) = d
	*(*int32)(unsafe.Add(a, _consts[169])) = G
	Z = *(*int32)(unsafe.Add(a, _consts[166]))
	H = Z
	I = h
	J = G
	K = d
	goto e
g:
	h = b << 1
	goto h
i:
	R = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = 48
	d = R
	goto j
b:
	goto o
n:
	D = 16
	E = 32 - base.I32_clz(int32(uint32(r+65543)>>(uint(D)%32))+-1)
	F = E & 65535 << 2
	Y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(E)&65535)%64))<<(uint(D)%32)+-4))) = Y
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[53]))) = j
	goto b
}
func Fn1750(m *base.Module) int32 {
	a := m.M
	var ai, b, J, K, i, L, j, o, aj, ak, p, N, q, r, al, O int32
	var am, P, d, e, an, Q, c, k, R, l, s, ao, ap, t, S, u int32
	var v, aq, T, ar, U, f, n, as, V, at, W, X, w, au, x, av int32
	var Y, aw, ax, ay, Z, az, y, aa, aA, z, g, ab, aB, aC, A, ac int32
	var B, aD, C, ad, aE, ae, D, E, af, F, aF, G, ag, aG, ah, H int32
	var I, aH, aI, aJ, h int32
	_, _, _ = av, aA, aI
	ai = m.G0
	b = ai - 1040
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, _consts[171]))
	if -1 < J {
		h = J
		goto a
	}
	K = 1
	i = 33561726
	Fn1706(m)
	a = m.M
	L = Fn360(m, i, 61)
	a = m.M
	if L != i {
		goto h
	}
	e = 0
i:
	an = 0
	*(*int32)(unsafe.Add(a, _consts[171])) = 1
	if e == an {
		h = K
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Q == 0 {
		h = K
		goto a
	}
	if Q != 58 {
		c = e
		goto j
	}
	c = e + 1
j:
	k = 33561729
	Fn1706(m)
	a = m.M
	R = Fn360(m, k, 61)
	a = m.M
	if R != k {
		goto k
	}
	n = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if as == 47 {
		goto m
	}
	V = 33561493
n:
	if n != 0 {
		goto o
	}
	X = 33561501
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	w = 16
	au = m.G0
	x = au - w
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b
	av = Fn1721(m, b+w, 1024, V, b)
	a = m.M
	m.G0 = x + w
	Y = 33561703
	aw = int32(*(*int8)(unsafe.Add(a, _consts[172])))
	ax = Fn366(m, 33561706, aw, 4)
	a = m.M
	if ax != 0 {
		goto q
	}
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = 28
	g = ay
r:
	if g == 0 {
		goto d
	}
	ab = 4
	aB = Fn1724(m, b+12, 1, ab, g)
	a = m.M
	if aB != ab {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aC != 1718180436 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[171])) = 1
s:
	aI = Fn1149(m, g)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[171]))
	h = aJ
a:
	m.G0 = b + 1040
	return h
h:
	j = 0
	o = L - i
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[173]))))
	if aj != 0 {
		d = j
		goto b
	}
	ak = 0
	p = *(*int32)(unsafe.Add(a, _consts[174]))
	if p == ak {
		d = j
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if N == 0 {
		d = j
		goto b
	}
	q = N
	r = p + 4
t:
	al = Fn365(m, i, q, o)
	a = m.M
	if al != 0 {
		goto u
	}
	O = q + o
	am = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if am == 61 {
		goto v
	}
u:
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if P != 0 {
		q = P
		r = r + 4
		goto t
	}
	d = j
b:
	e = d
	goto i
v:
	d = O + 1
	goto b
k:
	l = 0
	s = R - k
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[175]))))
	if ao != 0 {
		f = l
		goto c
	}
	ap = 0
	t = *(*int32)(unsafe.Add(a, _consts[174]))
	if t == ap {
		f = l
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if S == 0 {
		f = l
		goto c
	}
	u = S
	v = t + 4
w:
	aq = Fn365(m, k, u, s)
	a = m.M
	if aq != 0 {
		goto x
	}
	T = u + s
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ar == 61 {
		goto y
	}
x:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if U != 0 {
		u = U
		v = v + 4
		goto w
	}
	f = l
c:
	n = f
	goto l
y:
	f = T + 1
	goto c
m:
	V = 33561477
	goto n
o:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if at != 0 {
		goto z
	}
	W = 33561501
A:
	X = W
	goto p
z:
	W = n
	goto A
d:
	A = -1
B:
	ac = 1
	B = A + ac
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+A+ac))))
	if aD != 0 {
		A = B
		goto B
	}
	if B != 0 {
		goto C
	}
	D = 0
e:
	if D != 0 {
		I = 0
		goto D
	}
	E = -1
E:
	af = 1
	F = E + af
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+E+af))))
	if aF != 0 {
		E = F
		goto E
	}
	if F != 0 {
		goto F
	}
	H = 0
f:
	I = base.B2i32(H == 0)
D:
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[171])) = I
	if g == aH {
		h = I
		goto a
	}
	goto s
q:
	Z = 0
	az = Fn1107(m, Y)
	a = m.M
	y = Fn1115(m, b+16, az)
	a = m.M
	if y < Z {
		z = Z
		goto g
	}
	aa = Fn1129(m, y, Y)
	a = m.M
	if aa != 0 {
		z = aa
		goto g
	}
	aA = Fn388(m, y)
	a = m.M
	z = 0
g:
	g = z
	goto r
G:
	D = ad
	goto e
C:
	C = 0
H:
	ad = c + C
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aE == 44 {
		goto G
	}
	ae = C + 1
	if B != ae {
		C = ae
		goto H
	}
	D = 0
	goto e
I:
	H = ag
	goto f
F:
	G = 0
J:
	ag = c + G
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aG == 47 {
		goto I
	}
	ah = G + 1
	if F != ah {
		G = ah
		goto J
	}
	H = 0
	goto f
}
func Fn1756(m *base.Module, l0 int32) {
	a := m.M
	var v, w, b, x, k, y, z, A, d, l, B, C, n, c, D, o int32
	var e, E, p, f, q, F, g, G, H, r, h, I, i, J, K, s int32
	var L, N, O, P, Q, R, t, S, T, U, u, j, V int32
	var W, X, Y, Z int64
	var aa float64
	_, _, _, _, _, _, _ = v, D, H, K, N, Q, V
	v = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, _consts[176])) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, _consts[177])) = X
	Fn1757(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[178]))
	if 1 <= k {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	if y != 0 {
		goto b
	}
	z = 1
	*(*uint8)(unsafe.Add(a, _consts[180])) = uint8(z)
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn694(m, b+32, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+32))
	d = base.I32_trunc_sat_f64_u(aa)
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l != 195 {
		goto f
	}
	if d != 0 {
		goto g
	}
f:
	if l != 67 {
		goto b
	}
	if d == 0 {
		goto b
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(C+d)))
	c = *(*int32)(unsafe.Add(a, _consts[99]))
	D = Fn1711(m, 33561760, 9, 1, c)
	a = m.M
	if n == B {
		goto h
	}
	o = n
	e = d + 4
i:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(E+e))))
	if uint32(p) < 128 {
		goto j
	}
	f = 63
k:
	q = f & 255
	F = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if q == F {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g == G {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g + 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(f)
l:
	r = o + -1
	if r != 0 {
		o = r
		e = e + 2
		goto i
	}
h:
	h = 10
	I = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if h == I {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i == J {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i + 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(h)
m:
	Fn1730(m)
	a = m.M
	Fn1131(m)
	a = m.M
	Fn1108(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	t = R + d
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4
	T = *(*int32)(unsafe.Add(a, _consts[99]))
	U = m.G0
	u = 16
	j = U - u
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	V = Fn1717(m, T, 33561773, b)
	a = m.M
	m.G0 = j + u
	Fn1730(m)
	a = m.M
	Fn1131(m)
	a = m.M
	Fn1108(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = *(*int32)(unsafe.Add(a, _consts[179]))
	Fn22(m, O+k*164+-164, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = 1
	L = *(*int32)(unsafe.Add(a, _consts[99]))
	N = Fn1711(m, 33561814, 19, s, L)
	a = m.M
	Fn1730(m)
	a = m.M
	Fn1131(m)
	a = m.M
	Fn1108(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f = p
	goto k
c:
	H = Fn1728(m, c, q)
	a = m.M
	goto l
d:
	K = Fn1728(m, c, h)
	a = m.M
	goto m
}
func Fn1760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, b, d, af, ag, g, z, ah, ai, l, A, B, aj, C, e, D int32
	var ak, al, am, an, E, ao, ap, aq, ar, as, f, at, au, av, n, F int32
	var G, o, h, H, I, aw, J, ax, ay, p, az, i, q, c, aA, aB int32
	var aC, K, L, N, aD, aE, j, r, aF, aG, aH, aI, s, aJ int32
	var aK, aL, t, u, aM, aN, O, P, v, Q, w, R, S, k, T, U int64
	var V, aO, aP, W, x, X, Y, y, Z, aa, ab, aQ, aR, ac, ad, aS int64
	var aT int64
	_, _, _, _, _, _, _, _, _, _, _ = ah, aj, al, an, ap, aq, ar, at, aw, aF, aJ
	ae = m.G0
	b = ae - 32
	m.G0 = b
	d = l0
c:
	af = *(*int32)(unsafe.Add(a, _consts[18]))
	if af != 0 {
		goto g
	}
	ag = m.G0
	g = ag - 16
	m.G0 = g
	z = base.MemoryGrow(m, int32(2048))
	a = m.M
	if z == -1 {
		goto h
	}
	ah = 0
	*(*int64)(unsafe.Add(a, _consts[181])) = 134217728
	*(*int32)(unsafe.Add(a, _consts[1])) = z << 16
	ai = *(*int32)(unsafe.Add(a, _consts[182]))
	l = (ai + 8191) & -8192
	*(*int32)(unsafe.Add(a, _consts[18])) = l
	*(*int32)(unsafe.Add(a, _consts[75])) = l
	A = l + 65536
	if 134217729 <= uint32(A) {
		goto i
	}
	B = base.MemoryGrow(m, int32(300))
	a = m.M
	if B == -1 {
		goto j
	}
	aj = 0
	C = 16
	e = B << (uint(C) % 32)
	*(*int32)(unsafe.Add(a, _consts[8])) = e
	*(*int32)(unsafe.Add(a, _consts[20])) = e + 8388608
	*(*int32)(unsafe.Add(a, _consts[19])) = e + 12582912
	*(*int32)(unsafe.Add(a, _consts[138])) = e + 12845056
	*(*int32)(unsafe.Add(a, _consts[139])) = e + 13369344
	m.G0 = g + C
	goto c
k:
	r = 16
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(b+r))) = aG
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aT = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aT) >> 20)
	aH = *(*int32)(unsafe.Add(a, _consts[99]))
	aI = m.G0
	s = aI - r
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
	aJ = Fn1717(m, aH, 33561946, b)
	a = m.M
	m.G0 = s + r
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return j
l:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6]))) = c + i
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	if l1 == 250 {
		goto m
	}
	K = aB
n:
	if uint32(l1) < 196 {
		goto o
	}
	L = K
p:
	if l1 != 0 {
		goto q
	}
	N = -2
r:
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(c)>>4)))) = uint8(N)
	if l1 != 0 {
		j = c
		goto a
	}
	if i == 0 {
		j = c
		goto a
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aE+c, aD, i)
	j = c
	goto a
g:
	aq = 0
	aK = *(*int64)(unsafe.Add(a, _consts[100]))
	aL = *(*int64)(unsafe.Add(a, _consts[101]))
	t = aK + aL
	u = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	aM = *(*int64)(unsafe.Add(a, _consts[103]))
	if aM < 51 {
		w = u
		goto s
	}
	aN = *(*int64)(unsafe.Add(a, _consts[104]))
	O = aN << 1
	P = 134217728
	if O < P {
		goto t
	}
	v = P
u:
	if u < v {
		goto v
	}
	Q = u
w:
	w = Q
s:
	R = 134217728
	S = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	if uint64(S) < uint64(R) {
		goto x
	}
	k = 0
y:
	T = 1048576
	if uint64(T) < uint64(k) {
		goto z
	}
	U = T
A:
	if uint64(k) < uint64(w) {
		goto B
	}
	V = w
C:
	if t < V {
		goto D
	}
	ar = 0
	*(*int64)(unsafe.Add(a, _consts[100])) = 0
	as = m.G0
	f = as - 16
	m.G0 = f
	at = Fn569(m, 33712564, f)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[183])) = 1
	aO = *(*int64)(unsafe.Add(a, _consts[184]))
	aP = *(*int64)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = base.I32_div_s(au, int32(1000000))
	W = aP*1000 + base.I64_extend_i32_s(av)
	*(*int64)(unsafe.Add(a, _consts[184])) = W
	x = *(*int64)(unsafe.Add(a, _consts[104]))
	X = x << 3
	Y = 1048576
	if uint64(Y) < uint64(X) {
		goto E
	}
	y = Y
F:
	Z = 8388608
	if uint64(y) < uint64(Z) {
		goto G
	}
	aa = Z
H:
	if 8388607 < uint64(x) {
		goto I
	}
	n = base.I32_wrap_i64(aa)
J:
	ab = W - aO
	if 49 < ab {
		goto K
	}
	F = *(*int32)(unsafe.Add(a, _consts[102]))
	G = F << 1
	if uint32(n) < uint32(G) {
		h = F
		goto d
	}
	I = G
L:
	*(*int32)(unsafe.Add(a, _consts[102])) = I
b:
	aw = 0
	aQ = *(*int64)(unsafe.Add(a, _consts[103]))
	J = base.B2i32(8388607 < uint64(x)) & base.B2i32(aQ < 51)
	Fn1768(m, J)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, _consts[185]))
	ac = 1
	if ac < t {
		goto M
	}
	ad = ac
N:
	aS = base.I64_div_s(aR*100, ad)
	*(*int64)(unsafe.Add(a, _consts[103])) = aS
	if J != 1 {
		goto e
	}
	ax = Fn1765(m, 0)
	a = m.M
	if ax == 0 {
		goto e
	}
	Fn1768(m, 0)
	a = m.M
e:
	m.G0 = f + 16
D:
	if uint32(d) < 8193 {
		goto O
	}
	ay = Fn1782(m, d, l1)
	a = m.M
	j = ay
	goto a
j:
	E = 1
	ao = *(*int32)(unsafe.Add(a, _consts[99]))
	ap = Fn1711(m, 33561834, 39, E, ao)
	a = m.M
	Fn1731(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(A&-1048576) + 1048576
	am = *(*int32)(unsafe.Add(a, _consts[99]))
	an = Fn1732(m, am, 33561908, g)
	a = m.M
	Fn1731(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	D = 1
	ak = *(*int32)(unsafe.Add(a, _consts[99]))
	al = Fn1711(m, 33561874, 33, D, ak)
	a = m.M
	Fn1731(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	v = O
	goto u
v:
	Q = v
	goto w
x:
	k = int64(uint64(R-S) >> 2)
	goto y
z:
	U = k
	goto A
B:
	V = U
	goto C
E:
	y = X
	goto F
G:
	aa = y
	goto H
I:
	n = 33554432
	goto J
f:
	I = int32(uint32(H) >> 1)
	goto L
P:
	if uint32(o) < 1048577 {
		goto b
	}
	H = o
	goto f
d:
	if uint32(h) <= uint32(n) {
		goto b
	}
	if 1048576 < uint32(h) {
		H = h
		goto f
	}
	goto b
K:
	o = *(*int32)(unsafe.Add(a, _consts[102]))
	if 1000 < uint64(ab) {
		goto P
	}
	h = o
	goto d
M:
	ad = t
	goto N
O:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[97]))))
	az = Fn1780(m, p)
	a = m.M
	if az == 0 {
		goto k
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[5]))))
	q = p * 12
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	if uint32(aA) <= uint32(c) {
		d = i
		goto c
	}
	goto l
m:
	K = l1
	goto n
o:
	L = l1
	goto p
q:
	N = L
	goto r
}
func Fn1765(m *base.Module, l0 int64) int32 {
	a := m.M
	var N, n, O, P, Q, R, d int32
	var S, o, c, p, l, q, r, T, s, t, u, v, w, x, y, z int64
	var A, b, U, e, B, V, f, C, W, g, D, X, h, E, Y, i int64
	var F, Z, j, G, aa, k, H, ab, I, ac, J, K, L int64
	_, _, _ = N, O, P
	N = 0
	n = 1
	S = *(*int64)(unsafe.Add(a, _consts[186]))
	o = S + l0
	c = *(*int64)(unsafe.Add(a, _consts[104]))
	p = 134217728
	if uint64(p) < uint64(c) {
		l = c
	} else {
		l = p
	}
	q = 268435456
	if uint64(l) < uint64(q) {
		r = l
	} else {
		r = q
	}
	if r < o {
		d = n
	} else {
		O = 0
		T = *(*int64)(unsafe.Add(a, _consts[187]))
		s = *(*int64)(unsafe.Add(a, _consts[188]))
		t = *(*int64)(unsafe.Add(a, _consts[189]))
		u = *(*int64)(unsafe.Add(a, _consts[190]))
		v = *(*int64)(unsafe.Add(a, _consts[191]))
		w = *(*int64)(unsafe.Add(a, _consts[192]))
		x = *(*int64)(unsafe.Add(a, _consts[193]))
		y = *(*int64)(unsafe.Add(a, _consts[194]))
		z = *(*int64)(unsafe.Add(a, _consts[195]))
		if uint64(z) < uint64(c) {
			A = z
		} else {
			A = c
		}
		P = 0
		b = *(*int64)(unsafe.Add(a, _consts[196]))
		U = *(*int64)(unsafe.Add(a, _consts[197]))
		if b-U < 8 {
			e = A
		} else {
			e = c
		}
		if uint64(y) < uint64(e) {
			B = y
		} else {
			B = e
		}
		V = *(*int64)(unsafe.Add(a, _consts[198]))
		if b-V < 8 {
			f = B
		} else {
			f = e
		}
		if uint64(x) < uint64(f) {
			C = x
		} else {
			C = f
		}
		W = *(*int64)(unsafe.Add(a, _consts[199]))
		if b-W < 8 {
			g = C
		} else {
			g = f
		}
		if uint64(w) < uint64(g) {
			D = w
		} else {
			D = g
		}
		X = *(*int64)(unsafe.Add(a, _consts[200]))
		if b-X < 8 {
			h = D
		} else {
			h = g
		}
		if uint64(v) < uint64(h) {
			E = v
		} else {
			E = h
		}
		Y = *(*int64)(unsafe.Add(a, _consts[201]))
		if b-Y < 8 {
			i = E
		} else {
			i = h
		}
		if uint64(u) < uint64(i) {
			F = u
		} else {
			F = i
		}
		Z = *(*int64)(unsafe.Add(a, _consts[202]))
		if b-Z < 8 {
			j = F
		} else {
			j = i
		}
		if uint64(t) < uint64(j) {
			G = t
		} else {
			G = j
		}
		aa = *(*int64)(unsafe.Add(a, _consts[203]))
		if b-aa < 8 {
			k = G
		} else {
			k = j
		}
		if uint64(s) < uint64(k) {
			H = s
		} else {
			H = k
		}
		ab = *(*int64)(unsafe.Add(a, _consts[204]))
		if b-ab < 8 {
			I = H
		} else {
			I = k
		}
		ac = *(*int64)(unsafe.Add(a, _consts[103]))
		J = I << (uint(base.I64_extend_i32_u(base.B2i32(25 < ac))) % 64)
		K = 268435456
		if uint64(J) < uint64(K) {
			L = J
		} else {
			L = K
		}
		if L < T {
			d = n
		} else {
			Q = 0
			R = *(*int32)(unsafe.Add(a, _consts[75]))
			if uint32(R) < 1073741825 {
				d = Q
			} else {
				d = base.B2i32(67108864 < o)
			}
		}
	}
	return d
}
func Fn1769(m *base.Module, l0 int32) {
	a := m.M
	var d, h, i, C, D, j, k, p, e, b, E, F, q, r, G, H int32
	var s, t, u, n, I, J, f, v, l, w, x, y, g, c, K int32
	var L, z, N, O, o, A, P, B, Q, R int64
	_ = K
	d = l0 * 12
	if 23 < uint32(l0+-32) {
		e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
		b = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
		if uint32(e) <= uint32(b) {
			g = b
			c = e
		} else {
			E = 0
			F = *(*int32)(unsafe.Add(a, _consts[139]))
			q = int32(uint32(b) >> 13)
			r = F + q*12
			G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
			if G&8 == E {
				s = q
			} else {
				H = *(*int32)(unsafe.Add(a, uint32(r)+8))
				s = H
			}
			t = 4
			u = int32(uint32(b) >> (uint(t) % 32))
			n = int32(uint32(e) >> (uint(t) % 32))
			if uint32(n) <= uint32(u) {
				g = b
				c = e
			} else {
				I = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[206]))))
				J = *(*int32)(unsafe.Add(a, _consts[20]))
				f = u
				for {
					v = int32(uint32(f) >> 1)
					l = J + v&2147483392 + v&224
					O = *(*int64)(unsafe.Add(a, uint32(l)))
					o = -1
					w = f & -64
					x = n - w
					if uint32(x) < 64 {
						A = o<<(uint(base.I64_extend_i32_u(x))%64) ^ o
					} else {
						A = o
					}
					P = *(*int64)(unsafe.Add(a, uint32(I<<3+33716352+int32(uint32(f-s<<9&268434944)>>3)&536870904)))
					B = A & (int64(-1) << (uint(base.I64_extend_i32_u(f)) % 64)) & P
					*(*int64)(unsafe.Add(a, uint32(l))) = O | B
					Q = *(*int64)(unsafe.Add(a, uint32(l)+16))
					*(*int64)(unsafe.Add(a, uint32(l)+16)) = Q | B
					y = w + 64
					if uint32(y) < uint32(n) {
						f = y
						continue
					}
					break
					break
				}
				g = b
				c = e
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
		i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
		if uint32(i) <= uint32(h) {
			g = h
			c = i
		} else {
			C = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[5]))))
			D = *(*int32)(unsafe.Add(a, _consts[20]))
			j = h
			for {
				k = D + int32(uint32(j)>>5)&134217696
				L = *(*int64)(unsafe.Add(a, uint32(k)))
				z = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(j)>>4))) % 64)
				*(*int64)(unsafe.Add(a, uint32(k))) = L | z
				N = *(*int64)(unsafe.Add(a, uint32(k)+16))
				*(*int64)(unsafe.Add(a, uint32(k)+16)) = N | z
				p = j + C
				if uint32(p) < uint32(i) {
					j = p
					continue
				}
				break
				break
			}
			g = h
			c = i
		}
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205]))) = c
	K = 0
	R = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, _consts[101])) = R + base.I64_extend_i32_u(c-g)
	return
}
func Fn1775(m *base.Module) {
	a := m.M
	var x, b, y, z, A, f, B, g, C, h, D, E, i, F, G, H int32
	var I, j, k, J, l, K, L, N, e, n, O, o, p, q, r, s int32
	var P, Q, t, u, R, S, T, v int32
	var U, d, w float64
	var c, V, W int64
	_, _, _ = B, I, K
	x = m.G0
	b = x - 32
	m.G0 = b
	y = Fn1817(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[207]))
	A = Fn1810(m, z)
	a = m.M
	if y|A == 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[208]))
	if f < 1 {
		goto e
	}
	B = 0
	g = f + -1
	*(*int32)(unsafe.Add(a, _consts[208])) = g
	C = *(*int32)(unsafe.Add(a, _consts[209]))
	h = C + g<<3
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn1772(m, D, E)
	a = m.M
	goto a
b:
	Fn1818(m)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[214]))
	if l < 1 {
		goto f
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[215]))
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	e = L
	n = l
g:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	o = N + O
	c = *(*int64)(unsafe.Add(a, uint32(o)))
	if 18444492273895866367 < uint64(c) {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
c:
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	d = *(*float64)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 4 {
		w = d
		goto i
	}
	if base.F64_lt(d, float64(2.251799813685248e+15)) != 0 {
		goto d
	}
	w = base.F64_add(d, float64(-2.251799813685248e+15))
i:
	r = 1
	s = base.I32_trunc_sat_f64_s(w)
	if s < r {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(s) < uint32(P) {
		t = r
		goto j
	}
d:
	Q = Fn1796(m, d, q)
	a = m.M
	t = Q
j:
	if t != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = -2251799813685248
k:
	u = n + -1
	if u != 0 {
		e = e + 4
		n = u
		goto g
	}
f:
	Fn1821(m)
	a = m.M
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[207]))
	T = Fn1811(m, S)
	a = m.M
	if T == R {
		goto l
	}
	v = 0
	*(*int32)(unsafe.Add(a, _consts[216])) = v
	*(*int32)(unsafe.Add(a, _consts[217])) = v
l:
	m.G0 = b + 32
	return
e:
	i = *(*int32)(unsafe.Add(a, _consts[210]))
	if i != 0 {
		goto m
	}
	F = Fn1817(m)
	a = m.M
	G = *(*int32)(unsafe.Add(a, _consts[207]))
	H = Fn1810(m, G)
	a = m.M
	if F|H == 0 {
		goto b
	}
	goto a
m:
	I = 0
	*(*int32)(unsafe.Add(a, _consts[210])) = i + -1
	j = *(*int32)(unsafe.Add(a, _consts[211]))
	*(*int32)(unsafe.Add(a, _consts[211])) = (j + 1) & 15
	k = j << 4
	U = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[212])))
	J = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213])))
	Fn1773(m, U, J)
	a = m.M
	goto a
h:
	if c&4398046511104 != 0 {
		p = b + 16
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto c
}
func Fn1781(m *base.Module, l0 int64) {
	a := m.M
	var am, u, c, an, e, ao, v, ap, aq, ar, p, w, x, q, f, y int32
	var z, as, A, at, B, au, av, aw, ax, g int32
	var C, D, E, ay, az, aA, F, r, G, H, s, I, J, K, aB, aC int64
	var L, N, aD, aE, O, d, P, t, Q, R, aF, S, T, U, V, W int64
	var X, Y, Z, aa, b, aG, h, ab, aH, i, ac, aI, j, ad, aJ, k int64
	var ae, aK, l, af, aL, n, ag, aM, o, ah, aN, ai, aO, aj, ak, al int64
	_, _, _, _, _ = ap, as, at, au, av
	am = m.G0
	u = 16
	c = am - u
	m.G0 = c
	an = m.G0
	e = an - u
	m.G0 = e
	ao = *(*int32)(unsafe.Add(a, _consts[218]))
	v = Fn558(m, ao, 1, e+8)
	a = m.M
	if v == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = v
g:
	m.G0 = e + 16
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = 1
	az = *(*int64)(unsafe.Add(a, _consts[184]))
	aA = *(*int64)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = base.I32_div_s(aq, int32(1000000))
	F = aA*1000 + base.I64_extend_i32_s(ar)
	*(*int64)(unsafe.Add(a, _consts[184])) = F
	r = *(*int64)(unsafe.Add(a, _consts[104]))
	G = r << 3
	H = 1048576
	if uint64(H) < uint64(G) {
		goto h
	}
	s = H
i:
	I = 8388608
	if uint64(s) < uint64(I) {
		goto j
	}
	J = I
k:
	if 8388607 < uint64(r) {
		goto l
	}
	p = base.I32_wrap_i64(J)
m:
	K = F - az
	if 49 < K {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, _consts[102]))
	x = w << 1
	if uint32(p) < uint32(x) {
		f = w
		goto c
	}
	z = x
o:
	*(*int32)(unsafe.Add(a, _consts[102])) = z
a:
	as = 0
	aB = *(*int64)(unsafe.Add(a, _consts[103]))
	A = base.B2i32(8388607 < uint64(r)) & base.B2i32(aB < 51)
	Fn1768(m, A)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, _consts[185]))
	L = 1
	if L < l0 {
		goto p
	}
	N = L
q:
	aD = base.I64_div_s(aC*100, N)
	*(*int64)(unsafe.Add(a, _consts[103])) = aD
	if A != 1 {
		goto d
	}
	at = 0
	B = 1
	aE = *(*int64)(unsafe.Add(a, _consts[186]))
	O = aE + 0
	d = *(*int64)(unsafe.Add(a, _consts[104]))
	P = 134217728
	if uint64(P) < uint64(d) {
		goto r
	}
	t = P
s:
	Q = 268435456
	if uint64(t) < uint64(Q) {
		goto t
	}
	R = Q
u:
	if R < O {
		g = B
		goto b
	}
	au = 0
	aF = *(*int64)(unsafe.Add(a, _consts[187]))
	S = *(*int64)(unsafe.Add(a, _consts[188]))
	T = *(*int64)(unsafe.Add(a, _consts[189]))
	U = *(*int64)(unsafe.Add(a, _consts[190]))
	V = *(*int64)(unsafe.Add(a, _consts[191]))
	W = *(*int64)(unsafe.Add(a, _consts[192]))
	X = *(*int64)(unsafe.Add(a, _consts[193]))
	Y = *(*int64)(unsafe.Add(a, _consts[194]))
	Z = *(*int64)(unsafe.Add(a, _consts[195]))
	if uint64(Z) < uint64(d) {
		goto v
	}
	aa = d
w:
	av = 0
	b = *(*int64)(unsafe.Add(a, _consts[196]))
	aG = *(*int64)(unsafe.Add(a, _consts[197]))
	if b-aG < 8 {
		goto x
	}
	h = d
y:
	if uint64(Y) < uint64(h) {
		goto z
	}
	ab = h
A:
	aH = *(*int64)(unsafe.Add(a, _consts[198]))
	if b-aH < 8 {
		goto B
	}
	i = h
C:
	if uint64(X) < uint64(i) {
		goto D
	}
	ac = i
E:
	aI = *(*int64)(unsafe.Add(a, _consts[199]))
	if b-aI < 8 {
		goto F
	}
	j = i
G:
	if uint64(W) < uint64(j) {
		goto H
	}
	ad = j
I:
	aJ = *(*int64)(unsafe.Add(a, _consts[200]))
	if b-aJ < 8 {
		goto J
	}
	k = j
K:
	if uint64(V) < uint64(k) {
		goto L
	}
	ae = k
M:
	aK = *(*int64)(unsafe.Add(a, _consts[201]))
	if b-aK < 8 {
		goto N
	}
	l = k
O:
	if uint64(U) < uint64(l) {
		goto P
	}
	af = l
Q:
	aL = *(*int64)(unsafe.Add(a, _consts[202]))
	if b-aL < 8 {
		goto R
	}
	n = l
S:
	if uint64(T) < uint64(n) {
		goto T
	}
	ag = n
U:
	aM = *(*int64)(unsafe.Add(a, _consts[203]))
	if b-aM < 8 {
		goto V
	}
	o = n
W:
	if uint64(S) < uint64(o) {
		goto X
	}
	ah = o
Y:
	aN = *(*int64)(unsafe.Add(a, _consts[204]))
	if b-aN < 8 {
		goto Z
	}
	ai = o
aa:
	aO = *(*int64)(unsafe.Add(a, _consts[103]))
	aj = ai << (uint(base.I64_extend_i32_u(base.B2i32(25 < aO))) % 64)
	ak = 268435456
	if uint64(aj) < uint64(ak) {
		goto ab
	}
	al = ak
ac:
	if al < aF {
		g = B
		goto b
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(ax) < 1073741825 {
		g = aw
		goto b
	}
	g = base.B2i32(67108864 < O)
b:
	if g == 0 {
		goto d
	}
	Fn1768(m, 0)
	a = m.M
d:
	m.G0 = c + 16
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	C = *(*int64)(unsafe.Add(a, uint32(e)+8))
	D = 1000000000
	E = base.I64_div_u_s(C, D)
	*(*int64)(unsafe.Add(a, uint32(c))) = E
	ay = C - E*D
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(ay)
	goto g
h:
	s = G
	goto i
j:
	J = s
	goto k
l:
	p = 33554432
	goto m
e:
	z = int32(uint32(y) >> 1)
	goto o
ad:
	if uint32(q) < 1048577 {
		goto a
	}
	y = q
	goto e
c:
	if uint32(f) <= uint32(p) {
		goto a
	}
	if 1048576 < uint32(f) {
		y = f
		goto e
	}
	goto a
n:
	q = *(*int32)(unsafe.Add(a, _consts[102]))
	if 1000 < uint64(K) {
		goto ad
	}
	f = q
	goto c
p:
	N = l0
	goto q
r:
	t = d
	goto s
t:
	R = t
	goto u
v:
	aa = Z
	goto w
x:
	h = aa
	goto y
z:
	ab = Y
	goto A
B:
	i = ab
	goto C
D:
	ac = X
	goto E
F:
	j = ac
	goto G
H:
	ad = W
	goto I
J:
	k = ad
	goto K
L:
	ae = V
	goto M
N:
	l = ae
	goto O
P:
	af = U
	goto Q
R:
	n = af
	goto S
T:
	ag = T
	goto U
V:
	o = ag
	goto W
X:
	ah = S
	goto Y
Z:
	ai = ah
	goto aa
ab:
	al = aj
	goto ac
}
func Fn1790(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, h, i, y, d, z, A, B, C, D, j, E, k, F, e, l int32
	var n, o, b, G, p, H, I, f, J, K, L, N, O, q, r, s int32
	var P, c, t, Q, u, v, w, g int64
	_ = G
	if !(1 <= l0) {
		return 0
	}
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[20]))
	i = int32(uint32(l0) >> 5)
	P = *(*int64)(unsafe.Add(a, uint32(h+i&67108608+i&224)))
	if int64(uint64(P)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[138]))
	d = int32(uint32(l0) >> 13)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+d))))
	switch z + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		j = x
	}
h:
	c = base.I64_extend_i32_u(j)
a:
	if 16 <= c {
		goto i
	}
	return 0
b:
	return s
e:
	E = 0
	k = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(k) <= uint32(l0) {
		s = E
		goto b
	}
	c = base.I64_extend_i32_u(k) - base.I64_extend_i32_u(l0)
	goto a
g:
	C = *(*int32)(unsafe.Add(a, _consts[139]))
	D = *(*int32)(unsafe.Add(a, uint32(C+d*12)+8))
	j = D << 13
	goto h
f:
	A = *(*int32)(unsafe.Add(a, _consts[139]))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A+d*12))))
	c = base.I64_extend_i32_u(B)
	goto a
i:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	e = F + l0
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(l) < uint32(n) {
		goto j
	}
	o = n
k:
	t = base.I64_extend_i32_u(o) << 3
	b = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if b != l0+16 {
		goto l
	}
	return base.B2i32(uint64(t+16) <= uint64(c))
j:
	o = l
	goto k
l:
	G = base.B2i32(b < 1)
	if b < 1 {
		goto c
	}
	p = int32(uint32(b) >> 5)
	Q = *(*int64)(unsafe.Add(a, uint32(h+p&67108608+p&224)))
	if int64(uint64(Q)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto c
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[138]))
	f = int32(uint32(b) >> 13)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+f))))
	switch J + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		q = H
	}
o:
	g = base.I64_extend_i32_u(q)
d:
	s = base.B2i32(t <= g)
	goto b
c:
	u = -1
	r = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(r) <= uint32(b) {
		goto p
	}
	v = base.I64_extend_i32_u(r) - base.I64_extend_i32_s(b)
q:
	if b < 1 {
		goto r
	}
	w = v
s:
	g = w
	goto d
n:
	N = *(*int32)(unsafe.Add(a, _consts[139]))
	O = *(*int32)(unsafe.Add(a, uint32(N+f*12)+8))
	q = O << 13
	goto o
m:
	K = *(*int32)(unsafe.Add(a, _consts[139]))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K+f*12))))
	g = base.I64_extend_i32_u(L)
	goto d
p:
	v = u
	goto q
r:
	w = u
	goto s
}
func Fn1806(m *base.Module, l0 int32) {
	a := m.M
	var n, c, i, o, p, q, r, s, e, t, u, v, f, w, x, j int32
	var y, z, A, B, C, b, D, E, F, g, G, H, I, h, J, K int32
	var k, L, N, O, P int32
	var Q, d, R, l int64
	if l0 == 0 {
		goto a
	}
	if l0 < 1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	c = n + int32(uint32(l0)>>5)&67108832
	Q = *(*int64)(unsafe.Add(a, uint32(c)))
	i = int32(uint32(l0) >> 4)
	d = int64(1) << (uint(base.I64_extend_i32_u(i)) % 64)
	if Q&d == 0 {
		goto c
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[219]))
	if p == o {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if R&d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[220])) = 1
f:
	l = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if l&d != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l | d
c:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[18]))
	if r == q {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[138]))
	e = int32(uint32(l0) >> 13)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+e))))
	switch t + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
b:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	b = *(*int32)(unsafe.Add(a, uint32(C+l0)+4))
	if b == l0+16 {
		goto a
	}
	if b < 1 {
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[18]))
	if E == D {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[138]))
	g = int32(uint32(b) >> 13)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+g))))
	switch G + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
a:
	return
d:
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = 246
	*(*uint8)(unsafe.Add(a, uint32(A+i))) = uint8(B)
	goto b
h:
	if l0&8191 != 0 {
		goto b
	}
	goto d
g:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[139]))
	f = v + e*12
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if w&8 == u {
		j = e
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = x
k:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	z = base.I32_rem_u_s(l0-j<<13, y)
	if z == 0 {
		goto d
	}
	goto b
e:
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	P = 246
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(b)>>4)))) = uint8(P)
	goto a
j:
	if b&8191 != 0 {
		goto a
	}
	goto e
i:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[139]))
	h = I + g*12
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if J&8 == H {
		k = g
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	k = K
l:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	N = base.I32_rem_u_s(b-k<<13, L)
	if N == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn1809(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, d, A, B, C, k, v, e, f, l, D, g, E, F, n, G int32
	var h, H, I, w, J, b, K, i, x, L, o, p, c, N, O, P int32
	var q, Q, r, y int32
	var R, s, S, T, U, t, V, W, X, u, Y, Z int64
	var j, aa float64
	_ = L
	if l0 == 0 {
		goto e
	}
	if l0 < 1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[20]))
	d = z + int32(uint32(l0)>>5)&67108832
	R = *(*int64)(unsafe.Add(a, uint32(d)))
	s = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l0)>>4))) % 64)
	if R&s == 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[219]))
	if B == A {
		goto h
	}
	S = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if S&s == 0 {
		goto a
	}
h:
	T = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = T | s
a:
	if l1 < 5 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	k = l0 + 104
	v = l1 + -4
	e = C
i:
	f = e + k
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l < 1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[20]))
	g = D + int32(uint32(l)>>5)&67108832
	U = *(*int64)(unsafe.Add(a, uint32(g)))
	t = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l)>>4))) % 64)
	if U&t == 0 {
		goto b
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[219]))
	if F == E {
		goto j
	}
	V = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if V&t == 0 {
		goto b
	}
j:
	W = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = W | t
b:
	n = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if n < 1 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[20]))
	h = G + int32(uint32(n)>>5)&67108832
	X = *(*int64)(unsafe.Add(a, uint32(h)))
	u = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(n)>>4))) % 64)
	if X&u == 0 {
		goto c
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[219]))
	if I == H {
		goto k
	}
	Y = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if Y&u == 0 {
		goto c
	}
k:
	Z = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Z | u
c:
	w = *(*int32)(unsafe.Add(a, uint32(f+8)))
	J = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(w) < uint32(J) {
		r = e
		goto f
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f+13))))
	if uint32(b) < 3 {
		r = e
		goto f
	}
	j = base.F64_convert_i32_u(w)
	K = *(*int32)(unsafe.Add(a, _consts[221]))
	if K != 0 {
		goto l
	}
	Fn1773(m, j, b)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = Q
f:
	y = v + -1
	if y != 0 {
		k = k + 24
		v = y
		e = r
		goto i
	}
e:
	return
l:
	i = base.I32_trunc_sat_f64_s(j)
	if i != 0 {
		goto m
	}
	if b != 4 {
		goto d
	}
m:
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	if b&-129 != 67 {
		goto n
	}
	if uint32(i) < uint32(x) {
		goto d
	}
n:
	if i < 1 {
		goto o
	}
	if !(uint32(i) < uint32(x)) {
	}
o:
	L = 0
	o = *(*int32)(unsafe.Add(a, _consts[211]))
	p = *(*int32)(unsafe.Add(a, _consts[210]))
	if p != 16 {
		goto p
	}
	c = o << 4
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213]))) = b
	aa = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[212]))) = j
	*(*int32)(unsafe.Add(a, _consts[211])) = (o + 1) & 15
	Fn1773(m, aa, O)
	a = m.M
	goto g
d:
	goto g
p:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[210])) = p + 1
	q = (o + p) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[222]))) = P
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213]))) = b
	*(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[212]))) = j
	goto d
}
func Fn1811(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, e, p, ab, B, ac, ad, ae, f, C, q, r, h, i, s, D int32
	var l, E, af, j, t, g, ag, F, G, H, I, J, K, L, N, ah int32
	var u, O, ai, aj, b, v, P, w, ak, al, x, Q, n, am, y int32
	var an, c, ao, R, z, S, T, U, V, W, ap, X, aq, ar int64
	var Y, as, d, o, A, k, Z float64
	aa = m.G0
	e = aa - 16
	m.G0 = e
	p = 1
	if l0 < p {
		y = p
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[20]))
	B = int32(uint32(l0) >> 5)
	an = *(*int64)(unsafe.Add(a, uint32(ab+B&67108608+B&224)))
	if int64(uint64(an)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		y = p
		goto b
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[223]))
	ae = *(*int32)(unsafe.Add(a, _consts[219]))
	if ae != 0 {
		goto h
	}
	f = ac
i:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	q = C + l0
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(r) <= uint32(f) {
		n = f
		goto j
	}
	h = l0 + f<<4 + C + 16
	i = f
	s = f
k:
	c = *(*int64)(unsafe.Add(a, uint32(h+-8)))
	if 18444492273895866367 < uint64(c) {
		goto l
	}
	Y = base.F64_reinterpret_i64(c)
	l = 1
	o = Y
	A = Y
c:
	E = base.I32_trunc_sat_f64_s(A)
	if E < 1 {
		j = l
		k = o
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(E) < uint32(af) {
		goto m
	}
	j = l
	k = o
d:
	t = 1
	if uint32(j) < 3 {
		b = t
		goto a
	}
	if j != 4 {
		Z = k
		goto n
	}
	if base.F64_lt(k, float64(2.251799813685248e+15)) != 0 {
		b = t
		goto a
	}
	Z = base.F64_add(k, float64(-2.251799813685248e+15))
n:
	g = base.I32_trunc_sat_f64_s(Z)
	if g == 0 {
		b = t
		goto a
	}
	if g < 1 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(ag) <= uint32(g) {
		goto e
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[224]))
	if G == F {
		b = F
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[225]))
	J = G + -1
	z = base.I64_extend_i32_u(g)<<8 | base.I64_extend_i32_u(j&255) | int64(-9223372036854775807-1)
	S = 33
	T = (int64(uint64(z)>>(uint(S)%64)) ^ z) * -49064778989728563
	K = J & base.I32_wrap_i64(int64(uint64(T)>>(uint(S)%64))^T)
	U = *(*int64)(unsafe.Add(a, uint32(I+K<<3)))
	if U == 0 {
		b = H
		goto a
	}
	L = K
	V = U
o:
	if V != z {
		goto p
	}
	v = 1
f:
	if v == 0 {
		x = i
		goto q
	}
m:
	if s == i {
		goto r
	}
	P = 4
	w = q + 8 + i<<(uint(P)%32)
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(w))) = c
	al = *(*int32)(unsafe.Add(a, uint32(h+P)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = al
r:
	x = i + 1
q:
	Q = s + 1
	if r != Q {
		h = h + 16
		i = x
		s = Q
		goto k
	}
	n = x
j:
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	am = *(*int32)(unsafe.Add(a, _consts[219]))
	if am != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[223])) = n
s:
	y = base.B2i32(n != r)
b:
	m.G0 = e + 16
	return y
h:
	f = ad
	goto i
l:
	if c&4398046511104 == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	ao = *(*int64)(unsafe.Add(a, uint32(e)+8))
	as = *(*float64)(unsafe.Add(a, uint32(e)))
	d = as
	R = ao
u:
	D = base.I32_wrap_i64(R)
	if D == 4 {
		goto v
	}
	l = D
	o = d
	A = d
	goto c
t:
	d = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	R = int64(uint64(c)>>43) & 255
	goto u
v:
	if base.F64_lt(d, float64(2.251799813685248e+15)) != 0 {
		j = 4
		k = d
		goto d
	}
	l = 4
	o = d
	A = base.F64_add(d, float64(-2.251799813685248e+15))
	goto c
a:
	v = b
	goto f
e:
	ah = *(*int32)(unsafe.Add(a, _consts[20]))
	u = ah + int32(uint32(g)>>5)&134217696
	ap = *(*int64)(unsafe.Add(a, uint32(u)))
	O = int32(uint32(g) >> 4)
	X = int64(1) << (uint(base.I64_extend_i32_u(O)) % 64)
	if ap&X == 0 {
		b = 0
		goto a
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[219]))
	if aj == ai {
		goto g
	}
	aq = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(aq&X == 0) == 0 {
		goto g
	}
	v = 1
	goto f
p:
	N = (L + 1) & J
	W = *(*int64)(unsafe.Add(a, uint32(I+N<<3)))
	if base.B2i32(W == 0) == 0 {
		L = N
		V = W
		goto o
	}
	b = H
	goto a
g:
	ar = *(*int64)(unsafe.Add(a, uint32(u)+8))
	b = base.I32_wrap_i64(int64(uint64(ar)>>(uint(base.I64_extend_i32_u(O&63))%64))) & 1
	goto a
}
func Fn1825(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, G, H, I, j, J, K, L, N, O, k, x, l, y, z, n int32
	var A, P, Q, R, o, B, C, b, e, p, S, q, T, U, r, s int32
	var c, V, W, X, t, Y, f, D, Z, u, v, d, aa, ab, ac, w int32
	var E int32
	var g int64
	var h, ad, i, ae float64
	_, _, _ = P, U, Z
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(l0)>>4)))))
	switch H + -245 {
	case 0, 1, 4:
		goto b
	default:
	case 5:
		goto f
	}
	Fn1814(m, l0)
	a = m.M
b:
	return
f:
	I = *(*int32)(unsafe.Add(a, _consts[138]))
	j = int32(uint32(l0) >> 13)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+j))))
	switch J + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		k = F
	}
d:
	x = k + l0
	if uint32(x) < uint32(l2) {
		goto i
	}
	l = l2
j:
	y = l1 - l0
	if uint32(l1) < uint32(y) {
		goto k
	}
	z = y
l:
	n = z&-8 + l0
	if uint32(l) <= uint32(n) {
		goto b
	}
	A = int32(uint32(l-n) >> 3)
	if A == 0 {
		goto b
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, _consts[18]))
	o = Q + n
	B = A
m:
	g = *(*int64)(unsafe.Add(a, uint32(o)))
	if uint64(g) < 18444492273895866368 {
		goto a
	}
	C = base.I32_wrap_i64(int64(uint64(g) >> 43))
	b = C & 255
	if uint32(b) < 3 {
		goto a
	}
	e = base.I32_wrap_i64(g)
	if b != 4 {
		goto n
	}
	if g&4398046511104 == 0 {
		goto a
	}
	h = base.F64_add(base.F64_convert_i32_u(e), float64(2.251799813685248e+15))
	p = 4
	S = *(*int32)(unsafe.Add(a, _consts[221]))
	if S != 0 {
		goto o
	}
	Fn1773(m, h, p)
	a = m.M
a:
	E = B + -1
	if E != 0 {
		o = o + 8
		B = E
		goto m
	}
	goto b
h:
	N = *(*int32)(unsafe.Add(a, _consts[139]))
	O = *(*int32)(unsafe.Add(a, uint32(N+j*12)+8))
	k = O << 13
	goto d
g:
	K = *(*int32)(unsafe.Add(a, _consts[139]))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K+j*12))))
	k = L
	goto d
i:
	l = x
	goto j
k:
	z = 0
	goto l
n:
	if e == 0 {
		goto a
	}
	if uint32(R) <= uint32(e) {
		goto p
	}
	if C&127 == 67 {
		goto a
	}
p:
	i = base.F64_convert_i32_u(e)
	Y = *(*int32)(unsafe.Add(a, _consts[221]))
	if Y != 0 {
		goto q
	}
	Fn1773(m, i, b)
	a = m.M
e:
	goto a
o:
	q = base.I32_trunc_sat_f64_s(h)
	if q == 0 {
	}
	T = *(*int32)(unsafe.Add(a, _consts[18]))
	if q < 1 {
		goto r
	}
	if !(uint32(q) < uint32(T)) {
	}
r:
	U = 0
	r = *(*int32)(unsafe.Add(a, _consts[211]))
	s = *(*int32)(unsafe.Add(a, _consts[210]))
	if s == 16 {
		c = r << 4
		V = 0
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222]))) = V
		W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213]))) = p
		ad = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
		*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[212]))) = h
		*(*int32)(unsafe.Add(a, _consts[211])) = (r + 1) & 15
		Fn1773(m, ad, W)
		a = m.M
		goto a
	}
	X = 0
	*(*int32)(unsafe.Add(a, _consts[210])) = s + 1
	t = (r + s) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[222]))) = X
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[213]))) = p
	*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[212]))) = h
	goto a
q:
	f = base.I32_trunc_sat_f64_s(i)
	if f != 0 {
		goto s
	}
	if b != 4 {
		goto c
	}
s:
	D = *(*int32)(unsafe.Add(a, _consts[18]))
	if b&-129 != 67 {
		goto t
	}
	if uint32(f) < uint32(D) {
		goto c
	}
t:
	if f < 1 {
		goto u
	}
	if !(uint32(f) < uint32(D)) {
	}
u:
	Z = 0
	u = *(*int32)(unsafe.Add(a, _consts[211]))
	v = *(*int32)(unsafe.Add(a, _consts[210]))
	if v != 16 {
		goto v
	}
	d = u << 4
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222]))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213]))) = b
	ae = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[212]))) = i
	*(*int32)(unsafe.Add(a, _consts[211])) = (u + 1) & 15
	Fn1773(m, ae, ab)
	a = m.M
	goto e
c:
	goto e
v:
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[210])) = v + 1
	w = (u + v) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[222]))) = ac
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[213]))) = b
	*(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[212]))) = i
	goto c
}
func Fn1873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var c, j, k, d, l, e, f, g, n, o, h, p, i, q, r int32
	var b, s, t, u, v, w, x, y, z, A, B, C int64
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = c
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = l8
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = c
	if l8 < 1 {
		goto a
	}
	j = l8 & 3
	if uint32(l8) < 4 {
		n = c
		goto b
	}
	k = 0
	d = k
	l = k
c:
	e = l0 + l2 + d
	f = l9 + d
	y = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e+168))) = y
	z = *(*int64)(unsafe.Add(a, uint32(f+8)))
	*(*int64)(unsafe.Add(a, uint32(e+176))) = z
	A = *(*int64)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(e+184))) = A
	B = *(*int64)(unsafe.Add(a, uint32(f+24)))
	*(*int64)(unsafe.Add(a, uint32(e+192))) = B
	g = l + 4
	if l8&2147483644 != g {
		d = d + 32
		l = g
		goto c
	}
	if j == 0 {
		goto a
	}
	n = g
b:
	o = n << 3
	h = l2 + o + l0 + 168
	p = j
	i = l9 + o
d:
	C = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h))) = C
	q = 8
	r = p + -1
	if r != 0 {
		h = h + q
		p = r
		i = i + q
		goto d
	}
a:
	return
}
func Fn1889(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, w, x, d, h, i, j, k, y, l, n, c, z, A, B, e int32
	var C, f, o, p, D int32
	var b float64
	var q, r, s, t, u, g int64
	_ = y
	v = *(*int32)(unsafe.Add(a, _consts[226]))
	if uint32(l0) < uint32(v) {
		goto d
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[227]))
	d = l0<<1 + 64
	h = 3
	i = Fn386(m, x, d<<(uint(h)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[227])) = i
	j = *(*int32)(unsafe.Add(a, _consts[226]))
	k = (d - j) << (uint(h) % 32)
	if k == w {
		goto e
	}
	base.MemoryFill(m, i+j<<3, int32(0), k)
e:
	*(*int32)(unsafe.Add(a, _consts[226])) = d
d:
	b = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	r = q + -1
	if 3 < uint64(r) {
		goto a
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto f
	}
	s = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(s) {
		goto g
	}
	t = s
h:
	g = t
b:
	D = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int64)(unsafe.Add(a, uint32(D+l0<<3))) = g
	return
a:
	g = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto b
f:
	if base.F64_ge(b, float64(0)) == 0 {
		goto i
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
i:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	p = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
j:
	g = base.I64_extend_i32_u(p) | -2212217395085312
	goto b
g:
	t = 9221120237041090560
	goto h
c:
	y = 0
	l = 4
	n = int32(*(*uint16)(unsafe.Add(a, _consts[5])))
	c = *(*int32)(unsafe.Add(a, _consts[6]))
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(z) <= uint32(c) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = c + n
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(c)>>4)))) = uint8(l)
	e = c
l:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + C
	u = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f))) = base.F64_lt(b, float64(0))
	if uint64(u) < 4294967296 {
		goto m
	}
	o = 2
n:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	p = e
	goto j
k:
	B = Fn1760(m, n, l)
	a = m.M
	e = B
	goto l
m:
	o = 1
	goto n
}
func Fn1898(m *base.Module, l0 float64) float64 {
	var a, e, f, g, h int64
	var p, q, i, r int32
	var j, d, b, k, l, s, t, u, v, n, o, c, w float64
	a = base.I64_reinterpret_f64(l0)
	if 4503599627370496 <= a {
		goto c
	}
	p = base.F64_eq(l0, float64(0))
	if p != 0 {
		goto d
	}
	j = math.Float64frombits(uint64(0x7ff8000000000000))
e:
	if p != 0 {
		d = j
		goto a
	}
	if a < 0 {
		d = j
		goto a
	}
	g = int64(uint64(base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16)))) >> 32)
	i = -1077
	h = a & 4294967295
b:
	r = base.I32_wrap_i64(g) + 614242
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(r&1048575+1072079006)<<32|h), float64(-1))
	k = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	l = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(b, k)) & -4294967296)
	s = float64(1.4426950407214463)
	t = base.F64_mul(l, s)
	u = base.F64_convert_i32_s(int32(uint32(r)>>20) + i)
	v = base.F64_add(t, u)
	n = base.F64_div(b, base.F64_add(b, float64(2)))
	o = base.F64_mul(n, n)
	c = base.F64_mul(o, o)
	w = base.F64_add(base.F64_sub(base.F64_sub(b, l), k), base.F64_mul(n, base.F64_add(k, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(o, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))))
	return base.F64_add(v, base.F64_add(base.F64_add(t, base.F64_sub(u, v)), base.F64_add(base.F64_mul(w, s), base.F64_mul(base.F64_add(w, l), float64(1.6751713164886512e-10)))))
a:
	return d
c:
	if 9218868437227405311 < uint64(a) {
		d = l0
		goto a
	}
	e = a & 4294967295
	q = -1023
	f = int64(uint64(a) >> 32)
	if f != 1072693248 {
		g = f
		i = q
		h = e
		goto b
	}
	if e != 0 {
		g = f
		i = q
		h = e
		goto b
	}
	d = float64(0)
	goto a
d:
	j = math.Float64frombits(uint64(0xfff0000000000000))
	goto e
}
func Fn1899(m *base.Module, l0 float64) float64 {
	var a, e, f, g, h int64
	var p, q, i, r int32
	var j, d, s, t, b, k, l, u, v, w, n, o, c, x float64
	a = base.I64_reinterpret_f64(l0)
	if 4503599627370496 <= a {
		goto c
	}
	p = base.F64_eq(l0, float64(0))
	if p != 0 {
		goto d
	}
	j = math.Float64frombits(uint64(0x7ff8000000000000))
e:
	if p != 0 {
		d = j
		goto a
	}
	if a < 0 {
		d = j
		goto a
	}
	g = int64(uint64(base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16)))) >> 32)
	i = -1077
	h = a & 4294967295
b:
	r = base.I32_wrap_i64(g) + 614242
	s = base.F64_convert_i32_s(int32(uint32(r)>>20) + i)
	t = base.F64_mul(s, float64(0.30102999566361177))
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(r&1048575+1072079006)<<32|h), float64(-1))
	k = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	l = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(b, k)) & -4294967296)
	u = float64(0.4342944818781689)
	v = base.F64_mul(l, u)
	w = base.F64_add(t, v)
	n = base.F64_div(b, base.F64_add(b, float64(2)))
	o = base.F64_mul(n, n)
	c = base.F64_mul(o, o)
	x = base.F64_add(base.F64_sub(base.F64_sub(b, l), k), base.F64_mul(n, base.F64_add(k, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(o, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))))
	return base.F64_add(w, base.F64_add(base.F64_add(v, base.F64_sub(t, w)), base.F64_add(base.F64_mul(x, u), base.F64_add(base.F64_mul(s, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(x, l), float64(2.5082946711645275e-11))))))
a:
	return d
c:
	if 9218868437227405311 < uint64(a) {
		d = l0
		goto a
	}
	e = a & 4294967295
	q = -1023
	f = int64(uint64(a) >> 32)
	if f != 1072693248 {
		g = f
		i = q
		h = e
		goto b
	}
	if e != 0 {
		g = f
		i = q
		h = e
		goto b
	}
	d = float64(0)
	goto a
d:
	j = math.Float64frombits(uint64(0xfff0000000000000))
	goto e
}
func Fn1905(m *base.Module, l0 float64) float64 {
	G := m.M
	var p, f, b, j, q, r, s, t int64
	var k, l, a, c, u, v, n, w, x, y int32
	var F, z, A, B, C, D, g, h, E, d, o, e, i float64
	if base.F64_ne(l0, l0) != 0 {
		i = l0
		goto b
	}
	p = base.I64_reinterpret_f64(l0)
	k = base.I32_wrap_i64(int64(uint64(p) >> 63))
	f = int64(uint64(p)>>32) & 2147483647
	if 1082532650 < uint64(f) {
		goto d
	}
	if uint64(f) <= 1071001154 {
		goto e
	}
	if uint64(f) <= 1072734898 {
		goto f
	}
g:
	F = *(*float64)(unsafe.Add(G, uint32(k<<3)+uint32(_consts[228])))
	l = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l0, float64(1.4426950408889634)), F))
h:
	z = base.F64_convert_i32_s(l)
	A = base.F64_add(l0, base.F64_mul(z, float64(-0.6931471803691238)))
	B = base.F64_mul(z, float64(1.9082149292705877e-10))
	C = A
	a = l
	D = B
	g = base.F64_sub(A, B)
i:
	h = base.F64_mul(g, g)
	E = base.F64_sub(g, base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	d = base.F64_add(base.F64_add(C, base.F64_sub(base.F64_div(base.F64_mul(g, E), base.F64_sub(float64(2), E)), D)), float64(1))
	if a == 0 {
		i = d
		goto b
	}
	if base.F64_ne(d, d) != 0 {
		o = d
		goto c
	}
	b = base.I64_reinterpret_f64(d)
	if 9218868437227405312 <= uint64(b&9223372036854775807) {
		o = d
		goto c
	}
	j = b & int64(-9223372036854775807-1)
	q = b << 1
	r = int64(uint64(q) >> 53)
	if r == 0 {
		goto j
	}
	c = base.I32_wrap_i64(r)
k:
	if a < 0 {
		goto l
	}
	if a <= 2046-c {
		goto m
	}
	e = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), d)
a:
	return e
b:
	return i
n:
	i = base.F64_add(l0, float64(1))
	goto b
f:
	l = k ^ 1 - k
	goto h
e:
	if uint64(f) <= 1043333120 {
		goto n
	}
	C = l0
	a = 0
	D = float64(0)
	g = l0
	goto i
d:
	if 2146435072 < uint64(f) {
		i = l0
		goto b
	}
	if base.F64_gt(l0, float64(709.782712893384)) != 0 {
		return math.Float64frombits(uint64(0x7ff0000000000000))
	}
	if base.F64_lt(l0, float64(-745.1332191019411)) == 0 {
		goto g
	}
	return float64(0)
o:
	e = base.F64_reinterpret_i64(b - base.I64_extend_i32_u(n)<<52)
	goto a
c:
	e = o
	goto a
j:
	c = 11 - base.I32_wrap_i64(base.I64_clz(q))
	goto k
l:
	v = 0
	n = v - a
	if v-c < a {
		goto o
	}
	if -52-c <= a {
		goto p
	}
	e = base.F64_reinterpret_i64(j)
	goto a
m:
	u = c + a
	if !(0 < u) {
		e = base.F64_reinterpret_i64(b<<(uint(base.I64_extend_i32_u(a))%64) | j)
		goto a
	}
	if !(0 < c) {
		e = base.F64_reinterpret_i64(b<<(uint(base.I64_extend_i32_u(1-c))%64)&4503599627370495 | base.I64_extend_i32_u(u)<<52 | j)
		goto a
	}
	e = base.F64_reinterpret_i64(base.I64_extend_i32_u(a)<<52 + b)
	goto a
p:
	if 0 < c {
		goto q
	}
	s = 0
r:
	w = 1 - (a + c)
	if n < w {
		goto s
	}
	x = w
t:
	y = x + -1
	t = 1
	o = base.F64_copysign(base.F64_reinterpret_i64(int64(uint64(int64(uint64(s|b&4503599627370495)>>(uint(base.I64_extend_i32_u(y))%64))+t)>>(uint(t)%64))&(base.I64_extend_i32_u(base.B2i32(base.I64_ctz(b) == base.I64_extend_i32_u(y&63)))^-1)), d)
	goto c
q:
	s = 4503599627370496
	goto r
s:
	x = n
	goto t
}
func Fn1919(m *base.Module, l0 int64, l1 int64) float64 {
	d := m.M
	var y, a, o, p, e, q, g int32
	var c, i, r, s, t, f, u, j, k, v, l, n, w, z, h, A int64
	var B, x, b int64
	y = m.G0
	a = y - 32
	m.G0 = a
	c = l1 & 9223372036854775807
	if uint64(c+-4899634919602388992) <= uint64(c+-4323737117252386816) {
		t = 9223090561878065152
		if c == t {
			o = base.B2i32(l0 != 0)
		} else {
			o = base.B2i32(uint64(t) < uint64(c))
		}
		if o != 0 {
			b = (int64(uint64(l0)>>60)|c<<4)&2251799813685247 | 9221120237041090560
		} else {
			if uint64(c) <= 4899634919602388991 {
				p = base.I32_wrap_i64(int64(uint64(c) >> 48))
				e = 15361 - p
				if uint32(e) <= 112 {
					q = a + 16
					f = l1&281474976710655 | 281474976710656
					g = (p + -1) & 127
					if g <= 63 {
						if g == 0 {
							j = l0
							k = f
						} else {
							u = base.I64_extend_i32_u(g)
							j = l0 << (uint(u) % 64)
							k = int64(uint64(l0)>>(uint(base.I64_extend_i32_u(0-g))%64)) | f<<(uint(u)%64)
						}
					} else {
						j = 0
						k = l0 << (uint(base.I64_extend_i32_u(g)) % 64)
					}
					*(*int64)(unsafe.Add(d, uint32(q))) = j
					*(*int64)(unsafe.Add(d, uint32(q)+8)) = k
					if e <= 63 {
						if e == 0 {
							l = l0
							n = f
						} else {
							v = base.I64_extend_i32_u(e)
							l = f<<(uint(base.I64_extend_i32_u(0-e))%64) | int64(uint64(l0)>>(uint(v)%64))
							n = int64(uint64(f) >> (uint(v) % 64))
						}
					} else {
						l = int64(uint64(f) >> (uint(base.I64_extend_i32_u(e)) % 64))
						n = 0
					}
					*(*int64)(unsafe.Add(d, uint32(a))) = l
					*(*int64)(unsafe.Add(d, uint32(a)+8)) = n
					w = *(*int64)(unsafe.Add(d, uint32(a)))
					z = *(*int64)(unsafe.Add(d, uint32(a)+8))
					h = int64(uint64(w)>>60) | z<<4
					A = *(*int64)(unsafe.Add(d, uint32(a)+16))
					B = *(*int64)(unsafe.Add(d, uint32(a)+24))
					x = w&1152921504606846975 | base.I64_extend_i32_u(base.B2i32(A|B != 0))
					if uint64(x) < 576460752303423489 {
						if x != 576460752303423488 {
							b = h
						} else {
							b = h&1 + h
						}
					} else {
						b = h + 1
					}
				} else {
					b = 0
				}
			} else {
				b = 9218868437227405312
			}
		}
	} else {
		i = int64(uint64(l0)>>60) | c<<4
		r = l0 & 1152921504606846975
		if uint64(r) <= 576460752303423488 {
			s = i + 4611686018427387904
			if r != 576460752303423488 {
				b = s
			} else {
				b = s + i&1
			}
		} else {
			b = i + 4611686018427387905
		}
	}
	m.G0 = a + 32
	return base.F64_reinterpret_i64(b | l1&int64(-9223372036854775807-1))
}
func Fn1920(m *base.Module, l0 int64, l1 int64) float32 {
	d := m.M
	var E, a, i, q, r, s, t, e, u, g, h, v, b int32
	var c, j, w, x, f, y, k, l, z, n, o, A, F, G, H, B int64
	var C, p, D int64
	E = m.G0
	a = E - 32
	m.G0 = a
	c = l1 & 9223372036854775807
	if uint64(c+-4647433340469641216) <= uint64(c+-4575938696385134592) {
		x = 9223090561878065152
		if c == x {
			s = base.B2i32(l0 != 0)
		} else {
			s = base.B2i32(uint64(x) < uint64(c))
		}
		if s != 0 {
			b = base.I32_wrap_i64(int64(uint64(c)>>25))&4194303 | 2143289344
		} else {
			if uint64(c) <= 4647433340469641215 {
				t = base.I32_wrap_i64(int64(uint64(c) >> 48))
				e = 16257 - t
				if uint32(e) <= 112 {
					u = a + 16
					f = l1&281474976710655 | 281474976710656
					g = (t + -1) & 127
					if g <= 63 {
						if g == 0 {
							k = l0
							l = f
						} else {
							y = base.I64_extend_i32_u(g)
							k = l0 << (uint(y) % 64)
							l = int64(uint64(l0)>>(uint(base.I64_extend_i32_u(0-g))%64)) | f<<(uint(y)%64)
						}
					} else {
						k = 0
						l = l0 << (uint(base.I64_extend_i32_u(g)) % 64)
					}
					*(*int64)(unsafe.Add(d, uint32(u))) = k
					*(*int64)(unsafe.Add(d, uint32(u)+8)) = l
					if e <= 63 {
						if e == 0 {
							n = l0
							o = f
						} else {
							z = base.I64_extend_i32_u(e)
							n = f<<(uint(base.I64_extend_i32_u(0-e))%64) | int64(uint64(l0)>>(uint(z)%64))
							o = int64(uint64(f) >> (uint(z) % 64))
						}
					} else {
						n = int64(uint64(f) >> (uint(base.I64_extend_i32_u(e)) % 64))
						o = 0
					}
					*(*int64)(unsafe.Add(d, uint32(a))) = n
					*(*int64)(unsafe.Add(d, uint32(a)+8)) = o
					A = *(*int64)(unsafe.Add(d, uint32(a)+8))
					h = base.I32_wrap_i64(int64(uint64(A) >> 25))
					F = *(*int64)(unsafe.Add(d, uint32(a)))
					G = *(*int64)(unsafe.Add(d, uint32(a)+16))
					H = *(*int64)(unsafe.Add(d, uint32(a)+24))
					B = 0
					C = F | base.I64_extend_i32_u(base.B2i32(G|H != B))
					p = A & 33554431
					D = 16777216
					if p == D {
						v = base.B2i32(C == B)
					} else {
						v = base.B2i32(uint64(p) < uint64(D))
					}
					if v != 0 {
						if C|(p^16777216) != 0 {
							b = h
						} else {
							b = h&1 + h
						}
					} else {
						b = h + 1
					}
				} else {
					b = 0
				}
			} else {
				b = 2139095040
			}
		}
	} else {
		i = base.I32_wrap_i64(int64(uint64(c) >> 25))
		j = c & 33554431
		w = 16777216
		if j == w {
			q = base.B2i32(l0 != 0)
		} else {
			q = base.B2i32(uint64(w) < uint64(j))
		}
		if q == 0 {
			r = i + 1073741824
			if l0|(j^16777216) != 0 {
				b = r
			} else {
				b = r + i&1
			}
		} else {
			b = i + 1073741825
		}
	}
	m.G0 = a + 32
	return base.F32_reinterpret_i32(b | base.I32_wrap_i64(int64(uint64(l1)>>32))&-2147483648)
}
