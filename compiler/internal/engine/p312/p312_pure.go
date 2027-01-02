package p312

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p311"
	"math"
	"unsafe"
)

func Fn353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var l, a, n, o, p, d, q, r, s, t int32
	var u, v float64
	var g, w, e, h, c, i, j, x, y, k, f, z, A, B, C, D int64
	var E, F, G, H, I, J int64
	l = m.G0
	a = l - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(n-(a+304)) < 131073 {
		goto b
	}
	Fn8678(m, a+304)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	d = p + l1
	u = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = u
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	w = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = w
	Fn10157(m, a+272, a+160, 6328, 2804568)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e
	h = 4682091046488768512
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = h
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	i = 4681883788546932736
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	j = 4685644118313926656
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	x = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = j
	Fn9933(m, a+192, a+144, a+128, a+112, a+96, a+80)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(d)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = v
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+96)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = k
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	z = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = B
	Fn9870(m, a+192, a+64, a+48, a+32)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = D
	t = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if t == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = G
	H = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = H
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2352
	return
a:
	return
c:
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(l0))) = J
	goto d
}
func Fn354(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, D, i, d, e, E, f, g, F, j, k, l int32
	var G, H, I, n, o, p int32
	var q, J, K, L, N, O, P, Q, R, r, s, t, S, T, U, V int64
	var W, X, Y, c, u, h, v, w, x, y float64
	z = m.G0
	b = z - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 9 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn8798(m, b+112, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if base.I32_wrap_i64(r) != 4 {
		goto f
	}
	s = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9070(m, b+96, 6, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	w = Y
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	x = float64(0)
	if base.F64_gt(w, x) != 0 {
		goto h
	}
	y = x
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2176
	return
a:
	return
d:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if L == 7 {
		goto j
	}
	e = i
k:
	if e == 0 {
		f = i
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
l:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	X = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = X
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	goto e
j:
	e = base.I32_trunc_sat_f64_u(W)
	goto k
c:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9162(m, b+96, b+64, 46304, 2998752)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
f:
	if r == 1 {
		n = b + 112
		goto n
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn9067(m, b+96, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = b + 96
n:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
p:
	w = base.F64_convert_i32_u(p & 8)
	goto g
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto q
	}
	u = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), u)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto r
	}
	v = h
s:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
q:
	p = o
	goto p
r:
	v = base.F64_add(h, u)
	goto s
h:
	y = float64(1)
	goto i
}
func Fn365(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, g, c, h, d, r, i, s, t, u, v int32
	var j, w, x, k, y, z, A, e, l, n, B, C, D, E, F, G int64
	var f, H, I, J, K, L, N int64
	var O, P, Q float64
	o = m.G0
	a = o - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+336)) < 131073 {
		goto b
	}
	Fn8678(m, a+336)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = j
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	c = g + l1
	w = int64(*(*uint8)(unsafe.Add(b, uint32(c)+112)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = w
	O = *(*float64)(unsafe.Add(b, uint32(c)+104))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = O
	x = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = x
	P = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = P
	h = 2
	Fn9120(m, a+288, h)
	b = m.M
	Fn9120(m, a+272, h)
	b = m.M
	Q = *(*float64)(unsafe.Add(b, uint32(a)+272))
	d = g + base.I32_trunc_sat_f64_u(Q)
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(h)
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = 4607182418800017408
	r = 1
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(r)
	i = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[3])))
	if i != 0 {
		goto c
	}
	s = Fn10115(m, 438856)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = base.F64_convert_i32_u(s)
	k = 72
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = k
	y = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	Fn9394(m, a+224, a+160, 2258448, a+144)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	l = 4681387359046991872
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = n
	B = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	D = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = n
	F = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = G
	Fn9933(m, a+256, a+128, a+112, a+96, a+80, a+64)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	H = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = L
	N = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = N
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = a + 2384
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(i)
	goto d
}
func Fn692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, c, d, t, e, g, u, i, j, k, v, w int32
	var f, x, y, l, z, A int32
	var B, C, D, E, F, G, n, o, H, I, J, K, L, N, O, P int64
	var p, Q, R, S int64
	var T, U, V float64
	q = m.G0
	b = q - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if D == 7 {
		goto d
	}
	d = h
e:
	if d == 0 {
		e = h
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = t
f:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[4])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = g & 65535
	k = j << 3
	E = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	U = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = U
