package p311

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p310"
	"math"
	"unsafe"
)

func Fn115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, s, e, g, t, f, c, h, u, v, w int32
	var i, j, x, y, z, A, B, C, D, E, k, F, G, H, d, I int64
	var J, K, L, N, O, P, Q, l int64
	var n, o, R, S, T float64
	p = m.G0
	b = p - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+240)) < 131073 {
		goto c
	}
	Fn8678(m, b+240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(j+-1) {
		goto e
	}
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto d
	}
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 2288
	return
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	g = e + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(g)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	R = *(*float64)(unsafe.Add(a, uint32(g)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = R
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	Fn9878(m, b+192, b+128, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+192))
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	f = 2
	Fn9120(m, b+208, f)
	a = m.M
	T = *(*float64)(unsafe.Add(a, uint32(b)+208))
	c = e + base.I32_trunc_sat_f64_u(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	if h != 0 {
		goto f
	}
	u = Fn10115(m, 243848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(u)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	Fn9394(m, b+192, b+96, 2201640, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn9933(m, b+192, b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	if j == 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	s = Fn10003(m, b+144)
	a = m.M
	if s == 0 {
		goto b
	}
	goto d
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto g
}
func Fn165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, g, e, h, i, s, t, f, d, j, u, v, w int32
	var x, k, y, z, A, c, l, B, C, D, E, n, F, G, H, I int64
	var J, K, L, N, O int64
	var P, o, Q, R float64
	p = m.G0
	b = p - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	g = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	h = e + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	P = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = P
	i = Fn10106(m, g, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+i))) = g
	o = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = o
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	Fn9212(m, b+256, b+144, b+128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = o
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	Fn9894(m, b+256, b+112, b+96, b+80, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+256))
	E = *(*int64)(unsafe.Add(a, uint32(b)+264))
	f = 2
	Fn9120(m, b+256, f)
	a = m.M
	R = *(*float64)(unsafe.Add(a, uint32(b)+256))
	d = e + base.I32_trunc_sat_f64_u(R)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = Q
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(f)
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	if j != 0 {
		goto c
	}
	u = Fn10115(m, 129992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(u)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	Fn9394(m, b+160, b+48, 2104296, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2336
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
e:
	N = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto f
}
func Fn219(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, i, d, e, E, f, g, F, j, k, l, G, H int32
	var I, J, n, o, p int32
	var q, K, L, N, O, r, s, P, Q, t, u, v, R, S, T, U int64
	var V, W, X, c, w, h, x, y, z, A float64
	B = m.G0
	b = B - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == 7 {
		goto d
	}
	e = i
e:
	if e == 0 {
		f = i
		goto f
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
f:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[4])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	W = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = W
g:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	Fn9881(m, b+128, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if base.I32_wrap_i64(t) != 4 {
		goto h
	}
	u = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9070(m, b+112, 6, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+112))
	y = X
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	z = float64(0)
	if base.F64_gt(y, z) != 0 {
		goto j
	}
	A = z
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2208
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(V)
	goto e
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn9162(m, b+112, b+80, 261480, 2982336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	if t == 1 {
		n = b + 128
		goto l
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn9067(m, b+112, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = b + 112
l:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
n:
	y = base.F64_convert_i32_u(p & 32)
	goto i
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto o
	}
	w = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), w)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto p
	}
	x = h
q:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
o:
	p = o
	goto n
p:
	x = base.F64_add(h, w)
	goto q
j:
	A = float64(1)
	goto k
}
func Fn354(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, i, d, e, E, f, g, F, j, k, l, G, H int32
	var I, J, n, o, p int32
	var q, K, L, N, O, r, s, P, Q, t, u, v, R, S, T, U int64
	var V, W, X, c, w, h, x, y, z, A float64
	B = m.G0
	b = B - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == 7 {
		goto d
	}
	e = i
e:
	if e == 0 {
		f = i
		goto f
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
f:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[5])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	W = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = W
g:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	Fn9881(m, b+128, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if base.I32_wrap_i64(t) != 4 {
		goto h
	}
	u = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9070(m, b+112, 6, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+112))
	y = X
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	z = float64(0)
	if base.F64_gt(y, z) != 0 {
		goto j
	}
	A = z
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2208
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(V)
	goto e
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn9162(m, b+112, b+80, 267608, 3079392)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	if t == 1 {
		n = b + 128
		goto l
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn9067(m, b+112, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = b + 112
l:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
n:
	y = base.F64_convert_i32_u(p & 4)
	goto i
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto o
	}
	w = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), w)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto p
	}
	x = h
q:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
o:
	p = o
	goto n
p:
	x = base.F64_add(h, w)
	goto q
j:
	A = float64(1)
	goto k
}
func Fn581(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, j, c, d, z, e, h, A, k, l, n, B int32
	var C, o, f, D, g, i, E, p, q, r, F, G, H int32
	var s, I, J, K, L, N, O, P, Q, R, t, u, S, T, U, V int64
	var W, X, Y float64
	v = m.G0
	b = v - 2192
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+112)) < 131073 {
		goto b
	}
	Fn8678(m, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4607182418800017408
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if I == 7 {
		goto g
	}
	d = j
h:
	if d == 0 {
		e = j
		goto i
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = z
i:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[6])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + A
	l = h & 65535
	n = l << 3
	*(*int64)(unsafe.Add(a, uint32(k+n+h&65528)+8)) = 4607182418800017408
	B = 2
	*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))) = uint8(B)
j:
	o = 0
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if O == 7 {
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
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[7])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + E
	q = i & 65535
	r = q << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = P
	Y = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = Y
e:
	t = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		m.G0 = b + 2192
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = base.I32_trunc_sat_f64_u(W)
	goto h
