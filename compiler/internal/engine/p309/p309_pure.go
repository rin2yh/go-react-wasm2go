package p309

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p308"
	"math"
	"unsafe"
)

func Fn33(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, q, d, r, s, t, u, v, f, e, w, x, c int32
	var y, z, g, h float64
	var i, A, B, C, D, E, F, G, j, H, I, J, K, L, N, O int64
	var P, Q, k, l, R, S, T, U, V, W, X, Y int64
	n = m.G0
	a = n - 2368
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(o-(a+320)) < 131073 {
		goto c
	}
	Fn8678(m, a+320)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	d = q + l1
	y = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = y
	i = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	A = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = A
	Fn10157(m, a+288, a+192, 433120, 4280856)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = G
	Fn9870(m, a+272, a+176, a+160, a+144)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = z
	j = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = j
	H = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = H
	Fn10157(m, a+240, a+128, 268120, 4280928)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = J
	Fn10157(m, a+224, a+112, 433120, 4281000)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = Q
	Fn9870(m, a+208, a+96, a+80, a+64)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+272))
	k = *(*int64)(unsafe.Add(b, uint32(a)+216))
	h = *(*float64)(unsafe.Add(b, uint32(a)+208))
	l = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if l != 1 {
		goto d
	}
	c = base.B2i32(k == 1) & base.F64_eq(g, h)
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = a + 2368
	return
a:
	return
d:
	f = base.I32_wrap_i64(k)
	e = base.I32_wrap_i64(l)
	if e&-129 != 67 {
		goto e
	}
	if f&-129 == 67 {
		R = *(*int64)(unsafe.Add(b, uint32(a)+280))
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = R
		S = *(*int64)(unsafe.Add(b, uint32(a)+272))
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = S
		T = *(*int64)(unsafe.Add(b, uint32(a)+208))
		*(*int64)(unsafe.Add(b, uint32(a))) = T
		U = *(*int64)(unsafe.Add(b, uint32(a)+216))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = U
		w = Fn10130(m, a+16, a)
		b = m.M
		c = w
		goto b
	}