g:
	n = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn9933(m, b+144, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn9120(m, l0, 2)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = c + base.I32_trunc_sat_f64_u(V)
	x = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4695741345908654080
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(y)
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	if l != 0 {
		goto h
	}
	z = Fn10115(m, 872592)
	a = m.M
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(z)
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn9394(m, b+144, b+16, 2584824, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	m.G0 = b + 2224
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(T)
	goto e
c:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn9162(m, b+144, b+112, 872024, 5927928)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto i
}
func Fn865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, e, d, c, s, f, t, u, v, w, x, y, z int32
	var g, h, i, j, A, k, l, B, C, D, E, F, G, H, I, n int64
	var J, K, L, N, o int64
	var O, P, Q, R float64
	p = m.G0
	b = p - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = e + d
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = O
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	P = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = P
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + s
	Q = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Q
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn10157(m, b+160, b+112, 127168, 5619336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn9876(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn10157(m, b+128, b+32, 721928, 5619408)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	R = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = R
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = Fn10113(m, w+6329, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(x)
	if base.I32_wrap_i64(n) != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn9166(m, b+144, b+16, 244040, b, 5620200, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2240
	return
}
func Fn972(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, d, e, o, p, q, r, s, f int32
	var c, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L, N int64
	var O, P, g, h, Q, R float64
	i = m.G0
	b = i - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	Fn10157(m, b+176, b+112, 244576, 5140248)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	Fn10157(m, b+160, b+96, 128016, 5140320)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if t != 1 {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if y != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	P = *(*float64)(unsafe.Add(a, uint32(b)+160))
	d = base.F64_ge(O, P)
	if d != 0 {
		goto g
	}
	g = float64(0)
h:
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	if d != 0 {
		goto d
	}
e:
	m.G0 = b + 2240
	return
a:
	return
d:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn10157(m, b+144, b+48, 244576, 5140392)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	Fn10157(m, b+128, b+32, 128040, 5140464)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H != 1 {
		goto f
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if I != 1 {
		goto f
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = *(*float64)(unsafe.Add(a, uint32(b)+128))
	f = base.F64_lt(Q, R)
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	goto e
c:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	e = Fn10149(m, b+80, b+64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if uint32(e) < 2 {
		goto j
	}
	h = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	if 1 < uint32(e) {
		goto e
	}
	goto d
g:
	g = float64(1)
	goto h
j:
	h = float64(1)
	goto k
f:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	r = Fn10149(m, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = base.B2i32(r == -1)
	goto i
}
func Fn977(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, d, e, p, q, r, s, f, t int32
	var c, g, u, v, w, x, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L int64
	var N, O, P, h, i, Q, R float64
	j = m.G0
	b = j - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == c {
		goto c
	}
	if g != 7 {
		goto h
	}
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto c
	}
h:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	Fn10157(m, b+144, b+96, 111736, 4972272)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	Fn10157(m, b+128, b+80, 128016, 4972344)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if y != 1 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if z != 1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	O = *(*float64)(unsafe.Add(a, uint32(b)+144))
	P = *(*float64)(unsafe.Add(a, uint32(b)+128))
	d = base.F64_ge(O, P)
	if d != 0 {
		goto i
	}
	h = float64(0)
j:
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	if d != 0 {
		goto e
	}
f:
	m.G0 = b + 2208
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	Fn10157(m, b+112, b+32, 128040, 4972416)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if G != 1 {
		goto g
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if H != 1 {
		goto g
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+144))
	R = *(*float64)(unsafe.Add(a, uint32(b)+112))
	f = base.F64_lt(Q, R)
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	goto f
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	e = Fn10149(m, b+64, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if uint32(e) < 2 {
		goto l
	}
	i = float64(0)
m:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	if 1 < uint32(e) {
		goto f
	}
	goto e
i:
	h = float64(1)
	goto j
l:
	i = float64(1)
	goto m
g:
	I = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	r = Fn10149(m, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = base.B2i32(r == -1)
	goto k
}
func Fn1066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, t, u, g, h, v, c, w, x, d, y int32
	var i, z, A, j, e, k, B, C, D, E, l, f, n, F, G, H int64
	var I, J, K, L, N int64
	var o, p, O, P, Q, R float64
	q = m.G0
	b = q - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+240)) < 131073 {
		goto c
	}
	Fn8678(m, b+240)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(i+-1) {
		goto d
	}
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto a
	}
e:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = g + l1
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	c = g + v
	O = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = O
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1552)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	P = *(*float64)(unsafe.Add(a, uint32(c)+1544))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	Fn9876(m, b+176, b+128, b+112, b+96, b+80)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	d = g + x
	Q = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Q
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1552)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	R = *(*float64)(unsafe.Add(a, uint32(d)+1544))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	F = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn9933(m, b+176, b+64, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
		N = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = N
		m.G0 = b + 2288
		return
	}
b:
	return
a:
	Fn10017(m, 42, 715432)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if i == 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	t = Fn10003(m, b+144)
	a = m.M
	if t != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn1121(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, d, h, p, e, q, f, r, i, s, t, u int32
	var c, v, w, j, x, y, z, A, B, C, k, D, E, F, g, G int64
	var H, I, J, K, L int64
	var N, O, P, Q, R float64
	l = m.G0
	b = l - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	h = d + l1
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	e = d + p
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	N = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = N
	w = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	O = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = O
	Fn9120(m, b+272, 2)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(h)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	j = int64(*(*uint8)(unsafe.Add(a, uint32(h)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn9120(m, b+224, 2)
	a = m.M
	R = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = d + base.I32_trunc_sat_f64_u(R)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = Q
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(r)
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if i != 0 {
		goto c
	}
	s = Fn10115(m, 836864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(s)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	Fn9394(m, b+176, b+80, 2531400, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	G = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2368
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(i)
	goto d
}
func Fn1138(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, D, i, d, e, E, f, g, F, j, k, l int32
	var G, H, I, n, o, p int32
	var q, J, K, L, N, O, P, Q, R, r, s, t, S, T, U, V int64
	var W, X, Y, c, u, h, v, w, x, y float64
	z = m.G0
	b = z - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 9 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn8798(m, b+112, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if base.I32_wrap_i64(r) != 4 {
		goto f
	}
	s = 4647714815446351872
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9070(m, b+96, 6, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	w = Y
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	x = float64(0)
	if base.F64_gt(w, x) != 0 {
		goto h
	}
	y = x
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2176
	return
a:
	return
d:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if L == 7 {
		goto j
	}
	e = i
k:
	if e == 0 {
		f = i
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
l:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[10])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	X = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = X
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	goto e
j:
	e = base.I32_trunc_sat_f64_u(W)
	goto k
c:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9162(m, b+96, b+64, 46304, 3000048)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
f:
	if r == 1 {
		n = b + 112
		goto n
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn9067(m, b+96, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = b + 96
n:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
p:
	w = base.F64_convert_i32_u(p & 512)
	goto g
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto q
	}
	u = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), u)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto r
	}
	v = h
s:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
q:
	p = o
	goto p
r:
	v = base.F64_add(h, u)
	goto s
h:
	y = float64(1)
	goto i
}
func Fn1193(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, j, c, e, A, f, h, B, k, l, n, C, D int32
	var E, o, d, F, g, i, G, p, q, r, s, H, I int32
	var J, K, L, N float64
	var O, P, Q, R, t, u, S, T, U, v, V, W, X, Y, w int64
	x = m.G0
	b = x - 2160
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+96)) < 131073 {
		goto c
	}
	Fn8678(m, b+96)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if O == 7 {
		goto f
	}
	e = j
g:
	if e == 0 {
		f = j
		goto h
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = A
h:
	if f == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[11])))
	if int32(uint32(h)>>16) != f {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	k = c + B
	l = h & 65535
	n = l << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = P
	K = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = K
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn9881(m, b+2144, b+48, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E == 0 {
		goto j
	}
	o = 0
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if U == 7 {
		goto k
	}
	d = o
l:
	if d == 0 {
		g = o
		goto m
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	g = F
m:
	if g == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[12])))
	if int32(uint32(i)>>16) != g {
		goto e
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	p = c + G
	q = i & 65535
	r = 3
	s = q << (uint(r) % 32)
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(p+s+i&65528)+8)) = N
	*(*uint8)(unsafe.Add(a, uint32(p+q+s&524224))) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < uint32(r) {
		goto b
	}
	Fn10056(m, d)
	a = m.M
b:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2160
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(J)
	goto g
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	Fn9162(m, b+2144, b+64, 441728, 3777072)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
j:
	Fn10017(m, 42, 96824)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d = base.I32_trunc_sat_f64_u(L)
	goto l
e:
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn9166(m, b+2144, b+16, 441560, b, 3777144, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1285(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, l, c, d, A, e, h, B, n, o, p, C, q int32
	var r, f, D, g, i, E, s, t, u, F int32
	var G, v, H, I, w float64
	var J, K, L, N, O, j, P, Q, R, S, k, T int64
	x = m.G0
	b = x - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+48)) < 131073 {
		goto c
	}
	Fn8678(m, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
c:
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 7 {
		goto h
	}
	d = l
i:
	if d == 0 {
		e = l
		goto j
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = A
j:
	if e == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[13])))
	if int32(uint32(h)>>16) != e {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	n = c + B
	o = h & 65535
	p = o << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	q = n + p + h&65528 + 8
	j = K
k:
	v = *(*float64)(unsafe.Add(a, uint32(q)))
	if j != 1 {
		goto l
	}
	if base.F64_eq(v, float64(0)) != 0 {
		goto e
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
m:
	m.G0 = b + 2096
	return
b:
	return
h:
	d = base.I32_trunc_sat_f64_u(G)
	goto i
d:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	Fn9162(m, b+32, b+16, 441560, 3782040)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+40))
	q = b + 32
	j = O
	goto k
e:
	r = 0
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if P == 7 {
		goto n
	}
	f = r
o:
	if f == 0 {
		g = r
		goto p
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = D
p:
	if g == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[14])))
	if int32(uint32(i)>>16) != g {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + E
	t = i & 65535
	u = t << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	I = *(*float64)(unsafe.Add(a, uint32(s+u+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = I
q:
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	T = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	w = *(*float64)(unsafe.Add(a, uint32(l0)))
	if k != 1 {
		goto r
	}
	if base.F64_ne(w, float64(10)) != 0 {
		goto a
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto m
l:
	if base.I32_wrap_i64(j) != 1 {
		goto a
	}
	if base.I32_trunc_sat_f64_u(v) != 0 {
		goto a
	}
	goto e
n:
	f = base.I32_trunc_sat_f64_u(H)
	goto o
f:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	Fn9162(m, b+32, b, 441504, 3782112)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto q
r:
	if base.I32_wrap_i64(k) != 1 {
		goto a
	}
	if base.I32_trunc_sat_f64_u(w) != 10 {
		goto a
	}
	goto g
	goto g
}
func Fn1360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, e, d, c, s, f, t, u, v, w, x, y, z int32
	var g, h, i, j, A, k, l, B, C, D, E, F, G, H, I, n int64
	var J, K, L, N, o int64
	var O, P, Q, R float64
	p = m.G0
	b = p - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = e + d
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = O
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	P = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = P
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + s
	Q = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Q
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn10157(m, b+160, b+112, 127168, 5580600)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn9876(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn10157(m, b+128, b+32, 721928, 5580672)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	R = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = R
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = Fn10113(m, w+6210, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(x)
	if base.I32_wrap_i64(n) != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn9166(m, b+144, b+16, 721656, b, 5581536, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2240
	return
}
func Fn1677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, e, d, c, s, f, t, u, v, w, x, y, z int32
	var g, h, i, j, A, k, l, B, C, D, E, F, G, H, I, n int64
	var J, K, L, N, o int64
	var O, P, Q, R float64
	p = m.G0
	b = p - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = e + d
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = O
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	P = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = P
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + s
	Q = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Q
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn10157(m, b+160, b+112, 127168, 5614656)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn9876(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn10157(m, b+128, b+32, 721928, 5614728)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	R = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = R
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = Fn10113(m, w+6314, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(x)
	if base.I32_wrap_i64(n) != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn9166(m, b+144, b+16, 244040, b, 5615808, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2240
	return
}
func Fn1691(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, D, i, d, e, E, f, g, F, j, k, l int32
	var G, H, I, n, o, p int32
	var q, J, K, L, N, O, P, Q, R, r, s, t, S, T, U, V int64
	var W, X, Y, c, u, h, v, w, x, y float64
	z = m.G0
	b = z - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 9 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn8798(m, b+112, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if base.I32_wrap_i64(r) != 4 {
		goto f
	}
	s = 4652218415073722368
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9070(m, b+96, 6, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	w = Y
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	x = float64(0)
	if base.F64_gt(w, x) != 0 {
		goto h
	}
	y = x
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2176
	return
a:
	return
d:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if L == 7 {
		goto j
	}
	e = i
k:
	if e == 0 {
		f = i
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
l:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[17])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	X = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = X
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	goto e
j:
	e = base.I32_trunc_sat_f64_u(W)
	goto k
c:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9162(m, b+96, b+64, 46304, 3000264)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
f:
	if r == 1 {
		n = b + 112
		goto n
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn9067(m, b+96, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = b + 96
n:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
p:
	w = base.F64_convert_i32_u(p & 1024)
	goto g
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto q
	}
	u = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), u)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto r
	}
	v = h
s:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
q:
	p = o
	goto p
r:
	v = base.F64_add(h, u)
	goto s
h:
	y = float64(1)
	goto i
}
func Fn1693(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, i, c, d, e, z, f, h, A, j, k, l, B int32
	var C, D, E int32
	var n, o, F, G, H, p, q, r, I, J, K, s, L, N, g, O int64
	var P, Q, R int64
	var t, S, T, u, v float64
	w = m.G0
	b = w - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	t = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = t
	if o == 7 {
		goto f
	}
	e = i
g:
	if e == 0 {
		f = i
		goto h
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = z
h:
	if f == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[18])))
	if int32(uint32(h)>>16) != f {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	j = c + A
	k = h & 65535
	l = k << 3
	F = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	S = *(*float64)(unsafe.Add(a, uint32(j+l+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = S
i:
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	T = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = T
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn9870(m, l0, b+80, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(s+-1) {
		goto j
	}
	u = *(*float64)(unsafe.Add(a, uint32(l0)))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) != 1 {
		goto b
	}
e:
	m.G0 = b + 2240
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(t)
	goto g
d:
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn9162(m, b+144, b+96, 281176, 3224328)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9881(m, b+128, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto e
j:
	if s == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	D = Fn10003(m, b+32)
	a = m.M
	if D != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn1901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, d, e, t, f, g, u, i, j, k, v, w int32
	var l, x, y int32
	var n, z, A, B, C, D, E, F, G, c, o, H, I, J, K, L int64
	var N, O, P, Q, p int64
	var R, S, T float64
	q = m.G0
	b = q - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(l3)))
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if z == 7 {
		goto d
	}
	e = h
e:
	if e == 0 {
		f = h
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = t
f:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[19])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + u
	j = g & 65535
	k = j << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	S = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = S
g:
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	Fn10157(m, b+192, b+96, 128816, 3952320)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	l = d + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(l)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	T = *(*float64)(unsafe.Add(a, uint32(l)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = T
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	Fn9924(m, b+128, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
i:
	m.G0 = b + 2272
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(R)
	goto e
c:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	Fn9162(m, b+176, b+112, 444960, 3952248)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn1924(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, e, r, f, g, s, t, u, d, v, w, h, x int32
	var y, z int32
	var c, i, j, k, l, A, B, n, C, D, E, F, G, H, I, J int64
	var K int64
	var L, N float64
	o = m.G0
	b = o - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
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
	e = Fn10114(m, l1, 1)
	a = m.M
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	k = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	Fn9121(m, l0, b+128, b+112, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = e + f
	L = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = L
	l = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	Fn10157(m, b+240, b+80, 217536, 5427528)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = Fn10113(m, t+8575, e)
	a = m.M
	Fn9120(m, b+224, 2)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = f + base.I32_trunc_sat_f64_u(N)
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_convert_i32_u(u)
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(w)
	h = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	if h != 0 {
		goto d
	}
	x = Fn10115(m, 709560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(x)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	C = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn9394(m, b+144, b+64, 2468832, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	Fn9870(m, b+144, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 2304
		return
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(h)
	goto e
}
func Fn1945(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, g, c, h, d, r, i, s, t, u, v int32
	var j, w, x, k, y, z, A, e, l, n, B, C, D, E, F, G int64
	var f, H, I, J, K, L, N int64
	var O, P, Q float64
	o = m.G0
	a = o - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+336)) < 131073 {
		goto b
	}
	Fn8678(m, a+336)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = j
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	c = g + l1
	w = int64(*(*uint8)(unsafe.Add(b, uint32(c)+112)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = w
	O = *(*float64)(unsafe.Add(b, uint32(c)+104))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = O
	x = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = x
	P = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = P
	h = 2
	Fn9120(m, a+288, h)
	b = m.M
	Fn9120(m, a+272, h)
	b = m.M
	Q = *(*float64)(unsafe.Add(b, uint32(a)+272))
	d = g + base.I32_trunc_sat_f64_u(Q)
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(h)
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = 4607182418800017408
	r = 1
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(r)
	i = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[21])))
	if i != 0 {
		goto c
	}
	s = Fn10115(m, 440496)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = base.F64_convert_i32_u(s)
	k = 72
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = k
	y = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	Fn9394(m, a+224, a+160, 2259960, a+144)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	l = 4681387359046991872
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = n
	B = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	D = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = n
	F = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = G
	Fn9933(m, a+256, a+128, a+112, a+96, a+80, a+64)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	H = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = L
	N = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = N
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = a + 2384
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(i)
	goto d
}
func Fn2077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, b, l, n, o, e, d, c, p, q, r, s, t, u, v, w int32
	var x int32
	var f, g, y, z, A, B, C, D, h, E, F, i, G, H, j, I int64
	var J, K, L, N, O int64
	var P, Q, R, S float64
	k = m.G0
	b = k - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	e = 3
	d = Fn10114(m, l1, e)
	a = m.M
	c = o + d
	P = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = P
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < uint32(e) {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn2078(m, b+144, p, b+96, b+80, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if h == 0 {
		goto c
	}
	if h != 7 {
		goto e
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.I32_trunc_sat_f64_u(Q) == 0 {
		goto c
	}
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn10157(m, b+128, b+48, 318152, 3668784)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+128))
	i = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = R
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn10157(m, b+112, b+32, 261248, 3668856)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+112))
	j = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = S
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	v = Fn10113(m, u+2542, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(v)
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == t {
		goto h
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2208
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
h:
	N = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto i
}
func Fn2097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, f, e, g, n, o, p, q, r, s, t, u int32
	var v int32
	var c, h, w, x, y, z, A, B, C, D, E, F, d, G, H, I int64
	var J, K, L, N, O, P, Q int64
	var R, S float64
	i = m.G0
	b = i - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l, 1)
	a = m.M
	g = f + e
	R = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = R
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	Fn9551(m, b+224, b+144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	q = Fn10113(m, p+5931, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(q)
	S = *(*float64)(unsafe.Add(a, uint32(b)+224))
	r = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(S))+12))
	if r == o {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	Fn10157(m, b+176, b+128, 129848, 5514648)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	Fn9870(m, b+192, b+112, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto f
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2288
	return
a:
	return
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	Fn8724(m, b+192, b+64, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto e
f:
	P = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto g
}
func Fn2122(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, g, c, h, d, r, i, s, t, u, v int32
	var j, w, x, k, y, z, A, e, l, n, B, C, D, E, F, G int64
	var f, H, I, J, K, L, N int64
	var O, P, Q float64
	o = m.G0
	a = o - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+336)) < 131073 {
		goto b
	}
	Fn8678(m, a+336)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = j
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	c = g + l1
	w = int64(*(*uint8)(unsafe.Add(b, uint32(c)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = w
	O = *(*float64)(unsafe.Add(b, uint32(c)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = O
	x = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = x
	P = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = P
	h = 2
	Fn9120(m, a+288, h)
	b = m.M
	Fn9120(m, a+272, h)
	b = m.M
	Q = *(*float64)(unsafe.Add(b, uint32(a)+272))
	d = g + base.I32_trunc_sat_f64_u(Q)
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(h)
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = 4607182418800017408
	r = 1
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(r)
	i = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[22])))
	if i != 0 {
		goto c
	}
	s = Fn10115(m, 436384)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = base.F64_convert_i32_u(s)
	k = 72
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = k
	y = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	Fn9394(m, a+224, a+160, 2256864, a+144)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	l = 4681387359046991872
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = n
	B = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	D = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = n
	F = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = G
	Fn9933(m, a+256, a+128, a+112, a+96, a+80, a+64)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	H = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = L
	N = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = N
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = a + 2384
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(i)
	goto d
}
func Fn2132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, g, d, c, s, t, h, u, v, w, i, x, y int32
	var z int32
	var e, j, A, B, C, D, k, E, F, G, H, I, l, n, J, o int64
	var f, K, L, N int64
	var O, P, Q float64
	p = m.G0
	b = p - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = g + d
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = O
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	Fn10157(m, b+208, b+112, 143552, 4386192)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	u = Fn10113(m, h+4352, t)
	a = m.M
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(u)
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn9870(m, b+144, b+96, b+80, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+144))
	l = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = P
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	i = g + w
	n = int64(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	Q = *(*float64)(unsafe.Add(a, uint32(i)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	Fn10157(m, b+192, b+48, 485832, 4386264)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn10113(m, h+4353, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(y)
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
}
func Fn2211(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, D, i, d, e, E, f, g, F, j, k, l int32
	var G, H, I, n, o, p int32
	var q, J, K, L, N, O, P, Q, R, r, s, t, S, T, U, V int64
	var W, X, Y, c, u, h, v, w, x, y float64
	z = m.G0
	b = z - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 9 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn8798(m, b+112, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if base.I32_wrap_i64(r) != 4 {
		goto f
	}
	s = 4634204016564240384
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9070(m, b+96, 6, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	w = Y
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	x = float64(0)
	if base.F64_gt(w, x) != 0 {
		goto h
	}
	y = x
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2176
	return
a:
	return
d:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if L == 7 {
		goto j
	}
	e = i
k:
	if e == 0 {
		f = i
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
l:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[23])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	X = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = X
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	goto e
j:
	e = base.I32_trunc_sat_f64_u(W)
	goto k
c:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9162(m, b+96, b+64, 46304, 2999400)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
f:
	if r == 1 {
		n = b + 112
		goto n
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn9067(m, b+96, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = b + 96
n:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
p:
	w = base.F64_convert_i32_u(p & 64)
	goto g
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto q
	}
	u = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), u)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto r
	}
	v = h
s:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
q:
	p = o
	goto p
r:
	v = base.F64_add(h, u)
	goto s
h:
	y = float64(1)
	goto i
}
func Fn2257(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, D, i, d, e, E, f, g, F, j, k, l int32
	var G, H, I, n, o, p int32
	var q, J, K, L, N, O, P, Q, R, r, s, t, S, T, U, V int64
	var W, X, Y, c, u, h, v, w, x, y float64
	z = m.G0
	b = z - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 9 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn8798(m, b+112, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if base.I32_wrap_i64(r) != 4 {
		goto f
	}
	s = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9070(m, b+96, 6, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	w = Y
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	x = float64(0)
	if base.F64_gt(w, x) != 0 {
		goto h
	}
	y = x
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2176
	return
a:
	return
d:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if L == 7 {
		goto j
	}
	e = i
k:
	if e == 0 {
		f = i
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
l:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[24])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	X = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = X
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	goto e
j:
	e = base.I32_trunc_sat_f64_u(W)
	goto k
c:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9162(m, b+96, b+64, 46304, 3000480)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
f:
	if r == 1 {
		n = b + 112
		goto n
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn9067(m, b+96, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = b + 96
n:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
p:
	w = base.F64_convert_i32_u(p & 2048)
	goto g
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto q
	}
	u = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), u)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto r
	}
	v = h
s:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
q:
	p = o
	goto p
r:
	v = base.F64_add(h, u)
	goto s
h:
	y = float64(1)
	goto i
}
func Fn2315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, d, e, t, f, g, u, i, j, k, v, w int32
	var l, x, y int32
	var n, z, A, B, C, D, E, F, G, c, o, H, I, J, K, L int64
	var N, O, P, Q, p int64
	var R, S, T float64
	q = m.G0
	b = q - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(l3)))
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if z == 7 {
		goto d
	}
	e = h
e:
	if e == 0 {
		f = h
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = t
f:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[25])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + u
	j = g & 65535
	k = j << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	S = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = S
g:
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	Fn10157(m, b+192, b+96, 128816, 3939432)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	l = d + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	T = *(*float64)(unsafe.Add(a, uint32(l)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = T
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	Fn9924(m, b+128, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
i:
	m.G0 = b + 2272
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(R)
	goto e
c:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	Fn9162(m, b+176, b+112, 444960, 3939360)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto i
}
func Fn2358(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, D, i, d, e, E, f, g, F, j, k, l int32
	var G, H, I, n, o, p int32
	var q, J, K, L, N, O, P, Q, R, r, s, t, S, T, U, V int64
	var W, X, Y, c, u, h, v, w, x, y float64
	z = m.G0
	b = z - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 9 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn8798(m, b+112, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if base.I32_wrap_i64(r) != 4 {
		goto f
	}
	s = 4665729213955833856
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9070(m, b+96, 6, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	w = Y
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	x = float64(0)
	if base.F64_gt(w, x) != 0 {
		goto h
	}
	y = x
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2176
	return
a:
	return
d:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if L == 7 {
		goto j
	}
	e = i
k:
	if e == 0 {
		f = i
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
l:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[26])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	X = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = X
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	goto e
j:
	e = base.I32_trunc_sat_f64_u(W)
	goto k
c:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9162(m, b+96, b+64, 46304, 3000912)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
f:
	if r == 1 {
		n = b + 112
		goto n
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn9067(m, b+96, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = b + 96
n:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
p:
	w = base.F64_convert_i32_u(p & 8192)
	goto g
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto q
	}
	u = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), u)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto r
	}
	v = h
s:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
q:
	p = o
	goto p
r:
	v = base.F64_add(h, u)
	goto s
h:
	y = float64(1)
	goto i
}
func Fn2398(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, i, c, j, d, w, e, h, x, k, l, n int32
	var y, z, A, B int32
	var f, C, D, o, p, E, F, G, H, I, J, K, L, N, O, P int64
	var Q, R int64
	var S, g, q, r, T float64
	s = m.G0
	b = s - 2224
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn10157(m, b+2208, b+80, 268120, 6089064)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if base.B2i32(o == 0) == 0 {
		goto e
	}
	g = float64(1)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	q = float64(0)
	if base.F64_gt(g, q)|base.F64_lt(g, q) != 0 {
		goto g
	}
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	j = c + l1
	r = *(*float64)(unsafe.Add(a, uint32(j)+8))
	p = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = r
	if p == 7 {
		goto h
	}
	d = i
i:
	if d == 0 {
		e = i
		goto j
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = w
j:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[27])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + x
	l = h & 65535
	n = l << 3
	E = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	T = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = T
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	Fn10157(m, b+128, b+48, 268120, 6089208)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	Fn10157(m, b+112, b+32, 111736, 6089280)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn9886(m, l0, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	m.G0 = b + 2224
	return
a:
	return
e:
	S = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	g = base.F64_convert_i32_u(base.B2i32(o == 7) & base.B2i32(base.I32_trunc_sat_f64_u(S) == 0))
	goto f
h:
	d = base.I32_trunc_sat_f64_u(r)
	goto i
c:
	F = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	Fn9162(m, b+96, b+64, 893128, 6089136)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var l, a, n, o, p, d, q, r, s, t int32
	var u, v float64
	var g, w, e, h, c, i, j, x, y, k, f, z, A, B, C, D int64
	var E, F, G, H, I, J int64
	l = m.G0
	a = l - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(n-(a+304)) < 131073 {
		goto b
	}
	Fn8678(m, a+304)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	d = p + l1
	u = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = u
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	w = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = w
	Fn10157(m, a+272, a+160, 6328, 2805360)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e
	h = 4682101491849232384
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = h
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	i = 4682098193314349056
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	j = 4685644118313926656
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	x = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = j
	Fn9933(m, a+192, a+144, a+128, a+112, a+96, a+80)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(d)+104))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = v
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+112)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = k
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	z = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = B
	Fn9870(m, a+192, a+64, a+48, a+32)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = D
	t = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if t == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = G
	H = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = H
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2352
	return
a:
	return
c:
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(l0))) = J
	goto d
}
func Fn2426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, g, d, c, s, t, h, u, v, w, i, x, y int32
	var z int32
	var e, j, A, B, C, D, k, E, F, G, H, I, l, n, J, o int64
	var f, K, L, N int64
	var O, P, Q float64
	p = m.G0
	b = p - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = g + d
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = O
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	Fn10157(m, b+208, b+112, 143552, 4383960)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	u = Fn10113(m, h+4347, t)
	a = m.M
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(u)
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn9870(m, b+144, b+96, b+80, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+144))
	l = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = P
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	i = g + w
	n = int64(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	Q = *(*float64)(unsafe.Add(a, uint32(i)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	Fn10157(m, b+192, b+48, 486232, 4384032)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn10113(m, h+4348, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(y)
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
}
func Fn2551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s int32
	var c, e, t, u, d, f, g, v, w, x, y, z, A, h, B, C int64
	var D, E, F, G, H, I, J, K int64
	var L, i, N float64
	j = m.G0
	b = j - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if e == c {
		goto d
	}
	if e != 7 {
		goto i
	}
	L = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(L) == 0 {
		goto d
	}
i:
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	Fn10157(m, b+176, b+128, 437976, 3759648)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	i = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = i
	if d == 0 {
		goto j
	}
	if d != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto e
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto k
	}
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2256
	return
a:
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto l
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
g:
	B = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn9878(m, b+160, b+80, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
d:
	Fn10017(m, 42, 96968)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	Fn2550(m, b+176, b+112, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if h == 1 {
		goto m
	}
	if base.I32_wrap_i64(h) == 1 {
		goto h
	}
	goto g
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	goto f
m:
	N = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_ne(N, float64(-1)) != 0 {
		goto g
	}
	goto h
l:
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto b
}
func Fn2552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s int32
	var c, e, t, u, d, f, g, v, w, x, y, z, A, h, B, C int64
	var D, E, F, G, H, I, J, K int64
	var L, i, N float64
	j = m.G0
	b = j - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if e == c {
		goto d
	}
	if e != 7 {
		goto i
	}
	L = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(L) == 0 {
		goto d
	}
i:
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	Fn10157(m, b+176, b+128, 438000, 3758784)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	i = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = i
	if d == 0 {
		goto j
	}
	if d != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto e
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto k
	}
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2256
	return
a:
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto l
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
g:
	B = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn9889(m, b+160, b+80, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
d:
	Fn10017(m, 42, 96968)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	Fn2550(m, b+176, b+112, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if h == 1 {
		goto m
	}
	if base.I32_wrap_i64(h) == 1 {
		goto h
	}
	goto g
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	goto f
m:
	N = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_ne(N, float64(-1)) != 0 {
		goto g
	}
	goto h
l:
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto b
}
func Fn2821(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, d, o, p, c, q, r, s, t, u, v, w int32
	var e, x, y, f, z, A, g, B, C, h, D, E, i, F, G, j int64
	var H, I, J, K, L, N float64
	k = m.G0
	b = k - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = Fn10114(m, l1, 5)
	a = m.M
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e == 0 {
		goto c
	}
	if e != 7 {
		goto d
	}
	H = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(H) == 0 {
		goto c
	}
d:
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	Fn10157(m, b+80, b+64, 481304, 4413120)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+80))
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	c = p + d
	f = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = I
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	Fn10157(m, b+80, b+48, 316048, 4413192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+80))
	g = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = J
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn10157(m, b+80, b+32, 507416, 4413264)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+80))
	h = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = K
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn10157(m, b+80, b+16, 514592, 4413336)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+80))
	i = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = L
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10157(m, b+80, b, 514608, 4413408)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+80))
	j = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = N
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	v = Fn10113(m, u+4521, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(v)
	m.G0 = b + 2144
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2878(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, f, c, g, s, t, u, h, d, i, v, w int32
	var x, y int32
	var z, j, A, B, C, D, E, k, F, G, H, e, l, I, J, K int64
	var L, N, O, P, Q, n float64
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
	r = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	L = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = L
	g = Fn10106(m, r, 2)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(c)+2696))
	O = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	P = *(*float64)(unsafe.Add(a, uint32(c)+1976))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2704)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1984)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	h = 3
	Fn9120(m, b+240, h)
	a = m.M
	Q = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = f + base.I32_trunc_sat_f64_u(Q)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = P
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = O
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = N
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	if i != 0 {
		goto c
	}
	v = Fn10115(m, 839416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(v)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	Fn9394(m, b+208, b+128, 2536440, b+112)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	Fn10112(m, g, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+g))) = 1
	n = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = n
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn9212(m, b+208, b+80, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = n
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn9894(m, l0, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(i)
	goto d
}
func Fn2941(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, D, i, d, e, E, f, g, F, j, k, l int32
	var G, H, I, n, o, p int32
	var q, J, K, L, N, O, P, Q, R, r, s, t, S, T, U, V int64
	var W, X, Y, c, u, h, v, w, x, y float64
	z = m.G0
	b = z - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 9 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn8798(m, b+112, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if base.I32_wrap_i64(r) != 4 {
		goto f
	}
	s = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9070(m, b+96, 6, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	w = Y
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	x = float64(0)
	if base.F64_gt(w, x) != 0 {
		goto h
	}
	y = x
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2176
	return
a:
	return
d:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if L == 7 {
		goto j
	}
	e = i
k:
	if e == 0 {
		f = i
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
l:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[31])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	X = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = X
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	goto e
j:
	e = base.I32_trunc_sat_f64_u(W)
	goto k
c:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9162(m, b+96, b+64, 46304, 2998968)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
f:
	if r == 1 {
		n = b + 112
		goto n
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn9067(m, b+96, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = b + 96
n:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
p:
	w = base.F64_convert_i32_u(p & 16)
	goto g
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto q
	}
	u = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), u)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto r
	}
	v = h
s:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
q:
	p = o
	goto p
r:
	v = base.F64_add(h, u)
	goto s
h:
	y = float64(1)
	goto i
}
func Fn3016(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, D, i, d, e, E, f, g, F, j, k, l int32
	var G, H, I, n, o, p int32
	var q, J, K, L, N, O, P, Q, R, r, s, t, S, T, U, V int64
	var W, X, Y, c, u, h, v, w, x, y float64
	z = m.G0
	b = z - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 9 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn8798(m, b+112, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if base.I32_wrap_i64(r) != 4 {
		goto f
	}
	s = 4638707616191610880
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9070(m, b+96, 6, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	w = Y
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	x = float64(0)
	if base.F64_gt(w, x) != 0 {
		goto h
	}
	y = x
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2176
	return
a:
	return
d:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if L == 7 {
		goto j
	}
	e = i
k:
	if e == 0 {
		f = i
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
l:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[32])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	X = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = X
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	goto e
j:
	e = base.I32_trunc_sat_f64_u(W)
	goto k
c:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9162(m, b+96, b+64, 46304, 2999616)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
f:
	if r == 1 {
		n = b + 112
		goto n
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn9067(m, b+96, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = b + 96
n:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
p:
	w = base.F64_convert_i32_u(p & 128)
	goto g
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto q
	}
	u = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), u)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto r
	}
	v = h
s:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
q:
	p = o
	goto p
r:
	v = base.F64_add(h, u)
	goto s
h:
	y = float64(1)
	goto i
}
func Fn3028(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t int32
	var c, d, u, v, w, x, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L, N, O, e, f, P, Q, g int64
	var h, i float64
	j = m.G0
	b = j - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+224)) < 131073 {
		goto d
	}
	Fn8678(m, b+224)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(d+-1) {
		goto e
	}
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto b
	}
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn10157(m, b+176, b+32, 268064, 3816888)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn9881(m, b+176, b+16, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2272
		return
	}
a:
	return
b:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	Fn10157(m, b+208, b+144, 444040, 3816744)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	Fn9881(m, b+176, b+128, b+112)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn10157(m, b+192, b+96, 444552, 3816816)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn9870(m, b+176, b+80, b+64, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
e:
	if d == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	n = Fn10003(m, b+160)
	a = m.M
	if n == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn3052(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, e, s, g, t, u, v, w, h, x int32
	var c, y, z, A, B, C, f, i, D, E, F, G, d, j, k, H int64
	var I, l, n, J, K, o, L, N, O, P int64
	var Q float64
	p = m.G0
	b = p - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(y)
	if uint32(e+-80) < 12 {
		d = c
		goto b
	}
	if e == 72 {
		d = 0
		goto b
	}
	if e == 195 {
		d = 0
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	Fn9115(m, b+208, b+128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	Fn10116(m, b+112)
	a = m.M
	Q = *(*float64)(unsafe.Add(a, uint32(b)+208))
	g = base.I32_trunc_sat_f64_u(Q)
	f = *(*int64)(unsafe.Add(a, uint32(b)+216))
	i = f & 4294967295
	if i != 0 {
		goto d
	}
	if g == 0 {
		d = f
		goto b
	}
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	Fn9207(m, b+176, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn9207(m, b+192, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = base.B2i32(i == 0) | base.B2i32(g != 0)
	o = f
e:
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	if o != 0 {
		goto f
	}
	if h == 0 {
		goto g
	}
f:
	Fn10117(m)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn9116(m, b+176, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	m.G0 = b + 2272
	return
a:
	return
b:
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn9878(m, b+176, b+64, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	n = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	Fn9878(m, b+192, b+32, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	o = d
	goto e
}
func Fn3091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, t, u, g, h, v, c, w, x, d, y int32
	var i, z, A, j, e, k, B, C, D, E, l, f, n, F, G, H int64
	var I, J, K, L, N int64
	var o, p, O, P, Q, R float64
	q = m.G0
	b = q - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+240)) < 131073 {
		goto c
	}
	Fn8678(m, b+240)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(i+-1) {
		goto d
	}
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto a
	}
e:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = g + l1
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	c = g + v
	O = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = O
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1584)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	P = *(*float64)(unsafe.Add(a, uint32(c)+1576))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	Fn9876(m, b+176, b+128, b+112, b+96, b+80)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	d = g + x
	Q = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Q
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1584)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	R = *(*float64)(unsafe.Add(a, uint32(d)+1576))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	F = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn9933(m, b+176, b+64, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
		N = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = N
		m.G0 = b + 2288
		return
	}
b:
	return
a:
	Fn10017(m, 42, 715512)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if i == 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	t = Fn10003(m, b+144)
	a = m.M
	if t != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn3095(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n, o, e, p, q, r, s int32
	var c, f, t, u, v, w, x, y, z, A, B, g, C, D, E, F int64
	var G, H, I, J, K int64
	var L, N float64
	h = m.G0
	b = h - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	d = k + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	L = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	t = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	Fn9878(m, b+256, b+144, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	Fn10157(m, b+240, b+112, 721928, 5514360)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn10157(m, b+224, b+96, 740440, 5514432)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	e = Fn10129(m, b+80, 128088, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(e)
	if e == 0 {
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = N
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	Fn9878(m, b+192, b+64, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	Fn10157(m, b+176, b+32, 721928, 5514504)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	Fn10157(m, b+160, b+16, 740456, 5514576)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	s = Fn10129(m, b, 128088, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(s)
c:
	m.G0 = b + 2336
	return
a:
	return
}
func Fn3176(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, g, c, s, h, t, i, u, v, w int32
	var d, j, x, y, f, z, A, B, C, D, E, F, e, k, G, H int64
	var I, J, K int64
	var L, l, n, o, N, O float64
	p = m.G0
	b = p - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+240)) < 131073 {
		goto d
	}
	Fn8678(m, b+240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = g + l1
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = g + s
	L = *(*float64)(unsafe.Add(a, uint32(h)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	j = int64(*(*uint8)(unsafe.Add(a, uint32(h)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	Fn10157(m, b+208, b+112, 6328, 3762600)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = l
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint64(f+-1) {
		goto e
	}
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto a
	}
f:
	if i&255 != 1 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if B != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	N = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_add(l, N)
g:
	O = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = O
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 2288
		return
	}
b:
	return
c:
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	Fn9558(m, b+160, b+80, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto g
a:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	goto c
e:
	if f == 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	u = Fn10003(m, b+96)
	a = m.M
	if u != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn3442(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, f, p, q, g, r, s, t, u, v int32
	var c, w, x, y, z, d, h, A, B, C, D, E, F, e, G, H int64
	var I, J, K, L, N, O, P, Q int64
	var R, S float64
	i = m.G0
	b = i - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	Fn10157(m, b+272, b+160, 139696, 4762536)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	n = Fn10129(m, b+144, 102208, 10)
	a = m.M
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	f = o + l1
	R = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = R
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	A = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn9870(m, l0, b+128, b+112, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	m.G0 = b + 2336
	return
a:
	return
e:
	Fn10017(m, 42, 96824)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	g = q + l1
	D = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	S = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = S
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	Fn10157(m, b+240, b+80, 594416, 4762608)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	G = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	Fn9870(m, b+224, b+64, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn9166(m, b+176, b+16, 594416, b, 4762680, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto d
}
func Fn3819(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, D, i, d, e, E, f, g, F, j, k, l int32
	var G, H, I, n, o, p int32
	var q, J, K, L, N, O, P, Q, R, r, s, t, S, T, U, V int64
	var W, X, Y, c, u, h, v, w, x, y float64
	z = m.G0
	b = z - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 9 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn8798(m, b+112, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if base.I32_wrap_i64(r) != 4 {
		goto f
	}
	s = 4661225614328463360
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9070(m, b+96, 6, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	w = Y
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	x = float64(0)
	if base.F64_gt(w, x) != 0 {
		goto h
	}
	y = x
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2176
	return
a:
	return
d:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if L == 7 {
		goto j
	}
	e = i
k:
	if e == 0 {
		f = i
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
l:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[33])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	X = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = X
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	goto e
j:
	e = base.I32_trunc_sat_f64_u(W)
	goto k
c:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9162(m, b+96, b+64, 46304, 3000696)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
f:
	if r == 1 {
		n = b + 112
		goto n
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn9067(m, b+96, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = b + 96
n:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
p:
	w = base.F64_convert_i32_u(p & 4096)
	goto g
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto q
	}
	u = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), u)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto r
	}
	v = h
s:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
q:
	p = o
	goto p
r:
	v = base.F64_add(h, u)
	goto s
h:
	y = float64(1)
	goto i
}
func Fn4069(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, D, i, d, e, E, f, g, F, j, k, l int32
	var G, H, I, n, o, p int32
	var q, J, K, L, N, O, P, Q, R, r, s, t, S, T, U, V int64
	var W, X, Y, c, u, h, v, w, x, y float64
	z = m.G0
	b = z - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 9 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn8798(m, b+112, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if base.I32_wrap_i64(r) != 4 {
		goto f
	}
	s = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9070(m, b+96, 6, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	w = Y
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	x = float64(0)
	if base.F64_gt(w, x) != 0 {
		goto h
	}
	y = x
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2176
	return
a:
	return
d:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if L == 7 {
		goto j
	}
	e = i
k:
	if e == 0 {
		f = i
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
l:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[34])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	X = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = X
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	goto e
j:
	e = base.I32_trunc_sat_f64_u(W)
	goto k
c:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9162(m, b+96, b+64, 46304, 2998536)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
f:
	if r == 1 {
		n = b + 112
		goto n
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn9067(m, b+96, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = b + 96
n:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
p:
	w = base.F64_convert_i32_u(p & 4)
	goto g
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto q
	}
	u = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), u)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto r
	}
	v = h
s:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
q:
	p = o
	goto p
r:
	v = base.F64_add(h, u)
	goto s
h:
	y = float64(1)
	goto i
}
func Fn4088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, o, p, q, r int32
	var d, s, t, u, v, w, x, y, z, A, B, C, D, c, E, F int64
	var G, H, I, J, K, L, N, O int64
	_ = p
	e = m.G0
	b = e - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(f-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	Fn10157(m, b+256, b+160, 97528, 4394328)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	i = Fn10129(m, b+144, 481304, 4)
	a = m.M
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if j != 9 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	Fn8799(m, b+224, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
e:
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
f:
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto g
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2320
	return
a:
	return
c:
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn10157(m, b+224, b+96, 317016, 4394472)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = Fn10113(m, o+4430, l2)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	Fn4088(m, b+240, b+80, l2, b+64, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto f
d:
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	Fn10157(m, b+224, b+128, 46288, 4394400)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto e
g:
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto h
}
func Fn4289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, e, f, c, o, p, g, q, r, s, t int32
	var h, u, v, w, x, y, d, i, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N, O, P, Q int64
	var R, S, T float64
	j = m.G0
	b = j - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn8774(m, b+176, b+144, b+128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_eq(R, float64(0)) != 0 {
		goto c
	}
	S = *(*float64)(unsafe.Add(a, uint32(l3)))
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e = 4
	Fn9120(m, b+192, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*float64)(unsafe.Add(a, uint32(b)+192))
	c = f + base.I32_trunc_sat_f64_u(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(y)
	o = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(o)
	p = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(p)
	d = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	if g != 0 {
		goto d
	}
	q = Fn10115(m, 586864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(q)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn9394(m, b+176, b+64, 2343480, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn9304(m, b+176, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 2256
	return
a:
	return
c:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	Fn9873(m, b+176, b+112, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto e
}
func Fn4433(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, k, c, d, C, e, i, D, l, n, o, E, F int32
	var p, f, G, g, j, H, q, r, s, I int32
	var t, J, K, L, N, h, u, O, P, Q, R, S, T, v, w int64
	var U, V, x, y, W, X float64
	z = m.G0
	b = z - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+96)) < 131073 {
		goto c
	}
	Fn8678(m, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 7 {
		goto h
	}
	d = k
i:
	if d == 0 {
		e = k
		goto j
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = C
j:
	if e == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[36])))
	if int32(uint32(i)>>16) != e {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + D
	n = i & 65535
	o = n << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	V = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = V
k:
	h = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	u = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	if 1 < uint64(h+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+80))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) != 1 {
		goto b
	}
e:
	m.G0 = b + 2144
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(U)
	goto i
d:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	Fn9162(m, b+48, b+32, 430920, 4172712)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto k
b:
	p = 0
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Q == 7 {
		goto m
	}
	f = p
n:
	if f == 0 {
		g = p
		goto o
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = G
o:
	if g == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[37])))
	if int32(uint32(j)>>16) != g {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + H
	r = j & 65535
	s = r << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	X = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = X
g:
	v = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto e
l:
	if h == 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	F = Fn10003(m, b+16)
	a = m.M
	if F != 0 {
		goto e
	}
	goto b
m:
	f = base.I32_trunc_sat_f64_u(W)
	goto n
f:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn9162(m, b+48, b, 130592, 4172784)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, c, d, A, B, C, D, E, F int64
	var e, f, g, G, H, I, J, K, L, N, O int64
	var P float64
	h = m.G0
	b = h - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	Fn10157(m, b+240, b+160, 214592, 5863128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	Fn10157(m, b+224, b+144, 368, 5863200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	Fn10157(m, b+208, b+128, 268120, 5863272)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	d = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	Fn10157(m, b+192, b+112, 433120, 5863344)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	Fn9870(m, b+208, b+96, b+80, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if e == 0 {
		goto e
	}
	if e != 7 {
		goto d
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(P) != 0 {
		goto d
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto f
	}
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2320
	return
a:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto g
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
g:
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto b
}
func Fn4622(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, d, e, s, g, t, u, v, h, f, i, c, w int32
	var j, x, y, z int32
	var A, B, C, D float64
	var k, l, E, F, G, H, I, J, n, K, L, N, o, O, P, Q int64
	var R, S, T, U int64
	p = m.G0
	b = p - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	g = d + s
	A = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = A
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	l = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	Fn10157(m, b+240, b+128, 721248, 5648424)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn10157(m, b+224, b+112, 721928, 5648496)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	Fn10157(m, b+208, b+96, 455464, 5648568)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = 0
	f = 2
	i = Fn10106(m, h, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+i))) = h
	Fn9120(m, b+192, f)
	a = m.M
	C = *(*float64)(unsafe.Add(a, uint32(b)+192))
	c = d + base.I32_trunc_sat_f64_u(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(J)
	w = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = B
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if j != 0 {
		goto c
	}
	x = Fn10115(m, 758520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(x)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	Fn9394(m, b+144, b+80, 2504760, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	D = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = D
	o = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	goto d
}
func Fn4689(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, z, g, c, d, A, e, f, B, h, i, j int32
	var C, D int32
	var k, l, E, F, n, G, H, I, J, K, L, o, p, q, r, N int64
	var O, s int64
	var t, u, P, Q float64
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
	k = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn9906(m, b+160, b+96, b+80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(n+-1) {
		goto g
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+160))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto c
	}
d:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
h:
	m.G0 = b + 2240
	return
a:
	return
c:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if I == 7 {
		goto i
	}
	d = g
j:
	if d == 0 {
		e = g
		goto k
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = A
k:
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[39])))
	if int32(uint32(f)>>16) != e {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + B
	i = f & 65535
	j = i << 3
	J = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Q = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = Q
f:
	o = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
g:
	if n == 0 {
		goto d
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	z = Fn10003(m, b+64)
	a = m.M
	if z == 0 {
		goto d
	}
	goto c
i:
	d = base.I32_trunc_sat_f64_u(P)
	goto j
e:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn9162(m, b+128, b+48, 306056, 3527448)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r int32
	var d, s, t, u, v, w, x, y, z, A, B, C, D, f, g, e int64
	var E, F, h, c, i, j, G, H, I, J int64
	k = m.G0
	b = k - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if s&4294967167 != 67 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if z&4294967167 != 67 {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
c:
	f = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4692033380382932992
	E = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4692031593676537856
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4692032005993398272
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	Fn10143(m, b+272, 5, b+176)
	a = m.M
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	j = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn9118(m, b+160, b+64, b+48, b+32, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn10015(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	Fn9072(m, b+256, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	Fn9072(m, b+256, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5110(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var o, a, p, q, r, e, f, s, t, u, v, w, x, y int32
	var c, g, z, A, B, d, h, i, C, D, E, F, j, G, H, I int64
	var J, K, L, k int64
	var N, l, O, n float64
	o = m.G0
	a = o - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+240)) < 131073 {
		goto b
	}
	Fn8678(m, a+240)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	r = *(*int32)(unsafe.Add(b, _consts[0]))
	e = r + l1
	N = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = N
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	g = base.I64_extend_i32_u(f) & 255
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = g
	z = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	Fn10157(m, a+208, a+112, 265936, 4612920)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = B
	Fn9067(m, a+144, a+96)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	l = *(*float64)(unsafe.Add(b, uint32(a)+144))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = l
	if base.I32_wrap_i64(d) != 4 {
		goto c
	}
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = h
	i = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	Fn9085(m, a+176, a+64)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = F
	Fn9070(m, a+160, 1, a+48, a+32)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	if f&255 != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = 4607182418800017408
	j = 1
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	if d == j {
		n = l
		goto f
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = H
	Fn9067(m, a+144, a+80)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(b, uint32(a)+144))
	n = O
f:
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = base.F64_add(n, float64(-1))
	goto d
e:
	I = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
	Fn9166(m, a+144, a+16, 265936, a, 4612992, 1)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(l0))) = k
	m.G0 = a + 2288
	return
}
func Fn5161(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, h, c, d, u, e, g, v, i, j, k, w, x int32
	var y, z, A, B int32
	var f, C, D, E, F, l, n, G, H, I, J, K, L, N, O, o int64
	var p int64
	var P, Q, q float64
	r = m.G0
	b = r - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if C == 7 {
		goto d
	}
	d = h
e:
	if d == 0 {
		e = h
		goto f
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = u
f:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[40])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + v
	j = g & 65535
	k = j << 3
	D = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	Q = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = Q
g:
	l = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn10157(m, b+128, b+80, 622128, 5997912)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn9900(m, b+160, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	Fn10157(m, b+144, b+32, 622144, 5997984)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	Fn10157(m, b+112, b+16, 139696, 5998056)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	B = Fn10129(m, b, 622424, 11)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if B != 0 {
		goto h
	}
	q = float64(1)
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2224
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(P)
	goto e
c:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn9162(m, b+112, b+96, 874088, 5997840)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto g
h:
	q = float64(0)
	goto i
}
func Fn5235(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var o, a, p, q, d, r, s, e, t, u int32
	var c, f, g, v, w, x, y, h, i, z, A, j, B, C, k, D int64
	var E, l, F, G, n int64
	var H, I float64
	o = m.G0
	a = o - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+240)) < 131073 {
		goto d
	}
	Fn8678(m, a+240)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d < 6 {
		goto b
	}
	H = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(H) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	g = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	v = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	Fn9293(m, a+224, a+112, a+96)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	i = 4672772685443366912
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	z = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = A
	Fn9233(m, a+208, a+80, a+64)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+216))
	if e < 6 {
		goto c
	}
	I = *(*float64)(unsafe.Add(b, uint32(a)+208))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(I) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = C
	k = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn9293(m, a+192, a+48, a+32)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = l
	F = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = G
	n = 4672774884466622464
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = n
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	Fn9233(m, l0, a+16, a)
	b = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = a + 2288
		return
	}
a:
	return
b:
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = y
	goto e
c:
	D = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = E
	goto f
}
func Fn5316(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, D, i, d, e, E, f, g, F, j, k, l int32
	var G, H, I, n, o, p int32
	var q, J, K, L, N, O, P, Q, R, r, s, t, S, T, U, V int64
	var W, X, Y, c, u, h, v, w, x, y float64
	z = m.G0
	b = z - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 9 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn8798(m, b+112, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if base.I32_wrap_i64(r) != 4 {
		goto f
	}
	s = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9070(m, b+96, 6, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	w = Y
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	x = float64(0)
	if base.F64_gt(w, x) != 0 {
		goto h
	}
	y = x
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2176
	return
a:
	return
d:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if L == 7 {
		goto j
	}
	e = i
k:
	if e == 0 {
		f = i
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
l:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[41])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	X = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = X
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	goto e
j:
	e = base.I32_trunc_sat_f64_u(W)
	goto k
c:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9162(m, b+96, b+64, 46304, 2998320)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
f:
	if r == 1 {
		n = b + 112
		goto n
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn9067(m, b+96, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = b + 96
n:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
p:
	w = base.F64_convert_i32_u(p & 2)
	goto g
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto q
	}
	u = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), u)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto r
	}
	v = h
s:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
q:
	p = o
	goto p
r:
	v = base.F64_add(h, u)
	goto s
h:
	y = float64(1)
	goto i
}
func Fn5369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, f, t, u int32
	var g, v, w, d, x, y, h, i, z, A, c, j, B, C, D, E int64
	var F, G, H, I, J, K, L, N, O int64
	var e, k, P float64
	l = m.G0
	b = l - 2288
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+224)) < 131073 {
		goto d
	}
	Fn8678(m, b+224)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	Fn10157(m, b+2272, b+160, 141216, 3787440)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	d = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = e
	if 1 < uint64(d+-1) {
		goto e
	}
	k = float64(0)
	if base.F64_gt(e, k)|base.F64_lt(e, k) != 1 {
		goto b
	}
f:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	f = s + l1
	P = *(*float64)(unsafe.Add(a, uint32(f)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = P
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	B = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn9933(m, b+208, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto g
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 2288
	return
a:
	return
b:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto h
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
e:
	if d == 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	q = Fn10003(m, b+144)
	a = m.M
	if q != 0 {
		goto f
	}
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
g:
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto c
}
func Fn5427(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, d, c, q, e, r, s, t, u int32
	var v, w, x, y, z, A float64
	var B, f, C, D, E, g, h, F, G, H, I, i, j, k, l, J int64
	var K, L, N, O, P, Q, R int64
	n = m.G0
	b = n - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = d + q
	v = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = v
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	w = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = w
	f = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	C = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	Fn10157(m, b+288, b+160, 376, 3617592)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	Fn8763(m, b+192, b+144)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	h = 4688576103508344832
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn9218(m, b+272, b+128, b+112, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	x = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = x
	y = *(*float64)(unsafe.Add(a, uint32(c)+56))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	z = *(*float64)(unsafe.Add(a, uint32(c)+40))
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	A = *(*float64)(unsafe.Add(a, uint32(c)+24))
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	J = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = y
	L = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	Fn9924(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2384
		return
	}
a:
	return
}
func Fn5773(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, g, h, i, j, k, l, n, d, o, p, q, r, s int32
	var c, t, u, v, w, x, y, z, A, e, B, C, D, E, F, G int64
	var H, I, J, K, L, N, O int64
	var P float64
	f = m.G0
	a = f - 2336
	m.G0 = a
	if 33030144 <= uint32(a+288) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(g-(a+288)) < 131073 {
		goto b
	}
	Fn8678(m, a+288)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = u
	Fn10157(m, a+272, a+160, 139696, 5276904)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = w
	j = Fn10129(m, a+144, 102208, 10)
	b = m.M
	if j == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = y
	Fn10157(m, a+256, a+128, 183536, 5277552)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = A
	Fn5774(m, l0, l1, a+112)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.G0 = a + 2336
	return
a:
	return
d:
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	d = n + l1
	P = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = P
	e = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	B = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = B
	Fn10157(m, a+224, a+96, 188328, 5277624)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = D
	Fn10157(m, a+208, a+80, 594416, 5277696)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = F
	Fn10157(m, a+192, a+64, 183536, 5277768)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = H
	Fn5774(m, a+176, l1, a+48)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = O
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, p, q, r, d, s, t, u, c, v int32
	var e, f, w, x, g, y, z, A, B, C, D, E, F, G, h, H int64
	var I, J, K, L, N, O, P, Q, R int64
	var i, j, S, k, l float64
	n = m.G0
	b = n - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(f+-1) {
		goto f
	}
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto d
	}
a:
	c = l5
e:
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto g
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2256
	return
b:
	return
d:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	d = r + l1
	S = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(l1)
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	Fn10157(m, b+160, b+112, 250344, 4372152)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn9876(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(h+-1) {
		goto i
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+144))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto a
	}
	c = l4
	goto e
f:
	if f == 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	q = Fn10003(m, b+128)
	a = m.M
	if q == 0 {
		goto a
	}
	goto d
i:
	if h == 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	u = Fn10003(m, b+32)
	a = m.M
	if u != 0 {
		c = l4
		goto e
	}
	goto a
g:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto h
}
func Fn6100(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, w, x, y int32
	var c, z, A, d, B, C, e, f, D, E, g, h, i, j, F, G int64
	var H, I, J, K, L, N int64
	var O, k, l, n, P, Q float64
	o = m.G0
	b = o - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r != 72 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(O))))
	k = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = k
	n = k
h:
	if base.F64_eq(n, float64(0)) != 0 {
		goto d
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Fn9916(m, b+160, b+96, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	Fn9902(m, b+192, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	j = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	Fn9877(m, b+176, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if H != 1 {
		goto f
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if I != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	P = *(*float64)(unsafe.Add(a, uint32(b)+192))
	Q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(P, Q)
b:
	m.G0 = b + 2272
	return
a:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto b
i:
	if base.I32_wrap_i64(d) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(l) != 0 {
		goto e
	}
	goto d
g:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn9872(m, b+208, b+112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+208))
	d = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if d != 1 {
		goto i
	}
	n = l
	goto h
f:
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn9558(m, l0, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, c, p, d, q, r, s, t, u int32
	var e, f, v, w, x, g, y, z, A, B, C, D, h, i, j, E int64
	var F, G, H, I, J, K, L, N int64
	var O, P, Q, R float64
	k = m.G0
	b = k - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	c = o + l1
	O = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = O
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn9900(m, b+208, b+144, b+128)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if g == 0 {
		goto e
	}
	if g != 7 {
		goto c
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(P) != 0 {
		goto c
	}
e:
	Q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = Q
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(d)
	switch d + -11 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	Fn10157(m, b+176, b+80, 293344, 6064872)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	R = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = R
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	Fn9901(m, b+160, b+64, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto h
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2272
	return
a:
	return
f:
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	Fn8796(m, b+176, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
g:
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn8760(m, b+176, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
h:
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto i
}
func Fn6161(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, D, i, d, e, E, f, g, F, j, k, l int32
	var G, H, I, n, o, p int32
	var q, J, K, L, N, O, P, Q, R, r, s, t, S, T, U, V int64
	var W, X, Y, c, u, h, v, w, x, y float64
	z = m.G0
	b = z - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 9 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn8798(m, b+112, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if base.I32_wrap_i64(r) != 4 {
		goto f
	}
	s = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9070(m, b+96, 6, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	w = Y
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	x = float64(0)
	if base.F64_gt(w, x) != 0 {
		goto h
	}
	y = x
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2176
	return
a:
	return
d:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if L == 7 {
		goto j
	}
	e = i
k:
	if e == 0 {
		f = i
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
l:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[44])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	X = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = X
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	goto e
j:
	e = base.I32_trunc_sat_f64_u(W)
	goto k
c:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9162(m, b+96, b+64, 46304, 2997240)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
f:
	if r == 1 {
		n = b + 112
		goto n
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn9067(m, b+96, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = b + 96
n:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
p:
	w = base.F64_convert_i32_u(p & 1)
	goto g
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto q
	}
	u = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), u)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto r
	}
	v = h
s:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
q:
	p = o
	goto p
r:
	v = base.F64_add(h, u)
	goto s
h:
	y = float64(1)
	goto i
}
func Fn6294(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, k, c, d, w, e, g, x, l, n, o, y, p int32
	var z, A, h, B int32
	var q, C, D, E, F, i, G, H, I, j, J, K, L, N, O, P int64
	var Q, R int64
	var S, T, U, r, f, s float64
	t = m.G0
	b = t - 2176
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C == 7 {
		goto f
	}
	d = k
g:
	if d == 0 {
		e = k
		goto h
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = w
h:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[45])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + x
	n = g & 65535
	o = n << 3
	D = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = D
	T = *(*float64)(unsafe.Add(a, uint32(l+o+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = T
i:
	i = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	G = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	if base.B2i32(i == 0) == 0 {
		goto j
	}
	f = float64(0)
d:
	s = float64(0)
	h = base.F64_gt(f, s) | base.F64_lt(f, s)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_s(h)
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		goto k
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn10004(m, l0, b+16, b)
	a = m.M
l:
	m.G0 = b + 2176
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(S)
	goto g
c:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	Fn9162(m, b+2160, b+64, 214592, 3682320)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto i
m:
	if base.B2i32(j == 0) == 0 {
		goto n
	}
	h = 0
	goto e
j:
	U = *(*float64)(unsafe.Add(a, uint32(b)+96))
	p = base.B2i32(i != 7) | base.B2i32(base.I32_trunc_sat_f64_u(U) != 0)
	if p == 0 {
		f = base.F64_convert_i32_u(p)
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	Fn10157(m, b+80, b+48, 128032, 3682392)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+80))
	j = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = r
	if 1 < uint64(j+-1) {
		goto m
	}
	f = r
	goto d
n:
	J = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	A = Fn10003(m, b+32)
	a = m.M
	h = A
	goto e
k:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto l
}
func Fn6721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, e, d, c, s, f, t, u, v, w, x, y, z int32
	var g, h, i, j, A, k, l, B, C, D, E, F, G, H, I, n int64
	var J, K, L, N, o int64
	var O, P, Q, R float64
	p = m.G0
	b = p - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = e + d
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = O
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	P = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = P
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + s
	Q = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Q
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn10157(m, b+160, b+112, 127168, 5589312)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn9876(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn10157(m, b+128, b+32, 721928, 5589384)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	R = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = R
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = Fn10113(m, w+6237, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(x)
	if base.I32_wrap_i64(n) != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn9166(m, b+144, b+16, 244040, b, 5590464, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2240
	return
}
func Fn6748(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, D, i, d, e, E, f, g, F, j, k, l int32
	var G, H, I, n, o, p int32
	var q, J, K, L, N, O, P, Q, R, r, s, t, S, T, U, V int64
	var W, X, Y, c, u, h, v, w, x, y float64
	z = m.G0
	b = z - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 9 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn8798(m, b+112, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if base.I32_wrap_i64(r) != 4 {
		goto f
	}
	s = 4643211215818981376
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9070(m, b+96, 6, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	w = Y
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	x = float64(0)
	if base.F64_gt(w, x) != 0 {
		goto h
	}
	y = x
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2176
	return
a:
	return
d:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if L == 7 {
		goto j
	}
	e = i
k:
	if e == 0 {
		f = i
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
l:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[46])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	X = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = X
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	goto e
j:
	e = base.I32_trunc_sat_f64_u(W)
	goto k
c:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9162(m, b+96, b+64, 46304, 2999832)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
f:
	if r == 1 {
		n = b + 112
		goto n
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn9067(m, b+96, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = b + 96
n:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
p:
	w = base.F64_convert_i32_u(p & 256)
	goto g
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto q
	}
	u = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), u)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto r
	}
	v = h
s:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
q:
	p = o
	goto p
r:
	v = base.F64_add(h, u)
	goto s
h:
	y = float64(1)
	goto i
}
func Fn6769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, e, d, c, s, f, t, u, v, w, x, y, z int32
	var g, h, i, j, A, k, l, B, C, D, E, F, G, H, I, n int64
	var J, K, L, N, o int64
	var O, P, Q, R float64
	p = m.G0
	b = p - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = e + d
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = O
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	P = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = P
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + s
	Q = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Q
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn10157(m, b+160, b+112, 127168, 5567208)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn9876(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn10157(m, b+128, b+32, 721928, 5567280)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	R = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = R
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = Fn10113(m, w+6176, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(x)
	if base.I32_wrap_i64(n) != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn9166(m, b+144, b+16, 721656, b, 5570880, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2240
	return
}
func Fn6939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, d, p, q, r, s int32
	var c, t, u, v, w, x, y, z, A, e, B, C, D, f, g, E int64
	var F, G, H, I, J, K, L, N, O int64
	var P float64
	h = m.G0
	b = h - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	j = m.ExcPending
	if j != 0 {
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
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	Fn10157(m, b+256, b+160, 97528, 2973696)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	l = Fn10129(m, b+144, 244416, 15)
	a = m.M
	if l == 0 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	Fn10157(m, b+240, b+128, 133880, 2973768)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l3))) = A
c:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(l1)
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	d = o + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	P = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	Fn10157(m, b+224, b+112, 376, 2973840)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn8763(m, b+192, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = 4687680963604381696
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	Fn9218(m, b+208, b+80, b+64, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
}
func Fn7111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, e, d, c, s, f, t, u, v, w, x, y, z int32
	var g, h, i, j, A, k, l, B, C, D, E, F, G, H, I, n int64
	var J, K, L, N, o int64
	var O, P, Q, R float64
	p = m.G0
	b = p - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = e + d
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = O
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	P = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = P
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + s
	Q = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Q
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn10157(m, b+160, b+112, 127168, 5548200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn9876(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn10157(m, b+128, b+32, 721928, 5548272)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	R = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = R
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = Fn10113(m, w+6126, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(x)
	if base.I32_wrap_i64(n) != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn9166(m, b+144, b+16, 721656, b, 5549136, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2240
	return
}
func Fn7192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, e, d, c, s, f, t, u, v, w, x, y, z int32
	var g, h, i, j, A, k, l, B, C, D, E, F, G, H, I, n int64
	var J, K, L, N, o int64
	var O, P, Q, R float64
	p = m.G0
	b = p - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = e + d
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = O
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	P = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = P
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + s
	Q = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Q
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn10157(m, b+160, b+112, 127168, 5607024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn9876(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn10157(m, b+128, b+32, 721928, 5607096)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	R = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = R
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = Fn10113(m, w+6298, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(x)
	if base.I32_wrap_i64(n) != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn9166(m, b+144, b+16, 244040, b, 5612136, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2240
	return
}
func Fn7223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r int32
	var d, s, t, u, v, w, x, y, z, A, B, C, D, f, g, e int64
	var E, F, h, c, i, j, G, H, I, J int64
	k = m.G0
	b = k - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if s&4294967167 != 67 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if z&4294967167 != 67 {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
c:
	f = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4692032693188165632
	E = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4692031593676537856
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4692032005993398272
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	Fn10143(m, b+272, 5, b+176)
	a = m.M
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	j = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn9118(m, b+160, b+64, b+48, b+32, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn10015(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	Fn9072(m, b+256, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	Fn9072(m, b+256, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7228(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, h, f, i, e, d, t, u, v, w, x, y int32
	var z, A, B, C, j, c, D, k, E, F, G int32
	var l, n, o, H, I, J, g, K, L int64
	var N, O float64
	p = m.G0
	b = p - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+128)) < 131073 {
		goto a
	}
	Fn8678(m, b+128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	s = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, s, 1)
	a = m.M
	i = h + f
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = N
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	e = 0
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	t = Fn10113(m, d+4407, e)
	a = m.M
	u = Fn10113(m, d+4408, e)
	a = m.M
	v = Fn10113(m, d+4409, e)
	a = m.M
	w = Fn10113(m, d+4410, f)
	a = m.M
	x = Fn10113(m, d+4411, e)
	a = m.M
	y = Fn10113(m, d+4412, e)
	a = m.M
	z = Fn10113(m, d+4413, e)
	a = m.M
	A = Fn10113(m, d+4414, e)
	a = m.M
	B = Fn10113(m, d+4415, e)
	a = m.M
	C = Fn10113(m, d+4416, f)
	a = m.M
	j = 10
	Fn9120(m, b+112, j)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+112))
	c = h + base.I32_trunc_sat_f64_u(O)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 434041037028460038
	D = 1542
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(D)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(x)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(y)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = base.F64_convert_i32_u(A)
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = base.F64_convert_i32_u(B)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(C)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	if k != 0 {
		goto d
	}
	E = Fn10115(m, 509936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(E)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	H = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	Fn9394(m, b+80, b+48, 2309280, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	K = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn9311(m, l0, b+16, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		m.G0 = b + 2176
		return
	}
b:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(k)
	goto e
}
func Fn7328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var n, b, o, p, q, f, r, g, e, s, t, c, u int32
	var v, h, i float64
	var d, j, w, x, y, z, A, B, C, k, l, D, E, F, G, H int64
	var I, J, K, L, N, O, P, Q, R, S, T int64
	n = m.G0
	b = n - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+240)) < 131073 {
		goto c
	}
	Fn8678(m, b+240)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = q + l1
	v = *(*float64)(unsafe.Add(a, uint32(f)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = v
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn9933(m, b+192, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	i = *(*float64)(unsafe.Add(a, uint32(b)+192))
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if l != 1 {
		goto e
	}
	if k != 1 {
		goto a
	}
	if base.F64_ne(i, h) != 0 {
		goto a
	}
	c = l5
b:
	L = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2288
	return
d:
	return
a:
	c = l4
	goto b
e:
	g = base.I32_wrap_i64(k)
	e = base.I32_wrap_i64(l)
	if e&-129 != 67 {
		goto h
	}
	if g&-129 == 67 {
		goto i
	}
h:
	if e != g {
		goto a
	}
	if e != 4 {
		goto j
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	s = Fn10146(m, b+80, b+64)
	a = m.M
	if s != 0 {
		goto a
	}
	c = l5
	goto b
i:
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	t = Fn10130(m, b+48, b+32)
	a = m.M
	if t != 0 {
		c = l5
		goto b
	}
	goto a
j:
	if base.I32_trunc_sat_f64_u(i) != base.I32_trunc_sat_f64_u(h) {
		goto a
	}
	c = l5
	goto b
f:
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto g
}
func Fn7385(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, d, c, q, g, r, e, s, h, t, u, v int32
	var w, f, i, x, y, z, A, B, C, D, E, F, G, H, j, I int64
	var J, K, k, l, L, N, O, P int64
	var Q, R, S, T, U float64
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	g = d + q
	w = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	Q = *(*float64)(unsafe.Add(a, uint32(g)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = Q
	Fn9120(m, b+224, 2)
	a = m.M
	R = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = R
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	Fn9876(m, l0, b+128, b+112, b+96, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	S = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = S
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	Fn9120(m, b+176, 2)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	T = *(*float64)(unsafe.Add(a, uint32(b)+224))
	e = d + base.I32_trunc_sat_f64_u(T)
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(H)
	U = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = U
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(s)
	h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if h != 0 {
		goto c
	}
	t = Fn10115(m, 753792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(t)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn9394(m, b+176, b+64, 2499216, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	l = 4694346684128296960
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn9304(m, b+176, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(h)
	goto d
}
func Fn7464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var n, a, o, p, q, d, r, s, t, u, v int32
	var w, x float64
	var f, y, g, z, c, h, A, B, e, i, j, k, l, C, D, E int64
	var F, G, H, I, J, K, L int64
	n = m.G0
	a = n - 2416
	m.G0 = a
	if 33030144 <= uint32(a+368) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(o-(a+368)) < 131073 {
		goto b
	}
	Fn8678(m, a+368)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	d = q + l1
	w = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = w
	f = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	y = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = y
	Fn10157(m, a+336, a+176, 195712, 2901912)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = x
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	z = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = z
	Fn10157(m, a+304, a+160, 186552, 2901984)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	h = 1
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	A = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = B
	Fn9870(m, a+288, a+144, a+128, a+112)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = e
	i = 4683253230279327744
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	k = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = k
	l = 2
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = j
	C = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = k
	Fn9933(m, a+272, a+96, a+80, a+64, a+48, a+32)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if v == 0 {
		goto c
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = I
	J = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = J
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2416
	return
a:
	return
c:
	K = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(l0))) = L
	goto d
}
func Fn7525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var l, a, n, o, p, d, q, r, s, t int32
	var u, v float64
	var g, w, e, h, c, i, j, x, y, k, f, z, A, B, C, D int64
	var E, F, G, H, I, J int64
	l = m.G0
	a = l - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(n-(a+304)) < 131073 {
		goto b
	}
	Fn8678(m, a+304)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	d = p + l1
	u = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = u
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	w = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = w
	Fn10157(m, a+272, a+160, 6328, 2795784)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e
	h = 4682022327012032512
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = h
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	i = 4681747998860902400
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	j = 4685644118313926656
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	x = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = j
	Fn9933(m, a+192, a+144, a+128, a+112, a+96, a+80)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = v
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = k
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	z = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = B
	Fn9870(m, a+192, a+64, a+48, a+32)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = D
	t = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if t == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = G
	H = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = H
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2352
	return
a:
	return
c:
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(l0))) = J
	goto d
}
func Fn7540(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, g, c, h, d, r, i, s, t, u, v int32
	var j, w, x, k, y, z, A, e, l, n, B, C, D, E, F, G int64
	var f, H, I, J, K, L, N int64
	var O, P, Q float64
	o = m.G0
	a = o - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+336)) < 131073 {
		goto b
	}
	Fn8678(m, a+336)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = j
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	c = g + l1
	w = int64(*(*uint8)(unsafe.Add(b, uint32(c)+112)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = w
	O = *(*float64)(unsafe.Add(b, uint32(c)+104))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = O
	x = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = x
	P = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = P
	h = 2
	Fn9120(m, a+288, h)
	b = m.M
	Fn9120(m, a+272, h)
	b = m.M
	Q = *(*float64)(unsafe.Add(b, uint32(a)+272))
	d = g + base.I32_trunc_sat_f64_u(Q)
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(h)
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = 4607182418800017408
	r = 1
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(r)
	i = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[51])))
	if i != 0 {
		goto c
	}
	s = Fn10115(m, 536728)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = base.F64_convert_i32_u(s)
	k = 72
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = k
	y = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	Fn9394(m, a+224, a+160, 2326848, a+144)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	l = 4681387359046991872
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = n
	B = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	D = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = n
	F = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = G
	Fn9933(m, a+256, a+128, a+112, a+96, a+80, a+64)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	H = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = L
	N = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = N
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = a + 2384
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(i)
	goto d
}
func Fn7649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, e, d, c, s, f, t, u, v, w, x, y, z int32
	var g, h, i, j, A, k, l, B, C, D, E, F, G, H, I, n int64
	var J, K, L, N, o int64
	var O, P, Q, R float64
	p = m.G0
	b = p - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = e + d
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = O
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	P = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = P
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + s
	Q = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Q
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn10157(m, b+160, b+112, 127168, 5612208)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn9876(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn10157(m, b+128, b+32, 721928, 5612280)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	R = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = R
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = Fn10113(m, w+6306, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(x)
	if base.I32_wrap_i64(n) != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn9166(m, b+144, b+16, 244040, b, 5614584, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2240
	return
}
func Fn7736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, i, d, e, x, f, g, y, j, k, l, z, A int32
	var n, h, B, C, c int32
	var D, E, o, p float64
	var F, G, H, I, q, r, J, K, L, N, s, t, O, P, Q, R int64
	var S, T, U, V int64
	u = m.G0
	b = u - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+176)) < 131073 {
		goto c
	}
	Fn8678(m, b+176)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
c:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if F == 7 {
		goto e
	}
	e = i
f:
	if e == 0 {
		f = i
		goto g
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = x
g:
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[52])))
	if int32(uint32(g)>>16) != f {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + y
	k = g & 65535
	l = k << 3
	G = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	E = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = E
h:
	q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	Fn9870(m, b+128, b+96, b+80, b+64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	p = *(*float64)(unsafe.Add(a, uint32(b)+128))
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if t != 1 {
		goto i
	}
	c = base.B2i32(s == 1) & base.F64_eq(p, o)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = b + 2224
	return
b:
	return
e:
	e = base.I32_trunc_sat_f64_u(D)
	goto f
d:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	Fn9162(m, b+144, b+112, 430256, 3736248)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto h
i:
	n = base.I32_wrap_i64(s)
	h = base.I32_wrap_i64(t)
	if h&-129 != 67 {
		goto j
	}
	if n&-129 == 67 {
		O = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
		P = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
		Q = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b))) = Q
		R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
		B = Fn10130(m, b+16, b)
		a = m.M
		c = B
		goto a
	}
j:
	if h != n {
		c = 0
		goto a
	}
	if h == 4 {
		S = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
		T = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
		U = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
		V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
		C = Fn10146(m, b+48, b+32)
		a = m.M
		c = base.B2i32(C == 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(p) == base.I32_trunc_sat_f64_u(o))
	goto a
}
func Fn7986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, f, c, q, e, r, s, t, u, v int32
	var d, g, h, i, w, x, y, z, A, B, j, k, C, D, E, F int64
	var G, H, I, J, K, L, N, O, l int64
	var P, Q, R, S, T float64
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = f + q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	P = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = P
	if g != 6 {
		goto d
	}
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Q = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	R = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = R
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn8974(m, b+240, b+80, b+64, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn7982(m, b+176, u, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		m.G0 = b + 2320
		return
	}
a:
	return
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	Fn10157(m, b+224, b+160, 26152, 6243864)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = S
	T = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = T
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	C = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8191(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, e, f, g, h, i, j, k, l, n, o, t, c int32
	var u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q, R, S, T int64
	var d, p float64
	q = m.G0
	b = q - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
b:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	e = Fn10129(m, b+176, 591304, 14)
	a = m.M
	if e != 0 {
		c = e
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	f = Fn10129(m, b+160, 591328, 20)
	a = m.M
	if f != 0 {
		c = f
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	g = Fn10129(m, b+144, 591352, 17)
	a = m.M
	if g != 0 {
		c = g
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	h = Fn10129(m, b+128, 591376, 21)
	a = m.M
	if h != 0 {
		c = h
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	i = Fn10129(m, b+112, 591408, 21)
	a = m.M
	if i != 0 {
		c = i
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	j = Fn10129(m, b+96, 591440, 18)
	a = m.M
	if j != 0 {
		c = j
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	k = Fn10129(m, b+80, 591464, 19)
	a = m.M
	if k != 0 {
		c = k
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	l = Fn10129(m, b+64, 591488, 19)
	a = m.M
	if l != 0 {
		c = l
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	n = Fn10129(m, b+48, 591512, 19)
	a = m.M
	if n != 0 {
		c = n
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	o = Fn10129(m, b+32, 591536, 26)
	a = m.M
	if o != 0 {
		c = o
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	t = Fn10129(m, b+16, 591568, 20)
	a = m.M
	c = t
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	d = base.F64_convert_i32_s(c)
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	p = float64(0)
	if base.F64_gt(d, p)|base.F64_lt(d, p) != 0 {
		goto d
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	u = Fn10129(m, b, 591592, 20)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(u)
d:
	m.G0 = b + 2240
	return
c:
	return
}
func Fn8238(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, j, c, d, y, e, h, z, k, l, n, A, B int32
	var C, o, f, D, g, i, E, p, q, r, F, G, H int32
	var I, J, K float64
	var L, N, O, P, s, t, Q, R, S, T, U, V, W, u int64
	v = m.G0
	b = v - 2176
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+96)) < 131073 {
		goto b
	}
	Fn8678(m, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if L == 7 {
		goto f
	}
	d = j
g:
	if d == 0 {
		e = j
		goto h
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = y
h:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[53])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + z
	l = h & 65535
	n = l << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = N
	J = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = J
i:
	s = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	Fn9881(m, b+2160, b+48, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 4607182418800017408
	o = 0
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S == 7 {
		goto k
	}
	f = o
l:
	if f == 0 {
		g = o
		goto m
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = D
m:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[54])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + E
	q = i & 65535
	r = q << 3
	*(*int64)(unsafe.Add(a, uint32(p+r+i&65528)+8)) = 4607182418800017408
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))) = uint8(F)
e:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2176
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(I)
	goto g
c:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9162(m, b+2160, b+64, 431264, 3698304)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
j:
	Fn10017(m, 42, 96824)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f = base.I32_trunc_sat_f64_u(K)
	goto l
d:
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn9166(m, b+2160, b+16, 431296, b, 3698376, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn8297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, e, d, c, s, f, t, u, v, w, x, y, z int32
	var g, h, i, j, A, k, l, B, C, D, E, F, G, H, I, n int64
	var J, K, L, N, o int64
	var O, P, Q, R float64
	p = m.G0
	b = p - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = e + d
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = O
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	P = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = P
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + s
	Q = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Q
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn10157(m, b+160, b+112, 127168, 5588664)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn9876(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn10157(m, b+128, b+32, 721928, 5588736)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	R = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = R
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = Fn10113(m, w+6234, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(x)
	if base.I32_wrap_i64(n) != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn9166(m, b+144, b+16, 244040, b, 5589240, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2240
	return
}
func Fn8322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, q, r, s, d, t, u, v, w int32
	var c, e, f, x, y, g, z, A, h, B, C, D, i, j, E, F int64
	var G, H, I, J, K, L, N, O, P, Q int64
	var k, l, R float64
	n = m.G0
	b = n - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(o-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	e = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn9906(m, l0, b+160, b+144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	k = *(*float64)(unsafe.Add(a, uint32(l0)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto b
	}
d:
	m.G0 = b + 2336
	return
a:
	return
b:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	d = s + l1
	R = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = R
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	Fn10157(m, b+256, b+112, 376, 3221736)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn8763(m, b+208, b+96)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	j = 4688571155706019840
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	Fn9218(m, b+240, b+80, b+64, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	Fn9870(m, b+176, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto d
e:
	if g == 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	r = Fn10003(m, b+128)
	a = m.M
	if r != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn8412(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, h, c, d, x, e, f, y, i, j, k, z int32
	var A, B int32
	var g, l, C, D, n, E, F, G, H, I, J, K, o, p, q, r int64
	var L, N, O, P, s int64
	var Q, R, S, T float64
	t = m.G0
	b = t - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+176)) < 131073 {
		goto b
	}
	Fn8678(m, b+176)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l == g {
		goto c
	}
	if l != 7 {
		goto f
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(Q) == 0 {
		goto c
	}
f:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	Fn10157(m, b+144, b+80, 268744, 3090552)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	if base.I32_wrap_i64(n) != 7 {
		goto g
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.I32_trunc_sat_f64_u(R) == 0 {
		goto h
	}
g:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if H == 7 {
		goto i
	}
	d = h
j:
	if d == 0 {
		e = h
		goto k
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = x
k:
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[55])))
	if int32(uint32(f)>>16) != e {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + y
	j = f & 65535
	k = j << 3
	I = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	T = *(*float64)(unsafe.Add(a, uint32(i+k+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = T
e:
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	q = 4688364997275811840
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn9876(m, b+112, b+48, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
h:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2224
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = base.I32_trunc_sat_f64_u(S)
	goto j
d:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	Fn9162(m, b+112, b+64, 265360, 3090624)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn8439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, e, d, c, s, f, t, u, v, w, x, y, z int32
	var g, h, i, j, A, k, l, B, C, D, E, F, G, H, I, n int64
	var J, K, L, N, o int64
	var O, P, Q, R float64
	p = m.G0
	b = p - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = e + d
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = O
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	P = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = P
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = e + s
	Q = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Q
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn10157(m, b+160, b+112, 127168, 5579736)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn9876(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn10157(m, b+128, b+32, 721928, 5579808)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	R = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = R
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = Fn10113(m, w+6208, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(x)
	if base.I32_wrap_i64(n) != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn9166(m, b+144, b+16, 721656, b, 5580528, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2240
	return
}
func Fn8464(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, D, i, d, e, E, f, g, F, j, k, l int32
	var G, H, I, n, o, p int32
	var q, J, K, L, N, O, P, Q, R, r, s, t, S, T, U, V int64
	var W, X, Y, c, u, h, v, w, x, y float64
	z = m.G0
	b = z - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 9 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	Fn8798(m, b+112, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if base.I32_wrap_i64(r) != 4 {
		goto f
	}
	s = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9070(m, b+96, 6, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+96))
	w = Y
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	x = float64(0)
	if base.F64_gt(w, x) != 0 {
		goto h
	}
	y = x
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2176
	return
a:
	return
d:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if L == 7 {
		goto j
	}
	e = i
k:
	if e == 0 {
		f = i
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
l:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[56])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	N = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	X = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = X
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	goto e
j:
	e = base.I32_trunc_sat_f64_u(W)
	goto k
c:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9162(m, b+96, b+64, 46304, 2999184)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
f:
	if r == 1 {
		n = b + 112
		goto n
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn9067(m, b+96, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = b + 96
n:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
p:
	w = base.F64_convert_i32_u(p & 32)
	goto g
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto q
	}
	u = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), u)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto r
	}
	v = h
s:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
q:
	p = o
	goto p
r:
	v = base.F64_add(h, u)
	goto s
h:
	y = float64(1)
	goto i
}
func Fn8727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, q, r, i, s, t, j, u, v, w, k, x, y, z, A int64
	var B, C, D, E, F, l, G, H int64
	var I, b, J, K, L, N, O, P, Q, R int32
	var d, e, c, n, o, p, f float64
	g = 0
	I = m.G0
	b = I - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J != 0 {
		goto e
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l3))) = h
e:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	Fn8723(m, b+160, b+144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn9188(m, b+208, b+128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 6 {
		goto f
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(d, float64(0)) == 0 {
		goto c
	}
	e = float64(0)
g:
	c = base.F64_sub(base.F64_add(d, float64(-1)), e)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = c
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	w = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	Fn9193(m, b+192, b+112, b+96)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	Fn9933(m, b+208, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(l+-1) {
		goto h
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+208))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto b
	}
	f = c
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 224
	return
a:
	return
f:
	Fn10017(m, 42, 51776)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = float64(-1)
	goto d
b:
	p = base.F64_add(e, float64(1))
	if base.F64_lt(p, d) != 0 {
		e = p
		goto g
	}
	goto c
h:
	if l == 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Q = Fn10003(m, b)
	a = m.M
	if Q != 0 {
		f = c
		goto d
	}
	goto b
	goto b
}
func Fn8868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, s, E, X, b, F, d, e, G, Y, H float64
	var t, I, J, K, L, N, o, Z, f, k, aa, ab, ac, u, ad, p int32
	var v, g, ae, af, ag, ah, ai, w, aj, ak, al, am, O, q, x, h int32
	var an, ao, ap, aq, ar, as, at, i, l, au, av, aw, y, ax, r, z int32
	var j, ay, az, aA, aB, aC, A, aD, aE, aF, aG, n, P, B, Q, R int32
	var S, aH, C, T, U, D, aI, aJ int32
	var aK, aL, V, aM, aN, aO, aP, W, aQ, aR int64
	_, _, _, _, _, _ = ab, aj, am, av, aD, aG
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = base.F64_ge(s, float64(0))
	if t == 0 {
		goto k
	}
	if base.F64_gt(c, s) != 0 {
		goto l
	}
k:
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*float64)(unsafe.Add(a, uint32(l0)))
	if t != 0 {
		goto m
	}
	b = X
n:
	if base.F64_eq(s, float64(-2)) != 0 {
		goto o
	}
	F = float64(2.147483647e+09)
p:
	if t != 0 {
		goto q
	}
	d = F
r:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto d
	}
	K = base.I32_trunc_sat_f64_s(d)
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
	Z = m.G0
	f = Z - 32
	m.G0 = f
	k = o
f:
	aa = *(*int32)(unsafe.Add(a, _consts[57]))
	if aa != 0 {
		goto w
	}
	Fn10023(m)
	a = m.M
	goto f
t:
	Fn10017(m, 45, 52688)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 45, 52648)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b = E
	goto n
d:
	if base.F64_lt(d, float64(0)) != 0 {
		goto x
	}
	I = 2147483647
y:
	if base.F64_ne(d, d) != 0 {
		goto z
	}
	J = I
A:
	K = J
	goto s
o:
	F = float64(2.147483646e+09)
	goto p
q:
	d = E
	goto r
x:
	I = -2147483648
	goto y
z:
	J = 0
	goto A
e:
	if base.F64_lt(e, float64(0)) != 0 {
		goto B
	}
	L = 2147483647
C:
	if base.F64_ne(e, e) != 0 {
		goto D
	}
	N = L
E:
	o = N
	goto u
B:
	L = -2147483648
	goto C
D:
	N = 0
	goto E
a:
	P = 2147483647
	if uint32(n) < uint32(P) {
		goto F
	}
	B = P
G:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto h
	}
	S = base.I32_trunc_sat_f64_s(c)
H:
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	C = aH + B
	*(*int32)(unsafe.Add(a, uint32(C))) = S
	G = float64(0)
	Y = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ne(Y, G) != 0 {
		goto I
	}
	H = G
J:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = K | base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto i
	}
	D = base.I32_trunc_sat_f64_s(b)
K:
	if D == 0 {
		goto L
	}
	base.MemoryFill(m, C+8, int32(0), D)
L:
	return B
v:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[58]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[59]))))
	x = O * 12
	h = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60])))
	an = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[61])))
	if uint32(an) <= uint32(h) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60]))) = h + q
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[62]))
	aq = 254
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(h)>>4)))) = uint8(aq)
	if q == ao {
		n = h
		goto a
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, as+h, ar, q)
	n = h
	goto a
N:
	n = w
	goto a
O:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = ak
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	aN = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(aN) >> 20)
	al = *(*int32)(unsafe.Add(a, _consts[65]))
	am = Fn9991(m, al, 33555012, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = f + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[60]))) = g + p
	af = *(*int32)(unsafe.Add(a, _consts[62]))
	ag = -2
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(g)>>4)))) = uint8(ag)
	if p == 0 {
		w = g
		goto b
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ai+g, ah, p)
	w = g
	goto b
w:
	ab = 0
	aK = *(*int64)(unsafe.Add(a, _consts[66]))
	aL = *(*int64)(unsafe.Add(a, _consts[67]))
	V = aK + aL
	aM = Fn10050(m)
	a = m.M
	if V < aM {
		goto Q
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn10051(m, V)
	a = m.M
Q:
	if !(uint32(k) < 8193) {
		ac = Fn10052(m, k, 0)
		a = m.M
		w = ac
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[58]))))
	ad = Fn10048(m, u)
	a = m.M
	if ad == 0 {
		goto O
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[59]))))
	v = u * 12
	g = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[60])))
	ae = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[61])))
	if uint32(ae) <= uint32(g) {
		k = p
		goto f
	}
	goto P
M:
	at = m.G0
	i = at - 32
	m.G0 = i
	l = q
j:
	au = *(*int32)(unsafe.Add(a, _consts[57]))
	if au != 0 {
		goto R
	}
	Fn10023(m)
	a = m.M
	goto j
S:
	n = A
	goto a
T:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = aE
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	aR = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(aR) >> 20)
	aF = *(*int32)(unsafe.Add(a, _consts[65]))
	aG = Fn9991(m, aF, 33555012, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = i + 32
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[60]))) = j + r
	az = *(*int32)(unsafe.Add(a, _consts[62]))
	aA = -2
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(j)>>4)))) = uint8(aA)
	if r == 0 {
		A = j
		goto c
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aC+j, aB, r)
	A = j
	goto c
R:
	av = 0
	aO = *(*int64)(unsafe.Add(a, _consts[66]))
	aP = *(*int64)(unsafe.Add(a, _consts[67]))
	W = aO + aP
	aQ = Fn10050(m)
	a = m.M
	if W < aQ {
		goto V
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn10051(m, W)
	a = m.M
V:
	if !(uint32(l) < 8193) {
		aw = Fn10052(m, l, 0)
		a = m.M
		A = aw
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[58]))))
	ax = Fn10048(m, y)
	a = m.M
	if ax == 0 {
		goto T
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[59]))))
	z = y * 12
	j = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[60])))
	ay = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[61])))
	if uint32(ay) <= uint32(j) {
		l = r
		goto j
	}
	goto U