c:
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	Fn9166(m, b+2176, b+80, 486352, b+64, 4346232, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(X)
	goto l
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	Fn9162(m, b+2176, b+48, 143552, 4346304)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var q, b, r, s, h, e, c, t, u, i, v, w, x, y, f, z int32
	var A, B int32
	var j, k, l, C, n, D, E, F, G, H, I, J, K, L, d, N int64
	var O, P, Q, o int64
	var R, S, g, p float64
	q = m.G0
	b = q - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, l1, 2)
	a = m.M
	c = h + e
	R = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = R
	k = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	t = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + u
	S = *(*float64)(unsafe.Add(a, uint32(i)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = S
	l = int64(*(*uint8)(unsafe.Add(a, uint32(i)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	Fn10157(m, b+160, b+112, 483128, 4337952)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = Fn10113(m, w+4127, e)
	a = m.M
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(x)
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn9876(m, b+2240, b+96, b+80, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	g = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = base.I64_extend_i32_u(f) & 255
	if 1 < uint32((f+-1)&255) {
		goto f
	}
	p = float64(0)
	if base.F64_gt(g, p)|base.F64_lt(g, p) != 1 {
		goto b
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
h:
	m.G0 = b + 2256
	return
a:
	return
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	N = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn9881(m, b+2240, b+16, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
f:
	if f&255 == 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	z = Fn10003(m, b+32)
	a = m.M
	if z != 0 {
		goto d
	}
	goto b
g:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto h
}
func Fn750(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, j, c, d, z, e, h, A, k, l, n, B, C int32
	var o, f, D, g, i, E, p, q, r, F, G, H int32
	var I, J, K, L float64
	var N, O, P, Q, s, R, S, T, U, V, W, X, Y, Z, t, u int64
	var aa, ab, v int64
	w = m.G0
	b = w - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if N == 7 {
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
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[9])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + A
	l = h & 65535
	n = l << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	J = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = J
i:
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	if base.I32_wrap_i64(s) == 0 {
		goto j
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	Fn9166(m, b+96, b+64, 97528, b+48, 3026400, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if W == 7 {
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
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[10])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + E
	q = i & 65535
	r = q << 3
	X = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	L = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = L
e:
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn9881(m, b+96, b+16, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2176
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(I)
	goto g
c:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn9162(m, b+96, b+80, 245536, 3026328)
	a = m.M
	B = m.ExcPending
	if B != 0 {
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
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	Fn9162(m, b+96, b+32, 246192, 3026472)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn891(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, p, c, d, F, e, h, G, q, r, s, H, t int32
	var i, u, f, I, g, j, J, v, w, x, K, y, k int32
	var L, z, l, A, N, B float64
	var O, P, Q, R, S, n, T, U, V, W, X, o int64
	C = m.G0
	b = C - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+48)) < 131073 {
		goto b
	}
	Fn8678(m, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if O == 7 {
		goto g
	}
	d = p
h:
	if d == 0 {
		e = p
		goto i
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = F
i:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[11])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	q = c + G
	r = h & 65535
	s = r << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	t = q + s + h&65528 + 8
	n = P
j:
	z = *(*float64)(unsafe.Add(a, uint32(t)))
	if n != 1 {
		goto k
	}
	i = base.F64_eq(z, float64(2))
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	l = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	A = float64(0)
	if base.F64_gt(l, A)|base.F64_lt(l, A) != 0 {
		goto l
	}
	u = 0
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if T == 7 {
		goto m
	}
	f = u
n:
	if f == 0 {
		g = u
		goto o
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = I
o:
	if g == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[12])))
	if int32(uint32(j)>>16) != g {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	v = c + J
	w = j & 65535
	x = w << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	y = v + x + j&65528 + 8
	o = U
p:
	B = *(*float64)(unsafe.Add(a, uint32(y)))
	if o != 1 {
		goto q
	}
	k = base.F64_eq(B, float64(1))
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
l:
	m.G0 = b + 2096
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(L)
	goto h
c:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	Fn9162(m, b+32, b+16, 97528, 3074640)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+40))
	t = b + 32
	n = S
	goto j
k:
	if base.I32_wrap_i64(n) != 1 {
		i = 0
		goto d
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(z) == 2)
	goto d
m:
	f = base.I32_trunc_sat_f64_u(N)
	goto n
e:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	Fn9162(m, b+32, b, 97528, 3074712)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+40))
	y = b + 32
	o = X
	goto p
q:
	if base.I32_wrap_i64(o) != 1 {
		k = 0
		goto f
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(B) == 1)
	goto f
}
func Fn938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, o, p, q, r, f, s, t, u, v, d, w int32
	var c, x, e, y, z, g, A, B, C, D, E, F, G, h, H, I int64
	var J, K, L, N, O, P int64
	var i, j, Q, k, l float64
	n = m.G0
	b = n - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	if 1 < uint64(e+-1) {
		goto f
	}
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto d
	}
b:
	h = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(h+-1) {
		goto g
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+192))
	l = float64(0)
	d = base.F64_gt(k, l) | base.F64_lt(k, l)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(d)
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2256
	return
a:
	return
d:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	f = r + l1
	Q = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(l1)
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	Fn10157(m, b+144, b+96, 128408, 2873472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn10157(m, b+128, b+80, 97528, 2873544)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn9878(m, b+192, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	if e == 0 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	q = Fn10003(m, b+112)
	a = m.M
	if q == 0 {
		goto b
	}
	goto d
g:
	if base.B2i32(h == 0) != 0 {
		d = 0
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	v = Fn10003(m, b+32)
	a = m.M
	d = v
	goto e
h:
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto i
}
func Fn961(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, s, t, d, u, v, w, x, y int32
	var c, e, z, A, B, f, C, D, E, F, g, h, G, H, I, J int64
	var i, j, K, L, N, O int64
	var k, l, n, P float64
	o = m.G0
	b = o - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	if r != 0 {
		k = float64(87888)
		goto f
	}
	s = Fn9378(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = base.F64_convert_i32_u(s)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = k
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	Fn9290(m, b+192, b+112, b+96)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(f+-1) {
		goto g
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+192))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto d
	}
e:
	if d < 6 {
		goto b
	}
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(P) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	h = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	Fn9293(m, b+176, b+64, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	j = 4692886326528180224
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	Fn9233(m, b+160, b+32, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	Fn8806(m, l0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
i:
	m.G0 = b + 2272
	return
a:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto i
g:
	if f == 0 {
		goto e
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	v = Fn10003(m, b+80)
	a = m.M
	if v == 0 {
		goto e
	}
	goto d
b:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	goto h
}
func Fn1006(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, i, d, e, E, f, g, F, j, k, l, G, H int32
	var I, J, n, o, p int32
	var q, K, L, N, O, r, s, P, Q, t, u, v, R, S, T, U int64
	var V, W, X, c, w, h, x, y, z, A float64
	B = m.G0
	b = B - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == 7 {
		goto d
	}
	e = i
e:
	if e == 0 {
		f = i
		goto f
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
f:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[14])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	W = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = W
g:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	Fn9881(m, b+128, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if base.I32_wrap_i64(t) != 4 {
		goto h
	}
	u = 4647714815446351872
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9070(m, b+112, 6, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+112))
	y = X
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	z = float64(0)
	if base.F64_gt(y, z) != 0 {
		goto j
	}
	A = z
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2208
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(V)
	goto e
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn9162(m, b+112, b+80, 261480, 2982408)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	if t == 1 {
		n = b + 128
		goto l
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn9067(m, b+112, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = b + 112
l:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
n:
	y = base.F64_convert_i32_u(p & 512)
	goto i
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto o
	}
	w = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), w)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto p
	}
	x = h
q:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
o:
	p = o
	goto n
p:
	x = base.F64_add(h, w)
	goto q
j:
	A = float64(1)
	goto k
}
func Fn1055(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, k, d, l, n, o, p, q, r int32
	var c, e, s, t, u, v, w, x, y, z, A, B, C, D, E, F int64
	var G, H, I, J int64
	var K float64
	f = m.G0
	b = f - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	h = m.ExcPending
	if h != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto e
	}
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(K) == 0 {
		goto c
	}
e:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	Fn10157(m, b+208, b+128, 130592, 3466608)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	Fn10157(m, b+192, b+112, 3152, 3466680)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	Fn10157(m, b+176, b+96, 3152, 3466752)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	d = Fn10129(m, b+80, 296112, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	if d == 0 {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn10157(m, b+160, b+64, 97528, 3466824)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	n = Fn10129(m, b+48, 102208, 10)
	a = m.M
	if n == 0 {
		goto g
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	Fn10157(m, b+144, b+32, 368, 3466896)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	I = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	q = Fn10129(m, b, 97528, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(q)
f:
	m.G0 = b + 2272
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	Fn10157(m, b+144, b+16, 3152, 3466968)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1066(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, g, d, h, i, q, r, s, t, u, v, w, x int32
	var j, c, k, y, z, A, B, C, D, E, F, G, H, I, J, e int64
	var f, K, L, N, O, l int64
	var P, Q float64
	n = m.G0
	b = n - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	d = g + l1
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(h)
	i = g + h
	j = int64(*(*uint8)(unsafe.Add(a, uint32(i)+160)))
	P = *(*float64)(unsafe.Add(a, uint32(i)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	Q = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = Q
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	Fn9870(m, b+256, b+160, b+144, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	r = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn10157(m, b+240, b+112, 214592, 4114320)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn10157(m, b+224, b+96, 128032, 4114392)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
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
c:
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn9166(m, b+176, b+80, 128032, b+64, 4114464, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn10157(m, b+176, b+48, 435256, 4114536)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	Fn9870(m, b+176, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 2320
	return
}
func Fn1249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, p, q, f, r, s, t, u, c, d, g, h int32
	var v, w, x int32
	var e, y, z, A, B, C, D, E, F, G, H, I, J, i, K, L int64
	var N, O, P, Q, R, S, T, U, V, j int64
	var W float64
	k = m.G0
	b = k - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	Fn10157(m, b+256, b+176, 433160, 3708024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if p != 72 {
		goto d
	}
	q = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*float64)(unsafe.Add(a, uint32(b)+256))
	r = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(W))+12))
	if r == q {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	Fn10157(m, b+240, b+96, 111680, 3708096)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	Fn9870(m, b+208, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2320
	return
a:
	return
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Fn10157(m, b+224, b+160, 111680, 6213624)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	Fn9870(m, b+208, b+144, b+128, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
e:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	c = Fn10049(m, u, 72)
	a = m.M
	d = f + c
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	g = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + g
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	Fn10109(m, c, h, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(c)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	Fn9301(m, b+208, b+g, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, p, q, f, r, s, t, u, c, d, g, h int32
	var v, w, x int32
	var e, y, z, A, B, C, D, E, F, G, H, I, J, i, K, L int64
	var N, O, P, Q, R, S, T, U, V, j int64
	var W float64
	k = m.G0
	b = k - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	Fn10157(m, b+256, b+176, 431136, 3708168)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if p != 72 {
		goto d
	}
	q = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*float64)(unsafe.Add(a, uint32(b)+256))
	r = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(W))+12))
	if r == q {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	Fn10157(m, b+240, b+96, 111680, 3708240)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	Fn9870(m, b+208, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2320
	return
a:
	return
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Fn10157(m, b+224, b+160, 111680, 6213696)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	Fn9870(m, b+208, b+144, b+128, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
e:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	c = Fn10049(m, u, 72)
	a = m.M
	d = f + c
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	g = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + g
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	Fn10109(m, c, h, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(c)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	Fn9301(m, b+208, b+g, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1339(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, i, d, e, E, f, g, F, j, k, l, G, H int32
	var I, J, n, o, p int32
	var q, K, L, N, O, r, s, P, Q, t, u, v, R, S, T, U int64
	var V, W, X, c, w, h, x, y, z, A float64
	B = m.G0
	b = B - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == 7 {
		goto d
	}
	e = i
e:
	if e == 0 {
		f = i
		goto f
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
f:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[16])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	W = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = W
g:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	Fn9881(m, b+128, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if base.I32_wrap_i64(t) != 4 {
		goto h
	}
	u = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9070(m, b+112, 6, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+112))
	y = X
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	z = float64(0)
	if base.F64_gt(y, z) != 0 {
		goto j
	}
	A = z
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2208
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(V)
	goto e
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn9162(m, b+112, b+80, 261480, 2982840)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	if t == 1 {
		n = b + 128
		goto l
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn9067(m, b+112, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = b + 112
l:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
n:
	y = base.F64_convert_i32_u(p & 2)
	goto i
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto o
	}
	w = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), w)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto p
	}
	x = h
q:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
o:
	p = o
	goto n
p:
	x = base.F64_add(h, w)
	goto q
j:
	A = float64(1)
	goto k
}
func Fn1428(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, i, d, e, E, f, g, F, j, k, l, G, H int32
	var I, J, n, o, p int32
	var q, K, L, N, O, r, s, P, Q, t, u, v, R, S, T, U int64
	var V, W, X, c, w, h, x, y, z, A float64
	B = m.G0
	b = B - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == 7 {
		goto d
	}
	e = i
e:
	if e == 0 {
		f = i
		goto f
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
f:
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
	L = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	W = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = W
g:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	Fn9881(m, b+128, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if base.I32_wrap_i64(t) != 4 {
		goto h
	}
	u = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9070(m, b+112, 6, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+112))
	y = X
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	z = float64(0)
	if base.F64_eq(y, z) != 0 {
		goto j
	}
	A = z
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2208
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(V)
	goto e
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn9162(m, b+112, b+80, 267608, 3079536)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	if t == 1 {
		n = b + 128
		goto l
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn9067(m, b+112, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = b + 112
l:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
n:
	y = base.F64_convert_i32_u(p & 16)
	goto i
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto o
	}
	w = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), w)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto p
	}
	x = h
q:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
o:
	p = o
	goto n
p:
	x = base.F64_add(h, w)
	goto q
j:
	A = float64(1)
	goto k
}
func Fn1467(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, c, s, e, t, u, v, w, x int32
	var d, i, y, z, j, k, A, B, f, l, C, n, D, E, F, G int64
	var H, I, J, K, L, N, O int64
	var P, Q, g, R, S, h, T float64
	o = m.G0
	b = o - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	c = r + l1
	P = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = P
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	Fn10157(m, b+240, b+128, 615224, 4619904)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	Q = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Q
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	if e == 0 {
		goto d
	}
	j = base.I64_extend_i32_u(e)
	g = *(*float64)(unsafe.Add(a, uint32(c)+184))
	if e != 7 {
		f = j
		h = g
		goto c
	}
	if base.I32_trunc_sat_f64_u(g) != 0 {
		f = j
		h = g
		goto c
	}
d:
	R = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = R
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn10157(m, b+176, b+112, 111736, 4619976)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	S = *(*float64)(unsafe.Add(a, uint32(b)+176))
	f = B
	h = S
c:
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	T = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn10157(m, b+160, b+96, 111736, 4620048)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = Fn10113(m, v+7462, l1)
	a = m.M
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(w)
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	Fn9924(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
}
func Fn1575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, s, g, e, f, t, c, h, u, v, w, x, y int32
	var z, A, B, C int32
	var d, i, D, E, F, G, H, j, I, J, K, L, N, O, P, Q int64
	var k, l, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, n, o float64
	p = m.G0
	b = p - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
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
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	g = s + l1
	ab = *(*float64)(unsafe.Add(a, uint32(g)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ab
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	D = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	e = b + 224
	f = b + 184
	t = m.G0
	c = t - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h == 6 {
		goto e
	}
	if h != 33 {
		goto f
	}
	E = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F
	Fn8721(m, c+32, c+16)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	j = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(j+-1) {
		goto g
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+224))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto b
	}
h:
	Fn9120(m, b+256, 4)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	Fn10157(m, b+240, b+152, 376, 4342416)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	Fn9306(m, b+208, b+136, b+120)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = -2251799813685248
	k = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	Fn9895(m, l0, b+104, b+88, b+72, 0, b+200)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	Fn1573(m, b+208, l1, b+56, b+40, b+24, b+8)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = b + 2336
		return
	}
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(ac))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(w)>>4) & 1)
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
b:
	Fn10017(m, 42, 243456)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if j == 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	x = Fn10003(m, b+168)
	a = m.M
	if x != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn1897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, y, i, d, f, z, c, j, A, B, C, D, E int32
	var F, G, H int32
	var g, k, I, J, K, L, N, l, O, P, Q, R, S, T, U, V int64
	var n, o, p, q, W, h, r, s, X, Y int64
	var Z, aa, t, u, e float64
	v = m.G0
	b = v - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	i = y + l1
	Z = *(*float64)(unsafe.Add(a, uint32(i)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = Z
	k = int64(*(*uint8)(unsafe.Add(a, uint32(i)+528)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	d = b + 160
	f = b + 120
	z = m.G0
	c = z - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j == 6 {
		goto h
	}
	if j != 33 {
		goto i
	}
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	Fn8721(m, c+32, c+16)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	Fn8779(m, d, c)
	a = m.M
d:
	m.G0 = c + 48
	l = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(l+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+160))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*float64)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(aa))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(int32(uint32(C)>>4) & 1)
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto d
e:
	Fn9120(m, b+192, 2)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn10157(m, b+176, b+88, 376, 2987664)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn9306(m, b+144, b+72, b+56)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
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
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	r = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	Fn9895(m, l0, b+40, b+24, b+8, 1, b+136)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.G0 = b + 2272
	return
j:
	if l == 0 {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	D = Fn10003(m, b+104)
	a = m.M
	if D == 0 {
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
	W = Fn9997(m, e)
	a = m.M
	h = W
	goto g
l:
	q = 9221120237041090560
	goto m
}
func Fn2024(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var p, a, q, r, s, t, u, v, w int32
	var c, d, e, x, y, f, z, A, B, C, g, h, D, E, F, i int64
	var G, H, j, k, l, I, J, K, L int64
	var n, o, N float64
	p = m.G0
	a = p - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(q-(a+272)) < 131073 {
		goto b
	}
	Fn8678(m, a+272)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	d = 4691255750784188416
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	x = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	Fn9913(m, a+224, a+144, a+128)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+232))
	if 1 < uint64(f+-1) {
		goto f
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+224))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto c
	}
d:
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	h = 4683504468686274560
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	D = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	Fn9883(m, a+256, a+96, a+80)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if F != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = 1
	N = *(*float64)(unsafe.Add(b, uint32(a)+256))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = base.F64_add(N, float64(1))
e:
	k = 1
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = k
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = l
	I = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = k
	K = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
	Fn9874(m, l0, a+32, a+16, a)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	m.G0 = a + 2320
	return
a:
	return
c:
	B = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = C
	goto h
f:
	if f == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = A
	t = Fn10003(m, a+112)
	b = m.M
	if t == 0 {
		goto d
	}
	goto c
g:
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = i
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = H
	j = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i
	Fn9558(m, a+240, a+64, a+48)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, y, i, d, f, z, c, j, A, B, C, D, E int32
	var F, G, H int32
	var g, k, I, J, K, L, N, l, O, P, Q, R, S, T, U, V int64
	var n, o, p, q, W, h, r, s, X, Y int64
	var Z, aa, t, u, e float64
	v = m.G0
	b = v - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	i = y + l1
	Z = *(*float64)(unsafe.Add(a, uint32(i)+1032))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = Z
	k = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1040)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	d = b + 160
	f = b + 120
	z = m.G0
	c = z - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j == 6 {
		goto h
	}
	if j != 33 {
		goto i
	}
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	Fn8721(m, c+32, c+16)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	Fn8779(m, d, c)
	a = m.M
d:
	m.G0 = c + 48
	l = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(l+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+160))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*float64)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(aa))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(int32(uint32(C)>>4) & 1)
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto d
e:
	Fn9120(m, b+192, 2)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn10157(m, b+176, b+88, 376, 3274512)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn9306(m, b+144, b+72, b+56)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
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
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	r = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	Fn9895(m, l0, b+40, b+24, b+8, 1, b+136)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.G0 = b + 2272
	return
j:
	if l == 0 {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	D = Fn10003(m, b+104)
	a = m.M
	if D == 0 {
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
	W = Fn9997(m, e)
	a = m.M
	h = W
	goto g
l:
	q = 9221120237041090560
	goto m
}
func Fn2375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, f, g, u, h, e, v, w, c, x int32
	var d, i, y, z, j, k, A, B, C, D, E, F, G, H, I, J int64
	var K, L, N, O int64
	var l, n, o, p, q float64
	r = m.G0
	b = r - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	i = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if i != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 2
	f = base.F64_eq(l, float64(84))
	if f != 0 {
		goto g
	}
	n = float64(0)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	if f != 0 {
		goto e
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto i
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn10004(m, l0, b+16, b)
	a = m.M
j:
	m.G0 = b + 2192
	return
d:
	return
e:
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn10157(m, b+112, b+96, 163968, 3792120)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	p = *(*float64)(unsafe.Add(a, uint32(l3)))
	q = *(*float64)(unsafe.Add(a, uint32(b)+112))
	k = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if k != 1 {
		goto k
	}
	c = base.B2i32(j == 1) & base.F64_eq(q, p)
a:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(c)
	goto b
f:
	if base.I32_wrap_i64(i) == 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	goto b
g:
	n = float64(1)
	goto h
l:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 2
	g = base.I32_trunc_sat_f64_u(l)
	if g == 84 {
		goto m
	}
	o = float64(0)
n:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = o
	if g != 84 {
		goto b
	}
	goto e
m:
	o = float64(1)
	goto n
k:
	h = base.I32_wrap_i64(j)
	e = base.I32_wrap_i64(k)
	if e&-129 != 67 {
		goto o
	}
	if h&-129 == 67 {
		A = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
		C = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
		D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
		v = Fn10130(m, b+48, b+32)
		a = m.M
		c = v
		goto a
	}
o:
	if e != h {
		c = 0
		goto a
	}
	if e == 4 {
		E = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
		G = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
		H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
		w = Fn10146(m, b+80, b+64)
		a = m.M
		c = base.B2i32(w == 0)
		goto a
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(q) == base.I32_trunc_sat_f64_u(p))
	goto a
i:
	N = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto j
}
func Fn2641(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, A, B, i, e, d, C, f, g, D, j, k, l int32
	var n, E, F, G int32
	var o, p, H, I, q, r, c, s, h, t, J, K, L, N, O, P int64
	var u, v, w, Q float64
	x = m.G0
	b = x - 2240
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(p+-1) {
		goto g
	}
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 895992)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	q = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	Fn9121(m, b+144, b+64, b+48, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if base.I32_wrap_i64(h) == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = w
	i = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if h == 7 {
		goto i
	}
	d = i
j:
	if d == 0 {
		f = i
		goto k
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e+d)+6)))
	f = C
k:
	if f == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(e+f<<2&28)+uint32(_consts[19])))
	if int32(uint32(g)>>16) != f {
		goto f
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	D = *(*int32)(unsafe.Add(a, uint32(e+d)+12))
	j = e + D
	k = g & 65535
	l = 3
	n = k << (uint(l) % 32)
	Q = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(j+n+g&65528)+8)) = Q
	*(*uint8)(unsafe.Add(a, uint32(j+k+n&524224))) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < uint32(l) {
		goto b
	}
	Fn10056(m, d)
	a = m.M
b:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 2240
	return
g:
	if p == 0 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	A = Fn10003(m, b+80)
	a = m.M
	if A == 0 {
		goto e
	}
	goto d
h:
	Fn10017(m, 42, 96824)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = base.I32_trunc_sat_f64_u(w)
	goto j
f:
	J = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn9166(m, b+2224, b+16, 895544, b, 6121464, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2652(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, i, d, e, E, f, g, F, j, k, l, G, H int32
	var I, J, n, o, p int32
	var q, K, L, N, O, r, s, P, Q, t, u, v, R, S, T, U int64
	var V, W, X, c, w, h, x, y, z, A float64
	B = m.G0
	b = B - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == 7 {
		goto d
	}
	e = i
e:
	if e == 0 {
		f = i
		goto f
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
f:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[20])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	W = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = W
g:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	Fn9881(m, b+128, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if base.I32_wrap_i64(t) != 4 {
		goto h
	}
	u = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9070(m, b+112, 6, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+112))
	y = X
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	z = float64(0)
	if base.F64_gt(y, z) != 0 {
		goto j
	}
	A = z
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2208
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(V)
	goto e
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn9162(m, b+112, b+80, 267608, 3079464)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	if t == 1 {
		n = b + 128
		goto l
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn9067(m, b+112, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = b + 112
l:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
n:
	y = base.F64_convert_i32_u(p & 8)
	goto i
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto o
	}
	w = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), w)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto p
	}
	x = h
q:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
o:
	p = o
	goto n
p:
	x = base.F64_add(h, w)
	goto q
j:
	A = float64(1)
	goto k
}
func Fn3185(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, g, d, h, i, q, r, s, t, u, v, w, x int32
	var j, c, k, y, z, A, B, C, D, E, F, G, H, I, J, e int64
	var f, K, L, N, O, l int64
	var P, Q float64
	n = m.G0
	b = n - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	d = g + l1
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(h)
	i = g + h
	j = int64(*(*uint8)(unsafe.Add(a, uint32(i)+160)))
	P = *(*float64)(unsafe.Add(a, uint32(i)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	Q = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = Q
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	Fn9870(m, b+256, b+160, b+144, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	r = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn10157(m, b+240, b+112, 214592, 4114608)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn10157(m, b+224, b+96, 128032, 4114680)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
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
c:
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn9166(m, b+176, b+80, 128032, b+64, 4114752, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn10157(m, b+176, b+48, 435256, 4114824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	Fn9870(m, b+176, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 2320
	return
}
func Fn3187(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, d, e, c, r, f, s, t, u, v, g, w, x int32
	var y, z, A, B int32
	var h, C, D, i, E, F, G, j, k, H, I, J, K, L, N, O int64
	var P, l, Q, R, S, n int64
	var T float64
	o = m.G0
	b = o - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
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
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	d = 2
	Fn9120(m, b+224, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*float64)(unsafe.Add(a, uint32(b)+224))
	c = e + base.I32_trunc_sat_f64_u(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(r)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	if f != 0 {
		goto c
	}
	s = Fn10115(m, 484752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(s)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn9394(m, b+208, b+128, 2296392, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	k = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	w = Fn10113(m, g+4138, v)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(w)
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x != 0 {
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
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
e:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn9166(m, b+240, b+48, 484776, b+32, 4338384, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn10113(m, g+4139, 0)
	a = m.M
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(A)
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9166(m, b+144, b+16, 484792, b, 4338456, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2304
	return
}
func Fn3258(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, A, B, i, e, d, C, f, g, D, j, k, l int32
	var n, E, F, G int32
	var o, p, H, I, q, r, c, s, h, t, J, K, L, N, O, P int64
	var u, v, w, Q float64
	x = m.G0
	b = x - 2240
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(p+-1) {
		goto g
	}
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 895240)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	q = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	Fn9121(m, b+144, b+64, b+48, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if base.I32_wrap_i64(h) == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = w
	i = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if h == 7 {
		goto i
	}
	d = i
j:
	if d == 0 {
		f = i
		goto k
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e+d)+6)))
	f = C
k:
	if f == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(e+f<<2&28)+uint32(_consts[22])))
	if int32(uint32(g)>>16) != f {
		goto f
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	D = *(*int32)(unsafe.Add(a, uint32(e+d)+12))
	j = e + D
	k = g & 65535
	l = 3
	n = k << (uint(l) % 32)
	Q = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(j+n+g&65528)+8)) = Q
	*(*uint8)(unsafe.Add(a, uint32(j+k+n&524224))) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < uint32(l) {
		goto b
	}
	Fn10056(m, d)
	a = m.M
b:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 2240
	return
g:
	if p == 0 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	A = Fn10003(m, b+80)
	a = m.M
	if A == 0 {
		goto e
	}
	goto d
h:
	Fn10017(m, 42, 96824)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = base.I32_trunc_sat_f64_u(w)
	goto j
f:
	J = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn9166(m, b+2224, b+16, 427392, b, 6106056, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, s, g, e, f, t, c, h, u, v, w, x, y int32
	var z, A, B, C int32
	var d, i, D, E, F, G, H, j, I, J, K, L, N, O, P, Q int64
	var k, l, R, S, T, U, V, W, X, Y int64
	var Z, aa, n, o float64
	p = m.G0
	b = p - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	g = s + l1
	Z = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = Z
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	D = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	e = b + 192
	f = b + 152
	t = m.G0
	c = t - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h == 6 {
		goto f
	}
	if h != 33 {
		goto g
	}
	E = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F
	Fn8721(m, c+32, c+16)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	Fn8779(m, e, c)
	a = m.M
c:
	m.G0 = c + 48
	j = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(j+-1) {
		goto h
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+192))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 243456)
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
f:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*float64)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(aa))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(w)>>4) & 1)
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto c
d:
	Fn9120(m, b+240, 4)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	Fn10157(m, b+224, b+120, 376, 5496360)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	Fn9306(m, b+176, b+104, b+88)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -2251799813685248
	k = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	Fn9895(m, b+208, b+72, b+56, b+40, 0, b+168)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto i
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	Fn10004(m, l0, b+24, b+8)
	a = m.M
j:
	m.G0 = b + 2320
	return
h:
	if j == 0 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	x = Fn10003(m, b+136)
	a = m.M
	if x == 0 {
		goto e
	}
	goto d
i:
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto j
}
func Fn3321(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, h, c, d, r, e, g, s, i, j, k, t, u int32
	var v, w, x, y, z int32
	var f, A, B, C, D, l, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, n int64
	var U, V, W float64
	o = m.G0
	b = o - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if A == 7 {
		goto e
	}
	d = h
f:
	if d == 0 {
		e = h
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[25])))
	if int32(uint32(g)>>16) != e {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + s
	j = g & 65535
	k = j << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	V = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = V
h:
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	if base.I32_wrap_i64(l) != 72 {
		goto i
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+176))
	u = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(W))+12))
	if u == 0 {
		goto j
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	Fn10157(m, b+160, b+48, 212544, 3079032)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	Fn9881(m, b+128, b+32, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2240
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(U)
	goto f
d:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	Fn9162(m, b+128, b+112, 267592, 3078960)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
i:
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Fn10157(m, b+144, b+96, 212544, 6200232)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	Fn9881(m, b+128, b+80, b+64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
j:
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn8734(m, b+128, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3336(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, f, g, r, s, t, u, c, d, h, i, v, w int32
	var x int32
	var e, j, y, z, A, B, C, D, E, F, G, H, k, I, J, K int64
	var L, N, O, P, Q, R, S, T, l int64
	var n float64
	o = m.G0
	b = o - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = f + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	n = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = n
	if j != 72 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(n))+12))
	if r == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn10157(m, b+224, b+96, 111680, 4425216)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	Fn9870(m, b+192, b+80, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 2304
	return
a:
	return
d:
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	Fn10157(m, b+208, b+160, 111680, 6250128)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	Fn9870(m, b+192, b+144, b+128, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
e:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	c = Fn10049(m, u, 72)
	a = m.M
	d = f + c
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	h = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + h
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	Fn10109(m, c, i, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(c)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn9301(m, b+192, b+h, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3455(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, i, d, e, E, f, g, F, j, k, l, G, H int32
	var I, J, n, o, p int32
	var q, K, L, N, O, r, s, P, Q, t, u, v, R, S, T, U int64
	var V, W, X, c, w, h, x, y, z, A float64
	B = m.G0
	b = B - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == 7 {
		goto d
	}
	e = i
e:
	if e == 0 {
		f = i
		goto f
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
f:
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
	L = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	W = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = W
g:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	Fn9881(m, b+128, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if base.I32_wrap_i64(t) != 4 {
		goto h
	}
	u = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9070(m, b+112, 6, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+112))
	y = X
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	z = float64(0)
	if base.F64_gt(y, z) != 0 {
		goto j
	}
	A = z
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2208
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(V)
	goto e
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn9162(m, b+112, b+80, 261480, 2982264)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	if t == 1 {
		n = b + 128
		goto l
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn9067(m, b+112, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = b + 112
l:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
n:
	y = base.F64_convert_i32_u(p & 16)
	goto i
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto o
	}
	w = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), w)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto p
	}
	x = h
q:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
o:
	p = o
	goto n
p:
	x = base.F64_add(h, w)
	goto q
j:
	A = float64(1)
	goto k
}
func Fn3476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, b, r, s, f, d, e, t, g, u, v, w, x, y, z, A int32
	var h, i, c, j, B, C, D, E, F, k, G, H, l, n, I, J int64
	var K, L, N, O, P, Q, R int64
	var S, T, o, p, U float64
	q = m.G0
	b = q - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn10114(m, l1, 1)
	a = m.M
	e = f + d
	S = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = S
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f + t
	T = *(*float64)(unsafe.Add(a, uint32(g)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = T
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	Fn9876(m, b+192, b+128, b+112, b+96, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(k+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+192))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto d
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto h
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
i:
	m.G0 = b + 2256
	return
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if l == 0 {
		goto e
	}
	if l != 7 {
		goto j
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(U) == 0 {
		goto e
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = Fn10113(m, w+4398, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(x)
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	Fn9892(m, b+144, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	if k == 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	v = Fn10003(m, b+64)
	a = m.M
	if v == 0 {
		goto b
	}
	goto d
h:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto i
}
func Fn3618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, h, d, e, q, f, g, r, i, j, k, s, t int32
	var u, v, w int32
	var c, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R, S, T, l int64
	var U, V float64
	n = m.G0
	b = n - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	p = m.ExcPending
	if p != 0 {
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
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 7 {
		goto e
	}
	e = h
f:
	if e == 0 {
		f = h
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = q
g:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[27])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + r
	j = g & 65535
	k = j << 3
	y = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	V = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = V
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	Fn10157(m, b+192, b+112, 111736, 6081648)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	Fn10157(m, b+176, b+96, 3152, 6081720)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	Fn10157(m, b+160, b+80, 594632, 6081792)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9933(m, b+144, b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		m.G0 = b + 2272
		return
	}
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(U)
	goto f
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	Fn9162(m, b+144, b+128, 889896, 6081576)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3749(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, l, c, y, p, e, d, z, A, B, f, C, q int32
	var r, D, n, E, g int32
	var o, h, F, i, G, H, s, I, j float64
	var J, K, L, N, O, P, Q, R, t, u, k, S int64
	v = m.G0
	b = v - 2208
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+128)) < 131073 {
		goto d
	}
	Fn8678(m, b+128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	p = l + y
	o = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[29]))))
	h = *(*float64)(unsafe.Add(a, uint32(c)+8))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = base.I64_extend_i32_u(e) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = o
	if d != 1 {
		goto g
	}
	if e&255 != 1 {
		goto a
	}
	if base.F64_ne(h, o) != 0 {
		goto a
	}
b:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
h:
	m.G0 = b + 2208
	return
e:
	return
f:
	if f&255 != 0 {
		g = f
		j = i
		goto c
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		g = f
		j = i
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	q = l + C
	G = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = G
	if uint32(r) < 3 {
		goto i
	}
	Fn10056(m, l1)
	a = m.M
i:
	H = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = H
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	Fn9881(m, b+2192, b+16, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	n = *(*int32)(unsafe.Add(a, uint32(b)+2200))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = s
	if uint32(n) < 3 {
		g = n
		j = s
		goto c
	}
	Fn10056(m, l1)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	I = *(*float64)(unsafe.Add(a, uint32(c)+8))
	g = E
	j = I
c:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(g) & 255
	goto h
a:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	f = B
	i = F
	goto f
g:
	if d&127 != 67 {
		goto j
	}
	if e&127 == 67 {
		goto k
	}
j:
	if d != e&255 {
		f = d
		i = h
		goto f
	}
	if d != 4 {
		goto l
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	z = Fn10146(m, b+80, b+64)
	a = m.M
	if z != 0 {
		goto a
	}
	goto b
l:
	if base.I32_trunc_sat_f64_u(h) != base.I32_trunc_sat_f64_u(o) {
		goto a
	}
	goto b
k:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	A = Fn10130(m, b+48, b+32)
	a = m.M
	if A != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, b, r, s, h, c, d, t, e, g, u, i, j, k, v, w int32
	var f, x, y, l, z, A int32
	var B, C, D, E, F, G, n, o, H, I, J, K, L, N, O, P int64
	var Q, R, p, S, T, U int64
	var V, W, X float64
	q = m.G0
	b = q - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[30])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + u
	j = g & 65535
	k = j << 3
	E = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	W = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = W
g:
	n = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	Fn9924(m, b+160, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn9120(m, l0, 2)
	a = m.M
	X = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = c + base.I32_trunc_sat_f64_u(X)
	x = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4695741345908654080
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(y)
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	if l != 0 {
		goto h
	}
	z = Fn10115(m, 872656)
	a = m.M
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(z)
	S = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn9394(m, b+160, b+16, 2584896, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	m.G0 = b + 2240
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(V)
	goto e
c:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn9162(m, b+160, b+128, 871992, 5928000)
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
func Fn4019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, y, i, d, f, z, c, j, A, B, C, D, E int32
	var F, G, H int32
	var g, k, I, J, K, L, N, l, O, P, Q, R, S, T, U, V int64
	var n, o, p, q, W, h, r, s, X, Y int64
	var Z, aa, t, u, e float64
	v = m.G0
	b = v - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	i = y + l1
	Z = *(*float64)(unsafe.Add(a, uint32(i)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = Z
	k = int64(*(*uint8)(unsafe.Add(a, uint32(i)+512)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	d = b + 160
	f = b + 120
	z = m.G0
	c = z - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j == 6 {
		goto h
	}
	if j != 33 {
		goto i
	}
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	Fn8721(m, c+32, c+16)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	Fn8779(m, d, c)
	a = m.M
d:
	m.G0 = c + 48
	l = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(l+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+160))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*float64)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(aa))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(int32(uint32(C)>>4) & 1)
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto d
e:
	Fn9120(m, b+192, 3)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn10157(m, b+176, b+88, 376, 2983200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn9306(m, b+144, b+72, b+56)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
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
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	r = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	Fn9895(m, l0, b+40, b+24, b+8, 1, b+136)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.G0 = b + 2272
	return
j:
	if l == 0 {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	D = Fn10003(m, b+104)
	a = m.M
	if D == 0 {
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
	W = Fn9997(m, e)
	a = m.M
	h = W
	goto g
l:
	q = 9221120237041090560
	goto m
}
func Fn4038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, h, c, d, v, e, g, w, i, j, k, x, y int32
	var z, A, B int32
	var f, C, D, E, F, G, H, I, J, l, K, L, n, N, O, P int64
	var Q, R, S, T, o int64
	var U, V, p, q, r float64
	s = m.G0
	b = s - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C == 7 {
		goto e
	}
	d = h
f:
	if d == 0 {
		e = h
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = v
g:
	if e == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[32])))
	if int32(uint32(g)>>16) != e {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + w
	j = g & 65535
	k = j << 3
	D = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	V = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = V
h:
	G = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	Fn10157(m, b+128, b+64, 3152, 3918552)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(l+-1) {
		goto i
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+128))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
j:
	r = float64(560)
k:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	R = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Fn9870(m, b+96, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		goto l
	}
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
m:
	m.G0 = b + 2208
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(U)
	goto f
d:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	Fn9162(m, b+96, b+80, 444072, 3918480)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
b:
	r = float64(568)
	goto k
i:
	if l == 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	z = Fn10003(m, b+48)
	a = m.M
	if z != 0 {
		goto j
	}
	goto b
l:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto m
}
func Fn4124(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, k, c, d, y, e, i, z, l, n, o, A, p int32
	var f, B, g, j, C, q, r, s, D, E, F int32
	var h, G, H, I, J, K, L, N, O, P, Q, t, u, R, S, T int64
	var U, V, W int64
	var X, Y, Z, aa float64
	v = m.G0
	b = v - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[33])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + z
	n = i & 65535
	o = n << 3
	H = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	Y = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = Y
i:
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	p = 0
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[34])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + C
	r = j & 65535
	s = r << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	aa = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = aa
e:
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	Fn10157(m, b+112, b+48, 125312, 3012360)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b + 2208
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(X)
	goto g
c:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	Fn9162(m, b+96, b+80, 264768, 3012216)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(Z)
	goto k
d:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	Fn9162(m, b+96, b+64, 245536, 3012288)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4126(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, i, d, e, E, f, g, F, j, k, l, G, H int32
	var I, J, n, o, p int32
	var q, K, L, N, O, r, s, P, Q, t, u, v, R, S, T, U int64
	var V, W, X, c, w, h, x, y, z, A float64
	B = m.G0
	b = B - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == 7 {
		goto d
	}
	e = i
e:
	if e == 0 {
		f = i
		goto f
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
f:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[35])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	W = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = W
g:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	Fn9881(m, b+128, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if base.I32_wrap_i64(t) != 4 {
		goto h
	}
	u = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9070(m, b+112, 6, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+112))
	y = X
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	z = float64(0)
	if base.F64_gt(y, z) != 0 {
		goto j
	}
	A = z
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2208
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(V)
	goto e
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn9162(m, b+112, b+80, 267608, 3079248)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	if t == 1 {
		n = b + 128
		goto l
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn9067(m, b+112, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = b + 112
l:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
n:
	y = base.F64_convert_i32_u(p & 2)
	goto i
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto o
	}
	w = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), w)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto p
	}
	x = h
q:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
o:
	p = o
	goto n
p:
	x = base.F64_add(h, w)
	goto q
j:
	A = float64(1)
	goto k
}
func Fn4277(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, h, c, d, r, e, g, s, i, j, k, t, u int32
	var v, w, x, y, z int32
	var f, A, B, C, D, l, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, n int64
	var U, V, W float64
	o = m.G0
	b = o - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if A == 7 {
		goto e
	}
	d = h
f:
	if d == 0 {
		e = h
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = r
g:
	if e == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[36])))
	if int32(uint32(g)>>16) != e {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + s
	j = g & 65535
	k = j << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	V = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = V
h:
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	if base.I32_wrap_i64(l) != 72 {
		goto i
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+176))
	u = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(W))+12))
	if u == 0 {
		goto j
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	Fn10157(m, b+160, b+48, 212544, 3076008)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	Fn9881(m, b+128, b+32, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2240
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(U)
	goto f
d:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	Fn9162(m, b+128, b+112, 97064, 3075936)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
i:
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Fn10157(m, b+144, b+96, 212544, 6200088)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	Fn9881(m, b+128, b+80, b+64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
j:
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn8734(m, b+128, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, b, r, s, i, d, e, t, f, h, u, j, k, l, v, w int32
	var x, y int32
	var g, z, A, B, C, D, E, n, o, c, p, F, G, H, I, J int64
	var K, L, N, O, P, Q, R int64
	var S, T float64
	q = m.G0
	b = q - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*float64)(unsafe.Add(a, uint32(l2)))
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if z == 7 {
		goto e
	}
	e = i
f:
	if e == 0 {
		f = i
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = t
g:
	if f == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[37])))
	if int32(uint32(h)>>16) != f {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + u
	k = h & 65535
	l = k << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	T = *(*float64)(unsafe.Add(a, uint32(j+l+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = T
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	n = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	Fn9121(m, b+224, b+128, b+112, b+96)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn4509(m, b+256, b+80, b+64, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn4508(m, l0, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(S)
	goto f
c:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	Fn9162(m, b+208, b+144, 887600, 6052920)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, b, l, n, o, c, p, q, r, s int32
	var t, f, g, u float64
	var d, h, v, w, x, y, z, A, B, i, C, D, j, e, E, F int64
	var G, H, I, J, K, L, N, O, P, Q, R, S, T int64
	k = m.G0
	b = k - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+304)) < 131073 {
		goto c
	}
	Fn8678(m, b+304)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	c = o + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = t
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	Fn9933(m, b+272, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(i+-1) {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+272))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) != 1 {
		goto b
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2352
	return
a:
	return
b:
	u = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = u
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	Fn9933(m, b+224, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
	goto d
e:
	if i == 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	q = Fn10003(m, b+112)
	a = m.M
	if q != 0 {
		goto d
	}
	goto b
f:
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto g
}
func Fn5076(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, k, c, d, y, e, i, z, l, n, o, A, p int32
	var f, B, g, j, C, q, r, s, D, E, F int32
	var h, G, H, I, J, K, L, N, O, P, Q, t, u, R, S, T int64
	var U, V, W int64
	var X, Y, Z, aa float64
	v = m.G0
	b = v - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[38])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + z
	n = i & 65535
	o = n << 3
	H = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	Y = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = Y
i:
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	p = 0
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[39])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + C
	r = j & 65535
	s = r << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	aa = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = aa
e:
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	Fn10157(m, b+112, b+48, 125312, 3013440)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b + 2208
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(X)
	goto g
c:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	Fn9162(m, b+96, b+80, 264872, 3013296)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(Z)
	goto k
d:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	Fn9162(m, b+96, b+64, 245536, 3013368)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5121(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, i, d, e, E, f, g, F, j, k, l, G, H int32
	var I, J, n, o, p int32
	var q, K, L, N, O, r, s, P, Q, t, u, v, R, S, T, U int64
	var V, W, X, c, w, h, x, y, z, A float64
	B = m.G0
	b = B - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == 7 {
		goto d
	}
	e = i
e:
	if e == 0 {
		f = i
		goto f
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
f:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[40])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	W = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = W
g:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	Fn9881(m, b+128, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if base.I32_wrap_i64(t) != 4 {
		goto h
	}
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9070(m, b+112, 6, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+112))
	y = X
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	z = float64(0)
	if base.F64_gt(y, z) != 0 {
		goto j
	}
	A = z
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2208
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(V)
	goto e
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn9162(m, b+112, b+80, 267608, 3079320)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	if t == 1 {
		n = b + 128
		goto l
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn9067(m, b+112, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = b + 112
l:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
n:
	y = base.F64_convert_i32_u(p & 1)
	goto i
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto o
	}
	w = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), w)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto p
	}
	x = h
q:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
o:
	p = o
	goto n
p:
	x = base.F64_add(h, w)
	goto q
j:
	A = float64(1)
	goto k
}
func Fn5186(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var r, a, s, t, u, v, w, x int32
	var e, f, y, z, d, g, h, A, B, C, D, E, i, j, k, l int64
	var c, n, o, F, G int64
	var p, q float64
	r = m.G0
	a = r - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(s-(a+304)) < 131073 {
		goto c
	}
	Fn8678(m, a+304)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if 1 < uint64(f+-1) {
		goto e
	}
	p = *(*float64)(unsafe.Add(b, uint32(l1)))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
f:
	A = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if A&4294967167 != 67 {
		goto g
	}
	B = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = C
d:
	i = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = 4694650561654423552
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = 4694650905251807232
	Fn10143(m, a+272, 3, a+176)
	b = m.M
	l = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	n = 7
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	o = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	F = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = G
	Fn9511(m, l0, a+80, a+64, a+48, a+32)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	m.G0 = a + 2352
	return
a:
	return
b:
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	h = 4694649049825935360
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	Fn9329(m, l0, a+16, a)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto h
e:
	if f == 0 {
		goto b
	}
	y = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = z
	u = Fn10003(m, a+112)
	b = m.M
	if u != 0 {
		goto f
	}
	goto b
g:
	D = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = E
	Fn9072(m, a+224, a+96)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, p, d, e, q, r, f, g, s, t, u int32
	var c, v, w, h, x, y, z, i, A, B, C, D, E, F, G, H int64
	var I, J, K, L, N, j, k, O, P int64
	var Q float64
	l = m.G0
	b = l - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	v = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	p = Fn10129(m, b+160, 473696, 4)
	a = m.M
	if p == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	Q = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = Q
	h = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	x = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	Fn10157(m, b+240, b+144, 128816, 4300296)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	Fn10157(m, b+224, b+128, 179528, 4300368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	g = Fn10106(m, f, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+g))) = f
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(g)
	A = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn9876(m, b+192, b+112, b+96, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn10004(m, l0, b+48, b+32)
	a = m.M
b:
	m.G0 = b + 2320
	return
a:
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto f
	}
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
e:
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn5584(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var p, a, q, r, s, c, t, e, u, v, g, w, x, y int32
	var d, z, h, i, j, A, B, k, C, f, D, E, F, G, H, I int64
	var J, K, L, N, O, P int64
	var Q, l, n, R, S, o float64
	p = m.G0
	a = p - 2304
	m.G0 = a
	if 33030144 <= uint32(a+256) {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(q-(a+256)) < 131073 {
		goto b
	}
	Fn8678(m, a+256)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	s = *(*int32)(unsafe.Add(b, _consts[1]))
	c = s + l1
	z = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = z
	Q = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = Q
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h
	l = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = l
	i = 1
	if h != i {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = base.F64_add(l, float64(2))
	f = i
d:
	n = *(*float64)(unsafe.Add(b, uint32(c)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = n
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = base.I64_extend_i32_u(e)
	if e == 4 {
		goto e
	}
	if f&4294967295 != 4 {
		goto f
	}
e:
	D = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = G
	Fn9070(m, a+176, 1, a+48, a+32)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
g:
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	L = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = P
	Fn5571(m, l0, x, a+16, a)
	b = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = a + 2304
		return
	}
a:
	return
c:
	j = 1
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j
	A = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = B
	k = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = j
	Fn9558(m, a+208, a+112, a+96)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	f = C
	goto d
f:
	if f == 1 {
		g = a + 208
		goto h
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	Fn9067(m, a+144, a+80)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = a + 144
h:
	R = *(*float64)(unsafe.Add(b, uint32(g)))
	if e == 1 {
		o = n
		goto i
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = K
	Fn9067(m, a+128, a+64)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(b, uint32(a)+128))
	o = S
i:
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = base.F64_sub(R, o)
	goto g
}
func Fn5611(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, i, d, f, z, c, j, A, B, C, D, E int32
	var F, G, H int32
	var g, k, I, J, K, L, N, l, O, P, Q, R, S, T, U, V int64
	var n, o, p, q, W, h, r, s, X, Y int64
	var Z, aa, t, u, e float64
	v = m.G0
	b = v - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	i = y + l1
	Z = *(*float64)(unsafe.Add(a, uint32(i)+1512))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = Z
	k = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1520)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	d = b + 160
	f = b + 120
	z = m.G0
	c = z - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j == 6 {
		goto h
	}
	if j != 33 {
		goto i
	}
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	Fn8721(m, c+32, c+16)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	Fn8779(m, d, c)
	a = m.M
d:
	m.G0 = c + 48
	l = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(l+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+160))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*float64)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(aa))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(int32(uint32(C)>>4) & 1)
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto d
e:
	Fn9120(m, b+192, 4)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn10157(m, b+176, b+88, 376, 4641288)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn9306(m, b+144, b+72, b+56)
	a = m.M
	F = m.ExcPending
	if F != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	r = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	Fn9895(m, l0, b+40, b+24, b+8, 1, b+136)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.G0 = b + 2272
	return
j:
	if l == 0 {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	D = Fn10003(m, b+104)
	a = m.M
	if D == 0 {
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
	W = Fn9997(m, e)
	a = m.M
	h = W
	goto g
l:
	q = 9221120237041090560
	goto m
}
func Fn5612(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, i, d, f, z, c, j, A, B, C, D, E int32
	var F, G, H int32
	var g, k, I, J, K, L, N, l, O, P, Q, R, S, T, U, V int64
	var n, o, p, q, W, h, r, s, X, Y int64
	var Z, aa, t, u, e float64
	v = m.G0
	b = v - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	i = y + l1
	Z = *(*float64)(unsafe.Add(a, uint32(i)+1560))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = Z
	k = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1568)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	d = b + 160
	f = b + 120
	z = m.G0
	c = z - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j == 6 {
		goto h
	}
	if j != 33 {
		goto i
	}
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	Fn8721(m, c+32, c+16)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	Fn8779(m, d, c)
	a = m.M
d:
	m.G0 = c + 48
	l = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(l+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+160))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*float64)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(aa))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(int32(uint32(C)>>4) & 1)
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto d
e:
	Fn9120(m, b+192, 4)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn10157(m, b+176, b+88, 376, 4640856)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn9306(m, b+144, b+72, b+56)
	a = m.M
	F = m.ExcPending
	if F != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	r = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	Fn9895(m, l0, b+40, b+24, b+8, 1, b+136)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.G0 = b + 2272
	return
j:
	if l == 0 {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	D = Fn10003(m, b+104)
	a = m.M
	if D == 0 {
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
	W = Fn9997(m, e)
	a = m.M
	h = W
	goto g
l:
	q = 9221120237041090560
	goto m
}
func Fn5995(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, q, r, s, t, u int32
	var c, v, e, f, d, g, h, w, x, i, y, z, A, B, C, D int64
	var E, F, G, H, I, J, K, L, N, O int64
	var j, k, l float64
	n = m.G0
	a = n - 2304
	m.G0 = a
	if 33030144 <= uint32(a+256) {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+256)) < 131073 {
		goto c
	}
	Fn8678(m, a+256)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	e = v & 4294967167
	if e == 67 {
		goto e
	}
	j = float64(0)
f:
	*(*float64)(unsafe.Add(b, uint32(l0))) = j
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = f
	if e != 67 {
		goto g
	}
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	h = 4693139901397336064
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	Fn9329(m, a+240, a+144, a+128)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = x
	Fn8778(m, a+160, a+112)
	b = m.M
	i = *(*int64)(unsafe.Add(b, uint32(a)+168))
	if 1 < uint64(i+-1) {
		goto h
	}
	k = *(*float64)(unsafe.Add(b, uint32(a)+160))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto b
	}
d:
	I = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
	Fn8800(m, a+224, a+16, a)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
i:
	N = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(l0))) = O
g:
	m.G0 = a + 2304
	return
a:
	return
e:
	j = float64(1)
	goto f
b:
	A = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = B
	Fn10157(m, a+208, a+80, 97168, 4488648)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = H
	Fn9870(m, a+224, a+64, a+48, a+32)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto i
h:
	if i == 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	r = Fn10003(m, a+96)
	b = m.M
	if r == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn6012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var n, a, o, p, q, r, s, t, u int32
	var e, c, f, g, h, v, w, x, y, d, i, j, k, l, z, A int64
	var B, C, D, E, F, G, H, I int64
	n = m.G0
	a = n - 2400
	m.G0 = a
	if 33030144 <= uint32(a+352) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+352)) < 131073 {
		goto b
	}
	Fn8678(m, a+352)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	e = 4683494023325810688
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	f = 4686004483249930240
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	Fn9329(m, a+336, a+176, a+160)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	h = 4693289984734527488
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = h
	v = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	Fn9898(m, a+320, a+144, a+128, a+112)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	i = 4686004483249930240
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	j = 4683493473569996800
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	Fn9329(m, a+304, a+96, a+80)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = k
	l = 4693290053454004224
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	z = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = C
	Fn9898(m, a+288, a+64, a+48, a+32)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if u == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	G = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = G
	Fn10004(m, l0, a+16, a)
	b = m.M
d:
	m.G0 = a + 2400
	return
a:
	return
c:
	H = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(l0))) = I
	goto d
}
func Fn6070(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, j, d, c, e, y, f, g, z, k, l, n, A int32
	var h, B, C int32
	var o, p, D, E, F, G, H, I, J, K, q, L, N, O, P, Q int64
	var R, S, r int64
	var s, T, U, i, t, u float64
	v = m.G0
	b = v - 2224
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	s = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = s
	if p == 7 {
		goto e
	}
	e = j
f:
	if e == 0 {
		f = j
		goto g
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = y
g:
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[41])))
	if int32(uint32(g)>>16) != f {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	k = d + z
	l = g & 65535
	n = l << 3
	D = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = D
	T = *(*float64)(unsafe.Add(a, uint32(k+n+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = T
h:
	G = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	U = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = U
	i = *(*float64)(unsafe.Add(a, uint32(c)+24))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(h) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = i
	if 1 < uint32((h+-1)&255) {
		goto i
	}
	t = float64(0)
	if base.F64_gt(i, t)|base.F64_lt(i, t) != 1 {
		goto a
	}
j:
	u = float64(98528)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = u
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	L = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	S = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	Fn9876(m, b+2208, b+48, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
		*(*int64)(unsafe.Add(a, uint32(l0))) = r
		m.G0 = b + 2224
		return
	}
c:
	return
e:
	e = base.I32_trunc_sat_f64_u(s)
	goto f
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	Fn9162(m, b+2208, b+80, 279552, 3425352)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto h
a:
	u = float64(98552)
	goto k
i:
	if h&255 == 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	B = Fn10003(m, b+64)
	a = m.M
	if B != 0 {
		goto j
	}
	goto a
	goto a
}
func Fn6124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, h, c, d, v, e, g, w, i, j, k, x, y int32
	var z, A, B int32
	var f, C, D, E, F, G, H, I, J, l, K, L, n, N, O, P int64
	var Q, R, S, T, o int64
	var U, V, p, q, r float64
	s = m.G0
	b = s - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C == 7 {
		goto e
	}
	d = h
f:
	if d == 0 {
		e = h
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = v
g:
	if e == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[42])))
	if int32(uint32(g)>>16) != e {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + w
	j = g & 65535
	k = j << 3
	D = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	V = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = V
h:
	G = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	Fn10157(m, b+128, b+64, 3152, 3907536)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(l+-1) {
		goto i
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+128))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
j:
	r = float64(560)
k:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	R = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Fn9870(m, b+96, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		goto l
	}
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
m:
	m.G0 = b + 2208
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(U)
	goto f
d:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	Fn9162(m, b+96, b+80, 444072, 3907464)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
b:
	r = float64(568)
	goto k
i:
	if l == 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	z = Fn10003(m, b+48)
	a = m.M
	if z != 0 {
		goto j
	}
	goto b
l:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto m
}
func Fn6168(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, g, o, p, d, e, q, r, s, t, u, v, w int32
	var x, y, z, A int32
	var B, C, c, h, D, E, F, G, H, I, J, K, L, i, f, N int64
	var O, P, Q, R int64
	var j float64
	k = m.G0
	b = k - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	g = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	d = Fn10049(m, p, 72)
	a = m.M
	e = o + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	Fn10109(m, d, g, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(d)
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	F = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	Fn9185(m, b+336, b+160, b+144, b+128, b+112)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn9935(m, b+320, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	Fn8960(m, b+304, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	Fn9058(m, b+288, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = Fn10113(m, v+4818, u)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(w)
	x = *(*int32)(unsafe.Add(a, _consts[43]))
	if x != 0 {
		j = float64(87744)
		goto c
	}
	y = Fn9340(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = base.F64_convert_i32_u(y)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = j
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	Fn9128(m, l0, b+48, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = b + 2400
		return
	}
a:
	return
}
func Fn6219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, q, r, s, t, u int32
	var c, v, e, f, d, g, h, w, x, i, y, z, A, B, C, D int64
	var E, F, G, H, I, J, K, L, N, O int64
	var j, k, l float64
	n = m.G0
	a = n - 2304
	m.G0 = a
	if 33030144 <= uint32(a+256) {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+256)) < 131073 {
		goto c
	}
	Fn8678(m, a+256)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	e = v & 4294967167
	if e == 67 {
		goto e
	}
	j = float64(0)
f:
	*(*float64)(unsafe.Add(b, uint32(l0))) = j
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = f
	if e != 67 {
		goto g
	}
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	h = 4691411743996379136
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	Fn9329(m, a+240, a+144, a+128)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = x
	Fn8778(m, a+160, a+112)
	b = m.M
	i = *(*int64)(unsafe.Add(b, uint32(a)+168))
	if 1 < uint64(i+-1) {
		goto h
	}
	k = *(*float64)(unsafe.Add(b, uint32(a)+160))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto b
	}
d:
	I = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
	Fn8800(m, a+224, a+16, a)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
i:
	N = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(l0))) = O
g:
	m.G0 = a + 2304
	return
a:
	return
e:
	j = float64(1)
	goto f
b:
	A = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = B
	Fn10157(m, a+208, a+80, 97168, 4488576)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = H
	Fn9870(m, a+224, a+64, a+48, a+32)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto i
h:
	if i == 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	r = Fn10003(m, a+96)
	b = m.M
	if r == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn6260(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, e, d, s, t, u, v, w, x int32
	var c, f, y, z, g, A, B, h, C, D, E, F, i, j, G, H int64
	var I, J, K, L int64
	var N, O, P, Q, R float64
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
	Fn8678(m, b+224)
	a = m.M
	n = m.ExcPending
	if n != 0 {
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
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f == c {
		goto c
	}
	if f != 7 {
		goto f
	}
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto c
	}
f:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	Fn10157(m, b+208, b+112, 482320, 4415208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if g == 0 {
		goto d
	}
	if g != 7 {
		goto g
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto d
	}
g:
	A = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	Fn10157(m, b+192, b+96, 149184, 4415280)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if h == 0 {
		goto e
	}
	if h != 7 {
		goto h
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(P) == 0 {
		goto e
	}
h:
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	Fn10157(m, b+176, b+80, 451688, 4415352)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	Fn10157(m, b+160, b+64, 511424, 4415424)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	Q = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = R
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(e+s)))
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	Fn6253(m, l0, t, b+48, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
e:
	Fn10017(m, 42, 96968)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 96968)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, g, s, t, h, c, i, u, v, d, w int32
	var j, k, x, y, l, z, A, B, C, D, E, F, G, H, I, J int64
	var K, L, N int64
	var O, e, n, f, o float64
	p = m.G0
	b = p - 2208
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	g = base.I32_wrap_i64(k)
	if uint32(g&-5) < 3 {
		e = float64(0)
		goto d
	}
	if g&-129 == 67 {
		e = float64(0)
		goto d
	}
	O = *(*float64)(unsafe.Add(a, uint32(l4)))
	e = base.F64_convert_i32_u(base.B2i32(k&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(O) != 0))
d:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = e
	n = float64(0)
	if base.F64_gt(e, n)|base.F64_lt(e, n) != 1 {
		goto e
	}
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	Fn10157(m, b+112, b+96, 585904, 4524360)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	h = t + l1
	f = *(*float64)(unsafe.Add(a, uint32(h)+184))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(h)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = f
	o = *(*float64)(unsafe.Add(a, uint32(b)+112))
	l = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if l != 1 {
		goto f
	}
	d = base.B2i32(c == 1) & base.F64_eq(o, f)
a:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(d)
e:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto g
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2208
	return
c:
	return
f:
	i = base.I32_wrap_i64(l)
	if i&-129 != 67 {
		goto i
	}
	if c&127 == 67 {
		z = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
		A = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+2192))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
		C = *(*int64)(unsafe.Add(a, uint32(b)+2200))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
		u = Fn10130(m, b+48, b+32)
		a = m.M
		d = u
		goto a
	}