e:
	if e != f {
		c = 0
		goto b
	}
	if e == 4 {
		V = *(*int64)(unsafe.Add(b, uint32(a)+280))
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = V
		W = *(*int64)(unsafe.Add(b, uint32(a)+272))
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = W
		X = *(*int64)(unsafe.Add(b, uint32(a)+208))
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = X
		Y = *(*int64)(unsafe.Add(b, uint32(a)+216))
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = Y
		x = Fn10146(m, a+48, a+32)
		b = m.M
		c = base.B2i32(x == 0)
		goto b
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(g) == base.I32_trunc_sat_f64_u(h))
	goto b
}
func Fn121(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, k, c, d, A, e, i, B, l, n, o, C, D int32
	var p, f, E, g, j, F, q, r, s, G, H int32
	var h, I, J, K, L, t, u, N, O, P, Q, R, S, v, w, T int64
	var U, V, W, X, Y int64
	var Z, aa, ab, ac float64
	x = m.G0
	b = x - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if I == 7 {
		goto f
	}
	d = k
g:
	if d == 0 {
		e = k
		goto h
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = A
h:
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[2])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + B
	n = i & 65535
	o = n << 3
	J = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	aa = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = aa
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	Fn9881(m, b+176, b+96, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 0
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if P == 7 {
		goto j
	}
	f = p
k:
	if f == 0 {
		g = p
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = E
l:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[3])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + F
	r = j & 65535
	s = r << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	ac = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ac
e:
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	V = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		m.G0 = b + 2240
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(Z)
	goto g
c:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	Fn9162(m, b+128, b+112, 264744, 3080328)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(ab)
	goto k
d:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	Fn9162(m, b+128, b+64, 267848, 3080400)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn178(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, k, c, e, f, B, g, h, C, l, n, o, D int32
	var E, F int32
	var p, G, H, I, J, K, q, L, r, s, t, u, v, N, i, j int64
	var w, O, P, Q, R, S, T int64
	var x, U, V, d float64
	y = m.G0
	b = y - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	x = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = x
	if p == 7 {
		goto f
	}
	f = k
g:
	if f == 0 {
		g = k
		goto h
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = B
h:
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[4])))
	if int32(uint32(h)>>16) != g {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	l = c + C
	n = h & 65535
	o = n << 3
	G = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	U = *(*float64)(unsafe.Add(a, uint32(l+o+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = U
i:
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	V = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = V
	q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn10157(m, b+144, b+48, 127048, 3860376)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	d = *(*float64)(unsafe.Add(a, uint32(b)+144))
	s = *(*int64)(unsafe.Add(a, uint32(b)+152))
	t = s + -1
	if 3 < uint64(t) {
		goto b
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto j
	}
	u = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(u) {
		goto k
	}
	v = u
l:
	i = v
e:
	j = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	w = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9895(m, l0, b+32, b+16, b, 6, b+80)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b + 2256
		return
	}
a:
	return
f:
	f = base.I32_trunc_sat_f64_u(x)
	goto g
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	Fn9162(m, b+160, b+64, 444960, 3860304)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto i
b:
	i = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
j:
	if base.F64_ge(d, float64(0)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
m:
	N = Fn9997(m, d)
	a = m.M
	i = N
	goto e
k:
	v = 9221120237041090560
	goto l
}
func Fn294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, d, e, c, s, f, t, u, v, g, w, x, y int32
	var z, A, B, C int32
	var h, i, j, D, E, F, G, H, I, J, K, L, k, N, l, n int64
	var O, P, Q, R, S, T, U, V, W, X, o int64
	var Y, Z, aa float64
	p = m.G0
	b = p - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	c = d + e
	Y = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = Y
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = d + s
	Z = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Z
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	Fn10157(m, b+208, b+176, 127168, 5840736)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	Fn9876(m, b+192, b+160, b+144, b+128, b+112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	g = d + v
	aa = *(*float64)(unsafe.Add(a, uint32(g)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aa
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn10157(m, b+192, b+96, 127168, 5840808)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9876(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = Fn10113(m, z+7137, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(A)
	if y != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9166(m, b+192, b+16, 220952, b, 5841096, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2288
	return
}
func Fn477(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, C, D, E, F, h, i int32
	var g, e, G, H, I, J, d, j, K, f, k, l int32
	var c, L, N, O, P, Q, R, S, T, n, o, U, V, p, q, W int64
	var X, r, s, Y, Z, aa, ab int64
	var ac float64
	t = m.G0
	b = t - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w != 2 {
		goto c
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ac) == 1 {
		goto d
	}
c:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	x = Fn10129(m, b+160, 266856, 7)
	a = m.M
	if x == 0 {
		goto e
	}
d:
	O = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Fn10157(m, b+272, b+112, 316032, 4378776)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	Fn10157(m, b+256, b+96, 502528, 4378848)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	Fn10157(m, b+240, b+80, 214592, 4378920)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	o = 4663697316467703808
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	Fn9888(m, b+224, b+64, b+48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Fn9878(m, b+288, b+32, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = 2
	h = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[9]))))
	g = h * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	if uint32(G) <= uint32(e) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = e + i
	H = *(*int32)(unsafe.Add(a, _consts[12]))
	I = 72
	*(*uint8)(unsafe.Add(a, uint32(H+int32(uint32(e)>>4)))) = uint8(I)
	d = e
h:
	j = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	f = K + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	k = E + d
	l = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = -536561674140096
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	Fn10109(m, d, l, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 2352
	return
a:
	return
e:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	s = 4686613337813811200
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	Fn476(m, b+288, l1, b+144, b+128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto f
g:
	J = Fn10019(m, i, 72)
	a = m.M
	d = J
	goto h
}
func Fn531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, f, s, t, u, v, d, e, g, h int32
	var w, x, y, z int32
	var c, i, A, B, C, D, E, F, G, H, I, J, K, L, j, N int64
	var O, P, Q, R, S, T, U, V, W, X, k int64
	var Y, Z float64
	l = m.G0
	b = l - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if i == c {
		goto d
	}
	if i != 7 {
		goto e
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(Y) == 0 {
		goto d
	}
e:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	Fn10157(m, b+256, b+176, 458448, 4136496)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if q != 72 {
		goto f
	}
	r = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*float64)(unsafe.Add(a, uint32(b)+256))
	s = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(Z))+12))
	if s == r {
		goto g
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn10157(m, b+240, b+96, 111680, 4136568)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn9870(m, b+208, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2320
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	Fn10157(m, b+224, b+160, 111680, 6234000)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Fn9870(m, b+208, b+144, b+128, b+112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	d = Fn10049(m, v, 72)
	a = m.M
	e = f + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	g = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + g
	h = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	Fn10109(m, d, h, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(d)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn9301(m, b+208, b+g, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, d, e, c, s, f, t, u, v, g, w, x, y int32
	var z, A, B, C int32
	var h, i, j, D, E, F, G, H, I, J, K, L, k, N, l, n int64
	var O, P, Q, R, S, T, U, V, W, X, o int64
	var Y, Z, aa float64
	p = m.G0
	b = p - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	c = d + e
	Y = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = Y
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = d + s
	Z = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Z
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	Fn10157(m, b+208, b+176, 127168, 5843040)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	Fn9876(m, b+192, b+160, b+144, b+128, b+112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	g = d + v
	aa = *(*float64)(unsafe.Add(a, uint32(g)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aa
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn10157(m, b+192, b+96, 127168, 5843112)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9876(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = Fn10113(m, z+7155, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(A)
	if y != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9166(m, b+192, b+16, 220952, b, 5843400, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2288
	return
}
func Fn772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, g, c, d, w, j, x, h, y, i, z, A, B int32
	var k, f, C, l, D, E, F int32
	var e, n, G, o, p, H, I, J, q, r, K, L, N, O, s int64
	var P, Q, R float64
	t = m.G0
	b = t - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 4)
	a = m.M
	d = g + c
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g + w
	P = *(*float64)(unsafe.Add(a, uint32(j)+856))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = P
	n = int64(*(*uint8)(unsafe.Add(a, uint32(j)+864)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	G = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	Fn9881(m, b+160, b+96, b+80)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+160))
	o = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = Q
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	y = Fn10113(m, h+5042, c)
	a = m.M
	i = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_convert_i32_u(y)
	Fn10056(m, c)
	a = m.M
	z = Fn10113(m, h+5044, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(z)
	Fn10056(m, c)
	a = m.M
	A = Fn10113(m, h+5046, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = base.F64_convert_i32_u(A)
	Fn10056(m, c)
	a = m.M
	B = Fn10113(m, h+5048, c)
	a = m.M
	k = 2
	Fn9120(m, b+176, k)
	a = m.M
	R = *(*float64)(unsafe.Add(a, uint32(b)+176))
	f = g + base.I32_trunc_sat_f64_u(R)
	C = 1538
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(C)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(B)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	if l != 0 {
		goto d
	}
	D = Fn10115(m, 585216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(D)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	Fn9394(m, b+160, b+64, 2342472, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = 4681368117593505792
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn9304(m, b+160, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		s = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
		*(*int64)(unsafe.Add(a, uint32(l0))) = s
		m.G0 = b + 2256
		return
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto e
}
func Fn985(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, l, d, n, o, p, q, r, s, t, u int32
	var c, v, w, x, y, z, A, B, C, D, e, E, F, G, H, I int64
	var J, K, L, N, O, P, Q, R, S, T, f int64
	var U, g, h, V float64
	i = m.G0
	a = i - 2368
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+320)) < 131073 {
		goto c
	}
	Fn8678(m, a+320)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	d = l + l1
	U = *(*float64)(unsafe.Add(b, uint32(d)+8))
	v = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = v
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = U
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = x
	Fn10157(m, a+288, a+160, 183536, 4969752)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = z
	Fn10157(m, a+272, a+144, 593888, 4969824)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = D
	Fn9886(m, a+192, a+128, a+112)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if 1 < uint64(e+-1) {
		goto e
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+192))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) != 1 {
		goto b
	}
d:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	m.G0 = a + 2368
	return
a:
	return
b:
	G = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = G
	V = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = V
	H = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = I
	Fn10157(m, a+240, a+80, 183536, 4969896)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = K
	Fn10157(m, a+224, a+64, 593888, 4969968)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = N
	Fn10157(m, a+208, a+48, 183536, 4970040)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = T
	Fn9901(m, a+176, a+32, a+16, a)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
e:
	if e == 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = F
	q = Fn10003(m, a+96)
	b = m.M
	if q != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn2035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, u, v int32
	var d, w, x, y, z, A, B, C, D, E, F, G, e, f, g, h int64
	var c, i, j, H, I, J, K, L, N, O, P, Q, R int64
	k = m.G0
	b = k - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o == 6 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	p = Fn10129(m, b+160, 282008, 4)
	a = m.M
	if p != 0 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	q = Fn10129(m, b+144, 463272, 5)
	a = m.M
	if q != 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	r = Fn10129(m, b+128, 214592, 4)
	a = m.M
	if r != 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if C&4294967167 != 67 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
e:
	e = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4691883984240508928
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4691886045824811008
	Fn10143(m, b+304, 3, b+240)
	a = m.M
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	j = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	H = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn9118(m, b+224, b+96, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	Fn10015(m, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2384
	return
d:
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn9072(m, b+288, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
f:
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto g
}
func Fn2122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, k, c, d, y, e, i, z, l, n, o, A, p int32
	var f, B, g, j, C, q, r, s, D, E, F int32
	var h, G, H, I, J, K, L, N, O, P, Q, t, u, R, S, T int64
	var U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae float64
	v = m.G0
	b = v - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if G == 7 {
		goto f
	}
	d = k
g:
	if d == 0 {
		e = k
		goto h
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = y
h:
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[18])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + z
	n = i & 65535
	o = n << 3
	H = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	ac = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ac
i:
	K = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	p = 0
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if N == 7 {
		goto j
	}
	f = p
k:
	if f == 0 {
		g = p
		goto l
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = B
l:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[19])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + C
	r = j & 65535
	s = r << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	ae = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ae
e:
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn10157(m, b+144, b+80, 245768, 3093288)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b + 2240
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(ab)
	goto g
c:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	Fn9162(m, b+128, b+112, 244400, 3093144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(ad)
	goto k
d:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	Fn9162(m, b+128, b+96, 245536, 3093216)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2261(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, f, g, d, s, h, t, u, v, w, x int32
	var c, i, y, z, A, B, j, C, D, E, e, F, G, H, I, J int64
	var K, L, N, O, k, l, n int64
	var P, Q, R, S float64
	o = m.G0
	b = o - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i == c {
		goto c
	}
	if i != 7 {
		goto e
	}
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(P) == 0 {
		goto c
	}
e:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn10157(m, b+256, b+96, 97528, 2957712)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+256))
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + l1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	R = *(*float64)(unsafe.Add(a, uint32(g)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = R
	Fn9120(m, b+240, 2)
	a = m.M
	S = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = f + base.I32_trunc_sat_f64_u(S)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = Q
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	h = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	if h != 0 {
		goto f
	}
	t = Fn10115(m, 241528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(t)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn9394(m, b+176, b+80, 2200704, b+64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	F = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	Fn9870(m, b+224, b+48, b+32, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if J&4294967167 != 67 {
		goto h
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4687536927581143040
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4687539676360212480
	Fn10143(m, l0, 3, b+112)
	a = m.M
	m.G0 = b + 2320
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(h)
	goto g
h:
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	Fn9072(m, b+176, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, f, h, c, v, g, i, w, j, d, k, x int32
	var y, z, A, B, C, D, E, F int32
	var e, G, H, l, I, J, K, n, o, L, N, O, P, Q, R, S int64
	var T, p, U, V, W, q int64
	var X float64
	_ = u
	r = m.G0
	b = r - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	u = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	h = 1
	c = Fn10114(m, l1, h)
	a = m.M
	v = Fn10113(m, f+4328, c)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	i = c + g
	w = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i32_u(v)
	Fn10056(m, c)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	j = 2
	Fn9120(m, b+224, j)
	a = m.M
	X = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = g + base.I32_trunc_sat_f64_u(X)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	k = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	if k != 0 {
		goto c
	}
	x = Fn10115(m, 503112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(x)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+160, b+128, 2306040, b+112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	o = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+160, b+96, b+80, b+64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn10113(m, f+4330, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(A)
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(k)
	goto d
e:
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 503136, b+32, 4380576, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn10113(m, f+4331, c)
	a = m.M
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(E)
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn9166(m, b+160, b+16, 503176, b, 4380864, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2304
	return
}
func Fn2931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, d, e, c, s, f, t, u, v, g, w, x, y int32
	var z, A, B, C int32
	var h, i, j, D, E, F, G, H, I, J, K, L, k, N, l, n int64
	var O, P, Q, R, S, T, U, V, W, X, o int64
	var Y, Z, aa float64
	p = m.G0
	b = p - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	c = d + e
	Y = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = Y
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = d + s
	Z = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Z
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	Fn10157(m, b+208, b+176, 127168, 5844768)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	Fn9876(m, b+192, b+160, b+144, b+128, b+112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	g = d + v
	aa = *(*float64)(unsafe.Add(a, uint32(g)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aa
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn10157(m, b+192, b+96, 127168, 5844840)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9876(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = Fn10113(m, z+7168, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(A)
	if y != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9166(m, b+192, b+16, 220952, b, 5845128, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2288
	return
}
func Fn2991(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, e, c, s, t, u, f, v, w, x, g, d, y int32
	var h, z, A int32
	var i, j, B, C, D, k, l, E, F, G, H, I, J, n, K, L int64
	var N, O, P, o, Q, R, S int64
	var T, U, V, W, X, Y float64
	p = m.G0
	b = p - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	T = *(*float64)(unsafe.Add(a, uint32(c)+1688))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = T
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1696)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	Fn9067(m, b+192, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	t = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if t != 4 {
		goto e
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	l = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	Fn9085(m, l0, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	f = base.B2i32(E == 1)
f:
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if F != 1 {
		goto c
	}
	if f == 0 {
		goto c
	}
	U = *(*float64)(unsafe.Add(a, uint32(l0)))
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1696)) = uint8(v)
	V = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*float64)(unsafe.Add(a, uint32(c)+1688)) = base.F64_add(U, V)
d:
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	Fn2990(m, b+160, l1, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 2
	Fn9120(m, b+128, g)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	X = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = e + base.I32_trunc_sat_f64_u(X)
	y = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(y)
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693470098483052544
	Y = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = Y
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	if h != 0 {
		goto g
	}
	z = Fn10115(m, 608120)
	a = m.M
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(z)
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn9394(m, b+128, b+16, 2363280, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
h:
	m.G0 = b + 2256
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	f = 1
	goto f
c:
	G = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn9558(m, b+128, b+64, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+128))
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(c)+1696)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+1688)) = W
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto d
	}
	Fn10056(m, l1)
	a = m.M
	goto d
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(h)
	goto h
}
func Fn3016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, h, d, e, s, f, g, t, i, j, k, u, v int32
	var w, x, y, z int32
	var c, A, B, C, D, l, n, E, F, G, H, I, J, K, L, N int64
	var O, P, Q, R, S, T, U, o int64
	var V, W float64
	p = m.G0
	b = p - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if A == 7 {
		goto e
	}
	e = h
f:
	if e == 0 {
		f = h
		goto g
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = s
g:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[25])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + t
	j = g & 65535
	k = j << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	W = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = W
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	Fn10157(m, b+224, b+128, 261760, 3114960)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	Fn10157(m, b+208, b+112, 368, 3115032)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn10157(m, b+192, b+96, 128032, 3115104)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	Fn10157(m, b+176, b+80, 128016, 3115176)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	Fn9933(m, b+160, b+64, b+48, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(a, uint32(l0))) = o
		m.G0 = b + 2304
		return
	}
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(V)
	goto f
c:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	Fn9162(m, b+160, b+144, 268120, 3114888)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, i, c, d, t, e, f, u, j, k, l, v, w int32
	var x, y, z, A, B, C int32
	var D, E, F, G, H, I, g, h, J, K, L, N, O, P, Q, R int64
	var S, T, U, V, n, o, W, X, p int64
	var Y, Z float64
	q = m.G0
	b = q - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if F == 7 {
		goto d
	}
	d = i
e:
	if d == 0 {
		e = i
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[26])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + u
	k = f & 65535
	l = k << 3
	G = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	Z = *(*float64)(unsafe.Add(a, uint32(j+l+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Z
g:
	g = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn9876(m, b+176, b+128, b+112, b+96, b+80)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	Fn10157(m, b+224, b+64, 622144, 6098352)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	Fn10157(m, b+208, b+48, 139696, 6098424)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	z = Fn10129(m, b+32, 5712, 6)
	a = m.M
	if z == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A == 0 {
		goto i
	}
	n = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	o = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn9166(m, b+192, b+16, 693296, b, 6098496, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2288
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(Y)
	goto e
c:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	Fn9162(m, b+176, b+144, 872136, 6098280)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
i:
	Fn10017(m, 42, 96824)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, i, c, d, w, e, f, x, j, k, l, y, z int32
	var A, g int32
	var h, n, B, C, D, E, F, G, o, H, I, J, K, L, p, q int64
	var r, N, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, s float64
	t = m.G0
	b = t - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if n != h {
		goto e
	}
	X = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(X) == 0 {
		g = l4
		goto f
	}
e:
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if B == 7 {
		goto g
	}
	d = i
h:
	if d == 0 {
		e = i
		goto i
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = w
i:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[27])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + x
	k = f & 65535
	l = k << 3
	C = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	Z = *(*float64)(unsafe.Add(a, uint32(j+l+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Z
j:
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	if n == o {
		goto k
	}
	s = float64(0)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H&4294967167 != 67 {
		goto m
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
d:
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4687006138342834176
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 4692118455095132160
	Fn10143(m, b+160, 3, b+96)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn9876(m, b+144, b+48, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = l3
f:
	V = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2272
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(Y)
	goto h
c:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	Fn9162(m, b+176, b+80, 487464, 4347816)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto j
k:
	s = float64(1)
	goto l
m:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	Fn9072(m, b+144, b+64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, y, f, g, z, A, h, B, C, D int32
	var j, k, E, F, G, H, l, I, J, K, L, N, O, P, Q, R int64
	var S int64
	var n, o, e, p, i, c, q, r, s, d, t, u float64
	v = m.G0
	b = v - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(k+-1) {
		goto f
	}
	n = *(*float64)(unsafe.Add(a, uint32(l3)))
	o = float64(0)
	f = base.F64_gt(n, o) | base.F64_lt(n, o)
g:
	if f != 0 {
		goto h
	}
	c = base.F64_convert_i32_u(f)
c:
	q = float64(0)
	if base.F64_gt(c, q)|base.F64_lt(c, q) != 1 {
		d = c
		goto d
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	Fn10157(m, b+112, b+64, 54560, 4337232)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if 1 < uint64(l+-1) {
		goto i
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+112))
	s = float64(0)
	h = base.F64_gt(r, s) | base.F64_lt(r, s)
e:
	d = base.F64_convert_i32_s(h)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = d
	t = float64(0)
	if base.F64_gt(d, t)|base.F64_lt(d, t) != 1 {
		goto j
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn10157(m, b+96, b+32, 54560, 4337304)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 2
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 6 {
		goto k
	}
	u = float64(0)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = u
j:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D == 0 {
		goto m
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn10004(m, l0, b+16, b)
	a = m.M
n:
	m.G0 = b + 2176
	return
a:
	return
f:
	if base.B2i32(k == 0) != 0 {
		d = float64(0)
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	y = Fn10003(m, b+80)
	a = m.M
	f = y
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 2
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e = base.F64_convert_i32_u(base.B2i32(2 < uint32(g&-5)) & base.B2i32(g&-129 != 67))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = e
	p = float64(0)
	if base.F64_gt(e, p)|base.F64_lt(e, p) != 0 {
		c = e
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 2
	if g == 6 {
		goto o
	}
	i = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = i
	c = i
	goto c
o:
	i = float64(1)
	goto p
i:
	if base.B2i32(l == 0) != 0 {
		h = 0
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	A = Fn10003(m, b+48)
	a = m.M
	h = A
	goto e
k:
	u = float64(1)
	goto l
m:
	R = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto n
}
func Fn3610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, e, g, p, q, r, s, t, u, v, w, x int32
	var y, z int32
	var c, h, A, B, i, C, D, E, f, d, F, G, H, I, J, K int64
	var L, N, O, P, Q, R int64
	var S, j, T float64
	k = m.G0
	b = k - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	g = o + e
	S = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = S
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	Fn10157(m, b+240, b+144, 3152, 5648352)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[28]))
	if q != 0 {
		j = float64(87832)
		goto f
	}
	r = Fn9365(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = base.F64_convert_i32_u(r)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = j
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	Fn9043(m, b+224, b+128, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if f == 0 {
		goto c
	}
	if f != 7 {
		goto g
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto c
	}
g:
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	v = Fn10113(m, u+6411, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(v)
	if base.I32_wrap_i64(f) != 32 {
		goto h
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	F = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn8768(m, l0, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	m.G0 = b + 2304
	return
a:
	return
c:
	Fn10017(m, 42, 97192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn10157(m, b+192, b+96, 54560, 6311256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	Fn9870(m, l0, b+80, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, j, d, e, v, f, i, w, k, l, n, x, y int32
	var g, z, A, B int32
	var c, C, D, E, F, o, p, G, H, I, J, h, q, r, K, L int64
	var N, O, P, Q, R, S, T, U int64
	var V, W, X, Y float64
	s = m.G0
	b = s - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C == 7 {
		goto e
	}
	e = j
f:
	if e == 0 {
		f = j
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = v
g:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[29])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	k = d + w
	l = i & 65535
	n = l << 3
	D = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	W = *(*float64)(unsafe.Add(a, uint32(k+n+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = W
d:
	o = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	Fn9870(m, l0, b+144, b+128, b+112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = d + l1
	X = *(*float64)(unsafe.Add(a, uint32(g)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = X
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	q = int64(*(*uint8)(unsafe.Add(a, uint32(g)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	Y = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = Y
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	Fn9876(m, b+224, b+96, b+80, b+64, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn10157(m, b+208, b+32, 183536, 5911008)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn9887(m, b+176, b+16, b)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(V)
	goto f
c:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	Fn9162(m, b+240, b+160, 635040, 5910936)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, f, d, q, g, r, s, t, u, v, h, c, i int32
	var w, x, y, z, A int32
	var e, j, B, C, k, D, E, F, G, H, I, J, K, L, l, N int64
	var O, P, Q, R int64
	var S, T, U, V, W, X, Y, Z float64
	n = m.G0
	b = n - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = f + l1
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	g = f + q
	S = *(*float64)(unsafe.Add(a, uint32(g)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	Fn10157(m, b+240, b+128, 6328, 4155864)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(d)+40))
	U = *(*float64)(unsafe.Add(a, uint32(d)+24))
	V = *(*float64)(unsafe.Add(a, uint32(d)+8))
	W = *(*float64)(unsafe.Add(a, uint32(d)+72))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	X = *(*float64)(unsafe.Add(a, uint32(l3)))
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	h = 5
	Fn9120(m, b+224, h)
	a = m.M
	Y = *(*float64)(unsafe.Add(a, uint32(b)+224))
	c = f + base.I32_trunc_sat_f64_u(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = W
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = V
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = U
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = T
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = X
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	if i != 0 {
		goto c
	}
	w = Fn10115(m, 462328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(w)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn9394(m, b+144, b+112, 2277168, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	Fn9900(m, b+208, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn10157(m, b+192, b+48, 289144, 4155936)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Z
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto d
}
func Fn3913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, v, h, d, w, e, c, x, f, y, i, z int32
	var A, B, C, D, E, j, F, G int32
	var H, I, J, K float64
	var k, L, N, O, l, n, P, Q, R, S, T, U, V, W, X, o int64
	var g, Y, p, q int64
	_ = u
	r = m.G0
	b = r - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	h = 2
	d = Fn10114(m, l1, h)
	a = m.M
	w = Fn10113(m, v+1180, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + e
	x = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(w)
	Fn10056(m, d)
	a = m.M
	Fn9120(m, b+208, h)
	a = m.M
	H = *(*float64)(unsafe.Add(a, uint32(b)+208))
	f = e + base.I32_trunc_sat_f64_u(H)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(y)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	if i != 0 {
		goto c
	}
	z = Fn10115(m, 215264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(z)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	Fn9394(m, b+224, b+128, 2192280, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	n = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	Fn9304(m, b+224, b+96, b+80, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	I = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = I
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == 0 {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Fn9166(m, b+160, b+48, 6328, b+32, 2938416, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	j = e + E
	o = int64(*(*uint8)(unsafe.Add(a, uint32(j)+208)))
	J = *(*float64)(unsafe.Add(a, uint32(j)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Fn9881(m, b+160, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+160))
	p = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = K
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2288
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(i)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3972(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, k, c, e, f, B, g, h, C, l, n, o, D int32
	var E, F int32
	var p, G, H, I, J, K, q, L, r, s, t, u, v, N, i, j int64
	var w, O, P, Q, R, S, T int64
	var x, U, V, d float64
	y = m.G0
	b = y - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	x = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = x
	if p == 7 {
		goto f
	}
	f = k
g:
	if f == 0 {
		g = k
		goto h
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = B
h:
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[34])))
	if int32(uint32(h)>>16) != g {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	l = c + C
	n = h & 65535
	o = n << 3
	G = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	U = *(*float64)(unsafe.Add(a, uint32(l+o+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = U
i:
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	V = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = V
	q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn10157(m, b+144, b+48, 162888, 3877656)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	d = *(*float64)(unsafe.Add(a, uint32(b)+144))
	s = *(*int64)(unsafe.Add(a, uint32(b)+152))
	t = s + -1
	if 3 < uint64(t) {
		goto b
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto j
	}
	u = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(u) {
		goto k
	}
	v = u
l:
	i = v
e:
	j = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	w = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9895(m, l0, b+32, b+16, b, 6, b+80)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b + 2256
		return
	}
a:
	return
f:
	f = base.I32_trunc_sat_f64_u(x)
	goto g
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	Fn9162(m, b+160, b+64, 444960, 3877584)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto i
b:
	i = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
j:
	if base.F64_ge(d, float64(0)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
m:
	N = Fn9997(m, d)
	a = m.M
	i = N
	goto e
k:
	v = 9221120237041090560
	goto l
}
func Fn3978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, u, i, c, d, v, e, f, w, j, k, l, x, y int32
	var z, g int32
	var h, n, A, B, C, D, E, F, G, H, I, J, K, o, p, q int64
	var L, N, O, P, Q, R, S, T, U, V int64
	var W, X, Y, r float64
	s = m.G0
	b = s - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if n != h {
		goto e
	}
	W = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(W) == 0 {
		g = l4
		goto f
	}
e:
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if A == 7 {
		goto g
	}
	d = i
h:
	if d == 0 {
		e = i
		goto i
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = v
i:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[35])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + w
	k = f & 65535
	l = k << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	Y = *(*float64)(unsafe.Add(a, uint32(j+l+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Y
j:
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 2
	if n&4294967167 == 67 {
		goto k
	}
	r = float64(0)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if G&4294967167 != 67 {
		goto m
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
d:
	o = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4687006138342834176
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 4692119417167806464
	Fn10143(m, b+160, 3, b+96)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn9876(m, b+144, b+48, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = l3
f:
	U = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 2272
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(X)
	goto h
c:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	Fn9162(m, b+176, b+80, 487464, 4347888)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto j
k:
	r = float64(1)
	goto l
m:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	Fn9072(m, b+144, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, d, e, c, s, f, t, u, v, g, w, x, y int32
	var z, A, B, C int32
	var h, i, j, D, E, F, G, H, I, J, K, L, k, N, l, n int64
	var O, P, Q, R, S, T, U, V, W, X, o int64
	var Y, Z, aa float64
	p = m.G0
	b = p - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	c = d + e
	Y = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = Y
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = d + s
	Z = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Z
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	Fn10157(m, b+208, b+176, 127168, 5845344)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	Fn9876(m, b+192, b+160, b+144, b+128, b+112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	g = d + v
	aa = *(*float64)(unsafe.Add(a, uint32(g)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aa
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn10157(m, b+192, b+96, 127168, 5845416)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9876(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = Fn10113(m, z+7173, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(A)
	if y != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9166(m, b+192, b+16, 220952, b, 5845704, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2288
	return
}
func Fn4123(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, l, n, o, p, d, q, r, s, t, u, v int32
	var c, w, x, y, z, A, B, C, D, E, F, G, H, I, J, e int64
	var f, g, h, K, L, N, O, P, Q, R, S, T, U int64
	var V float64
	i = m.G0
	a = i - 2368
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+320)) < 131073 {
		goto b
	}
	Fn8678(m, a+320)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = x
	Fn10157(m, a+304, a+144, 97528, 2954544)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	n = Fn10129(m, a+128, 101936, 16)
	b = m.M
	o = 0
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	d = p + l1
	A = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = A
	V = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = V
	if n == o {
		goto d
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = C
	Fn10157(m, a+272, a+112, 101936, 2954616)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = E
	Fn10157(m, a+256, a+96, 142880, 2954688)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if F&4294967167 != 67 {
		goto e
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
c:
	e = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	Fn10143(m, a+224, 3, a+160)
	b = m.M
	K = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = O
	Fn9878(m, l0, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	m.G0 = a + 2368
	return
a:
	return
d:
	P = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Q
	Fn10157(m, a+272, a+32, 97528, 2954760)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a))) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = U
	Fn9878(m, l0, a+16, a)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
e:
	I = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = J
	Fn9072(m, a+208, a+80)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4131(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, k, c, d, e, F, f, i, G, l, n, o, H int32
	var I, p, g, J, h, j, K, q, r, s, L, N int32
	var t, O, P, Q, u, v, w, R, S, T, x, U, V, W, y, z int64
	var X, Y int64
	var A, Z, aa, B, ab float64
	C = m.G0
	b = C - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	A = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = A
	if t == 7 {
		goto f
	}
	e = k
g:
	if e == 0 {
		f = k
		goto h
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = F
h:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[38])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + G
	n = i & 65535
	o = n << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	Z = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = Z
i:
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	aa = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = aa
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	T = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	Fn9870(m, b+112, b+80, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	B = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = B
	p = 0
	if x == 7 {
		goto j
	}
	g = p
k:
	if g == 0 {
		h = p
		goto l
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = J
l:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[39])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	q = c + K
	r = j & 65535
	s = r << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	ab = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = ab
e:
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn9881(m, l0, b+16, b)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		m.G0 = b + 2224
		return
	}
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(A)
	goto g
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	Fn9162(m, b+128, b+96, 268080, 3538248)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	g = base.I32_trunc_sat_f64_u(B)
	goto k
d:
	V = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	Fn9162(m, b+112, b+32, 306640, 3538320)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, e, v, w, x, y int32
	var c, z, A, d, f, B, C, D, E, F, G, g, H, h, i, j int64
	var k, I, J, K, L, N, O, P, Q, R, S, T, U, l int64
	var n, V float64
	o = m.G0
	b = o - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	Fn10157(m, b+272, b+176, 132312, 3637824)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	n = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = n
	if d == 0 {
		goto d
	}
	if d != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(n) != 0 {
		goto c
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
e:
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	t = Fn10129(m, b+144, 98296, 11)
	a = m.M
	if t != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	e = u + l1
	V = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = V
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	Fn10157(m, b+224, b+128, 376, 3637968)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	Fn8763(m, b+208, b+112)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	k = 4688803564976340992
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	Fn9218(m, b+240, b+96, b+80, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn9876(m, b+224, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 2352
	return
a:
	return
c:
	B = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	Fn10157(m, b+256, b+160, 97528, 3637896)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	goto e
}
func Fn4163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, d, e, c, s, f, t, u, v, g, w, x, y int32
	var z, A, B, C int32
	var h, i, j, D, E, F, G, H, I, J, K, L, k, N, l, n int64
	var O, P, Q, R, S, T, U, V, W, X, o int64
	var Y, Z, aa float64
	p = m.G0
	b = p - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	c = d + e
	Y = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = Y
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = d + s
	Z = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Z
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	Fn10157(m, b+208, b+176, 127168, 5845776)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	Fn9876(m, b+192, b+160, b+144, b+128, b+112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	g = d + v
	aa = *(*float64)(unsafe.Add(a, uint32(g)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aa
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn10157(m, b+192, b+96, 127168, 5845848)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9876(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = Fn10113(m, z+7176, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(A)
	if y != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9166(m, b+192, b+16, 220952, b, 5846136, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2288
	return
}
func Fn4295(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, j, k, l, n, o, p, q, r, s int32
	var c, t, u, v, w, x, y, z, A, B, C, D, E, e, f, F int64
	var G, H, I, d, J, K, L, N, O, P, Q, R, S, T int64
	g = m.G0
	a = g - 2368
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(h-(a+320)) < 131073 {
		goto b
	}
	Fn8678(m, a+320)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	j = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if j != 10 {
		goto c
	}
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = u
	Fn9078(m, a+288, a+128)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	B = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = C
	D = *(*int64)(unsafe.Add(b, _consts[14]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = D
	E = *(*int64)(unsafe.Add(b, _consts[13]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = E
	Fn10157(m, a+208, a+112, 521608, 4450272)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	F = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = G
	Fn8960(m, a+256, a+96)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	Fn9058(m, a+240, a+80)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	J = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = N
	Fn9870(m, a+224, a+64, a+48, a+32)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if s == 0 {
		goto e
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	Fn10004(m, l0, a+16, a)
	b = m.M
f:
	m.G0 = a + 2368
	return
a:
	return
c:
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = w
	Fn10157(m, a+272, a+176, 46656, 6251856)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = A
	Fn9881(m, a+288, a+160, a+144)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	S = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(l0))) = T
	goto f
}
func Fn4320(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, j, c, d, A, e, h, B, k, l, n, C, D int32
	var E, o, f, F, g, i, G, p, q, r, H, I int32
	var s, J, K, L, N, t, u, O, P, Q, R, S, T, U, V, v int64
	var w, W, X, Y, Z int64
	var aa, ab, ac, ad float64
	x = m.G0
	b = x - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 7 {
		goto f
	}
	d = j
g:
	if d == 0 {
		e = j
		goto h
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = A
h:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[42])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + B
	l = h & 65535
	n = l << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	ab = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ab
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn10157(m, b+128, b+80, 262944, 3269904)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	Fn9907(m, b+112, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S == 7 {
		goto j
	}
	f = o
k:
	if f == 0 {
		g = o
		goto l
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = F
l:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[43])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + G
	q = i & 65535
	r = q << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	ad = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = ad
e:
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		m.G0 = b + 2224
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aa)
	goto g
c:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn9162(m, b+160, b+96, 245536, 3269832)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(ac)
	goto k
d:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	Fn9162(m, b+112, b+48, 289336, 3269976)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4672(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, j, c, d, z, e, i, A, k, l, n, B, C int32
	var D, f, E, F int32
	var g, G, H, I, J, o, p, K, L, q, N, O, h, r, s, P int64
	var Q, R, S, T, U, t int64
	var V, W, u, v, X, Y float64
	w = m.G0
	b = w - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if G == 7 {
		goto f
	}
	d = j
g:
	if d == 0 {
		e = j
		goto h
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = z
h:
	if e == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[44])))
	if int32(uint32(i)>>16) != e {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + A
	l = i & 65535
	n = l << 3
	H = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	W = *(*float64)(unsafe.Add(a, uint32(k+n+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = W
i:
	o = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	Fn9881(m, b+176, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(q+-1) {
		goto j
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+176))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto b
	}
e:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 2304
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(V)
	goto g
d:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	Fn9162(m, b+192, b+128, 643736, 6185400)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
b:
	f = c + l1
	X = *(*float64)(unsafe.Add(a, uint32(f)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = X
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	r = int64(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	Y = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	s = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = Y
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	Fn9876(m, b+160, b+64, b+48, b+32, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	Fn10015(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if q == 0 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	D = Fn10003(m, b+80)
	a = m.M
	if D == 0 {
		goto e
	}
	goto b
	goto b
}
func Fn4835(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, i, z, d, f, A, c, j, B, C, D, E int32
	var F, G, H, I int32
	var g, k, J, K, L, N, O, P, Q, l, R, S, T, U, V, W int64
	var X, Y, n, o, p, q, Z, h, r, s, aa, ab int64
	var ac, ad, t, u, e float64
	v = m.G0
	b = v - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	i = y + l1
	ac = *(*float64)(unsafe.Add(a, uint32(i)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ac
	k = int64(*(*uint8)(unsafe.Add(a, uint32(i)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	Fn10157(m, b+224, b+128, 438432, 4459632)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	d = b + 176
	f = b + 112
	A = m.G0
	c = A - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j == 6 {
		goto h
	}
	if j != 33 {
		goto i
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O
	Fn8721(m, c+32, c+16)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	Fn8779(m, d, c)
	a = m.M
d:
	m.G0 = c + 48
	l = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(l+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+176))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*float64)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(ad))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[47]))))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(int32(uint32(D)>>4) & 1)
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto d
e:
	Fn9120(m, b+208, 4)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn10157(m, b+192, b+80, 376, 4459704)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Fn9306(m, b+160, b+64, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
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
	p = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(p) {
		goto l
	}
	q = p
m:
	h = q
g:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = -536561674354688
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	r = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn9895(m, l0, b+32, b+16, b, 2, b+144)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.G0 = b + 2304
	return
j:
	if l == 0 {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	E = Fn10003(m, b+96)
	a = m.M
	if E == 0 {
		goto f
	}
	goto e
b:
	h = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto g
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
n:
	Z = Fn9997(m, e)
	a = m.M
	h = Z
	goto g
l:
	q = 9221120237041090560
	goto m
}
func Fn4855(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l, n, o, p, q, r, s int32
	var t, u, v float64
	var d, w, e, x, y, z, A, B, C, D, E, F, f, G, H, I int64
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X int64
	g = m.G0
	a = g - 2448
	m.G0 = a
	if 33030144 <= uint32(a+400) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(h-(a+400)) < 131073 {
		goto b
	}
	Fn8678(m, a+400)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = t
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	w = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = w
	Fn10157(m, a+368, a+224, 186784, 5431848)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = u
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	x = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = x
	Fn10157(m, a+336, a+208, 183536, 5431920)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	Fn10157(m, a+320, a+192, 136616, 5431992)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = F
	Fn9870(m, a+304, a+176, a+160, a+144)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = v
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	G = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = G
	Fn10157(m, a+272, a+128, 183536, 5432064)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = I
	Fn10157(m, a+256, a+112, 368, 5432136)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = P
	Fn9870(m, a+240, a+96, a+80, a+64)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a))) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = X
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = a + 2448
		return
	}
a:
	return
}
func Fn4986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var h, a, i, j, k, c, l, n, o, p, q, r, s, t int32
	var u, v float64
	var d, w, x, y, e, z, A, B, C, D, E, F, G, H, f, g int64
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	h = m.G0
	a = h - 2448
	m.G0 = a
	if 33030144 <= uint32(a+400) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+400)) < 131073 {
		goto b
	}
	Fn8678(m, a+400)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	c = k + l1
	u = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = u
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	w = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = w
	Fn10157(m, a+368, a+224, 581512, 4495344)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = y
	Fn10157(m, a+352, a+208, 581960, 4495416)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = v
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	z = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	Fn10157(m, a+320, a+192, 581608, 4495488)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = B
	Fn10157(m, a+304, a+176, 581512, 4495560)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = H
	Fn9870(m, a+288, a+160, a+144, a+128)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 1
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	g = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = g
	I = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	Fn9878(m, a+272, a+112, a+96)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = S
	Fn9876(m, a+256, a+80, a+64, a+48, a+32)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if t == 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = V
	W = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = W
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2448
	return
a:
	return
c:
	X = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(l0))) = Y
	goto d
}
func Fn5019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, c, i, u, v, w, x, d, y, e, f, z int32
	var j, k, l, A, B int32
	var C, D, E float64
	var n, F, G, H, o, p, I, J, K, L, N, O, P, Q, R, S int64
	var T, U, V, W, g, h, X, Y, Z, aa int64
	q = m.G0
	b = q - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = c + l1
	C = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = C
	n = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	Fn10157(m, b+256, b+176, 376, 2974560)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	Fn8763(m, b+224, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	p = 4687682063116009472
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	Fn9218(m, b+240, b+144, b+128, b+112)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	Fn9870(m, l0, b+96, b+80, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if T == 7 {
		goto e
	}
	d = 0
f:
	if d == 0 {
		e = t
		goto g
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = y
g:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[50])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + z
	k = f & 65535
	l = k << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	E = *(*float64)(unsafe.Add(a, uint32(j+l+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
d:
	g = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn9870(m, b+192, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = b + 2336
		return
	}
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(D)
	goto f
c:
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	Fn9162(m, b+192, b+48, 244504, 2974632)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5060(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, a, h, i, j, c, k, l, n, o, p, q, r, s int32
	var t, u, v float64
	var d, w, e, x, y, z, A, B, C, D, E, F, f, G, H, I int64
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X int64
	g = m.G0
	a = g - 2448
	m.G0 = a
	if 33030144 <= uint32(a+400) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(h-(a+400)) < 131073 {
		goto b
	}
	Fn8678(m, a+400)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	t = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = t
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	w = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = w
	Fn10157(m, a+368, a+224, 184000, 5429544)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = u
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	x = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = x
	Fn10157(m, a+336, a+208, 183536, 5429616)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	Fn10157(m, a+320, a+192, 368, 5429688)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = F
	Fn9870(m, a+304, a+176, a+160, a+144)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = v
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	G = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = G
	Fn10157(m, a+272, a+128, 183536, 5429760)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = I
	Fn10157(m, a+256, a+112, 136616, 5429832)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = P
	Fn9870(m, a+240, a+96, a+80, a+64)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a))) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = X
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = a + 2448
		return
	}
a:
	return
}
func Fn5154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, d, e, c, s, f, t, u, v, g, w, x, y int32
	var z, A, B, C int32
	var h, i, j, D, E, F, G, H, I, J, K, L, k, N, l, n int64
	var O, P, Q, R, S, T, U, V, W, X, o int64
	var Y, Z, aa float64
	p = m.G0
	b = p - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	c = d + e
	Y = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = Y
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = d + s
	Z = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Z
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[52]))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	Fn10157(m, b+208, b+176, 127168, 5834544)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	Fn9876(m, b+192, b+160, b+144, b+128, b+112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	g = d + v
	aa = *(*float64)(unsafe.Add(a, uint32(g)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aa
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn10157(m, b+192, b+96, 127168, 5834616)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9876(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = Fn10113(m, z+7104, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(A)
	if y != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9166(m, b+192, b+16, 158320, b, 5834904, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2288
	return
}
func Fn5247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, d, e, c, s, f, t, u, v, g, w, x, y int32
	var z, A, B, C int32
	var h, i, j, D, E, F, G, H, I, J, K, L, k, N, l, n int64
	var O, P, Q, R, S, T, U, V, W, X, o int64
	var Y, Z, aa float64
	p = m.G0
	b = p - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	c = d + e
	Y = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = Y
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = d + s
	Z = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Z
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	Fn10157(m, b+208, b+176, 127168, 5842176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	Fn9876(m, b+192, b+160, b+144, b+128, b+112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	g = d + v
	aa = *(*float64)(unsafe.Add(a, uint32(g)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aa
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn10157(m, b+192, b+96, 127168, 5842248)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9876(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = Fn10113(m, z+7148, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(A)
	if y != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9166(m, b+192, b+16, 220952, b, 5842536, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2288
	return
}
func Fn5257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, s, c, t, u, v, w, f, x, y int32
	var d, g, z, e, A, B, C, D, h, E, F, G, H, I, J, i int64
	var K, L, N, O, j, P, Q, R, S, T, U int64
	var V, k, l, n, W, X, o float64
	p = m.G0
	b = p - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	c = s + l1
	V = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	Fn10157(m, b+256, b+160, 111328, 2937048)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	A = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	Fn9870(m, b+240, b+144, b+128, b+112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(h+-1) {
		goto e
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+240))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto d
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2336
	return
a:
	return
d:
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	Fn10157(m, b+224, b+80, 139696, 2937120)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	f = Fn10129(m, b+64, 123776, 3)
	a = m.M
	if f != 0 {
		goto h
	}
	if f != 0 {
		goto i
	}
	n = float64(1)
j:
	j = 2
	o = n
k:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = o
	goto b
e:
	if h == 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	v = Fn10003(m, b+96)
	a = m.M
	if v == 0 {
		goto b
	}
	goto d
h:
	W = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = W
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	Fn9878(m, b+176, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	X = *(*float64)(unsafe.Add(a, uint32(b)+176))
	j = O
	o = X
	goto k
i:
	n = float64(0)
	goto j
f:
	T = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto g
}
func Fn5298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, d, e, c, s, f, t, u, v, g, w, x, y int32
	var z, A, B, C int32
	var h, i, j, D, E, F, G, H, I, J, K, L, k, N, l, n int64
	var O, P, Q, R, S, T, U, V, W, X, o int64
	var Y, Z, aa float64
	p = m.G0
	b = p - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	c = d + e
	Y = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = Y
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = d + s
	Z = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Z
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	Fn10157(m, b+208, b+176, 127168, 5841168)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	Fn9876(m, b+192, b+160, b+144, b+128, b+112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	g = d + v
	aa = *(*float64)(unsafe.Add(a, uint32(g)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aa
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn10157(m, b+192, b+96, 127168, 5841240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9876(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = Fn10113(m, z+7140, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(A)
	if y != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9166(m, b+192, b+16, 220952, b, 5841528, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2288
	return
}
func Fn5798(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, x, y, z, A, B int32
	var f, C, D, g, E, F, G, H, c, I, J, K, L, N, d, O int64
	var P, Q, R, S, e, T, U, V, W, X int64
	var h, i, j, k, l, n, o, p float64
	q = m.G0
	b = q - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+192)) < 131073 {
		goto f
	}
	Fn8678(m, b+192)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	Fn5793(m, b+176, b+128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(g+-1) {
		goto k
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+176))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto c
	}
g:
	c = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	if 1 < uint64(c+-1) {
		goto l
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+176))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto d
	}
h:
	d = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	if 1 < uint64(d+-1) {
		goto m
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+160))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) != 1 {
		goto e
	}
i:
	e = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	T = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	if 1 < uint64(e+-1) {
		goto n
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+144))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto b
	}
j:
	m.G0 = b + 2240
	return
a:
	return
c:
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn5795(m, b+176, b+96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
k:
	if g == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	u = Fn10003(m, b+112)
	a = m.M
	if u != 0 {
		goto g
	}
	goto c
d:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	Fn5797(m, b+160, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
l:
	if c == 0 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	w = Fn10003(m, b+80)
	a = m.M
	if w != 0 {
		goto h
	}
	goto d
e:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	Fn5790(m, b+144, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto i
m:
	if d == 0 {
		goto e
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	y = Fn10003(m, b+48)
	a = m.M
	if y != 0 {
		goto i
	}
	goto e
b:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Fn5794(m, l0, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto j
n:
	if e == 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	A = Fn10003(m, b+16)
	a = m.M
	if A != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn5875(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var p, a, q, r, e, s, g, t, u, v, h, w, x, y, z int32
	var c, A, B, C, D, E, f, i, F, G, H, I, J, d, j, k int64
	var K, L, N, l, n, O, P, Q, R, S, T, U, V int64
	var W, X, Y, o float64
	p = m.G0
	a = p - 2304
	m.G0 = a
	if 33030144 <= uint32(a+256) {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(q-(a+256)) < 131073 {
		goto c
	}
	Fn8678(m, a+256)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	A = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	e = base.I32_wrap_i64(A)
	if uint32(e+-80) < 12 {
		d = c
		goto b
	}
	if e == 72 {
		d = c
		goto b
	}
	if e == 195 {
		d = c
		goto b
	}
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = C
	Fn9115(m, a+240, a+144)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = E
	Fn10116(m, a+128)
	b = m.M
	W = *(*float64)(unsafe.Add(b, uint32(a)+240))
	g = base.I32_trunc_sat_f64_u(W)
	f = *(*int64)(unsafe.Add(b, uint32(a)+248))
	i = f & 4294967295
	if i != 0 {
		goto d
	}
	if g == 0 {
		d = f
		goto b
	}
d:
	F = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = G
	Fn8912(m, a+176, a+112)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = I
	Fn9207(m, a+176, a+96)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+184))
	X = *(*float64)(unsafe.Add(b, uint32(a)+176))
	h = base.B2i32(i == 0) | base.B2i32(g != 0)
	l = f
	n = J
	o = X
e:
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = n
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = o
	if l != 0 {
		goto f
	}
	if h == 0 {
		goto g
	}
f:
	Fn10117(m)
	b = m.M
	O = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = P
	Fn9116(m, a+176, a+48)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = R
	Fn10157(m, a+208, a+32, 183536, 6023040)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = T
	Fn10157(m, a+192, a+16, 97528, 6023112)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a))) = V
	Fn5874(m, l0, l1, a)
	b = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = a + 2304
		return
	}
a:
	return
b:
	j = 1
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j
	k = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = k
	K = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	L = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = K
	Fn9878(m, a+176, a+80, a+64)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+184))
	Y = *(*float64)(unsafe.Add(b, uint32(a)+176))
	h = 0
	l = d
	n = N
	o = Y
	goto e
}
func Fn6751(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s, e, t, u, v, w int32
	var c, d, x, f, g, y, z, A, B, C, D, E, F, h, G, H int64
	var I, J, K, L, N, O, P, Q, R, S, T int64
	var U float64
	i = m.G0
	a = i - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(j-(a+304)) < 131073 {
		goto b
	}
	Fn8678(m, a+304)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	l = *(*int32)(unsafe.Add(b, _consts[57]))
	if l != 0 {
		goto c
	}
	n = Fn10115(m, 472152)
	b = m.M
	d = 72
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = base.F64_convert_i32_u(n)
	o = Fn10115(m, 472184)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = base.F64_convert_i32_u(o)
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	x = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = x
	Fn9552(m, a+208, a+176)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 4684437129424535552
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	y = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = B
	Fn9136(m, a+208, a+160, a+144, a+128, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = D
	Fn9552(m, a+208, a+112)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, _consts[57])) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, _consts[58])) = F
c:
	s = *(*int32)(unsafe.Add(b, _consts[0]))
	e = s + l1
	U = *(*float64)(unsafe.Add(b, uint32(e)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = U
	h = int64(*(*uint8)(unsafe.Add(b, uint32(e)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	G = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	Fn10157(m, a+256, a+96, 125840, 4269624)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	Fn10157(m, a+240, a+80, 133880, 4269696)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = K
	Fn10157(m, a+224, a+64, 317152, 4269768)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = P
	Q = *(*int64)(unsafe.Add(b, _consts[58]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Q
	R = *(*int64)(unsafe.Add(b, _consts[57]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = S
	T = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = T
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = a + 2352
		return
	}
a:
	return
}
func Fn6948(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, k, l, n, o, e, d, J, f int32
	var h, K, p, q, r, s, L, N int32
	var t, u, v, O, P, w, x, y, Q, R, S, T, U, g, V, W int64
	var X, Y, Z, z int64
	var aa, c, A, i, B, j, ab float64
	C = m.G0
	b = C - 2240
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F == 0 {
		goto e
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	v = 4691389478885916672
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Fn9303(m, b+144, b+96, b+80, -1727472577)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if base.I32_wrap_i64(w) != 4 {
		goto f
	}
	x = -4606056518893174784
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn9070(m, b+2224, 6, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	g = S
	j = aa
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = j
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if V == 7 {
		goto h
	}
	d = o
i:
	if d == 0 {
		f = o
		goto j
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e+d)+6)))
	f = J
j:
	if f == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+f<<2&28)+uint32(_consts[59])))
	if int32(uint32(h)>>16) != f {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e+d)+12))
	p = e + K
	q = h & 65535
	r = 3
	s = q << (uint(r) % 32)
	*(*float64)(unsafe.Add(a, uint32(p+s+h&65528)+8)) = j
	*(*uint8)(unsafe.Add(a, uint32(p+q+s&524224))) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < uint32(r) {
		goto b
	}
	Fn10056(m, d)
	a = m.M
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2240
	return
a:
	return
e:
	Fn10017(m, 42, 96824)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if w == 1 {
		k = b + 144
		goto k
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	Fn9067(m, b+2224, b+64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = b + 2224
k:
	c = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
m:
	g = 1
	j = base.F64_convert_i32_s(n & -5)
	goto g
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		l = 0
		goto n
	}
	A = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), A)), c)
	if base.F64_lt(i, float64(0)) != 0 {
		goto o
	}
	B = i
p:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
n:
	n = l
	goto m
o:
	B = base.F64_add(i, A)
	goto p
h:
	d = base.I32_trunc_sat_f64_u(ab)
	goto i
d:
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn9166(m, b+2224, b+16, 445048, b, 4020936, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7032(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p int32
	var c, e, q, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	var E, F, G, H, I, J, K, f, g, d, L, N, O, P int64
	var Q float64
	h = m.G0
	a = h - 2304
	m.G0 = a
	if 33030144 <= uint32(a+256) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+256)) < 131073 {
		goto b
	}
	Fn8678(m, a+256)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto e
	}
	Q = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(Q) == 0 {
		goto c
	}
e:
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	Fn10157(m, a+240, a+48, 241168, 2957640)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+248))
	if s&4294967167 != 67 {
		goto f
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = u
g:
	x = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+248))
	if z&4294967167 != 67 {
		goto h
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = B
i:
	E = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+248))
	if G&4294967167 != 67 {
		goto j
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = I
d:
	f = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 4687527031976493056
	L = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4687527856610213888
	O = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 4687528681243934720
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = 4687532804412538880
	Fn10143(m, l0, 7, a+64)
	b = m.M
	m.G0 = a + 2304
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	v = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = w
	Fn9072(m, a+176, a+32)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
h:
	C = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = D
	Fn9072(m, a+176, a+16)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto i
j:
	J = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	Fn9072(m, a+176, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, p, d, q, r, s, t, u, v, w int32
	var c, x, y, z, e, A, B, C, D, E, f, F, G, H, I, J int64
	var g, h, i, K, L, N, O, P, Q, j, R, S, T, U, V, k int64
	var W, X, Y, Z float64
	l = m.G0
	b = l - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	d = p + l1
	W = *(*float64)(unsafe.Add(a, uint32(l4)))
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	Fn10157(m, b+224, b+144, 435984, 3747696)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(d)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = X
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	Fn9870(m, b+192, b+128, b+112, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if f == 1 {
		g = f
		goto f
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn9067(m, b+192, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l3))) = I
	J = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	g = J
f:
	if base.I32_wrap_i64(g) != 4 {
		goto g
	}
	h = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	Fn9085(m, b+176, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn9070(m, b+192, 0, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l3))) = Q
h:
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	if j != 1 {
		goto d
	}
	if x != 1 {
		goto d
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_lt(Z, W) != 0 {
		goto c
	}
e:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2304
	return
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	Y = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_add(Y, float64(1))
	goto h
d:
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	v = Fn10149(m, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto c
	}
	goto e
	goto e
}
func Fn7526(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, d, u, v, c, w, x, y, z, A, B int32
	var e, i, f, j, k, g, l, n, o, h, p, q, C, D, E, F int64
	var G, H int64
	var I, J, K float64
	r = m.G0
	b = r - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	d = Fn10114(m, 0, 3)
	a = m.M
	i = 4691248603958607872
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	Fn9329(m, b+224, b+112, b+96)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+224))
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + v
	j = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = I
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	k = 4691249016275468288
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	Fn9329(m, b+224, b+80, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+224))
	n = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = J
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	o = 4691250528103956480
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	p = 4689171214176878592
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	Fn9329(m, b+224, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+224))
	q = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = K
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = Fn10113(m, z+2789, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(A)
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == y {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2304
	return
a:
	return
f:
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto g
}
func Fn7620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 197224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2183568, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = Fn10113(m, A+763, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2873832, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+608)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, c, d, w, e, g, x, i, j, k, y, z int32
	var A, l, B, n, C int32
	var f, D, E, F, G, o, p, q, H, I, J, K, L, N, O, P int64
	var Q, R, S, T, U, V, W, X int64
	var Y, Z, r, s, aa, ab float64
	t = m.G0
	b = t - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+176)) < 131073 {
		goto c
	}
	Fn8678(m, b+176)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(l3)))
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if D == 7 {
		goto g
	}
	d = h
h:
	if d == 0 {
		e = h
		goto i
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = w
i:
	if e == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[61])))
	if int32(uint32(g)>>16) != e {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + x
	j = g & 65535
	k = j << 3
	E = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	Z = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = Z
j:
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn10157(m, b+144, b+80, 865624, 5908848)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(q+-1) {
		goto k
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+144))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto e
	}
f:
	n = c + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[62]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	ab = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ab
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto l
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2224
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(Y)
	goto h
d:
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	Fn9162(m, b+112, b+96, 482320, 5908776)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto j
e:
	l = c + l1
	J = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[64]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	aa = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = aa
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto m
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
k:
	if q == 0 {
		goto f
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	A = Fn10003(m, b+64)
	a = m.M
	if A == 0 {
		goto f
	}
	goto e
m:
	P = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto b
l:
	W = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto b
}
func Fn7714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 208168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2186808, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = Fn10113(m, A+1108, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2904864, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+672)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, d, e, c, s, f, t, u, v, g, w, x, y int32
	var z, A, B, C int32
	var h, i, j, D, E, F, G, H, I, J, K, L, k, N, l, n int64
	var O, P, Q, R, S, T, U, V, W, X, o int64
	var Y, Z, aa float64
	p = m.G0
	b = p - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	c = d + e
	Y = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = Y
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = d + s
	Z = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Z
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[68]))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	Fn10157(m, b+208, b+176, 127168, 5842608)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	Fn9876(m, b+192, b+160, b+144, b+128, b+112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	g = d + v
	aa = *(*float64)(unsafe.Add(a, uint32(g)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aa
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn10157(m, b+192, b+96, 127168, 5842680)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9876(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = Fn10113(m, z+7152, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(A)
	if y != 0 {
		goto d
	}
	Fn10017(m, 42, 96824)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9166(m, b+192, b+16, 220952, b, 5842968, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2288
	return
}
func Fn8201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, B, C, k, c, l, e, D, f, i, E, n, o, p, F int32
	var G, q, d, H, g, j, I, r, s, t, u, J, K int32
	var v, h, L, N, O, w, x, P, Q, R, S, T, U, y, V, W int64
	var X, Y, Z, aa int64
	var z, ab, ac float64
	A = m.G0
	b = A - 2224
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = base.I32_trunc_sat_f64_u(z)
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if h == 7 {
		goto f
	}
	e = k
g:
	if e == 0 {
		f = k
		goto h
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = D
h:
	if f == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[69])))
	if int32(uint32(i)>>16) != f {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + E
	o = i & 65535
	p = o << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = L
	ab = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = ab
i:
	w = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if base.I32_wrap_i64(h) == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = z
	q = 0
	if h == 7 {
		goto k
	}
	d = q
l:
	if d == 0 {
		g = q
		goto m
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	g = H
m:
	if g == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[70])))
	if int32(uint32(j)>>16) != g {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	I = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	r = c + I
	s = j & 65535
	t = 3
	u = s << (uint(t) % 32)
	ac = *(*float64)(unsafe.Add(a, uint32(b)+112))
	*(*float64)(unsafe.Add(a, uint32(r+u+j&65528)+8)) = ac
	*(*uint8)(unsafe.Add(a, uint32(r+s+u&524224))) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < uint32(t) {
		goto b
	}
	Fn10056(m, d)
	a = m.M
b:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.G0 = b + 2224
	return
a:
	return
f:
	e = l
	goto g
d:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	Fn9162(m, b+2208, b+96, 720504, 5478000)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto i
j:
	Fn10017(m, 42, 96824)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d = l
	goto l
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn9166(m, b+2208, b+16, 720872, b, 5478072, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8225(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, h, q, r, s, t, u, v, w int32
	var f, x, y, z, A, B, C, c, D, E, F, G, H, I, d, J int64
	var K, L, N, O, P, Q, R int64
	var e, i, g, j, k float64
	l = m.G0
	b = l - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+192)) < 131073 {
		goto d
	}
	Fn8678(m, b+192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	Fn10157(m, b+176, b+128, 97528, 2974128)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	h = Fn10129(m, b+112, 136568, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(h)
	if h == 0 {
		goto g
	}
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn10157(m, b+2240, b+96, 139872, 2974200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	c = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = e
	if 1 < uint64(c+-1) {
		goto h
	}
	i = float64(0)
	if base.F64_gt(e, i)|base.F64_lt(e, i) != 1 {
		goto c
	}
	g = e
	d = c
e:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	if 1 < uint64(d+-1) {
		goto i
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+160))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
f:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
g:
	m.G0 = b + 2256
	return
a:
	return
c:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	Fn10157(m, b+160, b+64, 139696, 2974272)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	t = Fn10129(m, b+48, 3120, 3)
	a = m.M
	g = base.F64_convert_i32_s(t)
	d = 2
	goto e
h:
	if c == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	r = Fn10003(m, b+80)
	a = m.M
	if r != 0 {
		g = e
		d = c
		goto e
	}
	goto c
b:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	Fn10157(m, b+144, b+16, 139696, 2974344)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	w = Fn10129(m, b, 3128, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(w)
	goto f
i:
	if d == 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	u = Fn10003(m, b+32)
	a = m.M
	if u != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn8292(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, u, g, e, h, f, c, i, v, w, x, y, z int32
	var A, B, C, j, D, E, k, F, G int32
	var d, H, I, l, J, K, L, n, o, N, O, P, Q, R, S, T int64
	var U, V, W, p, q int64
	var X, Y float64
	r = m.G0
	b = r - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	u = 0
	g = 1
	e = Fn10114(m, u, g)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	h = 2
	Fn9120(m, b+208, h)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*float64)(unsafe.Add(a, uint32(b)+208))
	c = f + base.I32_trunc_sat_f64_u(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	i = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	if i != 0 {
		goto c
	}
	v = Fn10115(m, 487104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(v)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	Fn9394(m, b+144, b+112, 2297904, b+96)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	o = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	P = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	Fn9304(m, b+144, b+80, b+64, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = Fn10113(m, z+4193, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(A)
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == y {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	Fn9166(m, b+224, b+32, 487128, b+16, 4347384, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = Fn9360(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(j)
	if j == 0 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn10157(m, b+144, b, 56584, 2297976)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+144))
	k = f + e
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = Y
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2288
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto d
f:
	Fn10017(m, 42, 96968)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 210432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2188176, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = Fn10113(m, A+1126, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2921208, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+752)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, p, e, q, r, s, t, d, u, v, w int32
	var x, y float64
	var f, z, c, A, B, C, D, E, g, F, G, H, h, i, I, J int64
	var K, L, j, k, N, O, P, Q, R, S, T, U int64
	l = m.G0
	b = l - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+304)) < 131073 {
		goto c
	}
	Fn8678(m, b+304)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	e = p + l1
	x = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = x
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	Fn10157(m, b+256, b+176, 6328, 2921496)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	A = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	Fn9870(m, b+240, b+160, b+144, b+128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = E
	g = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l4))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	s = Fn10129(m, b+112, 124480, 4)
	a = m.M
	if s != 0 {
		goto d
	}
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	t = Fn10129(m, b+96, 124488, 9)
	a = m.M
	if t == 0 {
		goto e
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if d < 6 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(y) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	i = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	Fn9293(m, b+288, b+80, b+64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	k = 4686476173738246144
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn9233(m, l4, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2352
	return
a:
	return
b:
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	goto f
g:
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto h
}
func Fn8506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, d, r, s, t, u int32
	var c, v, w, x, y, z, A, B, C, D, E, e, F, G, H, f int64
	var g, I, J, K, L, N, O, P, Q, R, S int64
	var T float64
	h = m.G0
	b = h - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	j = m.ExcPending
	if j != 0 {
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
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	Fn10157(m, b+288, b+192, 97528, 2973408)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	l = Fn10129(m, b+176, 244416, 15)
	a = m.M
	if l == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	Fn10157(m, b+272, b+160, 133880, 2973480)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	Fn10157(m, b+256, b+144, 97528, 2973552)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	p = Fn10129(m, b+128, 101888, 16)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(p)
c:
	m.G0 = b + 2352
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(l1)
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	d = q + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	T = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	F = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	Fn10157(m, b+256, b+112, 376, 2973624)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn8763(m, b+224, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	g = 4682056411872493568
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn9218(m, b+240, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, f, i, c, d, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F int32
	var G, H, n, I, J, K, o, p, L, N, O, P, Q, R, S, T int64
	var q, e, U, r, s int64
	var V, W, X float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	f = Fn10114(m, l1, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	i = 2
	Fn9120(m, b+224, i)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = c + base.I32_trunc_sat_f64_u(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 207800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9394(m, b+208, b+128, 2186376, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = Fn10113(m, A+1102, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9166(m, b+240, b+48, 6328, b+32, 2904504, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = c + f
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(k)
	l = c + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+656)))
	W = *(*float64)(unsafe.Add(a, uint32(l)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9881(m, b+160, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = X
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2304
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8728(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, k, h, l, r, s, t, u, v, w, n, x, y, o, d, c int64
	var z, A, B, C, D, E int64
	var F, a, G, H, I, J, K, L int32
	var N, O, P, e, i, p, q, j, g float64
	f = 0
	F = m.G0
	a = F - 320
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = f
	k = int64(*(*uint32)(unsafe.Add(b, uint32(l2)+8)))
	if k != f {
		l = k
		goto c
	}
	h = 0
	*(*int64)(unsafe.Add(b, uint32(l2)+8)) = h
	*(*int64)(unsafe.Add(b, uint32(l2))) = h
	l = h
c:
	r = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = s
	Fn8723(m, a+288, a+176)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = u
	Fn9188(m, a+304, a+160)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(b, uint32(a)+304))
	if base.I32_wrap_i64(l) != 0 {
		goto d
	}
	g = float64(1)
b:
	n = 1
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = n
	x = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = n
	Fn9145(m, l0, a+128, a+112)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = 1
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	z = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	D = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	E = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	Fn9478(m, a+192, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = a + 320
		return
	}
a:
	return
d:
	I = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if I != 1 {
		goto e
	}
	O = *(*float64)(unsafe.Add(b, uint32(l2)))
	e = O
f:
	i = float64(0)
	if base.F64_gt(e, i)|base.F64_lt(e, i) != 1 {
		g = i
		goto b
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		j = e
		goto g
	}
	p = float64(0)
	q = base.F64_trunc(e)
	if base.F64_eq(q, p) != 0 {
		g = p
		goto b
	}
	j = q
g:
	if base.F64_lt(j, float64(0)) == 0 {
		g = j
		goto b
	}
	g = float64(0)
	goto b
e:
	v = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = w
	Fn9062(m, a+304, a+144)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(b, uint32(a)+304))
	e = P
	goto f
}
func Fn8741(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, j, k, e, l, n, o, c, p, q, f, r, s, g, t, u int64
	var v, w, h, i, x, y int64
	var z, a, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q float64
	d = 0
	z = m.G0
	a = z - 256
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	j = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = k
	Fn8723(m, a+224, a+144)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(a)+232))
	if B != 72 {
		goto c
	}
	C = *(*int32)(unsafe.Add(b, _consts[0]))
	P = *(*float64)(unsafe.Add(b, uint32(a)+224))
	D = *(*int32)(unsafe.Add(b, uint32(C+base.I32_trunc_sat_f64_u(P))+12))
	if D != 0 {
		goto c
	}
	Fn9435(m, a+192, 72)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9364(m)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = base.F64_convert_i32_u(F)
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	l = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = o
	H = Fn10151(m, a+128, a+112)
	b = m.M
	switch H {
	case 0, 2:
		goto c
	default:
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	p = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	Fn9192(m, l0, a+16, a)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = a + 256
	return
a:
	return
c:
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	r = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	g = 4676980516442865664
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	Fn9290(m, a+208, a+96, a+80)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(a)+216))
	if K != 6 {
		goto d
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	Fn9881(m, a+240, a+48, a+32)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = i
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(b, uint32(l0))) = i
	goto b
d:
	N = *(*int32)(unsafe.Add(b, uint32(a)+232))
	if N != 0 {
		goto e
	}
	Q = *(*float64)(unsafe.Add(b, uint32(a)+224))
	if base.I32_trunc_sat_f64_u(Q) == 0 {
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(b, uint32(l0))) = 4676836480419627008
		goto b
	}
e:
	x = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	Fn9318(m, l0, a+64)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, h, i, j, s, t, u, v, w, x, y, z, k, l, A int64
	var B, C, D, E, F, G, H, I, J, K, L, N, O int64
	var P, b, Q, R, n, c, o, S, T, U, d, e, p, q, r, V int32
	var W, X int32
	var Y float64
	f = 0
	P = m.G0
	b = P - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q != 6 {
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(Y) != 87864 {
		goto b
	}
	g = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	h = 4680774381314506752
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9511(m, l0, b+48, b+32, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	m.G0 = b + 336
	return
b:
	n = 0
	c = Fn10106(m, n, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	o = b + 320
	Fn10120(m, o, c, b+208)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	Fn10120(m, o, c, b+192)
	a = m.M
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = 7
	U = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	d = Fn10049(m, U, T)
	a = m.M
	e = S + d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(e))) = 281474976972800
	p = d + 16
	q = 2147483647
	if uint32(p) < uint32(q) {
		goto d
	}
	r = q
e:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 7
	k = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(d)
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	Fn9303(m, b+288, b+176, b+160, 132808088)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	Fn9306(m, b+224, b+144, b+128)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn9894(m, l0, b+112, b+96, b+80, b+64)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto c
	}
a:
	return
d:
	r = p
	goto e
}
func Fn8883(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, b, aa, ab, B, s, C, i, D, E, n, F, ac, e, j, ad int32
	var ae, af, t, ag, G, u, o, ah, ai, H, aj, ak, al, am, I, J int32
	var v, p, an, ao, ap, K, aq, f, k, ar, as, at, w, au, L, x int32
	var q, av, aw, N, ax, ay, az, aA, l, O, r, P, y, Q, R, S int32
	var aB int32
	var aC, aD, g, z, T, U, c, aE, d, h, V float64
	var aF, aG, W, A, aH, aI, X, aJ, aK, aL, aM, Y, aN, aO int64
	_, _, _, _, _, _ = ae, aj, am, as, ax, aA
	Z = m.G0
	b = Z - 32
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aa != 1 {
		goto i
	}
	aC = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = aC
j:
	z = float64(0)
	if base.F64_gt(g, z)|base.F64_lt(g, z) != 1 {
		c = z
		goto a
	}
	if base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto k
	}
	c = g
a:
	W = base.I64_reinterpret_f64(c)
	A = W & 9223372036854775807
	B = base.B2i32(W < 0)
	if base.B2i32(uint64(A+-1) < 4503599627370495)&B|base.B2i32(A == 9218868437227405312)|base.B2i32(uint64(A+-4503599627370496) < 9214364837600034816)&B == 1 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = s + base.I32_trunc_sat_f64_u(aE)
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	if i != 0 {
		goto m
	}
	V = float64(0)
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 32
	return
i:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn9062(m, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		aD = *(*float64)(unsafe.Add(a, uint32(b)+16))
		g = aD
		goto j
	}
o:
	return
k:
	T = float64(0)
	U = base.F64_trunc(g)
	if base.F64_eq(U, T) != 0 {
		c = T
		goto a
	}
	c = U
	goto a
l:
	Fn10017(m, 45, 46552)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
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
	F = 195
	ac = m.G0
	e = ac - 32
	m.G0 = e
	j = n
d:
	ad = *(*int32)(unsafe.Add(a, _consts[75]))
	if ad != 0 {
		goto r
	}
	Fn10023(m)
	a = m.M
	goto d
c:
	if base.F64_lt(h, float64(0)) != 0 {
		goto s
	}
	D = 2147483647
t:
	if base.F64_ne(h, h) != 0 {
		goto u
	}
	E = D
v:
	n = E
	goto p
s:
	D = -2147483648
	goto t
u:
	E = 0
	goto v
b:
	if base.F64_gt(c, float64(0)) == 0 {
		goto w
	}
	O = 4
	r = 0
x:
	if i == 0 {
		goto y
	}
	base.MemoryCopy(m, s+l+O+r*i, C+O, i)
y:
	P = r + 1
	if P < r {
		goto z
	}
	y = P
A:
	if base.F64_gt(c, base.F64_convert_i32_s(y)) != 0 {
		r = y
		goto x
	}
w:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto e
	}
	S = base.I32_trunc_sat_f64_s(d)
B:
	*(*int32)(unsafe.Add(a, uint32(s+l))) = S
	V = base.F64_convert_i32_u(l)
	goto n
q:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[76]))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[9]))))
	v = I * 12
	p = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	an = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	if uint32(an) <= uint32(p) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10]))) = p + J
	ao = *(*int32)(unsafe.Add(a, _consts[12]))
	ap = 195
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(p)>>4)))) = uint8(ap)
	l = p
	goto b
D:
	l = H
	goto b
E:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = ak
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	aK = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(aK) >> 20)
	al = *(*int32)(unsafe.Add(a, _consts[79]))
	am = Fn9991(m, al, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = e + 32
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10]))) = o + G
	ai = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(o)>>4)))) = uint8(F)
	H = o
	goto f
r:
	ae = 0
	aH = *(*int64)(unsafe.Add(a, _consts[80]))
	aI = *(*int64)(unsafe.Add(a, _consts[81]))
	X = aH + aI
	aJ = Fn10050(m)
	a = m.M
	if X < aJ {
		goto G
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn10051(m, X)
	a = m.M
G:
	if !(uint32(j) < 8193) {
		af = Fn10052(m, j, F)
		a = m.M
		H = af
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[76]))))
	ag = Fn10048(m, t)
	a = m.M
	if ag == 0 {
		goto E
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[9]))))
	u = t * 12
	o = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	ah = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
	if uint32(ah) <= uint32(o) {
		j = G
		goto d
	}
	goto F
C:
	K = 195
	aq = m.G0
	f = aq - 32
	m.G0 = f
	k = J
g:
	ar = *(*int32)(unsafe.Add(a, _consts[75]))
	if ar != 0 {
		goto H
	}
	Fn10023(m)
	a = m.M
	goto g
I:
	l = N
	goto b
J:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = ay
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	aO = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(aO) >> 20)
	az = *(*int32)(unsafe.Add(a, _consts[79]))
	aA = Fn9991(m, az, 33555012, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = f + 32
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10]))) = q + L
	aw = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(q)>>4)))) = uint8(K)
	N = q
	goto h
H:
	as = 0
	aL = *(*int64)(unsafe.Add(a, _consts[80]))
	aM = *(*int64)(unsafe.Add(a, _consts[81]))
	Y = aL + aM
	aN = Fn10050(m)
	a = m.M
	if Y < aN {
		goto L
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn10051(m, Y)
	a = m.M
L:
	if !(uint32(k) < 8193) {
		at = Fn10052(m, k, K)
		a = m.M
		N = at
		goto h
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[76]))))
	au = Fn10048(m, w)
	a = m.M
	if au == 0 {
		goto J
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[9]))))
	x = w * 12
	q = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	av = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	if uint32(av) <= uint32(q) {
		k = L
		goto g
	}
	goto K
z:
	y = 2147483647
	goto A
e:
	if base.F64_lt(d, float64(0)) != 0 {
		goto M
	}
	Q = 2147483647
N:
	if base.F64_ne(d, d) != 0 {
		goto O
	}
	R = Q
P:
	S = R
	goto B
M:
	Q = -2147483648
	goto N
O:
	R = 0
	goto P
}
func Fn8929(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = Fn10151(m, b+80, b+64)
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
	N = *(*int32)(unsafe.Add(a, _consts[0]))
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
	t = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn8923(m, b+112, b+16, b)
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
	Fn9290(m, b+128, b+48, b+32)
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
func Fn8930(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, b, f, e, z, A, B, g, C, D, E, F, h, i, G int32
	var H int32
	var j, k, c, l, n, o, p, q, r, s, d, t, I, J, u, v int64
	var K, L, N, O, P, Q, R, w int64
	var S, T float64
	x = 0
	j = 0
	y = m.G0
	b = y - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = f + base.I32_trunc_sat_f64_u(S)
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z == x {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if A != 0 {
		goto f
	}
e:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
a:
	n = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	p = 4663002425118949376
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn9303(m, b+160, b+80, b+64, 1607383141)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if r == 0 {
		goto d
	}
	if r != 7 {
		goto g
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto d
	}
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if D == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if E != 0 {
		goto i
	}
h:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
b:
	I = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	i = 0
	G = Fn10106(m, i, i)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(G)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	Fn9894(m, b+144, b+48, b+32, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
d:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 192
	return
f:
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(f+B)))
	if c == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		g = b + 144
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
c:
	return
i:
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(f+F)))
	if d == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		h = b + 144
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
}
func Fn8931(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, T, e, U, w, V float64
	var f, x, y, W, X, z, Y, Z, aa, d, A, B, C, g, ab int64
	var ac, b, D, k, ad, ae, E, af, F, ag, ah, h, ai, G, c, aj int32
	var H, I, ak, J, K, al, am, an, L, ao, ap, l, aq, ar, as, n int32
	var at, au, N, av, aw, ax, o, i, ay, O, p, q, r, az, aA, aB int32
	var j, s, P, Q, aC, t, u, R, S, aD, aE int32
	v = float64(0)
	f = 0
	ac = m.G0
	b = ac - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	D = b + 176
	k = Fn10106(m, 0, 4)
	a = m.M
	T = *(*float64)(unsafe.Add(a, uint32(b+80)))
	if base.F64_eq(T, v) != 0 {
		e = v
		goto e
	}
	ad = Fn10106(m, 0, 4)
	a = m.M
	e = base.F64_convert_i32_u(ad)
e:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	E = Fn10049(m, ae, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_convert_i32_u(E)
	if -1 < k {
		F = k
		goto f
	}
	af = Fn10005(m, base.F64_convert_i32_u(k))
	a = m.M
	F = af
f:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	h = ah + E
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if base.F64_gt(e, float64(-2.147483649e+09)) == ag {
		goto b
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto b
	}
	G = base.I32_trunc_sat_f64_s(e)
g:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = y
	U = *(*float64)(unsafe.Add(a, uint32(b)+176))
	c = base.I32_trunc_sat_f64_u(U)
	if c == 0 {
		goto a
	}
	aj = 0
	H = *(*int32)(unsafe.Add(a, _consts[75]))
	if H == aj {
		goto a
	}
	I = int32(uint32(c) >> 4)
	if uint32(c) < uint32(H) {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, _consts[83]))
	J = int32(uint32(c) >> 5)
	K = ak + J&134217472 + J&224
	W = *(*int64)(unsafe.Add(a, uint32(K)))
	X = *(*int64)(unsafe.Add(a, uint32(K)+16))
	if W&(int64(1)<<(uint(base.I64_extend_i32_u(I))%64))&(X^-1) == 0 {
		goto i
	}
h:
	al = *(*int32)(unsafe.Add(a, _consts[84]))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(c)>>9)))) = uint8(am)
i:
	an = *(*int32)(unsafe.Add(a, _consts[12]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(an+I))))
	if L == 11 {
		goto a
	}
	if L == 246 {
		goto a
	}
	ao = 11
	ap = *(*int32)(unsafe.Add(a, _consts[85]))
	l = int32(uint32(c) >> 13)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+l))))
	switch aq + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
a:
	w = base.F64_convert_i32_u(c)
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = o + base.I32_trunc_sat_f64_u(V)
	ay = *(*int32)(unsafe.Add(a, uint32(i)+20))
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	p = O
	q = ay
	r = O
l:
	if p != r {
		goto m
	}
	j = q
	s = p
n:
	P = o + s
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q <= j {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	t = o + (aC + j<<3)
	u = j
p:
	d = *(*int64)(unsafe.Add(a, uint32(t)))
	if d != -1 {
		goto q
	}
	R = u + 1
	if Q != R {
		t = t + 8
		u = R
		goto p
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 11
	*(*float64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 192
	return
b:
	ai = Fn10005(m, e)
	a = m.M
	G = ai
	goto g
c:
	ax = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(c)>>4)))) = uint8(ao)
	goto a
k:
	if c&8191 != 0 {
		goto a
	}
	goto c
j:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[86]))
	n = as + l*12
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if at&8 == ar {
		N = l
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	N = au
r:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	aw = base.I32_rem_u_s(c-N<<13, av)
	if aw == 0 {
		goto c
	}
	goto a
m:
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_s(r)
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	az = Fn8894(m, b+64, b+48, q)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		aB = *(*int32)(unsafe.Add(a, uint32(i)))
		j = az
		s = aB
		goto n
	}
s:
	return
q:
	if 18444492273895866367 < uint64(d) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = w
	C = 11
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	ab = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	Fn8823(m, b+160, b+32, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	p = aE
	q = u + 1
	r = s
	goto l
t:
	if d&4398046511104 != 0 {
		S = b + 176
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto d
}
func Fn9072(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, q, r, f, g, s, t, h, i, u, v, j, k, l, n int64
	var w, x, y, z, A, B, C int64
	var D, b, c, E, o, F, G, H, I, J int32
	var p float64
	d = 0
	D = m.G0
	b = D - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = base.I32_wrap_i64(e)
	if c&-129 != 67 {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
a:
	m.G0 = b + 192
	return
d:
	if c == 0 {
		goto e
	}
	if c != 5 {
		goto f
	}
	Fn10017(m, 42, 488)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = base.I32_trunc_sat_f64_u(p)
	if e&4294967295 != 7 {
		goto c
	}
	if o != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4647925921678884864
	goto a
b:
	return
c:
	switch c + -1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	default:
	}
	if c == 36 {
		goto k
	}
i:
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	n = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	Fn9293(m, b+160, b+32, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if y&4294967167 != 67 {
		goto l
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	goto a
j:
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	k = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	Fn9088(m, l0, p, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
g:
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	i = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	Fn9422(m, l0, b+96, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
h:
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	F = Fn10151(m, b+64, b+48)
	a = m.M
	switch F {
	case 0, 2:
		goto m
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4648137027911417856
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4648207396655595520
	goto a
l:
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn9072(m, l0, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn9163(m, l0, b+16, b, l3)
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
	C = *(*int32)(unsafe.Add(a, _consts[87]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[88]))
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
	af = *(*int32)(unsafe.Add(a, _consts[88]))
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
func Fn9234(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aD, o, R, S, p, q, c, r, b, i, T, U, aE, d, j, aF int32
	var aG, aH, B, aI, V, C, s, aJ, aK, W, aL, aM, aN, aO, X, Y int32
	var D, t, aP, aQ, aR, Z, aS, e, k, aT, aU, aV, E, aW, aa, F int32
	var u, aX, aY, ab, aZ, a0, a1, a2, v, ac, ad, ae, af, ag, a3, f int32
	var l, a4, a5, a6, G, a7, ah, H, w, a8, a9, ai, ba, bb, bc, bd int32
	var aj, ak, I, x, be, bf, bg, al, bh, g, n, bi, bj, bk, J, bl int32
	var am, K, y, bm, bn, an, bo, bp, bq, br, h, ao, L, N, O, ap int32
	var bs, aq, ar, as, P, Q, at, bt, au, av, z int32
	var aw, ax, bu, bv, ay, bw, bx, by, bz, az, bA, bB, bC, bD, aA, bE int64
	var bF, bG, bH, aB, bI, bJ, aC, A int64
	var bK, bL float64
	_, _, _, _, _, _, _, _, _, _, _, _ = aG, aL, aO, aU, aZ, a2, a5, ba, bd, bj, bo, br
	aD = m.G0
	o = aD - 16
	m.G0 = o
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bK = *(*float64)(unsafe.Add(a, uint32(l2)))
	bL = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = base.I32_trunc_sat_f64_u(bL)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = R
	S = base.I32_trunc_sat_f64_u(bK)
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	q = p + S
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	r = p + R
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	i = c + b
	if ax != 195 {
		goto e
	}
	if aw != 195 {
		goto e
	}
	T = i + 4
	if uint32(T) < 8193 {
		goto n
	}
	U = 195
	aE = m.G0
	d = aE - 32
	m.G0 = d
	j = T
f:
	aF = *(*int32)(unsafe.Add(a, _consts[75]))
	if aF != 0 {
		goto o
	}
	Fn10023(m)
	a = m.M
	goto f
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(z)
	m.G0 = o + 16
	return
e:
	ae = i << 1
	af = ae + 4
	if uint32(af) < 8193 {
		goto p
	}
	ag = 67
	a3 = m.G0
	f = a3 - 32
	m.G0 = f
	l = af
g:
	a4 = *(*int32)(unsafe.Add(a, _consts[75]))
	if a4 != 0 {
		goto q
	}
	Fn10023(m)
	a = m.M
	goto g
b:
	ac = p + v
	*(*int32)(unsafe.Add(a, uint32(ac))) = i
	ad = ac + 4
	if b == 0 {
		goto r
	}
	base.MemoryCopy(m, ad, r+4, b)
r:
	if c == 0 {
		goto s
	}
	base.MemoryCopy(m, ad+b, q+4, c)
s:
	A = 195
	z = v
	goto a
n:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+11)>>3))+uint32(_consts[76]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[9]))))
	D = X * 12
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[10])))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[11])))
	if uint32(aP) <= uint32(t) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[10]))) = t + Y
	aQ = *(*int32)(unsafe.Add(a, _consts[12]))
	aR = 195
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(t)>>4)))) = uint8(aR)
	v = t
	goto b
u:
	v = W
	goto b
v:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aM
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	bx = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(bx) >> 20)
	aN = *(*int32)(unsafe.Add(a, _consts[79]))
	aO = Fn9991(m, aN, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10]))) = s + V
	aK = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(s)>>4)))) = uint8(U)
	W = s
	goto h
o:
	aG = 0
	bu = *(*int64)(unsafe.Add(a, _consts[80]))
	bv = *(*int64)(unsafe.Add(a, _consts[81]))
	ay = bu + bv
	bw = Fn10050(m)
	a = m.M
	if ay < bw {
		goto x
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn10051(m, ay)
	a = m.M
x:
	if !(uint32(j) < 8193) {
		aH = Fn10052(m, j, U)
		a = m.M
		W = aH
		goto h
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[76]))))
	aI = Fn10048(m, B)
	a = m.M
	if aI == 0 {
		goto v
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[9]))))
	C = B * 12
	s = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[11])))
	if uint32(aJ) <= uint32(s) {
		j = V
		goto f
	}
	goto w
t:
	Z = 195
	aS = m.G0
	e = aS - 32
	m.G0 = e
	k = Y
i:
	aT = *(*int32)(unsafe.Add(a, _consts[75]))
	if aT != 0 {
		goto y
	}
	Fn10023(m)
	a = m.M
	goto i
z:
	v = ab
	goto b
A:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = a0
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	bB = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bB) >> 20)
	a1 = *(*int32)(unsafe.Add(a, _consts[79]))
	a2 = Fn9991(m, a1, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = e + 32
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[10]))) = u + aa
	aY = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(u)>>4)))) = uint8(Z)
	ab = u
	goto j
y:
	aU = 0
	by = *(*int64)(unsafe.Add(a, _consts[80]))
	bz = *(*int64)(unsafe.Add(a, _consts[81]))
	az = by + bz
	bA = Fn10050(m)
	a = m.M
	if az < bA {
		goto C
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn10051(m, az)
	a = m.M
C:
	if !(uint32(k) < 8193) {
		aV = Fn10052(m, k, Z)
		a = m.M
		ab = aV
		goto j
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[76]))))
	aW = Fn10048(m, E)
	a = m.M
	if aW == 0 {
		goto A
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[9]))))
	F = E * 12
	u = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[10])))
	aX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[11])))
	if uint32(aX) <= uint32(u) {
		k = aa
		goto i
	}
	goto B