F:
	B = n
	goto G
h:
	if base.F64_lt(c, float64(0)) != 0 {
		goto W
	}
	Q = 2147483647
X:
	if base.F64_ne(c, c) != 0 {
		goto Y
	}
	R = Q
Z:
	S = R
	goto H
W:
	Q = -2147483648
	goto X
Y:
	R = 0
	goto Z
I:
	H = float64(2.147483648e+09)
	goto J
i:
	if base.F64_lt(b, float64(0)) != 0 {
		goto aa
	}
	T = 2147483647
ab:
	if base.F64_ne(b, b) != 0 {
		goto ac
	}
	U = T
ad:
	D = U
	goto K
aa:
	T = -2147483648
	goto ab
ac:
	U = 0
	goto ad
g:
	return 0
}
func Fn8909(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, n, o, p, q, r, s, t, u, v, w, x, y, e, f, z int64
	var A, g, B, C, D, E, F, G, h, H, I int64
	var J, b, K, L, N, O, P, Q int32
	var i, j, k, l, c float64
	d = 0
	J = m.G0
	b = J - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if n&4294967167 != 67 {
		goto e
	}
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
f:
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if u&4294967167 != 67 {
		goto g
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
h:
	e = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	Fn8910(m, b+160, b+80, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(g+-1) {
		goto i
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+160))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) != 1 {
		goto c
	}
j:
	c = float64(-1)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 176
	return
e:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	Fn9072(m, b+160, b+112)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto f
	}