i:
	if i != c {
		d = 0
		goto a
	}
	if c == 4 {
		D = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+2192))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
		G = *(*int64)(unsafe.Add(a, uint32(b)+2200))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
		v = Fn10146(m, b+80, b+64)
		a = m.M
		d = base.B2i32(v == 0)
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(o) == base.I32_trunc_sat_f64_u(f))
	goto a
g:
	L = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto h
}
func Fn6683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, f, d, e, g, t, u, v, h, i, w, x, j int32
	var y, z, A int32
	var B, k, C, D, E, c, l, F, G, H, n, o, I, J, K, L int64
	var N, O, P, Q, R, S, T int64
	var U, p, V, W float64
	q = m.G0
	b = q - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+304)) < 131073 {
		goto c
	}
	Fn8678(m, b+304)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	f = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	U = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = U
	g = Fn10106(m, f, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+g))) = f
	p = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = p
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	C = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	Fn9212(m, b+272, b+176, b+160)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn9894(m, l0, b+144, b+128, b+112, b+96)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto b
	}
	if n != 7 {
		goto d
	}
	V = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(V) == 0 {
		goto b
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	h = d + v
	W = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = W
	o = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	i = Fn10151(m, b+80, b+64)
	a = m.M
	if i != 2 {
		j = i
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	w = Fn9093(m, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = w
e:
	if j != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y == 0 {
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9166(m, b+192, b+16, 128032, b, 6003024, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b + 2352
	return
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6698(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, i, d, e, E, f, g, F, j, k, l, G, H int32
	var I, J, n, o, p int32
	var q, K, L, N, O, r, s, P, Q, t, u, v, R, S, T, U int64
	var V, W, X, c, w, h, x, y, z, A float64
	B = m.G0
	b = B - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == 7 {
		goto d
	}
	e = i
e:
	if e == 0 {
		f = i
		goto f
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
f:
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
	L = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	W = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = W
g:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	Fn9881(m, b+128, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if base.I32_wrap_i64(t) != 4 {
		goto h
	}
	u = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9070(m, b+112, 6, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+112))
	y = X
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	z = float64(0)
	if base.F64_gt(y, z) != 0 {
		goto j
	}
	A = z
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2208
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(V)
	goto e
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn9162(m, b+112, b+80, 261440, 2982192)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	if t == 1 {
		n = b + 128
		goto l
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn9067(m, b+112, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = b + 112
l:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
n:
	y = base.F64_convert_i32_u(p & 2)
	goto i
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto o
	}
	w = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), w)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto p
	}
	x = h
q:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
o:
	p = o
	goto n
p:
	x = base.F64_add(h, w)
	goto q
j:
	A = float64(1)
	goto k
}
func Fn6701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var k, a, l, n, o, c, p, q, r, s, d, t, e, u int32
	var f, g, v, w, x, h, y, z, A, i, j, B, C, D, E, F int64
	var G, H, I, J, K, L, N, O, P int64
	var Q, R, S, T float64
	k = m.G0
	a = k - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+272)) < 131073 {
		goto b
	}
	Fn8678(m, a+272)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = f
	o = *(*int32)(unsafe.Add(b, _consts[1]))
	c = o + l1
	Q = *(*float64)(unsafe.Add(b, uint32(c)+424))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = Q
	g = int64(*(*uint8)(unsafe.Add(b, uint32(c)+432)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g
	v = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	w = *(*int64)(unsafe.Add(b, uint32(l4)))
	x = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = v
	Fn9878(m, a+240, a+144, a+128)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+432)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h
	R = *(*float64)(unsafe.Add(b, uint32(c)+424))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = R
	y = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	z = *(*int64)(unsafe.Add(b, uint32(l5)))
	A = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = y
	Fn9878(m, a+208, a+112, a+96)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+248))
	if base.I32_wrap_i64(i) == 4 {
		goto c
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if j&4294967295 != 4 {
		goto d
	}
c:
	B = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = E
	Fn9070(m, a+192, 1, a+48, a+32)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	u = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if u == 0 {
		goto f
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = L
	N = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = N
	Fn10004(m, l0, a+16, a)
	b = m.M
g:
	m.G0 = a + 2320
	return
a:
	return
d:
	if i == 1 {
		d = a + 240
		goto h
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = G
	Fn9067(m, a+176, a+80)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = a + 176
h:
	S = *(*float64)(unsafe.Add(b, uint32(d)))
	if j == 1 {
		e = a + 208
		goto i
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = I
	Fn9067(m, a+160, a+64)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = a + 160
i:
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = 1
	T = *(*float64)(unsafe.Add(b, uint32(e)))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = base.F64_sub(S, T)
	goto e
f:
	O = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(l0))) = P
	goto g
}
func Fn6723(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var q, a, r, s, t, c, u, f, v, w, x, y int32
	var g, h, z, d, i, j, k, A, B, C, D, l, E, F, G, H int64
	var n, o, p int64
	var I, e, J float64
	q = m.G0
	a = q - 2272
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(r-(a+208)) < 131073 {
		goto b
	}
	Fn8678(m, a+208)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g
	t = *(*int32)(unsafe.Add(b, _consts[1]))
	c = t + l1
	I = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = I
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	z = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = z
	Fn9067(m, a+2256, a+64)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	e = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = e
	f = base.I32_wrap_i64(d)
	if f != 4 {
		goto d
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = i
	j = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i
	Fn9085(m, a+160, a+48)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	A = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = D
	Fn9558(m, a+2256, a+32, a+16)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	l = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[48]))) = uint8(l)
	*(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[47]))) = J
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto f
	}
	Fn10056(m, l1)
	b = m.M