c:
	ao = p + h
	*(*int32)(unsafe.Add(a, uint32(ao))) = i
	L = ao + 4
	if ax != 195 {
		goto D
	}
	if b == 0 {
		goto d
	}
	N = L
	O = r + 4
	ap = b
E:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(bs)
	aq = ap + -1
	if aq != 0 {
		N = N + 2
		O = O + 1
		ap = aq
		goto E
	}
d:
	as = L + b<<1
	if aw != 195 {
		goto F
	}
	aC = 67
	if c == 0 {
		A = aC
		z = h
		goto a
	}
	P = q + 4
	Q = as
	at = c
G:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(bt)
	au = at + -1
	if au != 0 {
		P = P + 1
		Q = Q + 2
		at = au
		goto G
	}
	A = aC
	z = h
	goto a
p:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae+11)>>3))+uint32(_consts[76]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[9]))))
	I = aj * 12
	x = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[10])))
	be = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[11])))
	if uint32(be) <= uint32(x) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[10]))) = x + ak
	bf = *(*int32)(unsafe.Add(a, _consts[12]))
	bg = 67
	*(*uint8)(unsafe.Add(a, uint32(bf+int32(uint32(x)>>4)))) = uint8(bg)
	h = x
	goto c
I:
	h = ai
	goto c
J:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bb
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	bF = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bF) >> 20)
	bc = *(*int32)(unsafe.Add(a, _consts[79]))
	bd = Fn9991(m, bc, 33555012, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = f + 32
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[10]))) = w + ah
	a9 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(w)>>4)))) = uint8(ag)
	ai = w
	goto k
q:
	a5 = 0
	bC = *(*int64)(unsafe.Add(a, _consts[80]))
	bD = *(*int64)(unsafe.Add(a, _consts[81]))
	aA = bC + bD
	bE = Fn10050(m)
	a = m.M
	if aA < bE {
		goto L
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn10051(m, aA)
	a = m.M
L:
	if !(uint32(l) < 8193) {
		a6 = Fn10052(m, l, ag)
		a = m.M
		ai = a6
		goto k
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[76]))))
	a7 = Fn10048(m, G)
	a = m.M
	if a7 == 0 {
		goto J
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[9]))))
	H = G * 12
	w = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[10])))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[11])))
	if uint32(a8) <= uint32(w) {
		l = ah
		goto g
	}
	goto K
H:
	al = 67
	bh = m.G0
	g = bh - 32
	m.G0 = g
	n = ak
l:
	bi = *(*int32)(unsafe.Add(a, _consts[75]))
	if bi != 0 {
		goto M
	}
	Fn10023(m)
	a = m.M
	goto l