b:
	return
g:
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	Fn9072(m, b+160, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto h
c:
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn8910(m, b+160, b+32, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(h+-1) {
		goto k
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+160))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto a
	}
l:
	c = float64(1)
	goto d
i:
	if g == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	O = Fn10003(m, b+48)
	a = m.M
	if O != 0 {
		goto j
	}
	goto c
a:
	c = float64(0)
	goto d
k:
	if h == 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Q = Fn10003(m, b)
	a = m.M
	if Q != 0 {
		goto l
	}
	goto a
	goto a
}
func Fn9200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ao, b, ap, aq, l, G, d, H, I, ar, e, h, as, at, au, t int32
	var av, J, u, n, aw, ax, K, ay, az, aA, aB, L, N, v, o, aC int32
	var aD, aE, O, aF, f, i, aG, aH, aI, w, aJ, P, x, p, aK, aL int32
	var Q, aM, aN, aO, aP, j, R, y, z, S, T, U, V, W, aQ, q int32
	var aR, A, aS, c, X, Y, Z, aT, B, aa, ab, aU, k, r, ac, ad int32
	var C, ae, af, aV, D, s, aW, ag, g int32
	var aX, aY, aZ, a0, a1, a2, a3, ah, a4, a5, ai, a6, a7, a8, a9, aj int64
	var ba, bb, E, ak, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var al, F, am, bm, bn, bo, an float64
	_, _, _, _, _, _ = at, ay, aB, aH, aM, aP
	ao = m.G0
	b = ao - 80
	m.G0 = b
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
j:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aX&4294967167 != 67 {
		goto k
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
l:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a3
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ah == 195 {
		am = al
		ak = ah
		goto c
	}
	G = l + base.I32_trunc_sat_f64_u(al)
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	H = d + 6
	if uint32(H) < 8193 {
		goto m
	}
	I = 195
	ar = m.G0
	e = ar - 32
	m.G0 = e
	h = H
d:
	as = *(*int32)(unsafe.Add(a, _consts[57]))
	if as != 0 {
		goto n
	}
	Fn10023(m)
	a = m.M
	goto d
k:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	Fn9072(m, b+64, b+48)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		goto l
	}