f:
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = e
	if f&-129 != 67 {
		goto c
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = F
g:
	n = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = 4695496360974090240
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = 4683493473569996800
	Fn10143(m, l0, 3, a+80)
	b = m.M
	m.G0 = a + 2272
	return
a:
	return
c:
	G = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a))) = H
	Fn9072(m, a+128, a)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
d:
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = 4607182418800017408
	k = 1
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = k
	if d != k {
		goto e
	}
	w = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[48]))) = uint8(w)
	*(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[47]))) = base.F64_add(e, float64(1))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = e
	goto c
}
func Fn6752(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, h, c, d, w, e, g, x, i, j, k, y, z int32
	var A, B, C, D int32
	var f, E, F, G, H, I, l, J, n, K, L, o, N, O, P, Q int64
	var p, q int64
	var R, S, T, r, s float64
	t = m.G0
	b = t - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+128)) < 131073 {
		goto c
	}
	Fn8678(m, b+128)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if E == 7 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[49])))
	if int32(uint32(g)>>16) != e {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + x
	j = g & 65535
	k = j << 3
	F = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	S = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = S
j:
	I = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn10157(m, b+112, b+48, 214592, 4325496)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if n == 0 {
		goto e
	}
	if n != 7 {
		goto k
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto e
	}
k:
	K = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	Fn10157(m, b+96, b+32, 139248, 4325568)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if 1 < uint64(o+-1) {
		goto l
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+96))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto b
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
m:
	m.G0 = b + 2176
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(R)
	goto h
d:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	Fn9162(m, b+80, b+64, 430584, 4325424)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto j
e:
	Fn10017(m, 42, 96968)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn10157(m, b+80, b, 3152, 4325640)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto m
l:
	if o == 0 {
		goto f
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	B = Fn10003(m, b+16)
	a = m.M
	if B == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn6753(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, i, c, d, u, e, g, v, j, k, l, w, x int32
	var y int32
	var f, z, A, B, C, n, D, E, F, G, H, I, J, K, L, N int64
	var O, P, o, p, h, q, Q, R int64
	var S, T float64
	r = m.G0
	b = r - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if z == 7 {
		goto e
	}
	d = i
f:
	if d == 0 {
		e = i
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = u
g:
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[50])))
	if int32(uint32(g)>>16) != e {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + v
	k = g & 65535
	l = k << 3
	A = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	T = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = T
h:
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	if n&4294967167 != 67 {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
j:
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if K&4294967167 != 67 {
		goto k
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
d:
	o = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	Fn10143(m, l0, 5, b+48)
	a = m.M
	m.G0 = b + 2240
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(S)
	goto f
c:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn9162(m, b+128, b+32, 487296, 4348032)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
i:
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	Fn9072(m, b+128, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto j
k:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn9072(m, b+128, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6843(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, u, v, d int32
	var c, w, x, y, z, A, B, e, C, D, E, F, G, H, I, J int64
	var K, L, f, N, O int64
	var g, h, i, j float64
	k = m.G0
	b = k - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn10157(m, b+208, b+128, 99176, 4110216)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	Fn9881(m, l0, b+112, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(e+-1) {
		goto f
	}
	g = *(*float64)(unsafe.Add(a, uint32(l0)))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) == 1 {
		goto d
	}
b:
	m.G0 = b + 2272
	return
a:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	Fn10157(m, b+192, b+64, 428544, 4110288)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	Fn10157(m, b+176, b+48, 428544, 4110360)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	Fn10157(m, b+160, b+32, 214592, 4110432)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	Fn10157(m, b+144, b+16, 145296, 4110504)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(f+-1) {
		goto g
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+144))
	j = float64(0)
	d = base.F64_gt(i, j) | base.F64_lt(i, j)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
	goto b
f:
	if e == 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	q = Fn10003(m, b+80)
	a = m.M
	if q == 0 {
		goto b
	}
	goto d
g:
	if base.B2i32(f == 0) != 0 {
		d = 0
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	v = Fn10003(m, b)
	a = m.M
	d = v
	goto e
}
func Fn6937(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, k, c, d, y, e, i, z, l, n, o, A, p int32
	var f, B, g, j, C, q, r, s, D, E, F int32
	var h, G, H, I, J, K, L, N, O, P, Q, t, u, R, S, T int64
	var U, V, W int64
	var X, Y, Z, aa float64
	v = m.G0
	b = v - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[51])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + z
	n = i & 65535
	o = n << 3
	H = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	Y = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = Y
i:
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	p = 0
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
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
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[52])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + C
	r = j & 65535
	s = r << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	aa = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = aa
e:
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	Fn10157(m, b+112, b+48, 125312, 3013080)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b + 2208
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(X)
	goto g
c:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	Fn9162(m, b+96, b+80, 264816, 3012936)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(Z)
	goto k
d:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	Fn9162(m, b+96, b+64, 245536, 3013008)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, h, d, e, y, f, g, z, i, j, k, A int32
	var B, C, D int32
	var E, F, G, H, I, J, l, n, K, L, N, O, o, p, c, q int64
	var r, s, t, P, Q int64
	var R, S float64
	u = m.G0
	b = u - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	x = Fn10129(m, b+144, 480080, 16)
	a = m.M
	if x != 0 {
		goto e
	}
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if G == 7 {
		goto f
	}
	e = h
g:
	if e == 0 {
		f = h
		goto h
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = y
h:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[53])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + z
	j = g & 65535
	k = j << 3
	H = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	S = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = S
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn9901(m, b+160, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(a, uint32(l0))) = o
		m.G0 = b + 2320
		return
	}
a:
	return
e:
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	r = 4691991736380030976
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	t = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	Fn9118(m, b+240, b+128, b+112, b+96, b+80)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	Fn10015(m, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = base.I32_trunc_sat_f64_u(R)
	goto g
c:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	Fn9162(m, b+160, b+48, 440760, 4326000)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, f, d, e, t, h, g, u, v, w, x, y, i int32
	var c, z, j, A, B, C, D, E, F int32
	var G, H float64
	var k, I, J, K, l, n, o, L, N, O, P, p int64
	q = m.G0
	b = q - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+144)) < 131073 {
		goto b
	}
	Fn8678(m, b+144)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	f = 0
	d = Fn10114(m, f, 2)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	t = Fn10113(m, e+3926, f)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	g = d + h
	u = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_convert_i32_u(t)
	Fn10056(m, d)
	a = m.M
	v = Fn10113(m, e+3927, d)
	a = m.M
	w = Fn10113(m, e+3928, f)
	a = m.M
	x = Fn10113(m, e+3929, f)
	a = m.M
	y = Fn10113(m, e+3930, d)
	a = m.M
	i = 5
	Fn9120(m, b+128, i)
	a = m.M
	G = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = h + base.I32_trunc_sat_f64_u(G)
	z = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = 101058054
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4683504468686274560
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_convert_i32_u(x)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(y)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	if j != 0 {
		goto c
	}
	A = Fn10115(m, 472880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(A)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	Fn9394(m, b+96, b+80, 2290128, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	H = *(*float64)(unsafe.Add(a, uint32(b)+128))
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = H
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	n = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn9166(m, b+96, b+48, 472936, b+32, 2290200, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D != 0 {
		goto f
	}
	Fn10017(m, 42, 96824)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	goto d
f:
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn9166(m, b+96, b+16, 96504, b, 4285896, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2192
	return
}
func Fn7342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A int32
	var d, B, C, e, D, E, F, G, f, H, I, J, K, g, h, c int64
	var i, j, k, l, L, N int64
	var n, o, p, q float64
	r = m.G0
	b = r - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+256)) < 131073 {
		goto e
	}
	Fn8678(m, b+256)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	Fn10157(m, b+240, b+128, 142504, 2718024)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(e+-1) {
		goto f
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+240))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto b
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto g
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
h:
	m.G0 = b + 2304
	return
a:
	return
d:
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	j = 4684139711529222144
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	l = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Fn9125(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	Fn10015(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	Fn10157(m, b+224, b+96, 142520, 2718096)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(f+-1) {
		goto i
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+224))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto c
	}
	goto d
f:
	if e == 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	v = Fn10003(m, b+112)
	a = m.M
	if v != 0 {
		goto c
	}
	goto b
i:
	if f == 0 {
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	x = Fn10003(m, b+80)
	a = m.M
	if x == 0 {
		goto d
	}
	goto c
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto h
}
func Fn7377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, q, r, e, f, s, t, u, g, h, v, w, x int32
	var c, y, z, i, A, B, d, j, C, D, E, F, G, k, H, I int64
	var J, K, L, N, O, P, Q, l int64
	var R, S, T float64
	n = m.G0
	b = n - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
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
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn10157(m, b+256, b+144, 137896, 5570952)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if i == 0 {
		goto c
	}
	if i != 7 {
		goto d
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(R) == 0 {
		goto c
	}
d:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	g = r
e:
	h = g + l1
	T = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = T
	k = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	H = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	Fn10157(m, b+240, b+64, 127168, 5571096)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn9876(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		m.G0 = b + 2320
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	S = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = S
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	C = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	Fn9881(m, b+208, b+128, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if t == 0 {
		goto f
	}
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn9166(m, b+192, b+96, 137896, b+80, 5571024, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = e
	goto e
}
func Fn7426(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, r, s, t, e, u, v, w, f, d, x, y, c int32
	var z, A, B, C, g, h, i, D, j, E, F, G, H, k, I, J int64
	var K, L, N, O, P, Q int64
	var R, l, n float64
	o = m.G0
	a = o - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(p-(a+272)) < 131073 {
		goto c
	}
	Fn8678(m, a+272)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = A
	Fn10157(m, a+256, a+144, 97528, 5888904)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = C
	Fn10157(m, a+240, a+128, 139696, 5888976)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, _consts[1]))
	e = t + l1
	R = *(*float64)(unsafe.Add(b, uint32(e)+104))
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = R
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g
	h = 1
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	i = int64(*(*uint8)(unsafe.Add(b, uint32(e)+112)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	D = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = D
	l = *(*float64)(unsafe.Add(b, uint32(a)+240))
	j = *(*int64)(unsafe.Add(b, uint32(a)+248))
	Fn9878(m, a+208, a+112, a+96)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = F
	Fn10157(m, a+192, a+80, 97528, 5889048)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = H
	Fn10157(m, a+176, a+64, 139696, 5889120)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+184))
	n = *(*float64)(unsafe.Add(b, uint32(a)+176))
	if j != 1 {
		goto d
	}
	c = base.B2i32(k == 1) & base.F64_eq(l, n)
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = a + 2320
	return
a:
	return
d:
	f = base.I32_wrap_i64(k)
	d = base.I32_wrap_i64(j)
	if d&-129 != 67 {
		goto e
	}
	if f&-129 == 67 {
		I = *(*int64)(unsafe.Add(b, uint32(a)+248))
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
		J = *(*int64)(unsafe.Add(b, uint32(a)+240))
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
		K = *(*int64)(unsafe.Add(b, uint32(a)+176))
		*(*int64)(unsafe.Add(b, uint32(a))) = K
		L = *(*int64)(unsafe.Add(b, uint32(a)+184))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
		x = Fn10130(m, a+16, a)
		b = m.M
		c = x
		goto b
	}
e:
	if d != f {
		c = 0
		goto b
	}
	if d == 4 {
		N = *(*int64)(unsafe.Add(b, uint32(a)+248))
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = N
		O = *(*int64)(unsafe.Add(b, uint32(a)+240))
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = O
		P = *(*int64)(unsafe.Add(b, uint32(a)+176))
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = P
		Q = *(*int64)(unsafe.Add(b, uint32(a)+184))
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = Q
		y = Fn10146(m, a+48, a+32)
		b = m.M
		c = base.B2i32(y == 0)
		goto b
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(n))
	goto b
}
func Fn7662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, r, c, s, t, u, v, w, e, x int32
	var y, f, g, z, h, i float64
	var j, A, d, B, C, D, E, k, F, G, l, H, I, J, n, K int64
	var L, N, O, P, Q, R, S int64
	o = m.G0
	b = o - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	c = r + l1
	y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = y
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	Fn10157(m, b+224, b+144, 6328, 2941296)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	B = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	Fn9870(m, b+208, b+128, b+112, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(k+-1) {
		goto f
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+208))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto d
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2304
	return
a:
	return
d:
	z = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = z
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn9886(m, b+160, b+64, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(n+-1) {
		goto i
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = float64(0)
	e = base.F64_gt(h, i) | base.F64_lt(h, i) ^ 1
e:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(e)
	goto b
f:
	if k == 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	u = Fn10003(m, b+80)
	a = m.M
	if u == 0 {
		goto b
	}
	goto d
i:
	if base.B2i32(n == 0) != 0 {
		e = 1
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	w = Fn10003(m, b+32)
	a = m.M
	e = base.B2i32(w == 0)
	goto e
g:
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto h
}
func Fn8125(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, i, d, e, E, f, g, F, j, k, l, G, H int32
	var I, J, n, o, p int32
	var q, K, L, N, O, r, s, P, Q, t, u, v, R, S, T, U int64
	var V, W, X, c, w, h, x, y, z, A float64
	B = m.G0
	b = B - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == 7 {
		goto d
	}
	e = i
e:
	if e == 0 {
		f = i
		goto f
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
f:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[59])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	j = d + F
	k = g & 65535
	l = k << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	W = *(*float64)(unsafe.Add(a, uint32(j+l+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = W
g:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	Fn9881(m, b+128, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if base.I32_wrap_i64(t) != 4 {
		goto h
	}
	u = 4634204016564240384
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9070(m, b+112, 6, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+112))
	y = X
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	z = float64(0)
	if base.F64_gt(y, z) != 0 {
		goto j
	}
	A = z
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2208
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(V)
	goto e
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn9162(m, b+112, b+80, 261480, 2982480)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	if t == 1 {
		n = b + 128
		goto l
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn9067(m, b+112, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = b + 112
l:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
n:
	y = base.F64_convert_i32_u(p & 64)
	goto i
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto o
	}
	w = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), w)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto p
	}
	x = h
q:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
o:
	p = o
	goto n
p:
	x = base.F64_add(h, w)
	goto q
j:
	A = float64(1)
	goto k
}
func Fn8442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, C, D, e, E, f, g, F, G int64
	var H, I, J, K, L, N, O, P, Q, R, h int64
	var S, T float64
	i = m.G0
	b = i - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))))
	S = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	Fn10157(m, b+224, b+192, 127168, 5833968)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	Fn9876(m, b+208, b+176, b+160, b+144, b+128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	T = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	Fn10157(m, b+208, b+112, 127168, 5834040)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	F = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	Fn9876(m, b+208, b+96, b+80, b+64, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	Fn10157(m, b+240, b+32, 149184, 5834112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn9166(m, b+208, b+16, 149184, b, 5834184, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2304
	return
}
func Fn8480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q, d, r, s, t, u int32
	var e, v, f, w, x, y, g, h, z, A, B, C, D, E, i, F int64
	var G, H, I, J, K, L, N, O, P int64
	var Q, R, S, T, U float64
	j = m.G0
	b = j - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	c = n + l1
	Q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = Q
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	R = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = R
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	Fn9067(m, b+208, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	p = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if p != 4 {
		goto e
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	h = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	Fn9085(m, b+160, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	d = base.B2i32(z == 1)
f:
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if A != 1 {
		goto c
	}
	if d == 0 {
		goto c
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+160))
	T = *(*float64)(unsafe.Add(a, uint32(b)+176))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(T, S)
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn9878(m, b+176, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto g
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2288
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4607182418800017408
	d = 1
	goto f
c:
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn9558(m, b+128, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+128))
	i = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = U
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, l1)
	a = m.M
	goto d
g:
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto h
}
func Fn8572(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, d, e, c, r, f, s, t, u, v, g, w, x int32
	var y, z, A, B int32
	var h, C, D, i, E, F, G, j, k, H, I, J, K, L, N, O int64
	var P, l, Q, R, S, n int64
	var T float64
	o = m.G0
	b = o - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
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
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	d = 2
	Fn9120(m, b+224, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*float64)(unsafe.Add(a, uint32(b)+224))
	c = e + base.I32_trunc_sat_f64_u(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(r)
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	if f != 0 {
		goto c
	}
	s = Fn10115(m, 484560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(s)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn9394(m, b+208, b+128, 2296248, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	k = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	Fn9304(m, b+208, b+96, b+80, b+64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	w = Fn10113(m, g+4136, v)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(w)
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x != 0 {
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
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(f)
	goto d
e:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn9166(m, b+240, b+48, 484584, b+32, 4338240, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn10113(m, g+4134, 0)
	a = m.M
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(A)
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn9166(m, b+144, b+16, 484608, b, 4338312, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2304
	return
}
func Fn8965(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, i, e, j, t, k, u, v, w, l, x, n, o, y, z, f int64
	var p, q, A, B, C, D int64
	var E, b, c, h, g, F, r, G, H, s, I, J, K, L, N, O int32
	var P, Q, R float64
	d = 0
	E = m.G0
	b = E - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Fn10114(m, l1, 1)
	a = m.M
	g = c + h
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = P
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto b
	}
	Fn10056(m, h)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	r = c + F
	Q = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = Q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	Fn9881(m, b+304, b+160, b+144)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	s = c + H
	R = *(*float64)(unsafe.Add(a, uint32(s)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = R
	k = int64(*(*uint8)(unsafe.Add(a, uint32(s)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	u = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	Fn8783(m, b+272, b+128, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = 9011803459682304
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[65]))
	L = Fn10113(m, K+10, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(L)
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	x = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	Fn10112(m, 2098208, J, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = 1
	n = 4677731482884636672
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	Fn9290(m, b+224, b+80, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	p = 4701760278717530112
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn9894(m, l0, b+48, b+32, b+16, b)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		m.G0 = b + 320
		return
	}
a:
	return
}
func Fn9004(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, i, e, x, y, z, j, A, B, C, D, E int32
	var F, G float64
	var k, c, l, f, g, n, o, p, H, h, d, q, r, I, J, K int64
	var L, s, t int64
	u = m.G0
	b = u - 192
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v != 52 {
		goto d
	}
	w = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = i + base.I32_trunc_sat_f64_u(F)
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x == w {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y != 0 {
		goto f
	}
e:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
b:
	f = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	n = 4663002425118949376
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn9303(m, b+144, b+80, b+64, 1607383141)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	h = p & 4294967295
	if base.B2i32(h != 7)&base.B2i32(h != 0) != 0 {
		goto c
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.I32_trunc_sat_f64_u(G) != 0 {
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn8993(m, l0, b+48, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	m.G0 = b + 192
	return
h:
	Fn10017(m, 42, 69248)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 68624)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(i+z)))
	if c == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		j = b + 144
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
a:
	return
c:
	if h != 6 {
		goto h
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9881(m, b+144, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto g
}
func Fn9227(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, r, h, C, i, j, s, e, t, u, f, n, D int32
	var o, p, E, v int32
	var w, F, G, H, I, J int64
	var K, L, c, q, x, y, g, N, k, d, l float64
	z = m.G0
	b = z - 48
	m.G0 = b
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(w) != 1 {
		l = float64(0)
		goto b
	}
	if w != 1 {
		goto i
	}
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = K
j:
	q = float64(0)
	if base.F64_gt(c, q) == 0 {
		goto e
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto e
	}
	x = base.F64_trunc(c)
	if base.F64_eq(c, x) != 0 {
		goto c
	}
	if base.F64_eq(base.F64_copysign(base.F64_sub(c, x), c), float64(0)) != 0 {
		goto c
	}
	l = q
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 48
	return
i:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	Fn9067(m, b+32, b+16)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		L = *(*float64)(unsafe.Add(a, uint32(b)+32))
		c = L
		goto j
	}
	return
c:
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	g = float64(0)
	B = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	h = r + base.I32_trunc_sat_f64_u(N)
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(r+(C-i)+-4)))
	if j < B {
		d = g
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if -1 < s {
		p = s
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	e = base.I32_wrap_i64(J)
	if 83 <= e {
		goto k
	}
	f = 1
d:
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < n {
		goto l
	}
	if j < i {
		d = g
		goto a
	}
	k = base.F64_floor(base.F64_div(base.F64_convert_i32_s(j-i), base.F64_convert_i32_u(f)))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto g
	}
	o = base.I32_trunc_sat_f64_s(k)
m:
	if o < 0 {
		d = g
		goto a
	}
	p = o
f:
	d = base.F64_convert_i32_u(p)
a:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto h
	}
	v = base.I32_trunc_sat_f64_s(d)
n:
	l = base.F64_convert_i32_u(base.F64_ge(y, g) & base.F64_lt(y, base.F64_convert_i32_s(v)))
	goto b
e:
	if base.F64_ne(base.F64_sub(c, base.F64_trunc(c)), float64(0)) != 0 {
		l = q
		goto b
	}
	goto c
k:
	if !(85 <= uint32(e)) {
		f = 2
		goto d
	}
	if !(87 <= uint32(e)) {
		f = 4
		goto d
	}
	if e == 90 {
		goto o
	}
	t = 8
p:
	if e == 89 {
		goto q
	}
	u = t
r:
	f = u
	goto d
o:
	t = 4
	goto p
q:
	u = 2
	goto r
g:
	D = Fn10005(m, k)
	a = m.M
	o = D
	goto m
l:
	if n*f+i <= j {
		p = n
		goto f
	}
	d = g
	goto a
h:
	E = Fn10005(m, d)
	a = m.M
	v = E
	goto n
}
func Fn9286(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, l, T, U, V, u, v, g, w, x, y, W, c, e, X int32
	var Y, Z, n, aa, z, o, h, ab, ac, A, ad, ae, af, ag, B, C int32
	var p, i, ah, ai, aj, D, ak, d, f, al, am, an, q, ao, E, r int32
	var j, ap, aq, F, ar, as, at, au, k, G, H, s, t, I, av, J int32
	var aw, ax, ay int32
	var K, az, aA, aB, aC, aD, aE, aF, aG, aH, L, aI, aJ, aK, aL, N int64
	var aM, aN, O, P, aO, aP, Q, R, aQ, aR int64
	var aS, aT float64
	_, _, _, _, _, _ = Y, ad, ag, am, ar, au
	S = m.G0
	b = S - 144
	m.G0 = b
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 7 {
		goto j
	}
	if l == 67 {
		goto b
	}
	if l != 0 {
		goto d
	}
	Fn10017(m, 42, 63432)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 63432)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	P = 4678959637372862464
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	Fn9233(m, b+128, b+48, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = 4678960736884490240
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	Fn9233(m, l0, b+16, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.G0 = b + 144
	return
d:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if az&4294967167 != 67 {
		goto l
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
m:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aF
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V != 195 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = u + base.I32_trunc_sat_f64_u(aT)
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	w = g << 1
	x = w + 6
	if uint32(x) < 8193 {
		goto n
	}
	y = 67
	W = m.G0
	c = W - 32
	m.G0 = c
	e = x
e:
	X = *(*int32)(unsafe.Add(a, _consts[66]))
	if X != 0 {
		goto o
	}
	Fn10023(m)
	a = m.M
	goto e
j:
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aS) == 0 {
		goto k
	}
	goto d
a:
	return
l:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	Fn9072(m, b+112, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto m
c:
	G = u + k
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	if g == 0 {
		goto p
	}
	H = 4
	s = G + H
	t = v + H
	I = g
q:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(av)
	J = I + -1
	if J != 0 {
		s = s + 2
		t = t + 1
		I = J
		goto q
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(k)
	goto b
n:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+13)>>3))+uint32(_consts[67]))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[68]))))
	p = B * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69])))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[70])))
	if uint32(ah) <= uint32(i) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69]))) = i + C
	ai = *(*int32)(unsafe.Add(a, _consts[71]))
	aj = 67
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(i)>>4)))) = uint8(aj)
	k = i
	goto c