N:
	h = an
	goto c
O:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bp
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	bJ = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bJ) >> 20)
	bq = *(*int32)(unsafe.Add(a, _consts[79]))
	br = Fn9991(m, bq, 33555012, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = g + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[10]))) = y + am
	bn = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(y)>>4)))) = uint8(al)
	an = y
	goto m
M:
	bj = 0
	bG = *(*int64)(unsafe.Add(a, _consts[80]))
	bH = *(*int64)(unsafe.Add(a, _consts[81]))
	aB = bG + bH
	bI = Fn10050(m)
	a = m.M
	if aB < bI {
		goto Q
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn10051(m, aB)
	a = m.M
Q:
	if !(uint32(n) < 8193) {
		bk = Fn10052(m, n, al)
		a = m.M
		an = bk
		goto m
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[76]))))
	bl = Fn10048(m, J)
	a = m.M
	if bl == 0 {
		goto O
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[9]))))
	K = J * 12
	y = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[10])))
	bm = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[11])))
	if uint32(bm) <= uint32(y) {
		n = am
		goto l
	}
	goto P
D:
	ar = b << 1
	if ar == 0 {
		goto d
	}
	base.MemoryCopy(m, L, r+4, ar)
	goto d
F:
	av = c << 1
	if av == 0 {
		goto R
	}
	base.MemoryCopy(m, as, q+4, av)