o:
	return
c:
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(bm))))
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	q = Fn9197(m, b+32, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto o
	}
	if base.I32_wrap_i64(ak) != 0 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(am) == 0 {
		an = float64(-1)
		goto q
	}
p:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	A = b + 16
	aS = m.G0
	c = aS - 32
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*float64)(unsafe.Add(a, uint32(A)))
	Y = X + base.I32_trunc_sat_f64_u(bn)
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != -1 {
		B = Z
		goto r
	}
	bi = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bj
	aT = Fn9182(m, c+16)
	a = m.M
	B = aT
r:
	bo = *(*float64)(unsafe.Add(a, uint32(b)))
	aa = X + base.I32_trunc_sat_f64_u(bo)
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != -1 {
		k = ab
		goto s
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bl
	aU = Fn9182(m, c)
	a = m.M
	k = aU
s:
	r = -1
	if B-q < k {
		g = r
		goto a
	}
	if k != 0 {
		goto t
	}
	g = q
a:
	m.G0 = c + 32
	an = base.F64_convert_i32_s(g)
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = an
	m.G0 = b + 80
	return
b:
	if d < 1 {
		goto e
	}
	R = 4
	y = G + R
	z = j + l + R
	S = d
u:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if uint32(T) <= 255 {
		goto v
	}
	F = float64(0)
	E = 0
w:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = E
	*(*float64)(unsafe.Add(a, uint32(l2))) = F
	am = F
	ak = E
	goto c
m:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+13)>>3))+uint32(_consts[58]))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[59]))))
	v = L * 12
	o = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[60])))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[61])))
	if uint32(aC) <= uint32(o) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[60]))) = o + N
	aD = *(*int32)(unsafe.Add(a, _consts[62]))
	aE = 195
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(o)>>4)))) = uint8(aE)
	j = o
	goto b