s:
	k = A
	goto c
t:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ae
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aJ = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aJ) >> 20)
	af = *(*int32)(unsafe.Add(a, _consts[74]))
	ag = Fn9991(m, af, 33555012, c)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = c + 32
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69]))) = h + z
	ac = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(h)>>4)))) = uint8(y)
	A = h
	goto f
o:
	Y = 0
	aG = *(*int64)(unsafe.Add(a, _consts[75]))
	aH = *(*int64)(unsafe.Add(a, _consts[76]))
	L = aG + aH
	aI = Fn10050(m)
	a = m.M
	if L < aI {
		goto v
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn10051(m, L)
	a = m.M
v:
	if !(uint32(e) < 8193) {
		Z = Fn10052(m, e, y)
		a = m.M
		A = Z
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[67]))))
	aa = Fn10048(m, n)
	a = m.M
	if aa == 0 {
		goto t
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[68]))))
	o = n * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
	if uint32(ab) <= uint32(h) {
		e = z
		goto e
	}
	goto u
r:
	D = 67
	ak = m.G0
	d = ak - 32
	m.G0 = d
	f = C
g:
	al = *(*int32)(unsafe.Add(a, _consts[66]))
	if al != 0 {
		goto w
	}
	Fn10023(m)
	a = m.M
	goto g
x:
	k = F
	goto c
y:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = as
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	aN = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aN) >> 20)
	at = *(*int32)(unsafe.Add(a, _consts[74]))
	au = Fn9991(m, at, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 32
	goto x
i:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[69]))) = j + E
	aq = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(j)>>4)))) = uint8(D)
	F = j
	goto h
w:
	am = 0
	aK = *(*int64)(unsafe.Add(a, _consts[75]))
	aL = *(*int64)(unsafe.Add(a, _consts[76]))
	N = aK + aL
	aM = Fn10050(m)
	a = m.M
	if N < aM {
		goto z
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn10051(m, N)
	a = m.M
z:
	if !(uint32(f) < 8193) {
		an = Fn10052(m, f, D)
		a = m.M
		F = an
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[67]))))
	ao = Fn10048(m, q)
	a = m.M
	if ao == 0 {
		goto y
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[68]))))
	r = q * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[69])))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[70])))
	if uint32(ap) <= uint32(j) {
		f = E
		goto g
	}
	goto i
	goto i
}
func Fn9336(m *base.Module) int32 {
	b := m.M
	var u, a, g, v, w, x, y, c, f, h, i, j, z, A, B, C int32
	var D, E, F, G, H, I, k int32
	var l, n, o, d, J, p, e, q, K, L, r, N, O, P, s, t int64
	var Q, R, S, T int64
	_ = F
	u = m.G0
	a = u - 320
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[77]))
	if g != 0 {
		k = g
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(b, _consts[1]))
	x = 7
	y = int32(*(*uint8)(unsafe.Add(b, _consts[78])))
	c = Fn10049(m, y, x)
	b = m.M
	f = w + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = v
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474976972800
	h = c + 16
	i = 2147483647
	if uint32(h) < uint32(i) {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(b, _consts[77])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = base.F64_convert_i32_u(c)
	l = 4645181540655955968
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = l
	n = 4678826596465901568
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = n
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = o
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	J = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = n
	Fn9338(m, a+256, a+160, a+144, a+128, 10)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 4645603753121021952
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = p
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	K = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = L
	Fn9338(m, a+256, a+112, a+96, a+80, 10)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9339(m)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = base.F64_convert_i32_u(B)
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	N = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	Fn9306(m, a+256, a+64, a+48)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4635329916471083008
	E = *(*int32)(unsafe.Add(b, _consts[79]))
	if E != 0 {
		goto e
	}
	F = Fn9335(m)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	t = 4680765585221484544
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = t
	Q = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = T
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	Fn9338(m, a+256, a+32, a+16, a, 10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[77]))
	k = I
b:
	m.G0 = a + 320
	return k
c:
	j = h
	goto d
a:
	return 0
}
func Fn9369(m *base.Module) int32 {
	b := m.M
	var u, a, g, v, w, x, y, c, f, h, i, j, z, A, B, C int32
	var D, E, F, G, H, I, k int32
	var l, n, o, d, J, p, e, q, K, L, r, N, O, P, s, t int64
	var Q, R, S, T int64
	_ = F
	u = m.G0
	a = u - 320
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[80]))
	if g != 0 {
		k = g
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(b, _consts[1]))
	x = 7
	y = int32(*(*uint8)(unsafe.Add(b, _consts[78])))
	c = Fn10049(m, y, x)
	b = m.M
	f = w + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = v
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474976972800
	h = c + 16
	i = 2147483647
	if uint32(h) < uint32(i) {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(b, _consts[80])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = base.F64_convert_i32_u(c)
	l = 4645181540655955968
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = l
	n = 4678837591582179328
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = n
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = o
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	J = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = n
	Fn9338(m, a+256, a+160, a+144, a+128, 10)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 4645603753121021952
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = p
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	K = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = L
	Fn9338(m, a+256, a+112, a+96, a+80, 10)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9339(m)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = base.F64_convert_i32_u(B)
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	N = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	Fn9306(m, a+256, a+64, a+48)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4635329916471083008
	E = *(*int32)(unsafe.Add(b, _consts[81]))
	if E != 0 {
		goto e
	}
	F = Fn9368(m)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	t = 4680773281802878976
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = t
	Q = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = T
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	Fn9338(m, a+256, a+32, a+16, a, 10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[80]))
	k = I
b:
	m.G0 = a + 320
	return k
c:
	j = h
	goto d
a:
	return 0
}
func Fn9371(m *base.Module) int32 {
	b := m.M
	var u, a, g, v, w, x, y, c, f, h, i, j, z, A, B, C int32
	var D, E, F, G, H, I, k int32
	var l, n, o, d, J, p, e, q, K, L, r, N, O, P, s, t int64
	var Q, R, S, T int64
	_ = F
	u = m.G0
	a = u - 320
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[82]))
	if g != 0 {
		k = g
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(b, _consts[1]))
	x = 7
	y = int32(*(*uint8)(unsafe.Add(b, _consts[78])))
	c = Fn10049(m, y, x)
	b = m.M
	f = w + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = v
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474976972800
	h = c + 16
	i = 2147483647
	if uint32(h) < uint32(i) {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(b, _consts[82])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = base.F64_convert_i32_u(c)
	l = 4645181540655955968
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = l
	n = 4678832094024040448
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = n
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = o
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	J = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = n
	Fn9338(m, a+256, a+160, a+144, a+128, 10)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 4645603753121021952
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = p
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	K = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = L
	Fn9338(m, a+256, a+112, a+96, a+80, 10)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9339(m)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = base.F64_convert_i32_u(B)
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	N = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	Fn9306(m, a+256, a+64, a+48)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4635329916471083008
	E = *(*int32)(unsafe.Add(b, _consts[83]))
	if E != 0 {
		goto e
	}
	F = Fn9370(m)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	t = 4680773831558692864
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = t
	Q = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = T
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	Fn9338(m, a+256, a+32, a+16, a, 10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[82]))
	k = I
b:
	m.G0 = a + 320
	return k
c:
	j = h
	goto d
a:
	return 0
}
func Fn9381(m *base.Module) int32 {
	b := m.M
	var u, a, g, v, w, x, y, c, f, h, i, j, z, A, B, C int32
	var D, E, F, G, H, I, k int32
	var l, n, o, d, J, p, e, q, K, L, r, N, O, P, s, t int64
	var Q, R, S, T int64
	_ = F
	u = m.G0
	a = u - 320
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[84]))
	if g != 0 {
		k = g
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(b, _consts[1]))
	x = 7
	y = int32(*(*uint8)(unsafe.Add(b, _consts[78])))
	c = Fn10049(m, y, x)
	b = m.M
	f = w + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = v
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474976972800
	h = c + 16
	i = 2147483647
	if uint32(h) < uint32(i) {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(b, _consts[84])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = base.F64_convert_i32_u(c)
	l = 4645181540655955968
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = l
	n = 4678835392558923776
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = n
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = o
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	J = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = n
	Fn9338(m, a+256, a+160, a+144, a+128, 10)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 4645603753121021952
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = p
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	K = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = L
	Fn9338(m, a+256, a+112, a+96, a+80, 10)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9339(m)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = base.F64_convert_i32_u(B)
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	N = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	Fn9306(m, a+256, a+64, a+48)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4635329916471083008
	E = *(*int32)(unsafe.Add(b, _consts[85]))
	if E != 0 {
		goto e
	}
	F = Fn9380(m)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	t = 4680776580337762304
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = t
	Q = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = T
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	Fn9338(m, a+256, a+32, a+16, a, 10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[84]))
	k = I
b:
	m.G0 = a + 320
	return k
c:
	j = h
	goto d
a:
	return 0
}
func Fn9383(m *base.Module) int32 {
	b := m.M
	var u, a, g, v, w, x, y, c, f, h, i, j, z, A, B, C int32
	var D, E, F, G, H, I, k int32
	var l, n, o, d, J, p, e, q, K, L, r, N, O, P, s, t int64
	var Q, R, S, T int64
	_ = F
	u = m.G0
	a = u - 320
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[86]))
	if g != 0 {
		k = g
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(b, _consts[1]))
	x = 7
	y = int32(*(*uint8)(unsafe.Add(b, _consts[78])))
	c = Fn10049(m, y, x)
	b = m.M
	f = w + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = v
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474976972800
	h = c + 16
	i = 2147483647
	if uint32(h) < uint32(i) {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(b, _consts[86])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = base.F64_convert_i32_u(c)
	l = 4645181540655955968
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = l
	n = 4678829895000784896
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = n
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = o
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	J = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = n
	Fn9338(m, a+256, a+160, a+144, a+128, 10)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 4645603753121021952
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = p
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	K = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = L
	Fn9338(m, a+256, a+112, a+96, a+80, 10)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9339(m)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = base.F64_convert_i32_u(B)
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	N = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	Fn9306(m, a+256, a+64, a+48)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4635329916471083008
	E = *(*int32)(unsafe.Add(b, _consts[87]))
	if E != 0 {
		goto e
	}
	F = Fn9382(m)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	t = 4680777130093576192
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = t
	Q = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = T
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	Fn9338(m, a+256, a+32, a+16, a, 10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[86]))
	k = I
b:
	m.G0 = a + 320
	return k
c:
	j = h
	goto d