R:
	A = 67
	z = h
	goto a
}
func Fn9237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var k, a, l, n, o, p, q, r, s, t, u int32
	var c, v, w, x, y, d, e, z, A, f, g, B, C, D, E, F int64
	var G, H, I, J, K, L, N, O, P, Q, h, i, R, S, T, U int64
	var j int64
	var V float64
	k = m.G0
	a = k - 336
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	v = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = w
	l = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if l != 5 {
		goto c
	}
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = y
	Fn9238(m, a+304, a+192)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+312))
	if o != 0 {
		goto b
	}
	V = *(*float64)(unsafe.Add(b, uint32(a)+304))
	if base.I32_trunc_sat_f64_u(V) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = 0
d:
	D = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = E
c:
	F = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = G
	Fn9295(m, a+288, a+112)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if s == 4 {
		goto e
	}
	H = int64(*(*uint32)(unsafe.Add(b, uint32(a)+328)))
	if H != 4 {
		goto f
	}
e:
	I = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = L
	Fn9070(m, a+272, 0, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
g:
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h
	i = 4645181540655955968
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = i
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = h
	T = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a))) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = U
	Fn9136(m, a+208, a+32, a+16, a, 2)
	b = m.M
	u = m.ExcPending
	if u == 0 {
		j = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(b, uint32(l0))) = j
		m.G0 = a + 336
		return
	}
a:
	return