y:
	j = K
	goto b
z:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = az
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	a7 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a7) >> 20)
	aA = *(*int32)(unsafe.Add(a, _consts[65]))
	aB = Fn9991(m, aA, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = e + 32
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[60]))) = n + J
	ax = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(n)>>4)))) = uint8(I)
	K = n
	goto f
n:
	at = 0
	a4 = *(*int64)(unsafe.Add(a, _consts[66]))
	a5 = *(*int64)(unsafe.Add(a, _consts[67]))
	ai = a4 + a5
	a6 = Fn10050(m)
	a = m.M
	if ai < a6 {
		goto B
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn10051(m, ai)
	a = m.M
B:
	if !(uint32(h) < 8193) {
		au = Fn10052(m, h, I)
		a = m.M
		K = au
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[58]))))
	av = Fn10048(m, t)
	a = m.M
	if av == 0 {
		goto z
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[59]))))
	u = t * 12
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[60])))
	aw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[61])))
	if uint32(aw) <= uint32(n) {
		h = J
		goto d
	}
	goto A
x:
	O = 195
	aF = m.G0
	f = aF - 32
	m.G0 = f
	i = N
g:
	aG = *(*int32)(unsafe.Add(a, _consts[57]))
	if aG != 0 {
		goto C
	}
	Fn10023(m)
	a = m.M
	goto g