a:
	return 0
}
func Fn9398(m *base.Module) int32 {
	b := m.M
	var w, a, e, x, y, z, A, c, d, f, g, h, B, C, D, E int32
	var F, G, H, i int32
	var j, k, l, n, o, I, p, q, r, s, J, K, t, L, N, O int64
	var u, v, P, Q, R, S int64
	w = m.G0
	a = w - 304
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[88]))
	if e != 0 {
		i = e
		goto b
	}
	x = 0
	y = *(*int32)(unsafe.Add(b, _consts[1]))
	z = 7
	A = int32(*(*uint8)(unsafe.Add(b, _consts[78])))
	c = Fn10049(m, A, z)
	b = m.M
	d = y + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = x
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474976972800
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[88])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = base.F64_convert_i32_u(c)
	j = 4662589008746905600
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = j
	k = 4680903024174956544
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = o
	I = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = k
	Fn9338(m, a+240, a+160, a+144, a+128, 10)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 4663002425118949376
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = q
	r = 4680903573930770432
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = s
	J = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = K
	Fn9338(m, a+240, a+112, a+96, a+80, 10)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9357(m)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = base.F64_convert_i32_u(D)
	t = 7
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = t
	L = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = O
	Fn9306(m, a+240, a+64, a+48)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = 4679441773221642240
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = v
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = v
	P = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Q
	R = *(*int64)(unsafe.Add(b, _consts[89]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = R
	S = *(*int64)(unsafe.Add(b, _consts[90]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = S
	Fn9338(m, a+240, a+32, a+16, a, 2)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, _consts[88]))
	i = H
b:
	m.G0 = a + 304
	return i
c:
	h = f
	goto d
a:
	return 0
}
func Fn9509(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, i, e, j, t, k, u, v, w, l, x, n, o, y, z, f int64
	var p, q, A, B, C, D int64
	var E, b, c, h, g, F, r, G, H, s, I, J, K, L, N, O int32
	var P, Q, R float64
	d = 0
	E = m.G0
	b = E - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Fn10114(m, l1, 1)
	a = m.M
	g = c + h
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = P
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto b
	}
	Fn10056(m, h)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	r = c + F
	Q = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = Q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	Fn9881(m, b+304, b+160, b+144)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	s = c + H
	R = *(*float64)(unsafe.Add(a, uint32(s)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = R
	k = int64(*(*uint8)(unsafe.Add(a, uint32(s)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	u = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	Fn8783(m, b+272, b+128, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))) = 9011940898635776
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[65]))
	L = Fn10113(m, K+12, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(L)
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	x = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	Fn10112(m, 2098240, J, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))) = 1
	n = 4677731482884636672
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	Fn9290(m, b+224, b+80, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	p = 4701760347437006848
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn9894(m, l0, b+48, b+32, b+16, b)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		m.G0 = b + 320
		return
	}
a:
	return
}
func Fn9528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, T, v, U, V, W, X, Y, w, x, k, y, z, q, A int32
	var B, C, Z, e, D, aa, E, F, r, l, ab, ac, ad, ae, n, G int32
	var H, I, J, K int32
	var af, ag, ah, f, s, L, N, g, ai, aj, h, t, O, P, i, j float64
	var Q, o, c, R, p, u, d, ak float64
	var al, am, an, ao, ap, aq int64
	S = m.G0
	b = S - 64
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(T+base.I32_trunc_sat_f64_u(af))))
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(v)
h:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V != 1 {
		goto i
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l2)))
	f = ag
j:
	s = float64(0)
	if base.F64_gt(f, s)|base.F64_lt(f, s) != 1 {
		g = s
		goto a
	}
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto k
	}
	g = f
a:
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X != 1 {
		goto l
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = ai
m:
	t = float64(0)
	if base.F64_gt(h, t)|base.F64_lt(h, t) != 1 {
		i = t
		goto b
	}
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto n
	}
	i = h
b:
	j = base.F64_convert_i32_s(v)
	if base.F64_lt(g, float64(0)) == 0 {
		o = g
		goto c
	}
	Q = base.F64_add(g, j)
	if base.F64_lt(Q, float64(0)) == 0 {
		o = Q
		goto c
	}
	o = float64(0)
c:
	if base.F64_gt(o, j) != 0 {
		goto o
	}
	c = o
p:
	if base.F64_lt(i, float64(0)) == 0 {
		p = i
		goto d
	}
	R = base.F64_add(i, j)
	if base.F64_lt(R, float64(0)) == 0 {
		p = R
		goto d
	}
	p = float64(0)
d:
	if base.F64_gt(p, j) != 0 {
		goto q
	}
	u = p
r:
	if base.F64_gt(c, u) != 0 {
		goto s
	}
	d = u
t:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	k = base.I32_trunc_sat_f64_s(c)
u:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto f
	}
	q = base.I32_trunc_sat_f64_s(d)
v:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*float64)(unsafe.Add(a, uint32(b)))
	B = base.I32_trunc_sat_f64_u(ak)
	C = A + B
	if k != 0 {
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if q == Z {
		K = B
		goto x
	}
w:
	e = q - k
	D = e + 6
	if uint32(D) < 8193 {
		goto y
	}
	aa = Fn10019(m, D, 195)
	a = m.M
	n = aa
g:
	G = A + n
	if e == 0 {
		goto z
	}
	H = 4
	base.MemoryCopy(m, G+H, C+k+H, e)
z:
	I = 0
	if I < e {
		goto A
	}
	J = I
B:
	*(*int32)(unsafe.Add(a, uint32(G))) = J
	K = n
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(K)
	m.G0 = b + 64
	return
i:
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	Fn9062(m, b+48, b+32)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		ah = *(*float64)(unsafe.Add(a, uint32(b)+48))
		f = ah
		goto j
	}
C:
	return
k:
	L = float64(0)
	N = base.F64_trunc(f)
	if base.F64_eq(N, L) != 0 {
		g = L
		goto a
	}
	g = N
	goto a
l:
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	Fn9062(m, b+48, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto C
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+48))
	h = aj
	goto m
n:
	O = float64(0)
	P = base.F64_trunc(h)
	if base.F64_eq(P, O) != 0 {
		i = O
		goto b
	}
	i = P
	goto b
o:
	c = j
	goto p
q:
	u = j
	goto r
s:
	d = c
	goto t
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto D
	}
	w = 2147483647
E:
	if base.F64_ne(c, c) != 0 {
		goto F
	}
	x = w
G:
	k = x
	goto u
D:
	w = -2147483648
	goto E
F:
	x = 0
	goto G
f:
	if base.F64_lt(d, float64(0)) != 0 {
		goto H
	}
	y = 2147483647
I:
	if base.F64_ne(d, d) != 0 {
		goto J
	}
	z = y
K:
	q = z
	goto v
H:
	y = -2147483648
	goto I
J:
	z = 0
	goto K
y:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+13)>>3))+uint32(_consts[67]))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[68]))))
	r = E * 12
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[69])))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[70])))
	if !(uint32(ab) <= uint32(l)) {
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[69]))) = l + F
		ac = *(*int32)(unsafe.Add(a, _consts[71]))
		ad = 195
		*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(l)>>4)))) = uint8(ad)
		n = l
		goto g
	}
	ae = Fn10019(m, F, 195)
	a = m.M
	n = ae
	goto g
A:
	J = e
	goto B
}
func Fn9530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, S, u, T, U, V, W, X, v, w, k, x, y, p, z int32
	var A, B, Y, e, C, Z, D, E, q, l, aa, ab, ac, ad, n, F int32
	var G, H, I, J int32
	var ae, af, ag, f, r, K, L, o, N, d, i, ah, ai, g, c, s float64
	var O, P, j, t, Q, h, aj float64
	var ak, al, am, an, ao, ap int64
	R = m.G0
	b = R - 64
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(ae))))
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T != 1 {
		goto f
	}
	af = *(*float64)(unsafe.Add(a, uint32(l2)))
	f = af
g:
	r = float64(0)
	if base.F64_gt(f, r)|base.F64_lt(f, r) != 1 {
		d = r
		goto a
	}
	if base.F64_eq(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		o = f
		goto h
	}
	K = float64(0)
	L = base.F64_trunc(f)
	if base.F64_eq(L, K) != 0 {
		d = K
		goto a
	}
	o = L
h:
	if base.F64_lt(o, float64(0)) != 0 {
		goto i
	}
	d = o
a:
	i = base.F64_convert_i32_s(u)
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_sub(i, d)
j:
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W != 1 {
		goto k
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = ah
l:
	if base.F64_gt(d, i) != 0 {
		goto m
	}
	c = d
n:
	s = float64(0)
	if base.F64_gt(g, s)|base.F64_lt(g, s) != 1 {
		j = s
		goto b
	}
	if base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto o
	}
	j = g
b:
	if base.F64_gt(base.F64_add(c, j), i) != 0 {
		goto p
	}
	t = j
q:
	if base.F64_lt(t, float64(0)) != 0 {
		goto r
	}
	Q = t
s:
	h = base.F64_add(c, Q)
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto c
	}
	k = base.I32_trunc_sat_f64_s(c)
t:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto d
	}
	p = base.I32_trunc_sat_f64_s(h)
u:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*float64)(unsafe.Add(a, uint32(b)))
	A = base.I32_trunc_sat_f64_u(aj)
	B = z + A
	if k != 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if p == Y {
		J = A
		goto w
	}
v:
	e = p - k
	C = e + 6
	if uint32(C) < 8193 {
		goto x
	}
	Z = Fn10019(m, C, 195)
	a = m.M
	n = Z
e:
	F = z + n
	if e == 0 {
		goto y
	}
	G = 4
	base.MemoryCopy(m, F+G, B+k+G, e)
y:
	H = 0
	if H < e {
		goto z
	}
	I = H
A:
	*(*int32)(unsafe.Add(a, uint32(F))) = I
	J = n
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(J)
	m.G0 = b + 64
	return
f:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	Fn9062(m, b+48, b+32)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		ag = *(*float64)(unsafe.Add(a, uint32(b)+48))
		f = ag
		goto g
	}
B:
	return
i:
	N = base.F64_add(o, base.F64_convert_i32_s(u))
	if base.F64_lt(N, float64(0)) == 0 {
		d = N
		goto a
	}
	d = float64(0)
	goto a
k:
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	Fn9062(m, b+48, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto B
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+48))
	g = ai
	goto l
m:
	c = i
	goto n
o:
	O = float64(0)
	P = base.F64_trunc(g)
	if base.F64_eq(P, O) != 0 {
		j = O
		goto b
	}
	j = P
	goto b
p:
	t = base.F64_sub(i, c)
	goto q
r:
	Q = float64(0)
	goto s
c:
	if base.F64_lt(c, float64(0)) != 0 {
		goto C
	}
	v = 2147483647
D:
	if base.F64_ne(c, c) != 0 {
		goto E
	}
	w = v
F:
	k = w
	goto t
C:
	v = -2147483648
	goto D
E:
	w = 0
	goto F
d:
	if base.F64_lt(h, float64(0)) != 0 {
		goto G
	}
	x = 2147483647
H:
	if base.F64_ne(h, h) != 0 {
		goto I
	}
	y = x
J:
	p = y
	goto u
G:
	x = -2147483648
	goto H
I:
	y = 0
	goto J
x:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+13)>>3))+uint32(_consts[67]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[68]))))
	q = D * 12
	l = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[69])))
	aa = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[70])))
	if !(uint32(aa) <= uint32(l)) {
		*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[69]))) = l + E
		ab = *(*int32)(unsafe.Add(a, _consts[71]))
		ac = 195
		*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(l)>>4)))) = uint8(ac)
		n = l
		goto e
	}
	ad = Fn10019(m, E, 195)
	a = m.M
	n = ad
	goto e
z:
	I = e
	goto A
}
func Fn9546(m *base.Module, l0 int32) float64 {
	a := m.M
	var v, N, O, P, Q, R, w, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var ad, b, ae, x, af, ag, o, ah, ai, e, y, p, h, z, A, i int32
	var q, B, r, C, j, D, aj, k, l, f, E, F, g, s, G, H int32
	var t, I, J, K, u int32
	var ak, al, n, d, c, am, L float64
	v = 0
	ad = m.G0
	b = ad - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	N = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if N&4294967167 != 67 {
		goto i
	}
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
j:
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	x = base.I32_wrap_i64(w)
	if x == 195 {
		goto k
	}
	if x != 67 {
		goto l
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn9547(m, b+80, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
m:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	al = *(*float64)(unsafe.Add(a, uint32(l0)))
	j = C + base.I32_trunc_sat_f64_u(al)
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if D != -1 {
		u = D
		goto d
	}
	n = float64(0)
	aj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = *(*int32)(unsafe.Add(a, uint32(C+(aj-k)+-4)))
	if l < 0 {
		c = n
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 83 <= f {
		goto n
	}
	g = 1
b:
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if -1 < s {
		goto o
	}
	if l < k {
		c = n
		goto a
	}
	d = base.F64_floor(base.F64_div(base.F64_convert_i32_s(l-k), base.F64_convert_i32_u(g)))
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto e
	}
	t = base.I32_trunc_sat_f64_s(d)
p:
	if t < 0 {
		c = n
		goto a
	}
	I = t
q:
	c = base.F64_convert_i32_u(I)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto f
	}
	u = base.I32_trunc_sat_f64_s(c)
d:
	if u != 0 {
		goto r
	}
	L = math.Float64frombits(uint64(0x7ff8000000000000))
s:
	m.G0 = b + 112
	return L
i:
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	Fn9072(m, b+64, b+48)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		goto j
	}
c:
	return float64(0)
k:
	V = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	o = b + 32
	ah = 0
	ai = m.G0
	e = ai - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*float64)(unsafe.Add(a, uint32(o)))
	p = base.I32_trunc_sat_f64_u(ak)
	h = *(*int32)(unsafe.Add(a, uint32(y+p)))
	if h < 1 {
		r = ah
		goto g
	}
	z = 2147483647
	if uint32(p) < uint32(z) {
		goto t
	}
	A = z
u:
	i = 0
v:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(A+y+4+i))))
	if uint32(q+-9) < 5 {
		goto h
	}
	if q == 160 {
		goto h
	}
	if q != 32 {
		r = i
		goto g
	}
h:
	B = i + 1
	if h != B {
		i = B
		goto v
	}
	r = h
g:
	X = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(e))) = Y
	Fn9529(m, b+80, e, r, h)
	a = m.M
	m.G0 = e + 16
	goto m
l:
	Fn10017(m, 42, 51384)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	A = p
	goto u
n:
	if !(85 <= uint32(f)) {
		g = 2
		goto b
	}
	if !(87 <= uint32(f)) {
		g = 4
		goto b
	}
	if f == 90 {
		goto w
	}
	E = 8
x:
	if f == 89 {
		goto y
	}
	F = E
z:
	g = F
	goto b
w:
	E = 4
	goto x
y:
	F = 2
	goto z
e:
	if base.F64_lt(d, float64(0)) != 0 {
		goto A
	}
	G = 2147483647
B:
	if base.F64_ne(d, d) != 0 {
		goto C
	}
	H = G
D:
	t = H
	goto p
o:
	if s*g+k <= l {
		I = s
		goto q
	}
	c = n
	goto a
A:
	G = -2147483648
	goto B
C:
	H = 0
	goto D
f:
	if base.F64_lt(c, float64(0)) != 0 {
		goto E
	}
	J = 2147483647
F:
	if base.F64_ne(c, c) != 0 {
		goto G
	}
	K = J
H:
	u = K
	goto d
E:
	J = -2147483648
	goto F
G:
	K = 0
	goto H
r:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	am = Fn10140(m, b, 0)
	a = m.M
	L = am
	goto s
}
func Fn9602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, i, c, d, w, x, y, z, A, e, B, C, D, j int32
	var k, E, l, n, F, G, H, o, I, J, g, K, L, N, h, O int32
	var P, p, Q, R, S, T, U, V, W int32
	var X, Y, Z float64
	var aa, q, r, f, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, s int64
	var t, am, an, ao, ap int64
	u = m.G0
	b = u - 208
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v != 9 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(X)
	d = i + c
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	if w != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x != 9 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y != 0 {
		goto c
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(Y) != 0 {
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = 4680774381314506752
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	ab = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	Fn9511(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
h:
	Z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	e = i + base.I32_trunc_sat_f64_u(Z)
	ai = *(*int64)(unsafe.Add(a, uint32(e)))
	aj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(d))) = ai
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+22)))
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(C)
	if c == 0 {
		goto a
	}
	D = 0
	j = *(*int32)(unsafe.Add(a, _consts[66]))
	if j == D {
		goto a
	}
	k = int32(uint32(c) >> 4)
	if uint32(c) < uint32(j) {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, _consts[93]))
	l = int32(uint32(c) >> 5)
	n = E + l&134217472 + l&224
	ak = *(*int64)(unsafe.Add(a, uint32(n)))
	al = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if ak&(int64(1)<<(uint(base.I64_extend_i32_u(k))%64))&(al^-1) == 0 {
		goto j
	}
i:
	F = *(*int32)(unsafe.Add(a, _consts[94]))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(c)>>9)))) = uint8(G)
j:
	H = *(*int32)(unsafe.Add(a, _consts[71]))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(H+k))))
	if o == 9 {
		goto a
	}
	if o == 246 {
		goto a
	}
	I = 9
	J = *(*int32)(unsafe.Add(a, _consts[95]))
	g = int32(uint32(c) >> 13)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+g))))
	switch K + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
a:
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn9575(m, b+192, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	m.G0 = b + 208
	return
c:
	Fn10017(m, 42, 59392)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 59328)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 59264)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	Fn9524(m, b+192, b+112, b+96)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto h
	}
b:
	return
d:
	S = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(c)>>4)))) = uint8(I)
	goto a
l:
	if c&8191 != 0 {
		goto a
	}
	goto d
k:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[96]))
	h = N + g*12
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if O&8 == L {
		p = g
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	p = P
m:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	R = base.I32_rem_u_s(c-p<<13, Q)
	if R == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn9680(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, d, t, u, v, w, e int32
	var f, x, y, z, A, B, g, C, D, E, F, G, h, H, I, J int64
	var K, L, i, N, O, P, Q, R int64
	var S, T, c, j, U, V, k float64
	l = m.G0
	b = l - 2192
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+128)) < 131073 {
		goto b
	}
	Fn8678(m, b+128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 4636526185122103296
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = f
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x != f {
		goto e
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(S, float64(97)) != 0 {
		goto c
	}
f:
	c = float64(0)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	j = float64(0)
	if base.F64_gt(c, j)|base.F64_lt(c, j) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 4634274385308418048
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = h
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if H != h {
		goto i
	}
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(U, float64(65)) != 0 {
		goto d
	}
j:
	k = float64(0)
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
h:
	m.G0 = b + 2192
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 4638285403726544896
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = g
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if C != g {
		goto l
	}
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.F64_le(T, float64(122))
m:
	c = base.F64_convert_i32_u(d)
	goto g
e:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	p = Fn10149(m, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 1 < uint32(p) {
		goto f
	}
	goto c
l:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	r = Fn10149(m, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = base.B2i32(r < 1)
	goto m
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 4636033603912859648
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = i
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if N != i {
		goto n
	}
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(V, float64(90))
o:
	k = base.F64_convert_i32_u(e)
	goto k
i:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	t = Fn10149(m, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if 1 < uint32(t) {
		goto j
	}
	goto d
n:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	v = Fn10149(m, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = base.B2i32(v < 1)
	goto o
}
func Fn9781(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, d, s, e, t, f, u int32
	var c, g, v, w, x, y, z, h, i, A, B, C, D, j, k, E int64
	var F, G, H, l, I, J, K int64
	var L, N, O float64
	n = m.G0
	b = n - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+208)) < 131073 {
		goto d
	}
	Fn8678(m, b+208)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4621819117588971520
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v != g {
		goto f
	}
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_lt(L, float64(10)) != 0 {
		goto e
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e < 6 {
		goto b
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(O) == 0) != 0 {
		goto b
	}
	if e|128 == 195 {
		goto b
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	k = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	Fn9293(m, b+192, b+80, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	f = b + 128
i:
	l = 195
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	I = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9233(m, l0, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d < 6 {
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(N) == 0) != 0 {
		goto c
	}
	if d|128 == 195 {
		goto c
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	i = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	Fn9293(m, b+192, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4658850669212467200
	f = b + 160
	goto i
f:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	q = Fn10149(m, b+112, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != -1 {
		goto g
	}
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	goto j
b:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	goto h
}
func Fn9929(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, q int32
	var c, r, s, d, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I, J, K, L, N, O, P, Q, R int64
	var e, f float64
	g = m.G0
	b = g - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 38 {
		goto e
	}
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn8778(m, b+192, b+112)
	a = m.M
	d = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(d+-1) {
		goto f
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+192))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) == 1 {
		goto b
	}
d:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn8908(m, b+240, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
g:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
h:
	m.G0 = b + 2304
	return
a:
	return
e:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	Fn10157(m, b+208, b+176, 54896, 6361808)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn9870(m, l0, b+160, b+144, b+128)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto h
b:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	Fn10157(m, b+224, b+80, 54896, 6355976)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn9870(m, b+240, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto g
f:
	if d == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	k = Fn10003(m, b+96)
	a = m.M
	if k == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn10111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, u, n, am, L, N, o, h, O, an, d, i, ao, ap, aq, v int32
	var ar, P, w, p, as, at, Q, au, av, aw, ax, R, S, x, q, ay int32
	var az, aA, T, aB, e, j, aC, aD, aE, y, aF, U, z, r, aG, aH int32
	var V, aI, aJ, aK, aL, b, aM, A, B, k, aN, aO, aP, C, aQ, aR int32
	var aS, aT, aU, s, W, f, X, aV, aW, c, aX, l, aY, D, aZ, a0 int32
	var a1, E, a2, a3, Y, a4, a5, a6, a7, a8, a9, g, ba, F, bb, bc int32
	var bd, G, be, bf, Z, bg, bh, bi, bj, bk, aa, ab, ac, bl, ad, bm int32
	var ae, af, bn, bo, bp, H, bq, br int32
	var I, J, ag, ah, ai, t, K, bs, bt, aj, bu, bv, bw, bx, ak, by int64
	var bz, bA, bB int64
	_, _, _, _, _, _, _, _ = ap, au, ax, aD, aI, aL, a6, br
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	u = al + l0
	n = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if !(uint32(n) < uint32(l1)) {
		am = *(*int32)(unsafe.Add(a, uint32(u)+4))
		return am
	}
	I = base.I64_extend_i32_u(l1)
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	J = base.I64_extend_i32_u(n)
m:
	ag = int64(uint64(J) >> 1)
	ah = 4
	if uint64(ah) < uint64(ag) {
		goto n
	}
	ai = ah
o:
	t = ai + J
	if uint64(t) < uint64(I) {
		J = t
		goto m
	}
	if uint64(t) < 134217729 {
		K = t
		goto p
	}
	if 134217729 <= uint32(l1) {
		goto q
	}
	K = I
p:
	if uint32(L) < uint32(n) {
		goto r
	}
	N = n
s:
	o = base.I32_wrap_i64(K)
	h = o << 3
	if uint64(K) < 1025 {
		goto t
	}
	O = 250
	an = m.G0
	d = an - 32
	m.G0 = d
	i = h
d:
	ao = *(*int32)(unsafe.Add(a, _consts[66]))
	if ao != 0 {
		goto u
	}
	Fn10023(m)
	a = m.M
	goto d
n:
	ai = ag
	goto o
q:
	bp = m.G0
	H = bp - 16
	m.G0 = H
	*(*int64)(unsafe.Add(a, uint32(H))) = I
	bq = *(*int32)(unsafe.Add(a, _consts[74]))
	br = Fn9991(m, bq, 33555137, H)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	N = L
	goto s
c:
	aM = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(A+l0)+4))
	k = N << 3
	if k == aM {
		goto v
	}
	base.MemoryCopy(m, A+b, A+B, k)
v:
	aN = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(b) <= uint32(aN+-1) {
		f = h
		goto w
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[95]))
	C = int32(uint32(b) >> 13)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+C))))
	switch aQ + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		s = aO
	}
e:
	if uint32(h) < uint32(s) {
		goto z
	}
	W = h
A:
	f = W
w:
	if uint32(f) <= uint32(k) {
		goto f
	}
	X = f - k
	if X == 0 {
		goto f
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aW+b+k, aV, X)
f:
	if B == l0+16 {
		goto B
	}
	c = B
C:
	aX = 0
	l = *(*int32)(unsafe.Add(a, _consts[66]))
	if l == aX {
		goto a
	}
	if b < 1 {
		g = l
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, _consts[95]))
	D = int32(uint32(b) >> 13)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+D))))
	switch aZ + -1 {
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
	ba = *(*int32)(unsafe.Add(a, _consts[95]))
	F = int32(uint32(c) >> 13)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba+F))))
	switch bb + -1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
a:
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = bk + l0
	if uint32(f) < 1073741832 {
		goto H
	}
	ab = o
I:
	if uint32(h) < uint32(f) {
		goto J
	}
	ac = o
K:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = b
	bl = 0
	ad = *(*int32)(unsafe.Add(a, _consts[66]))
	if ad == bl {
		goto g
	}
	if uint32(l0) < uint32(ad) {
		goto L
	}
	bm = *(*int32)(unsafe.Add(a, _consts[93]))
	ae = int32(uint32(l0) >> 5)
	af = bm + ae&134217472 + ae&224
	bA = *(*int64)(unsafe.Add(a, uint32(af)))
	bB = *(*int64)(unsafe.Add(a, uint32(af)+16))
	if bA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&(bB^-1) == 0 {
		goto g
	}
L:
	bn = *(*int32)(unsafe.Add(a, _consts[94]))
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(l0)>>9)))) = uint8(bo)
g:
	return b
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[67]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[68]))))
	x = R * 12
	q = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[69])))
	ay = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[70])))
	if uint32(ay) <= uint32(q) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[69]))) = q + S
	az = *(*int32)(unsafe.Add(a, _consts[71]))
	aA = 250
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(q)>>4)))) = uint8(aA)
	b = q
	goto c
N:
	b = Q
	goto c
O:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = av
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	bv = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(bv) >> 20)
	aw = *(*int32)(unsafe.Add(a, _consts[74]))
	ax = Fn9991(m, aw, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[69]))) = p + P
	at = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(p)>>4)))) = uint8(O)
	Q = p
	goto h
u:
	ap = 0
	bs = *(*int64)(unsafe.Add(a, _consts[75]))
	bt = *(*int64)(unsafe.Add(a, _consts[76]))
	aj = bs + bt
	bu = Fn10050(m)
	a = m.M
	if aj < bu {
		goto Q
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn10051(m, aj)
	a = m.M
Q:
	if !(uint32(i) < 8193) {
		aq = Fn10052(m, i, O)
		a = m.M
		Q = aq
		goto h
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[67]))))
	ar = Fn10048(m, v)
	a = m.M
	if ar == 0 {
		goto O
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[68]))))
	w = v * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[69])))
	as = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[70])))
	if uint32(as) <= uint32(p) {
		i = P
		goto d
	}
	goto P
M:
	T = 250
	aB = m.G0
	e = aB - 32
	m.G0 = e
	j = S
i:
	aC = *(*int32)(unsafe.Add(a, _consts[66]))
	if aC != 0 {
		goto R
	}
	Fn10023(m)
	a = m.M
	goto i
S:
	b = V
	goto c
T:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aJ
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	bz = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bz) >> 20)
	aK = *(*int32)(unsafe.Add(a, _consts[74]))
	aL = Fn9991(m, aK, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = e + 32
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69]))) = r + U
	aH = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(r)>>4)))) = uint8(T)
	V = r
	goto j
R:
	aD = 0
	bw = *(*int64)(unsafe.Add(a, _consts[75]))
	bx = *(*int64)(unsafe.Add(a, _consts[76]))
	ak = bw + bx
	by = Fn10050(m)
	a = m.M
	if ak < by {
		goto V
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn10051(m, ak)
	a = m.M
V:
	if !(uint32(j) < 8193) {
		aE = Fn10052(m, j, T)
		a = m.M
		V = aE
		goto j
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[67]))))
	aF = Fn10048(m, y)
	a = m.M
	if aF == 0 {
		goto T
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[68]))))
	z = y * 12
	r = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	aG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[70])))
	if uint32(aG) <= uint32(r) {
		j = U
		goto i
	}
	goto U
y:
	aT = *(*int32)(unsafe.Add(a, _consts[96]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+C*12)+8))
	s = aU << 13
	goto e
x:
	aR = *(*int32)(unsafe.Add(a, _consts[96]))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR+C*12))))
	s = aS
	goto e
z:
	W = s
	goto A
B:
	c = 0
	goto C
k:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[71]))
	a8 = 250
	*(*uint8)(unsafe.Add(a, uint32(a7+int32(uint32(b)>>4)))) = uint8(a8)
	a9 = *(*int32)(unsafe.Add(a, _consts[66]))
	g = a9
	goto b
E:
	if b&8191 != 0 {
		g = l
		goto b
	}
	goto k
D:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[96]))
	E = a1 + D*12
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if a2&8 == a0 {
		Y = D
		goto W
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	Y = a3
W:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	a5 = base.I32_rem_u_s(b-Y<<13, a4)
	if a5 == 0 {
		goto k
	}
	g = l
	goto b
l:
	bi = *(*int32)(unsafe.Add(a, _consts[71]))
	bj = 254
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(c)>>4)))) = uint8(bj)
	goto a
G:
	if c&8191 != 0 {
		goto a
	}
	goto l
F:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[96]))
	G = bd + F*12
	be = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if be&8 == bc {
		Z = F
		goto X
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)+8))
	Z = bf
X:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	bh = base.I32_rem_u_s(c-Z<<13, bg)
	if bh == 0 {
		goto l
	}
	goto a
H:
	ab = int32(uint32(f) >> 3)
	goto I
J:
	ac = ab
	goto K
}
func Fn10143(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ax, b, N, c, O, P, Q, j, R, ay, az, d, S, T, aA, U int32
	var V, u, k, aB, aC, aD, aE, g, aF, aG, W, v, w, aH, aI, X int32
	var x, Y, Z, aa, ab, aJ, e, h, aK, aL, aM, y, aN, ac, z, l int32
	var aO, aP, ad, aQ, aR, aS, aT, ae, af, A, n, aU, aV, aW, ag, aX int32
	var f, i, aY, aZ, a0, B, a1, ah, C, o, a2, a3, ai, a4, a5, a6 int32
	var a7, p, a8, aj, ak, D, q, r, al, E, s, F, G, am, a9, an int32
	var ao, ba, H, ap, aq, bb, ar, as, I, t, bc, bd, be, bf, J, bg int32
	var K int32
	var at, bh, bi, bj, bk, bl, au, bm, bn, av, bo, bp, bq, br, aw, bs int64
	var bt, bu, L int64
	var bv, bw, bx float64
	_, _, _, _, _, _ = aL, aQ, aT, aZ, a4, a7
	ax = m.G0
	b = ax - 32
	m.G0 = b
	if l1 < 1 {
		goto i
	}
	N = 0
	c = l2
	O = l1
	P = N
	Q = N
j:
	j = c + 8
	at = *(*int64)(unsafe.Add(a, uint32(j)))
	if at|128 == 195 {
		au = at
		goto k
	}
	bh = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	Fn10142(m, b+16, b)
	a = m.M
	bj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(j))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(j)))
	au = bl
k:
	R = Q | base.B2i32(au == 67)
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*float64)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+base.I32_trunc_sat_f64_u(bv))))
	d = az + P
	S = O + -1
	if S != 0 {
		c = c + 16
		O = S
		P = d
		Q = R
		goto j
	}
	if R != 0 {
		goto l
	}
	T = d + 4
	if uint32(T) < 8193 {
		goto m
	}
	aA = Fn10019(m, T, 195)
	a = m.M
	g = aA
b:
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aF+g))) = d
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	W = l1
	v = l2
	w = g + aG + 4
n:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	bw = *(*float64)(unsafe.Add(a, uint32(v)))
	X = aI + base.I32_trunc_sat_f64_u(bw)
	x = *(*int32)(unsafe.Add(a, uint32(X)))
	if x == aH {
		goto o
	}
	base.MemoryCopy(m, w, X+4, x)
o:
	Y = W + -1
	if Y != 0 {
		W = Y
		v = v + 16
		w = w + x
		goto n
	}
	L = 195
	K = g
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(K)
	m.G0 = b + 32
	return
i:
	bb = 1
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<(uint(bb)%32))+uint32(_consts[68]))))
	I = ar * 12
	t = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[69])))
	bc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[70])))
	if uint32(bc) <= uint32(t) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[69]))) = t + as
	bd = *(*int32)(unsafe.Add(a, _consts[71]))
	be = 195
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(t)>>4)))) = uint8(be)
	J = t
q:
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bg+J))) = 0
	L = 195
	K = J
	goto c
l:
	Z = d << 1
	aa = Z + 4
	if uint32(aa) < 8193 {
		goto r
	}
	ab = 67
	aJ = m.G0
	e = aJ - 32
	m.G0 = e
	h = aa
d:
	aK = *(*int32)(unsafe.Add(a, _consts[66]))
	if aK != 0 {
		goto s
	}
	Fn10023(m)
	a = m.M
	goto d
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+11)>>3))+uint32(_consts[67]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[68]))))
	u = U * 12
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[69])))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[70])))
	if !(uint32(aB) <= uint32(k)) {
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[69]))) = k + V
		aC = *(*int32)(unsafe.Add(a, _consts[71]))
		aD = 195
		*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(k)>>4)))) = uint8(aD)
		g = k
		goto b
	}
	aE = Fn10019(m, V, 195)
	a = m.M
	g = aE
	goto b
a:
	a8 = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = aj + p
	*(*int32)(unsafe.Add(a, uint32(ak))) = d
	D = a8
	q = aj
	r = ak + 4
t:
	al = l2 + D<<4
	bx = *(*float64)(unsafe.Add(a, uint32(al)))
	E = q + base.I32_trunc_sat_f64_u(bx)
	s = *(*int32)(unsafe.Add(a, uint32(E)))
	bu = *(*int64)(unsafe.Add(a, uint32(al)+8))
	if bu != 195 {
		goto u
	}
	if s == 0 {
		H = q
		goto e
	}
	F = E + 4
	G = r
	am = s
v:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(a9)
	an = am + -1
	if an != 0 {
		F = F + 1
		G = G + 2
		am = an
		goto v
	}
	H = q
e:
	ap = 1
	aq = D + ap
	if aq != l1 {
		D = aq
		q = H
		r = r + s<<(uint(ap)%32)
		goto t
	}
	L = 67
	K = p
	goto c
r:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z+11)>>3))+uint32(_consts[67]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[68]))))
	A = ae * 12
	n = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[69])))
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
	if uint32(aU) <= uint32(n) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[69]))) = n + af
	aV = *(*int32)(unsafe.Add(a, _consts[71]))
	aW = 67
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(n)>>4)))) = uint8(aW)
	p = n
	goto a
x:
	p = ad
	goto a
y:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aR
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	bp = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bp) >> 20)
	aS = *(*int32)(unsafe.Add(a, _consts[74]))
	aT = Fn9991(m, aS, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = e + 32
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69]))) = l + ac
	aP = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(l)>>4)))) = uint8(ab)
	ad = l
	goto f
s:
	aL = 0
	bm = *(*int64)(unsafe.Add(a, _consts[75]))
	bn = *(*int64)(unsafe.Add(a, _consts[76]))
	av = bm + bn
	bo = Fn10050(m)
	a = m.M
	if av < bo {
		goto A
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn10051(m, av)
	a = m.M
A:
	if !(uint32(h) < 8193) {
		aM = Fn10052(m, h, ab)
		a = m.M
		ad = aM
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[67]))))
	aN = Fn10048(m, y)
	a = m.M
	if aN == 0 {
		goto y
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[68]))))
	z = y * 12
	l = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[70])))
	if uint32(aO) <= uint32(l) {
		h = ac
		goto d
	}
	goto z
w:
	ag = 67
	aX = m.G0
	f = aX - 32
	m.G0 = f
	i = af
g:
	aY = *(*int32)(unsafe.Add(a, _consts[66]))
	if aY != 0 {
		goto B
	}
	Fn10023(m)
	a = m.M
	goto g
C:
	p = ai
	goto a
D:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = a5
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	bt = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bt) >> 20)
	a6 = *(*int32)(unsafe.Add(a, _consts[74]))
	a7 = Fn9991(m, a6, 33555012, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = f + 32
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[69]))) = o + ah
	a3 = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(o)>>4)))) = uint8(ag)
	ai = o
	goto h
B:
	aZ = 0
	bq = *(*int64)(unsafe.Add(a, _consts[75]))
	br = *(*int64)(unsafe.Add(a, _consts[76]))
	aw = bq + br
	bs = Fn10050(m)
	a = m.M
	if aw < bs {
		goto F
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn10051(m, aw)
	a = m.M
F:
	if !(uint32(i) < 8193) {
		a0 = Fn10052(m, i, ag)
		a = m.M
		ai = a0
		goto h
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[67]))))
	a1 = Fn10048(m, B)
	a = m.M
	if a1 == 0 {
		goto D
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[68]))))
	C = B * 12
	o = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[69])))
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[70])))
	if uint32(a2) <= uint32(o) {
		i = ah
		goto g
	}
	goto E
u:
	ao = s << 1
	if ao == 0 {
		goto G
	}
	base.MemoryCopy(m, r, E+4, ao)
G:
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	H = ba
	goto e
p:
	bf = Fn10019(m, as, 195)
	a = m.M
	J = bf
	goto q
}