b:
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	e = 4672772685443366912
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	z = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = A
	Fn9233(m, a+272, a+176, a+160)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	g = 4672774884466622464
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	B = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	Fn9233(m, a+288, a+144, a+128)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
f:
	N = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Q
	Fn10147(m, a+272, a+96, a+80)
	b = m.M
	goto g
}
func Fn9340(m *base.Module) int32 {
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
	t = *(*int32)(unsafe.Add(b, _consts[89]))
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[89])) = 1
	e = 4680766134977298432
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	Fn9295(m, a+384, a+208)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	h = 4679185037256556544
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = h
	i = 4680783727163342848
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
	Fn9136(m, a+320, a+192, a+176, a+160, 10)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 4680782627651715072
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
	F = *(*int64)(unsafe.Add(b, _consts[90]))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = F
	G = *(*int64)(unsafe.Add(b, _consts[91]))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = G
	Fn9341(m, a+320, a+144, a+128, a+112, a+96, 3)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 4679187236279812096
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = o
	p = 4680783177407528960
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
	Fn9136(m, a+320, a+80, a+64, a+48, 10)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 4645322278144311296
	y = Fn9342(m)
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
	Fn9136(m, a+320, a+32, a+16, a, 0)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = a + 400
	return 87744
a:
	return 0
}
func Fn9376(m *base.Module) int32 {
	b := m.M
	var t, a, u, v, w, x, y, z, A, B int32
	var c, d, e, f, g, h, i, C, D, j, k, l, n, E, F, o int64
	var p, q, r, G, H, s, I, J, K, L, N int64
	t = m.G0
	a = t - 384
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	u = *(*int32)(unsafe.Add(b, _consts[92]))
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[92])) = 1
	d = 4680775480826134528
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	Fn9295(m, a+368, a+192)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	g = 4679265851361198080
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = g
	h = 4681260915209797632
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = i
	C = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = D
	Fn9136(m, a+304, a+176, a+160, a+144, 10)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 4679266950872825856
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = k
	l = 4681261464965611520
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = l
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = n
	E = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = F
	Fn9136(m, a+304, a+128, a+112, a+96, 10)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = 4678523131256635392
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = p
	q = 4681280156663283712
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = q
	r = 6
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	G = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = H
	Fn9136(m, a+304, a+80, a+64, a+48, 10)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = 4645322278144311296
	z = Fn9377(m)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = base.F64_convert_i32_u(z)
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	I = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = N
	Fn9136(m, a+304, a+32, a+16, a, 0)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = a + 384
	return 87880
a:
	return 0
}
func Fn9384(m *base.Module) int32 {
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
	t = *(*int32)(unsafe.Add(b, _consts[93]))
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[93])) = 1
	e = 4680777679849390080
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	Fn9295(m, a+384, a+208)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	h = 4679187236279812096
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = h
	i = 4681284004953980928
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
	Fn9136(m, a+320, a+192, a+176, a+160, 10)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 4681283455198167040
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
	F = *(*int64)(unsafe.Add(b, _consts[90]))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = F
	G = *(*int64)(unsafe.Add(b, _consts[91]))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = G
	Fn9341(m, a+320, a+144, a+128, a+112, a+96, 3)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 4679271348919336960
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = o
	p = 4681284554709794816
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
	Fn9136(m, a+320, a+80, a+64, a+48, 10)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 4645322278144311296
	y = Fn9385(m)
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
	Fn9136(m, a+320, a+32, a+16, a, 0)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = a + 400
	return 87912
a:
	return 0
}
func Fn9405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, x, y, z, A, B, h, n, o, p, C, e, i, q, D, E int64
	var r, s, F, G, H, I, J, K int64
	var L, b, N, O, P, Q, R, S, T, U, V, W, X, j, t, Y int32
	var u, c, d, f, g, k, v, w, Z, aa float64
	l = 0
	L = m.G0
	b = L - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N != 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O != 0 {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	Q = Fn10049(m, P, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 5
	u = base.F64_convert_i32_u(Q)
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	f = u
	e = 0
	g = float64(0)
b:
	k = f
	i = e<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
e:
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(V+base.I32_trunc_sat_f64_u(k)))) = i
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(q+-1) {
		goto h
	}
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto c
	}
a:
	m.G0 = b + 144
	return
f:
	Fn10017(m, 42, 2984)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if x&4294967167 != 67 {
		goto i
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
j:
	c = *(*float64)(unsafe.Add(a, uint32(b)+128))
	h = *(*int64)(unsafe.Add(a, uint32(b)+136))
	S = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	T = Fn10049(m, S, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 5
	d = base.F64_convert_i32_u(T)
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	n = h + -1
	if 3 < uint64(n) {
		f = d
		e = h
		g = c
		goto b
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
		f = d
		e = h
		g = c
		goto b
	case 3:
		goto k
	}
	o = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(o) {
		goto l
	}
	p = o
m:
	k = d
	i = p
	goto e
i:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	Fn9072(m, b+128, b+80)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto j
	}
d:
	return
k:
	if base.F64_ge(c, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		f = d
		e = 4
		g = c
		goto b
	}
n:
	C = Fn9997(m, c)
	a = m.M
	k = d
	i = C
	goto e
l:
	p = 9221120237041090560
	goto m
c:
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(Z) == 87888 {
		goto a
	}
	r = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9303(m, b+128, b+48, b+32, 132808088)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if j&-129 == 67 {
		goto a
	}
	if j < 6 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+128))
	t = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aa) != t) == t {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9306(m, b+96, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	goto a
h:
	if q == 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	W = Fn10003(m, b+64)
	a = m.M
	if W == 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9547(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aq, b, u, ar, as, j, at, I, k, J, K, L, au, d, f, av int32
	var aw, ax, v, ay, N, w, l, az, aA, O, aB, aC, aD, aE, P, Q int32
	var x, n, aF, aG, aH, R, aI, e, g, aJ, aK, aL, y, aM, S, z int32
	var o, aN, aO, T, aP, aQ, aR, aS, p, U, V, A, B, W, aT, X int32
	var aU, aV, q, C, h, Y, Z, D, E, c, aa, i, ab, ac, ad, aW int32
	var F, r, ae, aX, af, ag, G, s, aY, aZ, a0, a1, t, ah, ai, aj int32
	var ak, al int32
	var a2, am, an, a3, H, a4 float64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, ao, be, bf, bg, bh, ap, bi int64
	var bj, bk, bl int64
	_, _, _, _, _, _ = aw, aB, aE, aK, aP, aS
	aq = m.G0
	b = aq - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u == 7 {
		goto l
	}
	if u == 67 {
		goto m
	}
	if u != 0 {
		goto e
	}
	Fn10017(m, 42, 59200)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = base.I32_trunc_sat_f64_u(H)
	h = *(*int32)(unsafe.Add(a, uint32(q+C)))
	if 1 <= h {
		goto n
	}
	i = 0
f:
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)))
	ac = base.I32_trunc_sat_f64_u(a4)
	ad = ab + ac
	if i != 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if h == aW {
		al = ac
		goto p
	}
o:
	F = h - i
	r = F << 1
	ae = r + 6
	if uint32(ae) < 8193 {
		goto q
	}
	aX = Fn10019(m, ae, 67)
	a = m.M
	t = aX
g:
	ah = ab + t
	if r == 0 {
		goto r
	}
	ai = 4
	base.MemoryCopy(m, ah+ai, ad+i<<1+ai, r)
r:
	aj = 0
	if aj < F {
		goto s
	}
	ak = aj
t:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ak
	al = t
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(al)
	m.G0 = b + 48
	return
u:
	Fn10017(m, 42, 59200)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	q = aU
	H = a3
	goto c
e:
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a5&4294967167 != 67 {
		goto v
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
w:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bb
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if at != 195 {
		q = j
		H = am
		goto c
	}
	I = j + base.I32_trunc_sat_f64_u(am)
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	J = k << 1
	K = J + 6
	if uint32(K) < 8193 {
		goto x
	}
	L = 67
	au = m.G0
	d = au - 32
	m.G0 = d
	f = K
h:
	av = *(*int32)(unsafe.Add(a, _consts[75]))
	if av != 0 {
		goto y
	}
	Fn10023(m)
	a = m.M
	goto h
l:
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(a2) == 0 {
		goto u
	}
	goto e
b:
	return
v:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	Fn9072(m, b+32, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto w
d:
	U = j + p
	*(*int32)(unsafe.Add(a, uint32(U))) = k
	if k == 0 {
		goto z
	}
	V = 4
	A = U + V
	B = I + V
	W = k
A:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(aT)
	X = W + -1
	if X != 0 {
		A = A + 2
		B = B + 1
		W = X
		goto A
	}
z:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	an = base.F64_convert_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(l1))) = an
	q = j
	H = an
	goto c
x:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+13)>>3))+uint32(_consts[76]))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[9]))))
	x = P * 12
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	if uint32(aF) <= uint32(n) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10]))) = n + Q
	aG = *(*int32)(unsafe.Add(a, _consts[12]))
	aH = 67
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(n)>>4)))) = uint8(aH)
	p = n
	goto d
C:
	p = O
	goto d
D:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aC
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	bf = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(bf) >> 20)
	aD = *(*int32)(unsafe.Add(a, _consts[79]))
	aE = Fn9991(m, aD, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = d + 32
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10]))) = l + N
	aA = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(l)>>4)))) = uint8(L)
	O = l
	goto i
y:
	aw = 0
	bc = *(*int64)(unsafe.Add(a, _consts[80]))
	bd = *(*int64)(unsafe.Add(a, _consts[81]))
	ao = bc + bd
	be = Fn10050(m)
	a = m.M
	if ao < be {
		goto F
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn10051(m, ao)
	a = m.M
F:
	if !(uint32(f) < 8193) {
		ax = Fn10052(m, f, L)
		a = m.M
		O = ax
		goto i
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[76]))))
	ay = Fn10048(m, v)
	a = m.M
	if ay == 0 {
		goto D
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[9]))))
	w = v * 12
	l = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[11])))
	if uint32(az) <= uint32(l) {
		f = N
		goto h
	}
	goto E
B:
	R = 67
	aI = m.G0
	e = aI - 32
	m.G0 = e
	g = Q
j:
	aJ = *(*int32)(unsafe.Add(a, _consts[75]))
	if aJ != 0 {
		goto G
	}
	Fn10023(m)
	a = m.M
	goto j
H:
	p = T
	goto d
I:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aQ
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	bj = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bj) >> 20)
	aR = *(*int32)(unsafe.Add(a, _consts[79]))
	aS = Fn9991(m, aR, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = e + 32
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10]))) = o + S
	aO = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(o)>>4)))) = uint8(R)
	T = o
	goto k
G:
	aK = 0
	bg = *(*int64)(unsafe.Add(a, _consts[80]))
	bh = *(*int64)(unsafe.Add(a, _consts[81]))
	ap = bg + bh
	bi = Fn10050(m)
	a = m.M
	if ap < bi {
		goto K
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn10051(m, ap)
	a = m.M
K:
	if !(uint32(g) < 8193) {
		aL = Fn10052(m, g, R)
		a = m.M
		T = aL
		goto k
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[76]))))
	aM = Fn10048(m, y)
	a = m.M
	if aM == 0 {
		goto I
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[9]))))
	z = y * 12
	o = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	aN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[11])))
	if uint32(aN) <= uint32(o) {
		g = S
		goto j
	}
	goto J
n:
	Y = 2147483647
	if uint32(C) < uint32(Y) {
		goto L
	}
	Z = Y
M:
	D = Z + q + 4
	E = 0
N:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if c == 65279 {
		goto a
	}
	if c == 12288 {
		goto a
	}
	if c == 8287 {
		goto a
	}
	if c == 8239 {
		goto a
	}
	if c&65534 == 8232 {
		goto a
	}
	if uint32((c+-8192)&65535) < 11 {
		goto a
	}
	if c == 5760 {
		goto a
	}
	if uint32((c+-9)&65535) < 5 {
		goto a
	}
	if c&65407 != 32 {
		i = E
		goto f
	}
a:
	aa = E + 1
	if h != aa {
		D = D + 2
		E = aa
		goto N
	}
	i = h
	goto f
L:
	Z = C
	goto M
q:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+13)>>3))+uint32(_consts[76]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[9]))))
	G = af * 12
	s = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[10])))
	aY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[11])))
	if !(uint32(aY) <= uint32(s)) {
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[10]))) = s + ag
		aZ = *(*int32)(unsafe.Add(a, _consts[12]))
		a0 = 67
		*(*uint8)(unsafe.Add(a, uint32(aZ+int32(uint32(s)>>4)))) = uint8(a0)
		t = s
		goto g
	}
	a1 = Fn10019(m, ag, 67)
	a = m.M
	t = a1
	goto g
s:
	ak = F
	goto t
}
func Fn9550(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, P, Q, c, z, A, B, R, S, d, C, D, E, T, U, V int64
	var W, X, Y int64
	var Z, b, aa, p, F, e, h, k, g, l, q, r, s, G, H, ab int32
	var ac, t, n, f, ad, i, j, o, u, v, w, I, J, ae, af, x int32
	var ag, ah, ai, K, aj, ak, al, L, am, N, O int32
	var an float64
	y = 0
	Z = m.G0
	b = Z - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	Fn9551(m, b+160, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	p = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+160))
	e = F + base.I32_trunc_sat_f64_u(an)
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	k = Fn10106(m, p, h)
	a = m.M
	if p < h {
		goto h
	}
	g = p
i:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	q = l + k
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(r) <= uint32(g) {
		t = l
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(s) <= uint32(g) {
		t = l
		goto f
	}
	if uint32(r) < uint32(s) {
		goto j
	}
	G = s
k:
	H = (G - g) << 3
	if H == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)+4))
	base.MemoryFill(m, l+ab+g<<3, int32(0), H)
l:
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	t = ac
f:
	*(*int32)(unsafe.Add(a, uint32(t+k))) = g
	if h < 1 {
		goto m
	}
	n = F
	f = 0
n:
	ad = 0
	i = 2
	j = Fn10106(m, ad, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(j)
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	u = o + j
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(v) <= uint32(i) {
		x = o
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(w) <= uint32(i) {
		x = o
		goto g
	}
	if uint32(v) < uint32(w) {
		goto o
	}
	I = w
p:
	J = (I - i) << 3
	if J == 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)+4))
	base.MemoryFill(m, o+ae+16, int32(0), J)
q:
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	x = af
g:
	*(*int32)(unsafe.Add(a, uint32(x+j))) = i
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ag) <= uint32(f) {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(ah) <= uint32(f) {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(n+ai)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
b:
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	Fn10112(m, j, 0, b+64)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aj) <= uint32(f) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(ak) <= uint32(f) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(n+al)))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn9290(m, b+112, b+48, b+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	N = 1
	Fn10112(m, j, N, b+16)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn10112(m, k, f, b)
	a = m.M
	O = f + N
	if h != O {
		n = n + 8
		f = O
		goto n
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	m.G0 = b + 176
	return
e:
	return
h:
	g = h
	goto i
j:
	G = r
	goto k
o:
	I = v
	goto p
a:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	goto b
r:
	if c&4398046511104 != 0 {
		K = b + 96
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	goto d
s:
	if d&4398046511104 != 0 {
		L = b + 96
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto d
}
func Fn9620(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, b, v, aq, ar, h, as, I, i, J, K, L, at, d, f, au int32
	var av, aw, w, ax, N, x, j, ay, az, O, aA, aB, aC, aD, P, Q int32
	var y, k, aE, aF, aG, R, aH, e, g, aI, aJ, aK, z, aL, S, A int32
	var l, aM, aN, T, aO, aP, aQ, aR, n, U, V, B, C, W, aS, X int32
	var aT, aU, o, D, p, Y, Z, E, q, c, r, aV, aa, ab, ac, aW int32
	var F, s, ad, aX, ae, af, G, t, aY, aZ, a0, a1, u, ag, ah, ai int32
	var aj, ak int32
	var a2, al, am, a3, H, a4 float64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, an, be, bf, bg, bh, ao, bi int64
	var bj, bk, bl int64
	_, _, _, _, _, _ = av, aA, aD, aJ, aO, aR
	ap = m.G0
	b = ap - 48
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 7 {
		goto l
	}
	if v == 67 {
		goto m
	}
	if v != 0 {
		goto e
	}
	Fn10017(m, 42, 54128)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = base.I32_trunc_sat_f64_u(H)
	p = *(*int32)(unsafe.Add(a, uint32(o+D)))
	if p < 1 {
		r = p
		goto f
	}
	Y = 2147483647
	if uint32(D) < uint32(Y) {
		goto n
	}
	Z = Y
o:
	E = Z + p<<1 + o + 2
	q = p
p:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if c == 65279 {
		goto a
	}
	if c == 12288 {
		goto a
	}
	if c == 8287 {
		goto a
	}
	if c == 8239 {
		goto a
	}
	if c&65534 == 8232 {
		goto a
	}
	if uint32((c+-8192)&65535) < 11 {
		goto a
	}
	if c == 5760 {
		goto a
	}
	if uint32((c+-9)&65535) < 5 {
		goto a
	}
	if c&65407 == 32 {
		goto a
	}
	r = q
f:
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	aV = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)))
	ab = base.I32_trunc_sat_f64_u(a4)
	ac = aa + ab
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if r == aW {
		ak = ab
		goto q
	}
	F = r - aV
	s = F << 1
	ad = s + 6
	if uint32(ad) < 8193 {
		goto r
	}
	aX = Fn10019(m, ad, 67)
	a = m.M
	u = aX
g:
	ag = aa + u
	if s == 0 {
		goto s
	}
	ah = 4
	base.MemoryCopy(m, ag+ah, ac+ah, s)
s:
	ai = 0
	if ai < F {
		goto t
	}
	aj = ai
u:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aj
	ak = u
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ak)
	m.G0 = b + 48
	return