D:
	j = Q
	goto b
E:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aN
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	bb = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bb) >> 20)
	aO = *(*int32)(unsafe.Add(a, _consts[65]))
	aP = Fn9991(m, aO, 33555012, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = f + 32
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60]))) = p + P
	aL = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(p)>>4)))) = uint8(O)
	Q = p
	goto h
C:
	aH = 0
	a8 = *(*int64)(unsafe.Add(a, _consts[66]))
	a9 = *(*int64)(unsafe.Add(a, _consts[67]))
	aj = a8 + a9
	ba = Fn10050(m)
	a = m.M
	if aj < ba {
		goto G
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn10051(m, aj)
	a = m.M
G:
	if !(uint32(i) < 8193) {
		aI = Fn10052(m, i, O)
		a = m.M
		Q = aI
		goto h
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[58]))))
	aJ = Fn10048(m, w)
	a = m.M
	if aJ == 0 {
		goto E
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[59]))))
	x = w * 12
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[61])))
	if uint32(aK) <= uint32(p) {
		i = P
		goto g
	}
	goto F
e:
	V = 0
	if V < d {
		goto H
	}
	W = V
I:
	*(*int32)(unsafe.Add(a, uint32(l+j))) = W
	F = base.F64_convert_i32_u(j)
	E = 195
	goto w
v:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(T)
	U = S + -1
	if U != 0 {
		y = y + 2
		z = z + 1
		S = U
		goto u
	}
	goto e
H:
	W = d
	goto I
t:
	ac = B - k
	if ac < q {
		g = r
		goto a
	}
	ad = 4
	C = Y + ad
	ae = C + ac
	af = aa + ad
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	D = C + q
J:
	s = Fn8654(m, D, aV, ae+1-D)
	a = m.M
	if s == 0 {
		g = r
		goto a
	}
	aW = Fn17951(m, s, af, k)
	a = m.M
	if aW != 0 {
		goto K
	}
	g = s - C
	goto a
i:
	g = r
	goto a
K:
	ag = s + 1
	if uint32(ag) <= uint32(ae) {
		D = ag
		goto J
	}
	goto i
	goto i
}
func Fn9228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, b, t, ay, az, aA, G, H, f, I, J, aB, K, L, u, g int32
	var aC, aD, aE, aF, h, N, O, v, w, P, aG, Q, R, aH, aI, i int32
	var S, T, aJ, aK, U, aL, V, W, j, X, Y, aM, Z, aa, x, k int32
	var aN, aO, aP, aQ, l, ab, ac, y, z, ad, aR, ae, A, af, aS, ag int32
	var n, aT, o, p, ah, d, ai, aj, e, B, aU, C, D, aV, ak, E int32
	var al, am, an, ao, ap, aq, ar, as, q, aW, aX, at, aY int32
	var aZ, a0, a1, a2, a3, a4, r, a5, s, c, au, F float64
	var a6, a7, a8, a9, ba, bb, bc, av, aw, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl int64
	ax = m.G0
	b = ax - 80
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 7 {
		goto m
	}
	if t == 67 {
		goto c
	}
	if t != 0 {
		goto f
	}
	Fn10017(m, 42, 53504)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 80
	return
g:
	F = float64(1)
	goto d
n:
	Fn10017(m, 42, 53504)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	av = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if av == 0 {
		goto o
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	R = base.B2i32(av != 0) | base.B2i32(base.I32_trunc_sat_f64_u(a1) != 0)
p:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	Fn9439(m, b+64, b+32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bg
	aI = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = base.I32_trunc_sat_f64_u(a2)
	T = *(*int32)(unsafe.Add(a, uint32(i+S)))
	if R == aI {
		U = T
		goto q
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	aJ = Fn9197(m, b+16, T)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	U = aJ
q:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aL != 195 {
		goto r
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	W = V + base.I32_trunc_sat_f64_u(a3)
	j = *(*int32)(unsafe.Add(a, uint32(W)))
	X = j << 1
	Y = X + 6
	if uint32(Y) < 8193 {
		goto s
	}
	aM = Fn10019(m, Y, 67)
	a = m.M
	l = aM
h:
	ab = V + l
	*(*int32)(unsafe.Add(a, uint32(ab))) = j
	if j == 0 {
		goto t
	}
	ac = 4
	y = ab + ac
	z = W + ac
	ad = j
u:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(aR)
	ae = ad + -1
	if ae != 0 {
		y = y + 2
		z = z + 1
		ad = ae
		goto u
	}
t:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(l)
r:
	a4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = base.I32_trunc_sat_f64_u(a4)
	af = *(*int32)(unsafe.Add(a, uint32(i+A)))
	if af != -1 {
		E = af
		goto v
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	r = float64(0)
	aS = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)))
	n = ag + base.I32_trunc_sat_f64_u(a5)
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	p = *(*int32)(unsafe.Add(a, uint32(ag+(aT-o)+-4)))
	if p < aS {
		c = r
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if -1 < ah {
		D = ah
		goto i
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	d = base.I32_wrap_i64(bl)
	if 83 <= d {
		goto w
	}
	e = 1
e:
	B = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if -1 < B {
		goto x
	}
	if p < o {
		c = r
		goto b
	}
	s = base.F64_floor(base.F64_div(base.F64_convert_i32_s(p-o), base.F64_convert_i32_u(e)))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto j
	}
	C = base.I32_trunc_sat_f64_s(s)
y:
	if C < 0 {
		c = r
		goto b
	}
	D = C
i:
	c = base.F64_convert_i32_u(D)
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto k
	}
	ak = base.I32_trunc_sat_f64_s(c)
z:
	E = ak
v:
	au = float64(0)
	al = U - E
	if al < 0 {
		F = au
		goto d
	}
	am = 1
	an = E << (uint(am) % 32)
	if an < am {
		goto g
	}
	ao = al<<1 + S
	ap = 2147483647
	if uint32(ao) < uint32(ap) {
		goto A
	}
	aq = ap
B:
	ar = 2147483647
	if uint32(A) < uint32(ar) {
		goto C
	}
	as = ar
D:
	q = 0
E:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aq+i+4+q))))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(as+i+4+q))))
	if aW != aX {
		F = au
		goto d
	}
	at = q + 2
	if an <= at {
		goto g
	}
	q = at
	goto E
f:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a6&4294967167 != 67 {
		goto F
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
G:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bc
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aA != 195 {
		goto c
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = G + base.I32_trunc_sat_f64_u(a0)
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	I = f << 1
	J = I + 6
	if uint32(J) < 8193 {
		goto H
	}
	aB = Fn10019(m, J, 67)
	a = m.M
	h = aB
l:
	N = G + h
	*(*int32)(unsafe.Add(a, uint32(N))) = f
	if f == 0 {
		goto I
	}
	O = 4
	v = N + O
	w = H + O
	P = f
J:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aG)
	Q = P + -1
	if Q != 0 {
		v = v + 2
		w = w + 1
		P = Q
		goto J
	}
I:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(h)
	goto c
m:
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aZ) == 0 {
		goto n
	}
	goto f
a:
	return
F:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	Fn9072(m, b+64, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto G
H:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+13)>>3))+uint32(_consts[58]))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[59]))))
	u = K * 12
	g = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[60])))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[61])))
	if !(uint32(aC) <= uint32(g)) {
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[60]))) = g + L
		aD = *(*int32)(unsafe.Add(a, _consts[62]))
		aE = 67
		*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(g)>>4)))) = uint8(aE)
		h = g
		goto l
	}
	aF = Fn10019(m, L, 67)
	a = m.M
	h = aF
	goto l
o:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l3))) = aw
	R = 0
	goto p
s:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+13)>>3))+uint32(_consts[58]))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[59]))))
	x = Z * 12
	k = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60])))
	aN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[61])))
	if !(uint32(aN) <= uint32(k)) {
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60]))) = k + aa
		aO = *(*int32)(unsafe.Add(a, _consts[62]))
		aP = 67
		*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(k)>>4)))) = uint8(aP)
		l = k
		goto h
	}
	aQ = Fn10019(m, aa, 67)
	a = m.M
	l = aQ
	goto h
w:
	if !(85 <= uint32(d)) {
		e = 2
		goto e
	}
	if !(87 <= uint32(d)) {
		e = 4
		goto e
	}
	if d == 90 {
		goto K
	}
	ai = 8
L:
	if d == 89 {
		goto M
	}
	aj = ai
N:
	e = aj
	goto e
K:
	ai = 4
	goto L
M:
	aj = 2
	goto N
j:
	aU = Fn10005(m, s)
	a = m.M
	C = aU
	goto y
x:
	if B*e+o <= p {
		D = B
		goto i
	}
	c = r
	goto b
k:
	aV = Fn10005(m, c)
	a = m.M
	ak = aV
	goto z
A:
	aq = ao
	goto B
C:
	as = A
	goto D
}
func Fn9272(m *base.Module) int32 {
	a := m.M
	var J, K, b, c, j, L, N, O, P, Q, R, S, q, f, r, s int32
	var g, T, U, V, W, X, Y, Z, t, e, u, aa, ab, k, ac, ad int32
	var ae, af, ag, ah, ai, v, w, x, aj, ak, al, am, an, ao, ap, y int32
	var z, d, n, aq, ar, o, l, as, at, au, av, aw, ax, ay, A, p int32
	var B, h, i, C, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ float64
	var D, E, F, G, H, I int64
	_, _, _, _, _, _, _, _, _, _, _ = J, N, Q, U, X, ad, ag, ak, an, at, aw
	J = 0
	K = m.G0
	b = K - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[68]))
	j = *(*int32)(unsafe.Add(a, _consts[69]))
	if j <= c {
		d = -1
		goto m
	}
	L = *(*int32)(unsafe.Add(a, _consts[69]))
	if L <= c {
		q = -1
		goto g
	}
	aC = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(aC, float64(0)) != 0 {
		goto n
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*float64)(unsafe.Add(a, _consts[73]))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(aD)+c<<1)+4)))
	f = P
o:
	r = f + -33
	if 31 < uint32(r) {
		goto p
	}
	s = int32(1) << (uint(r) % 32)
	if s&-33542595 != 0 {
		goto e
	}
	if s&20864 != 0 {
		goto f
	}
p:
	switch f + -91 {
	case 0, 2:
		goto f
	case 1:
		goto q
	case 3, 5:
		goto e
	case 4:
		goto h
	default:
	}
	switch f + -123 {
	case 0, 1, 2:
		goto f
	case 3:
		goto e
	default:
	}
h:
	aj = *(*int32)(unsafe.Add(a, _consts[69]))
	if aj <= c {
		y = -1
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(aL, float64(0)) != 0 {
		goto r
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, _consts[73]))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al+base.I32_trunc_sat_f64_u(aM)+c<<1)+4)))
	z = am
s:
	d = z
m:
	n = 1
	*(*int32)(unsafe.Add(a, _consts[70])) = n
	if d&-1024 != 55296 {
		h = d
		i = n
		goto a
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[71]))
	if ar&144 == aq {
		h = d
		i = n
		goto a
	}
	o = 1
	l = c + o
	if j <= l {
		h = d
		i = o
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[69]))
	if as <= l {
		A = -1
		goto j
	}
	aO = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(aO, float64(0)) != 0 {
		goto t
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, _consts[73]))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au+base.I32_trunc_sat_f64_u(aP)+l<<1)+4)))
	p = av
u:
	if p&-1024 != 56320 {
		h = d
		i = o
		goto a
	}
	B = 2
	*(*int32)(unsafe.Add(a, _consts[70])) = B
	h = d<<10 + p + -56613888
	i = B
a:
	*(*int32)(unsafe.Add(a, _consts[68])) = i + c
	C = h
v:
	m.G0 = b + 96
	return C
f:
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = 4680683121849401344
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	Fn9243(m, c, b+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	G = 4680679823314518016
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn9243(m, c, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = 4680685870628470784
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn9243(m, c, b+32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = c + 1
	if j <= k {
		x = -1
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, _consts[69]))
	if ac <= k {
		v = -1
		goto k
	}
	aI = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(aI, float64(0)) != 0 {
		goto y
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*float64)(unsafe.Add(a, _consts[73]))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae+base.I32_trunc_sat_f64_u(aJ)+k<<1)+4)))
	w = af
z:
	x = w
x:
	if x == f {
		goto w
	}
	goto h
g:
	f = q
	goto o
n:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*float64)(unsafe.Add(a, _consts[73]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(aE)+c)+4)))
	q = S
	goto g
q:
	g = c + 1
	*(*int32)(unsafe.Add(a, _consts[68])) = g
	if j <= g {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[69]))
	if T <= g {
		t = -1
		goto l
	}
	aF = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(aF, float64(0)) != 0 {
		goto A
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = *(*float64)(unsafe.Add(a, _consts[73]))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V+base.I32_trunc_sat_f64_u(aG)+g<<1)+4)))
	e = W
B:
	if 99 < e {
		goto C
	}
	switch e + -83 {
	case 0, 4:
		goto c
	case 1, 2, 3:
		goto d
	default:
	}
	if e == 68 {
		goto c
	}
	if e == 80 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, _consts[68])) = c
	aa = Fn9271(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	C = aa
	goto v
C:
	u = e + -100
	if 19 < uint32(u) {
		goto d
	}
	if int32(1)<<(uint(u)%32)&569345 != 0 {
		goto c
	}
	goto d
l:
	e = t
	goto B
A:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*float64)(unsafe.Add(a, _consts[73]))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(aH)+g)+4)))
	t = Z
	goto l
b:
	return 0
k:
	w = v
	goto z
y:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, _consts[73]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(aK)+k)+4)))
	v = ai
	goto k
i:
	z = y
	goto s
r:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*float64)(unsafe.Add(a, _consts[73]))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+base.I32_trunc_sat_f64_u(aN)+c)+4)))
	y = ap
	goto i
j:
	p = A
	goto u
t:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*float64)(unsafe.Add(a, _consts[73]))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+base.I32_trunc_sat_f64_u(aQ)+l)+4)))
	A = ay
	goto j
}
func Fn9645(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, c, t, u, f, d, v, w int32
	var g, h, x, y, z, A, i, j, B, C, e, D, k, E, F, G int64
	var H, I, J, K, L, l int64
	var N, n, o, p float64
	q = m.G0
	b = q - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+128)) < 131073 {
		goto e
	}
	Fn8678(m, b+128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = base.I32_wrap_i64(h)
	if uint32(c&-5) < 3 {
		goto f
	}
	if c&-129 == 67 {
		goto f
	}
	if h&4294967295 != 7 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto d
	}
g:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
h:
	n = *(*float64)(unsafe.Add(a, uint32(l0)))
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if base.I32_wrap_i64(j) != 0 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto a
	}
i:
	B = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn10157(m, b+112, b+64, 1140960, 6340128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	o = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = *(*float64)(unsafe.Add(a, uint32(l2)))
	if e != 1 {
		goto j
	}
	if k != 1 {
		goto a
	}
	if base.F64_eq(o, p) != 0 {
		goto b
	}
a:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
k:
	m.G0 = b + 2176
	return
c:
	return
d:
	x = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn8808(m, l0, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	goto h
f:
	if c != 6 {
		goto g
	}
	goto d
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	goto k
j:
	f = base.I32_wrap_i64(k)
	d = base.I32_wrap_i64(e)
	if d&-129 != 67 {
		goto l
	}
	if f&-129 == 67 {
		goto m
	}
l:
	if d != f {
		goto a
	}
	if d != 4 {
		goto n
	}
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	v = Fn10146(m, b+48, b+32)
	a = m.M
	if v == 0 {
		goto b
	}
	goto a
n:
	if base.I32_trunc_sat_f64_u(o) == base.I32_trunc_sat_f64_u(p) {
		goto b
	}
	goto a
m:
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	w = Fn10130(m, b+16, b)
	a = m.M
	if w == 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9677(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, q, r, e, s, t, u, v int32
	var d, w, x, y, z, f, g, A, B, C, D, h, i, E, F, j int64
	var c, k, l, G, H, I, J int64
	var K, L float64
	n = m.G0
	a = n - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(o-(a+304)) < 131073 {
		goto c
	}
	Fn8678(m, a+304)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	w = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = z
	Fn9645(m, l0, a+160, a+144)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if r != 0 {
		goto d
	}
	K = *(*float64)(unsafe.Add(b, uint32(l0)))
	if base.I32_trunc_sat_f64_u(K) != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if e < 6 {
		goto b
	}
	L = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(L) == 0) != 0 {
		goto b
	}
	if e|128 == 195 {
		goto b
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	g = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	Fn9293(m, a+288, a+128, a+112)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = h
	i = 4697656798243454976
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	E = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = F
	Fn9233(m, a+272, a+96, a+80)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	k = 7
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	l = 4680777130093576192
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	G = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = H
	Fn9125(m, a+224, a+64, a+48, a+32, a+16)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	Fn10015(m, a)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	m.G0 = a + 2352
	return
b:
	C = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = D
	goto e
}
func Fn9718(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s, t, u, v, w, x int32
	var c, y, z, A, B, C, D, E, F, G, H, d, I, J, e, K int64
	var L, f, g, h, i, N, O int64
	var j, k float64
	l = m.G0
	a = l - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(n-(a+240)) < 131073 {
		goto c
	}
	Fn8678(m, a+240)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = z
	A = *(*int64)(unsafe.Add(b, _consts[76]))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = A
	B = *(*int64)(unsafe.Add(b, _consts[77]))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = B
	Fn9677(m, a+208, a+144, a+128)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = D
	Fn10157(m, a+192, a+112, 1140976, 6345096)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = F
	Fn9691(m, a+224, a+96)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = H
	Fn10157(m, a+208, a+80, 1110312, 6345168)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if 1 < uint64(d+-1) {
		goto d
	}
	j = *(*float64)(unsafe.Add(b, uint32(a)+208))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
e:
	K = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = L
	Fn10157(m, a+160, a+48, 1110312, 6345528)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	Fn9769(m, a+160, a+32)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = h
	Fn9659(m, a+176, a+16)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	Fn9675(m, l0, a)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	m.G0 = a + 2288
	return
a:
	return
b:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(l0))) = e
	goto f
d:
	if d == 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = J
	t = Fn10003(m, a+64)
	b = m.M
	if t != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn9978(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
					Fn17984(m, d, b, 0, z+49)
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
func Fn10107(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, C, b, d, D, E, F, k, G, s, l, g, H, I, t, J int32
	var K, L, N, u, v, n, h, O, P, Q, w, R, c, e, S, T int32
	var U, o, V, x, p, i, W, X, y, Y, Z, aa, ab, f, z, ac int32
	var j, ad, q, ae, af int32
	var ag, ah, A, ai, aj, ak, al, B, am, an int64
	_, _, _, _, _, _, _ = E, J, N, T, Y, ab, af
	if 134217729 <= uint32(l0) {
		goto g
	}
	if uint32(l0) < 1023 {
		goto h
	}
	r = 72
	C = m.G0
	b = C - 32
	m.G0 = b
	d = l0<<3 + 16
b:
	D = *(*int32)(unsafe.Add(a, _consts[57]))
	if D != 0 {
		goto i
	}
	Fn10023(m)
	a = m.M
	goto b
g:
	ad = m.G0
	q = ad - 16
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_s(l0)
	ae = *(*int32)(unsafe.Add(a, _consts[65]))
	af = Fn9991(m, ae, 33555137, q)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	z = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	j = ac + f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	return f
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[78]))))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[59]))))
	n = u * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	O = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[61])))
	if uint32(O) <= uint32(h) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60]))) = h + v
	P = *(*int32)(unsafe.Add(a, _consts[62]))
	Q = 72
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(h)>>4)))) = uint8(Q)
	f = h
	goto a
k:
	f = t
	goto a
l:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aj = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aj) >> 20)
	L = *(*int32)(unsafe.Add(a, _consts[65]))
	N = Fn9991(m, L, 33555012, b)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60]))) = g + s
	I = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(g)>>4)))) = uint8(r)
	t = g
	goto c
i:
	E = 0
	ag = *(*int64)(unsafe.Add(a, _consts[66]))
	ah = *(*int64)(unsafe.Add(a, _consts[67]))
	A = ag + ah
	ai = Fn10050(m)
	a = m.M
	if A < ai {
		goto n
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn10051(m, A)
	a = m.M
n:
	if !(uint32(d) < 8193) {
		F = Fn10052(m, d, r)
		a = m.M
		t = F
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[58]))))
	G = Fn10048(m, k)
	a = m.M
	if G == 0 {
		goto l
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[59]))))
	l = k * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60])))
	H = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61])))
	if uint32(H) <= uint32(g) {
		d = s
		goto b
	}
	goto m
j:
	w = 72
	R = m.G0
	c = R - 32
	m.G0 = c
	e = v
d:
	S = *(*int32)(unsafe.Add(a, _consts[57]))
	if S != 0 {
		goto o
	}
	Fn10023(m)
	a = m.M
	goto d
p:
	f = y
	goto a
q:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = Z
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	an = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(an) >> 20)
	aa = *(*int32)(unsafe.Add(a, _consts[65]))
	ab = Fn9991(m, aa, 33555012, c)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto p
f:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[60]))) = i + x
	X = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(i)>>4)))) = uint8(w)
	y = i
	goto e
o:
	T = 0
	ak = *(*int64)(unsafe.Add(a, _consts[66]))
	al = *(*int64)(unsafe.Add(a, _consts[67]))
	B = ak + al
	am = Fn10050(m)
	a = m.M
	if B < am {
		goto r
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn10051(m, B)
	a = m.M
r:
	if !(uint32(e) < 8193) {
		U = Fn10052(m, e, w)
		a = m.M
		y = U
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[58]))))
	V = Fn10048(m, o)
	a = m.M
	if V == 0 {
		goto q
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[59]))))
	p = o * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[60])))
	W = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[61])))
	if uint32(W) <= uint32(i) {
		e = x
		goto d
	}
	goto f
	goto f
}
func Fn10120(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, f, d, E, F, G, b, k, l, n, H, g, I, o, p, J int32
	var K, q, L, r, s, N, O, P, t, Q, R, h, S, T, U, i int32
	var V, W, u, X, Y, Z, aa, v, ab, w, x, ac, ad int32
	var c float64
	var j, y, z, A, ae, e, B, af, C, ag, ah, ai, aj, ak int64
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	f = D + l1
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(E) <= uint32(d) {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = F
h:
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y = j + -1
	if 3 < uint64(y) {
		goto c
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto i
	}
	z = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(z) {
		goto j
	}
	A = z
k:
	e = A
e:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = d + 1
	*(*int32)(unsafe.Add(a, uint32(k+l1))) = l
	n = d << 3
	if e == 0 {
		goto l
	}
	B = e
m:
	*(*int64)(unsafe.Add(a, uint32(k+b+n))) = B
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto a
	}
	if b == l1+16 {
		goto n
	}
	H = 0
	g = *(*int32)(unsafe.Add(a, _consts[57]))
	if g == H {
		goto a
	}
	if b&15 != 0 {
		goto d
	}
	if uint32(b) < uint32(g) {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[79]))
	o = int32(uint32(b) >> 5)
	p = I + o&134217472 + o&224
	af = *(*int64)(unsafe.Add(a, uint32(p)))
	C = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(b)>>4))) % 64)
	if af&C == 0 {
		goto d
	}
	ag = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if ag&C != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[80]))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(b+n)>>9)))) = uint8(K)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
	return
g:
	G = Fn10111(m, l1, d+1)
	a = m.M
	b = G
	goto h
c:
	e = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
i:
	if base.F64_ge(c, float64(0)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
o:
	ae = Fn9997(m, c)
	a = m.M
	e = ae
	goto e
j:
	A = 9221120237041090560
	goto k
l:
	B = -2243003720663040
	goto m
n:
	aa = 0
	v = *(*int32)(unsafe.Add(a, _consts[57]))
	if v == aa {
		goto a
	}
	if uint32(l1) < uint32(v) {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, _consts[79]))
	w = int32(uint32(l1) >> 5)
	x = ab + w&134217472 + w&224
	aj = *(*int64)(unsafe.Add(a, uint32(x)))
	ak = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if aj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ak^-1) == 0 {
		goto a
	}
p:
	ac = *(*int32)(unsafe.Add(a, _consts[80]))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(l1)>>9)))) = uint8(ad)
	goto a
d:
	if l1 == 0 {
		goto a
	}
	q = int32(uint32(l1) >> 4)
	if uint32(l1) < uint32(g) {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, _consts[79]))
	r = int32(uint32(l1) >> 5)
	s = L + r&134217472 + r&224
	ah = *(*int64)(unsafe.Add(a, uint32(s)))
	ai = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if ah&(int64(1)<<(uint(base.I64_extend_i32_u(q))%64))&(ai^-1) == 0 {
		goto r
	}
q:
	N = *(*int32)(unsafe.Add(a, _consts[80]))
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(l1)>>9)))) = uint8(O)
r:
	P = *(*int32)(unsafe.Add(a, _consts[62]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(P+q))))
	if t == 72 {
		goto a
	}
	if t == 246 {
		goto a
	}
	Q = 72
	R = *(*int32)(unsafe.Add(a, _consts[81]))
	h = int32(uint32(l1) >> 13)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+h))))
	switch S + -1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
b:
	goto a
f:
	Z = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(l1)>>4)))) = uint8(Q)
	goto b
t:
	if l1&8191 != 0 {
		goto b
	}
	goto f
s:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[82]))
	i = U + h*12
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if V&8 == T {
		u = h
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	u = W
u:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	Y = base.I32_rem_u_s(l1-u<<13, X)
	if Y == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn10135(m *base.Module, l0 int32, l1 float64) int32 {
	c := m.M
	var F, a, G, b, j, H, k, l, n, o, I, u, d, f, e, v int32
	var w, J, x, p, K, y, q, z, L, N, A, r, s, O, B, t int32
	var P, h, C int32
	var g float64
	var i, D, E int64
	F = m.G0
	a = F - 48
	m.G0 = a
	if base.F64_lt(l1, float64(0)) != 0 {
		goto d
	}
	g = l1
	b = l0
e:
	if base.F64_lt(g, float64(9.007199254740992e+15)) == 0 {
		goto b
	}
	if base.F64_ne(g, base.F64_trunc(g)) != 0 {
		goto b
	}
	i = base.I64_trunc_sat_f64_u(g)
	j = 0
f:
	D = 10
	E = base.I64_div_u_s(i, D)
	H = base.I32_wrap_i64(i-E*D) | 48
	*(*uint8)(unsafe.Add(c, uint32(a+16+j))) = uint8(H)
	k = j + 1
	if 9 < uint64(i) {
		i = E
		j = k
		goto f
	}
	l = 0
	n = b
g:
	o = l + -1
	I = int32(*(*uint8)(unsafe.Add(c, uint32(o+(a+16+k)))))
	*(*uint8)(unsafe.Add(c, uint32(n))) = uint8(I)
	u = 1
	if k+l != u {
		l = o
		n = n + u
		goto g
	}
	C = b - l0 - o
h:
	m.G0 = a + 48
	return C
d:
	G = 45
	*(*uint8)(unsafe.Add(c, uint32(l0))) = uint8(G)
	g = base.F64_neg(l1)
	b = l0 + 1
	goto e
b:
	d = Fn10134(m, g, a+16, a+12)
	c = m.M
	f = *(*int32)(unsafe.Add(c, uint32(a)+12))
	e = f + 1
	if 20 < f {
		goto c
	}
	if e < d {
		goto c
	}
	if d == 0 {
		goto i
	}
	base.MemoryCopy(m, b, a+16, d)
i:
	v = e - d
	if v == 0 {
		goto j
	}
	base.MemoryFill(m, b+d, int32(48), v)
j:
	h = b + e
a:
	C = h - l0
	goto h
c:
	if 20 < uint32(f) {
		goto k
	}
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, b, a+16, e)
l:
	w = b + e
	J = 46
	*(*uint8)(unsafe.Add(c, uint32(w))) = uint8(J)
	x = w + 1
	p = d - e
	if p == 0 {
		goto m
	}
	base.MemoryCopy(m, x, a+16+e, p)
m:
	h = x + p
	goto a
k:
	if uint32(f) < 4294967290 {
		goto n
	}
	K = 11824
	*(*uint16)(unsafe.Add(c, uint32(b))) = uint16(K)
	y = b + 2
	q = f ^ -1
	if q == 0 {
		goto o
	}
	base.MemoryFill(m, y, int32(48), q)
o:
	z = y + q
	if d == 0 {
		goto p
	}
	base.MemoryCopy(m, z, a+16, d)
p:
	h = z + d
	goto a
n:
	L = int32(*(*uint8)(unsafe.Add(c, uint32(a)+16)))
	*(*uint8)(unsafe.Add(c, uint32(b))) = uint8(L)
	if 2 <= d {
		goto q
	}
	s = b + 1
r:
	*(*int32)(unsafe.Add(c, uint32(a))) = f
	O = m.G0
	B = 16
	t = O - B
	m.G0 = t
	*(*int32)(unsafe.Add(c, uint32(t)+12)) = a
	P = Fn9993(m, s, 33554764, a)
	c = m.M
	m.G0 = t + B
	h = s + P
	goto a
q:
	N = 46
	*(*uint8)(unsafe.Add(c, uint32(b)+1)) = uint8(N)
	A = b + 2
	r = d + -1
	if r == 0 {
		goto s
	}
	base.MemoryCopy(m, A, a+16|1, r)
s:
	s = A + r
	goto r
}
func Fn17959(m *base.Module, l0 float64) float64 {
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
	x = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[83])))
	w = 20
	t = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(j)>>52)) << (uint(w) % 32) >> (uint(w) % 32))
	u = base.F64_add(x, base.F64_mul(t, float64(0.6931471805598903)))
	y = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[84])))
	z = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[85])))
	A = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[86])))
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