v:
	Fn10017(m, 42, 54128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = aT
	H = a3
	goto c
e:
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a5&4294967167 != 67 {
		goto w
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
x:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bb
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if as != 195 {
		o = h
		H = al
		goto c
	}
	I = h + base.I32_trunc_sat_f64_u(al)
	i = *(*int32)(unsafe.Add(a, uint32(I)))
	J = i << 1
	K = J + 6
	if uint32(K) < 8193 {
		goto y
	}
	L = 67
	at = m.G0
	d = at - 32
	m.G0 = d
	f = K
h:
	au = *(*int32)(unsafe.Add(a, _consts[75]))
	if au != 0 {
		goto z
	}
	Fn10023(m)
	a = m.M
	goto h
l:
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(a2) == 0 {
		goto v
	}
	goto e
b:
	return
w:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	Fn9072(m, b+32, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto x
d:
	U = h + n
	*(*int32)(unsafe.Add(a, uint32(U))) = i
	if i == 0 {
		goto A
	}
	V = 4
	B = U + V
	C = I + V
	W = i
B:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(aS)
	X = W + -1
	if X != 0 {
		B = B + 2
		C = C + 1
		W = X
		goto B
	}
A:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	am = base.F64_convert_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(l1))) = am
	o = h
	H = am
	goto c
y:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+13)>>3))+uint32(_consts[76]))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[9]))))
	y = P * 12
	k = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	aE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[11])))
	if uint32(aE) <= uint32(k) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10]))) = k + Q
	aF = *(*int32)(unsafe.Add(a, _consts[12]))
	aG = 67
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(k)>>4)))) = uint8(aG)
	n = k
	goto d
D:
	n = O
	goto d
E:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aB
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	bf = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(bf) >> 20)
	aC = *(*int32)(unsafe.Add(a, _consts[79]))
	aD = Fn9991(m, aC, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = d + 32
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10]))) = j + N
	az = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(j)>>4)))) = uint8(L)
	O = j
	goto i
z:
	av = 0
	bc = *(*int64)(unsafe.Add(a, _consts[80]))
	bd = *(*int64)(unsafe.Add(a, _consts[81]))
	an = bc + bd
	be = Fn10050(m)
	a = m.M
	if an < be {
		goto G
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn10051(m, an)
	a = m.M
G:
	if !(uint32(f) < 8193) {
		aw = Fn10052(m, f, L)
		a = m.M
		O = aw
		goto i
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[76]))))
	ax = Fn10048(m, w)
	a = m.M
	if ax == 0 {
		goto E
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[9]))))
	x = w * 12
	j = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	ay = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	if uint32(ay) <= uint32(j) {
		f = N
		goto h
	}
	goto F
C:
	R = 67
	aH = m.G0
	e = aH - 32
	m.G0 = e
	g = Q
j:
	aI = *(*int32)(unsafe.Add(a, _consts[75]))
	if aI != 0 {
		goto H
	}
	Fn10023(m)
	a = m.M
	goto j
I:
	n = T
	goto d
J:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aP
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	bj = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bj) >> 20)
	aQ = *(*int32)(unsafe.Add(a, _consts[79]))
	aR = Fn9991(m, aQ, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = e + 32
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10]))) = l + S
	aN = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(l)>>4)))) = uint8(R)
	T = l
	goto k
H:
	aJ = 0
	bg = *(*int64)(unsafe.Add(a, _consts[80]))
	bh = *(*int64)(unsafe.Add(a, _consts[81]))
	ao = bg + bh
	bi = Fn10050(m)
	a = m.M
	if ao < bi {
		goto L
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn10051(m, ao)
	a = m.M
L:
	if !(uint32(g) < 8193) {
		aK = Fn10052(m, g, R)
		a = m.M
		T = aK
		goto k
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[76]))))
	aL = Fn10048(m, z)
	a = m.M
	if aL == 0 {
		goto J
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[9]))))
	A = z * 12
	l = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	aM = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[11])))
	if uint32(aM) <= uint32(l) {
		g = S
		goto j
	}
	goto K
n:
	Z = D
	goto o
M:
	r = 0
	goto f
a:
	if 1 < q {
		E = E + -2
		q = q + -1
		goto p
	}
	goto M
r:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+13)>>3))+uint32(_consts[76]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[9]))))
	G = ae * 12
	t = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[10])))
	aY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[11])))
	if !(uint32(aY) <= uint32(t)) {
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[10]))) = t + af
		aZ = *(*int32)(unsafe.Add(a, _consts[12]))
		a0 = 67
		*(*uint8)(unsafe.Add(a, uint32(aZ+int32(uint32(t)>>4)))) = uint8(a0)
		u = t
		goto g
	}
	a1 = Fn10019(m, af, 67)
	a = m.M
	u = a1
	goto g
t:
	aj = F
	goto u
}
func Fn9666(m *base.Module, l0 int32) {
	a := m.M
	var r, b, s, t, j, k, l, u, h, n, c, d, v, w, x, o int32
	var e, y, z, A, B, p, C, f, D, E, F, G, H, I, i, J int64
	var K, L, N, O, P, Q int64
	var g, R, q float64
	r = m.G0
	b = r - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	j = 0
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(k+l))) = j
	u = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	g = float64(0)
	h = -48
d:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = g
	y = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	n = 0
	z = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	c = Fn10049(m, u, 72)
	a = m.M
	d = l + c
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	Fn10109(m, c, n, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(c)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn9495(m, b+160, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn9200(m, b+208, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	i = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	if i == 1 {
		goto e
	}
	if base.I32_wrap_i64(i) != 1 {
		goto c
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	if uint32(h) < 10 {
		goto g
	}
	q = float64(131072)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_add(q, g)
i:
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn9643(m, b+112, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = h + 1
	if o != 80 {
		g = base.F64_add(g, float64(1))
		h = o
		goto d
	}
	m.G0 = b + 2272
	return
a:
	return
c:
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	goto i
e:
	R = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_eq(R, float64(-1)) != 0 {
		goto f
	}
	goto c
g:
	q = float64(65536)
	goto h
}
func Fn9689(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, B, C, D, E, F, g, h, G, H, I, J, K, i, j int32
	var L int32
	var k, N, O, l, n, P, Q, R, c, S, T, U, V, o, p, W int64
	var X, Y, d int64
	var Z, q, r, s, t, aa, e, u, v, ab, w, x, y, z, ac, f float64
	A = m.G0
	b = A - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+96)) < 131073 {
		goto e
	}
	Fn8678(m, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if k != 72 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(Z))))
	r = base.F64_convert_i32_u(E)
j:
	g = base.F64_eq(r, float64(2))
	if g != 0 {
		goto f
	}
	if g != 0 {
		goto k
	}
	s = float64(0)
l:
	e = s
	c = 2
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	if 1 < uint64(c+-1) {
		goto m
	}
	u = *(*float64)(unsafe.Add(a, uint32(l0)))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) != 1 {
		goto c
	}
g:
	m.G0 = b + 2144
	return
a:
	return
f:
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	Fn9686(m, b+80, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+80))
	e = aa
	c = R
	goto b
n:
	n = 2
	if base.I32_wrap_i64(l) == 1 {
		goto o
	}
	e = float64(0)
	c = n
	goto b
i:
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	Fn9872(m, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+80))
	l = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if l != 1 {
		goto n
	}
	r = q
	goto j
k:
	s = float64(1)
	goto l
o:
	h = base.I32_trunc_sat_f64_u(q)
	if h == 2 {
		goto f
	}
	if h == 2 {
		goto p
	}
	t = float64(0)
q:
	e = t
	c = n
	goto b
p:
	t = float64(1)
	goto q
c:
	if k != 72 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I+base.I32_trunc_sat_f64_u(ab))))
	x = base.F64_convert_i32_u(J)
s:
	i = base.F64_eq(x, float64(3))
	if i != 0 {
		goto h
	}
	if i != 0 {
		goto t
	}
	y = float64(0)
u:
	f = y
	d = 2
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	goto g
m:
	if c == 0 {
		goto c
	}
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	H = Fn10003(m, b+32)
	a = m.M
	if H != 0 {
		goto g
	}
	goto c
h:
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9687(m, b+80, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+80))
	f = ac
	d = Y
	goto d
v:
	p = 2
	if base.I32_wrap_i64(o) == 1 {
		goto w
	}
	f = float64(0)
	d = p
	goto d
r:
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	Fn9872(m, b+80, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+80))
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if o != 1 {
		goto v
	}
	x = w
	goto s
t:
	y = float64(1)
	goto u
w:
	j = base.I32_trunc_sat_f64_u(w)
	if j == 3 {
		goto h
	}
	if j == 3 {
		goto x
	}
	z = float64(0)
y:
	f = z
	d = p
	goto d
x:
	z = float64(1)
	goto y
}
func Fn9716(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var j, a, k, l, n, o, p, q, e, r, s, t, u, v, w, x int32
	var c, y, z, A int32
	var d, B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int64
	var R, f, g, S, T, U, V, h, W int64
	var X, Y, i float64
	j = m.G0
	a = j - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(k-(a+272)) < 131073 {
		goto b
	}
	Fn8678(m, a+272)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	B = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	D = *(*int64)(unsafe.Add(b, _consts[97]))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
	E = *(*int64)(unsafe.Add(b, _consts[98]))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = E
	Fn9677(m, a+256, a+160, a+144)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = G
	Fn10157(m, a+240, a+128, 1141424, 6344304)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(a)+248))
	if p != 0 {
		goto d
	}
	X = *(*float64)(unsafe.Add(b, uint32(a)+240))
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto c
	}
d:
	H = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = I
	Fn10157(m, a+224, a+112, 1141424, 6344376)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = K
	e = 0
	r = Fn10129(m, a+96, e, e)
	b = m.M
	if r != 0 {
		goto c
	}
	s = Fn10106(m, 0, 2)
	b = m.M
	L = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = N
	Fn10157(m, a+192, a+80, 1141424, 6344448)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = P
	c = s
e:
	U = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = V
	y = 0
	Fn10112(m, c, y, a+16)
	b = m.M
	z = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, uint32(z+c))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = base.F64_convert_i32_u(c)
	h = 72
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = h
	W = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = W
	Fn9675(m, l0, a)
	b = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = a + 2320
		return
	}
a:
	return
c:
	u = Fn10106(m, 0, 2)
	b = m.M
	Q = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = R
	Fn9698(m, a+192, a+64)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = g
	S = *(*int64)(unsafe.Add(b, _consts[99]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = S
	T = *(*int64)(unsafe.Add(b, _consts[100]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	Fn9878(m, a+176, a+48, a+32)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = 195
	x = *(*int32)(unsafe.Add(b, uint32(a)+184))
	Y = *(*float64)(unsafe.Add(b, uint32(a)+176))
	if x|base.I32_trunc_sat_f64_u(Y) != 0 {
		goto f
	}
	i = float64(1.1418e+06)
g:
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = i
	c = u
	goto e
f:
	i = float64(1.141792e+06)
	goto g
}
func Fn9887(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, d, k, l, n, o, p, q, r int32
	var c, s, t, e, u, v, w, x, y, z, A, B, C, D, E, F int64
	var G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var f, g float64
	h = m.G0
	b = h - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 30 {
		goto f
	}
	if d != 11 {
		goto g
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	Fn8778(m, b+224, b+176)
	a = m.M
	e = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(e+-1) {
		goto h
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+224))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto b
	}
d:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn8871(m, b+272, b+80, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
i:
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
e:
	m.G0 = b + 2336
	return
a:
	return
g:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	Fn10157(m, b+256, b+48, 45712, 6358640)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
f:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	Fn8811(m, l0, b+208, b+192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
b:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	Fn10157(m, b+240, b+144, 45712, 6358568)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	Fn9870(m, b+272, b+128, b+112, b+96)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto i
h:
	if e == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	k = Fn10003(m, b+160)
	a = m.M
	if k == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn9893(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, t, u int32
	var c, v, w, d, x, y, z, A, B, C, g, h, e, D, E, F int64
	var G, H, I, J, K, f, L, N, O, P, Q, R int64
	var S float64
	i = m.G0
	b = i - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 72 {
		goto d
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(S))+12))
	if p == n {
		goto e
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	Fn10157(m, b+288, b+128, 1236560, 6353168)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn9894(m, b+320, b+112, b+96, b+80, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
f:
	m.G0 = b + 2384
	return
a:
	return
d:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	Fn10157(m, b+272, b+208, 1236560, 6359288)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn9894(m, l0, b+192, b+176, b+160, b+144)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
e:
	g = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	h = 4680799670081945600
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9894(m, b+320, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9899(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, t, u int32
	var c, v, w, d, x, y, z, A, B, C, g, h, e, D, E, F int64
	var G, H, I, J, K, f, L, N, O, P, Q, R int64
	var S float64
	i = m.G0
	b = i - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 72 {
		goto d
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(S))+12))
	if p == n {
		goto e
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	Fn10157(m, b+288, b+128, 1236576, 6353960)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn9894(m, b+320, b+112, b+96, b+80, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
f:
	m.G0 = b + 2384
	return
a:
	return
d:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	Fn10157(m, b+272, b+208, 1236576, 6359720)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn9894(m, l0, b+192, b+176, b+160, b+144)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
e:
	g = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	h = 4680794722279620608
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9894(m, b+320, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9900(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, d, k, l, n, o, p, q, r int32
	var c, s, t, e, u, v, w, x, y, z, A, B, C, D, E, F int64
	var G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int64
	var f, g float64
	h = m.G0
	b = h - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 31 {
		goto f
	}
	if d != 12 {
		goto g
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	Fn8778(m, b+224, b+176)
	a = m.M
	e = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(e+-1) {
		goto h
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+224))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto b
	}
d:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn8757(m, b+272, b+80, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
i:
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
e:
	m.G0 = b + 2336
	return
a:
	return
g:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	Fn10157(m, b+240, b+48, 3120, 6359792)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
f:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	Fn8808(m, l0, b+208, b+192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
b:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	Fn10157(m, b+256, b+144, 3120, 6354032)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	Fn9870(m, b+272, b+128, b+112, b+96)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto i
h:
	if e == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	k = Fn10003(m, b+160)
	a = m.M
	if k == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn9912(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, t, u int32
	var c, v, w, d, x, y, z, A, B, C, g, h, e, D, E, F int64
	var G, H, I, J, K, f, L, N, O, P, Q, R int64
	var S float64
	i = m.G0
	b = i - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 72 {
		goto d
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(S))+12))
	if p == n {
		goto e
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	Fn10157(m, b+288, b+128, 1236616, 6354968)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn9894(m, b+320, b+112, b+96, b+80, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
f:
	m.G0 = b + 2384
	return
a:
	return
d:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	Fn10157(m, b+272, b+208, 1236616, 6360872)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn9894(m, l0, b+192, b+176, b+160, b+144)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
e:
	g = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	h = 4680798570570317824
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9894(m, b+320, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17956(m *base.Module, l0 float64) float64 {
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
			t = Fn17955(m, l0, g)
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
