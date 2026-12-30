package p52

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p51"
	"math"
	"unsafe"
)

func Fn34(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, c, t, u, v, f, w, x, y, z, A int32
	var B, g, h, C, D float64
	var i, E, j, F, G, k, l, n, d, e, H, I, J, o, p, K int64
	var L, N, O, P, Q, q int64
	r = m.G0
	b = r - 272
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	c = s + l1
	B = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = B
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	Fn576(m, b+160, t, b+144)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(j+-1) {
		goto d
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+160))
	h = float64(0)
	if base.F64_gt(g, h)|base.F64_lt(g, h) == 1 {
		goto c
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto e
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
f:
	m.G0 = b + 272
	return
a:
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	C = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	n = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	e = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	Fn367(m, b+224, f, b+112, b+96, b+80, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn681(m, b+224, f, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if y != 7 {
		goto g
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(D) == 0 {
		goto b
	}
g:
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	p = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	K = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn696(m, b+240, f, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
d:
	if j == 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	v = Fn2487(m, b+128)
	a = m.M
	if v == 0 {
		goto b
	}
	goto c
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto f
}
func Fn40(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, d, z, l, n, o, p, q, r, A, B, C, D, E int32
	var F int32
	var G, h, H, I, f, g, J, K, L, N, O, P, Q, R, S, T int64
	var U, V, W, X, s int64
	var Y, i, Z, c, t, j, u, e, v, k, w, aa float64
	x = m.G0
	b = x - 192
	m.G0 = b
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if G != 1 {
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(Y, float64(0)) != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	d = y + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+656)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	i = *(*float64)(unsafe.Add(a, uint32(d)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = i
	if h == 1 {
		c = i
		goto c
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn1001(m, b+160, b+128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = Z
c:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
e:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+656)) = uint8(o)
	p = n << (uint(o) % 32)
	e = base.F64_convert_i32_s(p)
	*(*float64)(unsafe.Add(a, uint32(d)+648)) = e
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		r = p
		goto f
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		q = 0
		goto g
	}
	v = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), v)), e)
	if base.F64_lt(k, float64(0)) != 0 {
		goto h
	}
	w = k
i:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
g:
	r = q
f:
	if r&62914560 != 0 {
		goto j
	}
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+656)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(d)+648)) = 4706261610602168320
j:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l3))) = i
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	Fn367(m, b+144, l1, b+112, b+96, b+80, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Fn681(m, b+144, l1, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l2))) = R
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D != 7 {
		goto k
	}
	aa = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aa) == 0 {
		goto l
	}
k:
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	Fn677(m, b+176, b+32, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn699(m, b+176, l1, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
l:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 192
	return
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		l = 0
		goto m
	}
	t = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), t)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto n
	}
	u = j
o:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
m:
	n = l
	goto e
n:
	u = base.F64_add(j, t)
	goto o
h:
	w = base.F64_add(k, v)
	goto i
}
func Fn71(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, G, H, k, l, I, n, o, J, p, q, K, r int32
	var s, t int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac int64
	var ad, ae, af, c, u, g, v, ag, d, w, h, x, e, y, i, z float64
	var f, A, j, B, C float64
	D = m.G0
	b = D - 224
	m.G0 = b
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	Fn2612(m, b+208, b+96, 87720, 1139264)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	ad = *(*float64)(unsafe.Add(a, uint32(b)+208))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	Fn2612(m, b+192, b+80, 90568, 1139336)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	ae = *(*float64)(unsafe.Add(a, uint32(b)+192))
	Fn2612(m, b+176, b+64, 90592, 1139408)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if Q == 1 {
		c = ad
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	Fn1001(m, b+160, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = af
b:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto c
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
d:
	if T == 1 {
		d = ae
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Fn1001(m, b+144, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+144))
	d = ag
e:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
g:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn1001(m, b+128, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
i:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == 1 {
		r = l2
		goto j
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn1001(m, b+112, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = b + 112
j:
	f = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if (q|(o^-1))&l&t != 0 {
		goto m
	}
	C = float64(1)
n:
	*(*float64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 224
	return
a:
	return
c:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		k = 0
		goto o
	}
	u = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), u)), c)
	if base.F64_lt(g, float64(0)) != 0 {
		goto p
	}
	v = g
q:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
o:
	l = k
	goto d
p:
	v = base.F64_add(g, u)
	goto q
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto r
	}
	w = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), w)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto s
	}
	x = h
t:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
r:
	o = n
	goto g
s:
	x = base.F64_add(h, w)
	goto t
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		p = 0
		goto u
	}
	y = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), y)), e)
	if base.F64_lt(i, float64(0)) != 0 {
		goto v
	}
	z = i
w:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
u:
	q = p
	goto i
v:
	z = base.F64_add(i, y)
	goto w
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		s = 0
		goto x
	}
	A = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), A)), f)
	if base.F64_lt(j, float64(0)) != 0 {
		goto y
	}
	B = j
z:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
x:
	t = s
	goto l
y:
	B = base.F64_add(j, A)
	goto z
m:
	C = float64(0)
	goto n
}
func Fn110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, c, x, y, z, A, h, i, j, B, k, l, n, C int32
	var D, o, E, F, G, p, H, I, J, K, L, N, O, P, Q, R int64
	var S, T, U, q int64
	var V, W, X, d, r, f, s, e, t, g, u float64
	v = m.G0
	b = v - 176
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	c = w + l1
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2624)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = D
	V = *(*float64)(unsafe.Add(a, uint32(c)+2616))
	*(*float64)(unsafe.Add(a, uint32(l2))) = V
	W = *(*float64)(unsafe.Add(a, uint32(c)+2632))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = W
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2640)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn96(m, b+144, l1, b+96, b+80)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(c)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = X
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2656)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn96(m, b+144, l1, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn2612(m, b+144, b+32, 109984, 1423664)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if P == 1 {
		h = b + 160
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	Fn1001(m, b+128, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = b + 128
b:
	d = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto c
	}
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
d:
	S = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if S == 1 {
		k = b + 144
		goto e
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	Fn1001(m, b+112, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = b + 112
e:
	e = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
g:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2624)) = uint8(C)
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(c)+2616)) = base.F64_convert_i32_s(n | j)
	m.G0 = b + 176
	return
a:
	return
c:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		i = 0
		goto h
	}
	r = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), r)), d)
	if base.F64_lt(f, float64(0)) != 0 {
		goto i
	}
	s = f
j:
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
h:
	j = i
	goto d
i:
	s = base.F64_add(f, r)
	goto j
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		l = 0
		goto k
	}
	t = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), t)), e)
	if base.F64_lt(g, float64(0)) != 0 {
		goto l
	}
	u = g
m:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
k:
	n = l
	goto g
l:
	u = base.F64_add(g, t)
	goto m
}
func Fn123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, i, j, k, B, l, n, o, C, D, E int32
	var F, G, H, I, J, K, L, N, O, P, e, p, Q, R, q, S int64
	var T, r, U int64
	var c, s, f, t, d, u, g, v, V, w, x, h float64
	y = m.G0
	b = y - 144
	m.G0 = b
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn2612(m, b+112, b+80, 88040, 1405160)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if H == 1 {
		i = b + 112
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	Fn1001(m, b+128, b+64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = b + 128
d:
	c = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if K == 1 {
		l = l3
		goto g
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	Fn1001(m, b+96, b+48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = b + 96
g:
	d = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
i:
	if o&k == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
k:
	m.G0 = b + 144
	return
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		j = 0
		goto l
	}
	s = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), s)), c)
	if base.F64_lt(f, float64(0)) != 0 {
		goto m
	}
	t = f
n:
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
l:
	k = j
	goto f
m:
	t = base.F64_add(f, s)
	goto n
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto o
	}
	u = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), u)), d)
	if base.F64_lt(g, float64(0)) != 0 {
		goto p
	}
	v = g
q:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
o:
	o = n
	goto i
p:
	v = base.F64_add(g, u)
	goto q
j:
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn2612(m, b+128, b+32, 87920, 1405232)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l2))) = p
	if base.I32_wrap_i64(e) != 7 {
		goto r
	}
	V = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(V) == 0 {
		goto b
	}
r:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	Fn102(m, b+128, l1, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(q+-1) {
		goto s
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+128))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto b
	}
	h = float64(1)
c:
	r = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = h
	U = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	goto k
b:
	h = float64(0)
	goto c
s:
	if q == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	E = Fn2487(m, b)
	a = m.M
	if E == 0 {
		goto b
	}
	h = float64(1)
	goto c
}
func Fn168(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var o, a, d, p, q, e, r, s int32
	var c, f, g, t, u, v, w, h, i, x, y, j, z, A, k, B int64
	var C, l, D, E, n int64
	var F, G float64
	o = m.G0
	a = o - 240
	m.G0 = a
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
	F = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(F) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	g = 4674111890605998080
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	Fn1127(m, a+224, a+112, a+96)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	i = 4681486864849305600
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	x = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = y
	Fn1168(m, a+208, a+80, a+64)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+216))
	if e < 6 {
		goto c
	}
	G = *(*float64)(unsafe.Add(b, uint32(a)+208))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(G) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	k = 4674111890605998080
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn1127(m, a+192, a+48, a+32)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = l
	D = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = E
	n = 4664515353118769152
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = n
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	Fn1168(m, l0, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = a + 240
	return
b:
	v = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = w
	goto d
a:
	return
c:
	B = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = C
	goto e
}
func Fn174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, i, j, k, l, n, o, p, d, e, q, r, f, s, t, u int64
	var v, w, x, y, z, A, g int64
	var B, b, C, D, E, F, G, H, I, h, J, K, L int32
	var N, O, P float64
	c = 0
	B = m.G0
	b = B - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	i = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	Fn154(m, b+208, l1, b+128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if D != 7 {
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto b
	}
c:
	k = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	Fn2612(m, b+192, b+112, 87784, 1301408)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if n != 1 {
		goto b
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_ne(O, float64(5)) != 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	Fn2612(m, b+176, b+96, 68448, 1301480)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	e = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	G = Fn2593(m, b+80, 94240, 4)
	a = m.M
	if G == 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	Fn161(m, b+192, l1, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
f:
	m.G0 = b + 224
	return
a:
	return
b:
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	h = I + l1
	P = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = P
	f = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	Fn2612(m, b+160, b+48, 72264, 1301912)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn1682(m, b+144, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto f
}
func Fn205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, h, r, s, i, t, u, j, k, d, v, w, x, y, l int64
	var n, e, z, A, B, C, o int64
	var D, b, p, c, E, q, F, G, H, I, J, K, L int32
	var N, O, P, Q, R float64
	f = 0
	D = m.G0
	b = D - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	c = p + l1
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	q = p + E
	g = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	N = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = N
	if g == f {
		goto b
	}
	h = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	r = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	Fn1531(m, b+224, b+144, 107016, b+128, 1330928, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	u = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	Fn2612(m, b+192, b+112, 70992, 1331000)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = O
	j = *(*int64)(unsafe.Add(a, uint32(b)+200))
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	P = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = P
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	v = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	w = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	Fn1682(m, b+192, b+96, b+80, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn2612(m, b+192, b+48, 70992, 1331072)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = Q
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	R = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = R
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn1682(m, b+192, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
d:
	m.G0 = b + 272
	return
b:
	Fn2501(m, 42, 67560)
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
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto d
}
func Fn231(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, n, d, o, p, q, A, c, B, C, D, E, F, G int64
	var H, b, r, f, s, t, u, i, g, I, J, K, e, h, v, L int32
	var N, O, P, Q, R, w, S, x, y, T, U int32
	var z float64
	j = 0
	H = m.G0
	b = H - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	f = r + l1
	z = *(*float64)(unsafe.Add(a, uint32(f)+2424))
	k = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2432)))
	if k != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(z) != 0 {
		goto b
	}
	s = 72
	t = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[9]))))
	i = t * 12
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	I = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	if uint32(I) <= uint32(g) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))) = g + u
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(g)>>4)))) = uint8(s)
	e = g
e:
	h = r + e
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e + 16
	v = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	l = 4646782429585997824
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	Fn2574(m, e, v, b+144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	o = 4646782429585997824
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(e)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn776(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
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
	B = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn984(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	Fn2499(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	Q = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+2432)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(f)+2424)) = 0
	R = 0
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	if w == R {
		goto c
	}
	if uint32(l1) < uint32(w) {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	x = int32(uint32(l1) >> 5)
	y = S + x&134217472 + x&224
	F = *(*int64)(unsafe.Add(a, uint32(y)))
	G = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if F&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(G^-1) == 0 {
		goto c
	}
f:
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(l1)>>9)))) = uint8(U)
c:
	m.G0 = b + 320
	return
d:
	K = Fn2503(m, u, s)
	a = m.M
	e = K
	goto e
a:
	return
}
func Fn250(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, q, r, f, g, s, t, u, v, h, i, w, x, j, k, l int64
	var y, z, A, n, o, p, B, C, D int64
	var E, b, d, F, G, H, e, I, J int32
	var K, L, N float64
	c = 0
	E = m.G0
	b = E - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d&-129 != 67 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
d:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 37
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	e = H + l1
	L = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = L
	j = 4680987136814481408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	l = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	A = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn1694(m, b+240, b+80, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = N
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	Fn1694(m, l0, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.G0 = b + 304
	return
c:
	if d < 6 {
		goto b
	}
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(K) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	g = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	Fn1127(m, b+272, b+144, b+128)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	w = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn1168(m, b+288, b+112, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
b:
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v
	goto e
a:
	return
}
func Fn271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, g, n, o, p, q, r, s, t, u, v, w, h, x, y, z int64
	var A, B, C, D, E, F, G, H, I, J, i int64
	var K, b, f, j, L, N, O, P, d, Q, e, k, R, S, T, U int32
	var V int32
	var l float64
	c = 0
	K = m.G0
	b = K - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	j = f + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	l = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = l
	if g != 72 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(l))+12))
	if L == 0 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	Fn2612(m, b+224, b+96, 68512, 1110608)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn1682(m, b+192, b+80, b+64, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
f:
	m.G0 = b + 256
	return
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	Fn2612(m, b+208, b+160, 68512, 1468016)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	Fn1682(m, b+192, b+144, b+128, b+112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
d:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	d = Fn2481(m, P, 72)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = f + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 16
	k = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn2575(m, d, k, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(d)
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	x = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn1136(m, b+192, b+16, b)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto b
	}
a:
	return
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto f
}
func Fn286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, g, e, u, v, w, x, y, z, A, j, f, k, l, n, B int64
	var C, D, E, o int64
	var F, b, G, c, H, I, J, p, K, q, r, L, N, h, O, P int32
	var Q, R int32
	var s, i, t, S, T float64
	d = 0
	F = m.G0
	b = F - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	c = G + l1
	s = *(*float64)(unsafe.Add(a, uint32(c)+8))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if g != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto a
	}
e:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	Fn1693(m, b+208, b+112, b+96)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	J = 0
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	if p == J {
		goto a
	}
	if uint32(l1) < uint32(p) {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	q = int32(uint32(l1) >> 5)
	r = K + q&134217472 + q&224
	v = *(*int64)(unsafe.Add(a, uint32(r)))
	w = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if v&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(w^-1) == 0 {
		goto a
	}
f:
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(l1)>>9)))) = uint8(N)
a:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	i = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto g
	}
	t = float64(0)
	if base.F64_gt(i, t)|base.F64_lt(i, t) != 1 {
		goto c
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto h
	}
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
i:
	m.G0 = b + 224
	return
b:
	return
c:
	z = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	Fn2612(m, b+208, b+64, 70976, 1314080)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = S
	j = *(*int64)(unsafe.Add(a, uint32(b)+216))
	T = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = T
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	k = 4626322717216342016
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	Fn1689(m, b+208, b+48, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto d
g:
	if h&255 == 0 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	O = Fn2487(m, b+80)
	a = m.M
	if O != 0 {
		goto d
	}
	goto c
h:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto i
}
func Fn291(m *base.Module) {
	a := m.M
	var N, b, p, q, k, c, O, P, Q, R, d, S, r, T, s, U int32
	var t, V, u, v, l, e, W, X, Y, Z, f, aa, ab, g, w, x int32
	var y, z, ac, A, B, n, h, ad, ae, af, ag, i, ah, ai, j, C int32
	var D, E, aj, o, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw int32
	var ax, ay, az, F, aA, aB, aC, G, H, I, J, aD, aE, aF, aG, K int64
	var L, aH, aI, aJ, aK int64
	var aL, aM float64
	_ = ap
	N = m.G0
	b = N - 224
	m.G0 = b
	p = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[9]))))
	k = p * 12
	c = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	O = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11])))
	if uint32(O) <= uint32(c) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10]))) = c + q
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = 37
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(c)>>4)))) = uint8(Q)
	d = c
c:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(S+d))) = 0
	r = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	s = T + d + r
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(r)
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(U+d)+4)) = 1
	t = b + 208
	V = 2
	u = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[9]))))
	l = u * 12
	e = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	W = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11])))
	if uint32(W) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10]))) = e + v
	X = *(*int32)(unsafe.Add(a, _consts[12]))
	Y = 7
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(e)>>4)))) = uint8(Y)
	f = e
e:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(f)
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	g = ab + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	w = f + 16
	x = 2147483647
	if uint32(w) < uint32(x) {
		goto f
	}
	y = x
g:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	ax = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	z = b + 176
	ac = 2
	A = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[9]))))
	n = A * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	if uint32(ad) <= uint32(h) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10]))) = h + B
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	af = 7
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(h)>>4)))) = uint8(af)
	i = h
i:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(i)
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	j = ai + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(ac)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ah)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	C = i + 16
	D = 2147483647
	if uint32(C) < uint32(D) {
		goto j
	}
	E = D
k:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+176))
	o = aj + base.I32_trunc_sat_f64_u(aL)
	aM = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = aM
	az = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(az)
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ak)
	al = Fn2581(m, 66976)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(al)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	aA = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	Fn1456(m, b+144, b+96, 1052208, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, _consts[19])) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, _consts[20])) = H
	I = 4679337869372817408
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn1139(m, b+144, b+64, b+48, -1057653075)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 8
	aD = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, _consts[21])) = aD
	aq = 0
	aE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, _consts[22])) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aG
	ar = *(*int32)(unsafe.Add(a, _consts[23]))
	as = Fn2579(m, ar, aq)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(as)
	au = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if au != 0 {
		goto l
	}
	Fn2501(m, 42, 67560)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = Fn2503(m, q, 37)
	a = m.M
	d = R
	goto c
d:
	Z = Fn2503(m, v, 7)
	a = m.M
	f = Z
	goto e
f:
	y = w
	goto g
h:
	ag = Fn2503(m, B, 7)
	a = m.M
	i = ag
	goto i
j:
	E = C
	goto k
a:
	return
l:
	K = 4679340618151886848
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	aH = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn1142(m, b+144, b+32, b+16, b, -1855019378)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.G0 = b + 224
	return
}
func Fn305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, i, j, p, q, r, s, t, k, l, u, v, n, w, x, y int64
	var z, d, A, B, C, D, E, F, G, H int64
	var I, b, J, K, L, N, O, P, e, f, g int32
	var o, Q, R, S, T, h, U float64
	c = 0
	I = m.G0
	b = I - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	i = 4680613302861037568
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	Fn1090(m, b+176, b+128, b+112)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = float64(0)
	Q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_eq(Q, o) != 0 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn2612(m, b+176, b+32, 85520, 1108304)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	R = *(*float64)(unsafe.Add(a, uint32(b)+176))
	h = R
	d = t
b:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = h
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	U = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(U) != 0) != 0 {
		g = e
		goto f
	}
c:
	g = b
f:
	E = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
g:
	m.G0 = b + 224
	return
a:
	return
d:
	k = 4680614402372665344
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn1090(m, b+176, b+96, b+80)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 1
	S = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_eq(S, float64(0)) != 0 {
		h = o
		d = n
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	Fn2612(m, b+192, b+64, 85536, 1108376)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	Fn1001(m, b+176, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+176))
	h = base.F64_neg(T)
	d = n
	goto b
e:
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto g
}
func Fn310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, g, n, o, p, q, r, s, t, u, v, w, h, x, y, z int64
	var A, B, C, D, E, F, G, H, I, J, i int64
	var K, b, f, j, L, N, O, P, d, Q, e, k, R, S, T, U int32
	var V int32
	var l float64
	c = 0
	K = m.G0
	b = K - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	j = f + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	l = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = l
	if g != 72 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(l))+12))
	if L == 0 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	Fn2612(m, b+224, b+96, 68512, 1466216)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn1682(m, b+192, b+80, b+64, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
f:
	m.G0 = b + 256
	return
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	Fn2612(m, b+208, b+160, 68512, 1481048)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	Fn1682(m, b+192, b+144, b+128, b+112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
d:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	d = Fn2481(m, P, 72)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = f + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 16
	k = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn2575(m, d, k, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(d)
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	x = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn1136(m, b+192, b+16, b)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto b
	}
a:
	return
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto f
}
func Fn328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, l, n, t, u, o, p, v, w, x, y, z, A, B, C, D int64
	var E, F, G, H, I, J, K, L, N, O, P int64
	var Q, b, R, e, S, T, U, V, W, q, r, h, f, X, Y, Z int32
	var aa, c, s, ab, g, ac, ad, ae, af, ag, i, j, k int32
	var ah, ai, aj float64
	d = 0
	Q = m.G0
	b = Q - 288
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	e = R + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3152)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	ah = *(*float64)(unsafe.Add(a, uint32(e)+3144))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(l1)
	n = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3072)))
	ai = *(*float64)(unsafe.Add(a, uint32(e)+3064))
	t = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	u = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	Fn1682(m, b+208, b+160, b+144, b+128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	v = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	Fn1683(m, b+272, b+112, b+96)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn319(m, b+256, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	Fn2612(m, b+240, b+80, 87936, 1277576)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 2
	q = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[9]))))
	h = q * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	if uint32(X) <= uint32(f) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = f + r
	Y = *(*int32)(unsafe.Add(a, _consts[12]))
	Z = 72
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(f)>>4)))) = uint8(Z)
	c = f
d:
	s = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	g = ab + c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	ac = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ac != 2 {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = A
f:
	D = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn2578(m, c, 0, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	Fn2578(m, c, 1, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(c)
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto g
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto b
	}
	if j&2147483519 == 67 {
		goto b
	}
	aj = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aj) != 0) != 0 {
		k = i
		goto h
	}
b:
	k = b
h:
	L = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
i:
	m.G0 = b + 288
	return
a:
	return
c:
	aa = Fn2503(m, r, 72)
	a = m.M
	c = aa
	goto d
e:
	B = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn317(m, b+256, l1, b+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto f
g:
	O = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto i
}
func Fn329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, v, l, w, x, y, z, A, B, C, D, E, n, d, o, p int64
	var F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V int64
	var W, X, Y, Z, aa, ab int64
	var ac, b, ad, ae, af, ag, f, q, e, ah, ai, c, r, g, aj, ak int32
	var al, s, am, an, ao, h, i, j, ap int32
	var aq, ar, as, t, u, at, au float64
	k = 0
	ac = m.G0
	b = ac - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	Fn319(m, b+160, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	ae = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ae == 0 {
		goto e
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	Fn1531(m, b+224, b+128, 88784, b+112, 1278872, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	f = ag + l1
	C = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2848)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	aq = *(*float64)(unsafe.Add(a, uint32(f)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aq
	q = base.I32_wrap_i64(v)
	if q != 33 {
		goto f
	}
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	e = b + 176
	ah = 0
	ai = m.G0
	c = ai - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*float64)(unsafe.Add(a, uint32(b+96)))
	g = r + base.I32_trunc_sat_f64_u(ar)
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj == ah {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ak != 0 {
		goto h
	}
g:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
b:
	p = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	F = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F
	s = base.I32_wrap_i64(p)
	if s == 33 {
		goto i
	}
	if s != 6 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665034322607079424
c:
	m.G0 = c + 48
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	am = Fn2593(m, b+80, 7560, 8)
	a = m.M
	u = base.F64_convert_i32_s(am)
k:
	if base.F64_eq(u, float64(0)) != 0 {
		goto l
	}
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
m:
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn323(m, b+144, l1, b+64, b+48, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto n
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto d
	}
	if i&2147483519 == 67 {
		goto d
	}
	au = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(au) != 0) != 0 {
		j = h
		goto o
	}
d:
	j = b
o:
	Y = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
p:
	m.G0 = b + 240
	return
a:
	return
e:
	Fn2501(m, 42, 67560)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if q == 6 {
		goto q
	}
	t = float64(0)
r:
	u = t
	goto k
h:
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(r+al)))
	if d == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn2482(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665051914793123840
	goto c
i:
	G = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	as = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(as))
	goto c
q:
	t = float64(1)
	goto r
l:
	N = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3072)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	at = *(*float64)(unsafe.Add(a, uint32(f)+3064))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = at
	goto m
n:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto p
}
func Fn330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, l, n, t, u, o, p, v, w, x, y, z, A, B, C, D int64
	var E, F, G, H, I, J, K, L, N, O, P int64
	var Q, b, R, e, S, T, U, V, W, q, r, h, f, X, Y, Z int32
	var aa, c, s, ab, g, ac, ad, ae, af, ag, i, j, k int32
	var ah, ai, aj float64
	d = 0
	Q = m.G0
	b = Q - 288
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	e = R + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3296)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	ah = *(*float64)(unsafe.Add(a, uint32(e)+3288))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(l1)
	n = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3072)))
	ai = *(*float64)(unsafe.Add(a, uint32(e)+3064))
	t = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	u = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	Fn1682(m, b+208, b+160, b+144, b+128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	v = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	Fn1683(m, b+272, b+112, b+96)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn319(m, b+256, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	Fn2612(m, b+240, b+80, 87936, 1280816)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 2
	q = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[9]))))
	h = q * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	if uint32(X) <= uint32(f) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = f + r
	Y = *(*int32)(unsafe.Add(a, _consts[12]))
	Z = 72
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(f)>>4)))) = uint8(Z)
	c = f
d:
	s = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	g = ab + c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	ac = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ac != 2 {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = A
f:
	D = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn2578(m, c, 0, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	Fn2578(m, c, 1, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(c)
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto g
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto b
	}
	if j&2147483519 == 67 {
		goto b
	}
	aj = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aj) != 0) != 0 {
		k = i
		goto h
	}
b:
	k = b
h:
	L = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
i:
	m.G0 = b + 288
	return
a:
	return
c:
	aa = Fn2503(m, r, 72)
	a = m.M
	c = aa
	goto d
e:
	B = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn317(m, b+256, l1, b+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto f
g:
	O = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto i
}
func Fn353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, K, t, L, N, O, P, u, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa int64
	var ab, b, e, f, ac, v, ad, w, x, n, g, ae, af, ag, ah, h int32
	var ai, aj, i, y, z, A, d, ak, al, B, am, an, ao, ap, C, aq int32
	var D, E, o, j, ar, as, at, au, k, av, aw, l, F, G, H, c int32
	var ax, I, ay, az, aA, aB, p, q, r int32
	var aC, aD, J, aE, aF, aG float64
	s = 0
	ab = m.G0
	b = ab - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+128)))
	aC = *(*float64)(unsafe.Add(a, uint32(f)+120))
	aD = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	v = b + 160
	ad = 2
	w = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[9]))))
	n = w * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	if uint32(ae) <= uint32(g) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10]))) = g + x
	af = *(*int32)(unsafe.Add(a, _consts[12]))
	ag = 7
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(g)>>4)))) = uint8(ag)
	h = g
d:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(h)
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	i = aj + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(ad)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ai)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	y = h + 16
	z = 2147483647
	if uint32(y) < uint32(z) {
		goto e
	}
	A = z
f:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	J = *(*float64)(unsafe.Add(a, uint32(b)+160))
	d = e + base.I32_trunc_sat_f64_u(J)
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aD
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -4616189618054758400
	al = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(al)
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	if B != 0 {
		goto g
	}
	am = Fn2581(m, 69960)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(am)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	Fn1456(m, b+112, b+80, 1053872, b+64)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	aE = *(*float64)(unsafe.Add(a, uint32(f)+344))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+352)))
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	C = b + 144
	aq = 3
	D = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[9]))))
	o = D * 12
	j = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	if uint32(ar) <= uint32(j) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10]))) = j + E
	as = *(*int32)(unsafe.Add(a, _consts[12]))
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(j)>>4)))) = uint8(at)
	k = j
j:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(k)
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aw + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(aq)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	F = k + 16
	G = 2147483647
	if uint32(F) < uint32(G) {
		goto k
	}
	H = G
l:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	aF = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = e + base.I32_trunc_sat_f64_u(aF)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aC
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = J
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aE
	ax = 3
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ax)
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	if I != 0 {
		goto m
	}
	ay = Fn2581(m, 69992)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(ay)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	Fn1456(m, b+112, b+48, 1053944, b+32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
n:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aB == 0 {
		goto o
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	p = b + 16
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q < 6 {
		goto b
	}
	if q&2147483519 == 67 {
		goto b
	}
	aG = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.B2i32(q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aG) != 0) != 0 {
		r = p
		goto p
	}
b:
	r = b
p:
	X = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
q:
	m.G0 = b + 176
	return
c:
	ah = Fn2503(m, x, 7)
	a = m.M
	h = ah
	goto d
e:
	A = y
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto h
a:
	return
i:
	au = Fn2503(m, E, 7)
	a = m.M
	k = au
	goto j
k:
	H = F
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(I)
	goto n
o:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto q
}
func Fn402(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, c, n, d, o, p, q, e, r, f int32
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N, O, P, Q int64
	var R, S, h, T, U float64
	i = m.G0
	b = i - 208
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	Fn2612(m, l0, b+112, 71040, 1091024)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn2612(m, b+176, b+96, 71040, 1091096)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if y == 1 {
		c = b + 192
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	Fn1001(m, b+144, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = b + 144
b:
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if B == 1 {
		d = b + 176
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	Fn1001(m, b+128, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = b + 128
c:
	S = *(*float64)(unsafe.Add(a, uint32(d)))
	h = base.F64_sub(R, S)
	if base.F64_eq(h, float64(0)) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
e:
	m.G0 = b + 208
	return
a:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn2612(m, b+192, b+48, 71056, 1091168)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	Fn2612(m, b+160, b+32, 71056, 1091240)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if K == 1 {
		e = b + 176
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	Fn1001(m, b+144, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = b + 144
f:
	T = *(*float64)(unsafe.Add(a, uint32(e)))
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if O == 1 {
		f = b + 160
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	Fn1001(m, b+128, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = b + 128
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	U = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(T, U)
	goto e
}
func Fn428(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, i, j, f, k, l, n, g, o, p, q, c, r, s, t, u int64
	var v, w, x, y, z, A, B, C, D, E, h int64
	var F, b, G, H, I, J, K, L, N, O, P int32
	var Q, R, d, S float64
	_ = J
	e = 0
	F = m.G0
	b = F - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	Fn2612(m, b+128, b+96, 87936, 1179368)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = f
	k = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l1))) = k
	if base.I32_wrap_i64(f) != 7 {
		goto f
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(Q) == 0 {
		goto c
	}
f:
	l = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	Fn2612(m, b+144, b+80, 94056, 1179440)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	o = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	if base.I32_wrap_i64(g) != 7 {
		goto g
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.I32_trunc_sat_f64_u(R) == 0 {
		goto c
	}
g:
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn2612(m, b+144, b+64, 96528, 1179512)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	d = *(*float64)(unsafe.Add(a, uint32(b)+128))
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	J = base.B2i32(c != 1)
	if c != 1 {
		goto h
	}
	if base.F64_eq(d, float64(0)) != 0 {
		goto d
	}
h:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	if c != 1 {
		goto e
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if u != 1 {
		goto e
	}
	S = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(d, S) != 0 {
		goto b
	}
d:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if N == 0 {
		goto j
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn1531(m, b+144, b+16, 96528, b, 1179584, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 160
	return
a:
	return
j:
	Fn2501(m, 42, 67560)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = d
	goto i
e:
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	K = Fn2606(m, b+48, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != -1 {
		goto d
	}
	goto b
	goto b
}
func Fn431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, r, C, D, s, d, t, u, E, F, G, H, I, J, K, v int64
	var L, N, O, P, Q, R, S, T, U, V, W, X int64
	var Y, b, i, e, Z, aa, c, w, j, ab, ac, ad, x, ae, af, ag int32
	var y, f, z, ah, g, ai, k, l, n int32
	var aj, ak, o, al, h, A, p, B, am float64
	q = 0
	Y = m.G0
	b = Y - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	i = base.I32_wrap_i64(r)
	if i != 33 {
		goto e
	}
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	e = b + 112
	Z = 0
	aa = m.G0
	c = aa - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(b+96)))
	j = w + base.I32_trunc_sat_f64_u(aj)
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if ab == Z {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ac != 0 {
		goto g
	}
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
a:
	u = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	E = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	x = base.I32_wrap_i64(u)
	if x == 33 {
		goto h
	}
	if x != 6 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665034322607079424
c:
	m.G0 = c + 48
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	ae = Fn2593(m, b+80, 7576, 6)
	a = m.M
	o = base.F64_convert_i32_s(ae)
j:
	if base.F64_eq(o, float64(0)) != 0 {
		h = o
		goto k
	}
	al = *(*float64)(unsafe.Add(a, uint32(l4)))
	h = base.F64_convert_i32_u(base.B2i32(r&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(al) != 0))
k:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = h
	A = float64(0)
	if base.F64_gt(h, A)|base.F64_lt(h, A) != 1 {
		goto l
	}
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	Fn2612(m, b+128, b+64, 68240, 1077416)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	y = ag + l1
	p = *(*float64)(unsafe.Add(a, uint32(y)+56))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(y)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = p
	B = *(*float64)(unsafe.Add(a, uint32(b)+128))
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if v != 1 {
		goto n
	}
	g = base.B2i32(f == 1) & base.F64_eq(B, p)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(g)
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai == 0 {
		goto o
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	k = b + 16
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto d
	}
	if l&2147483519 == 67 {
		goto d
	}
	am = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(am) != 0) != 0 {
		n = k
		goto p
	}
d:
	n = b
p:
	U = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
q:
	m.G0 = b + 176
	return
e:
	o = base.F64_convert_i32_u(base.B2i32(2 < uint32(i&-5)) & base.B2i32(i&-129 != 67))
	goto j
g:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = *(*int64)(unsafe.Add(a, uint32(w+ad)))
	if d == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		Fn2482(m, c+32, d)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665051914793123840
	goto c
h:
	F = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	ak = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ak))
	goto c
m:
	return
n:
	z = base.I32_wrap_i64(v)
	if z&-129 != 67 {
		goto r
	}
	if f&127 == 67 {
		L = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
		N = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
		O = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
		P = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
		ah = Fn2594(m, b+48, b+32)
		a = m.M
		g = ah
		goto b
	}
r:
	if z != f {
		g = 0
		goto b
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(B) == base.I32_trunc_sat_f64_u(p))
	goto b
o:
	W = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto q
}
func Fn445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, h, i, C, D, E, F, j, k, G, H, I, J, l, K, L int64
	var N, O, P, Q, R, S, T, U int64
	var V, b, n, o, W, p, q, X, Y, r, Z, s, aa, t, u, ab int32
	var ac, ad, d, e, f int32
	var v, w, x, y, z, A, ae, B, c, af float64
	g = 0
	V = m.G0
	b = V - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	v = *(*float64)(unsafe.Add(a, uint32(l4)))
	h = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	w = *(*float64)(unsafe.Add(a, uint32(l6)))
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if i != 1 {
		goto f
	}
	if h != 1 {
		goto b
	}
	if base.F64_ne(v, w) != 0 {
		goto b
	}
	c = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = c
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	af = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(af) != 0) != 0 {
		f = d
		goto h
	}
d:
	f = b
h:
	R = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
i:
	m.G0 = b + 112
	return
b:
	x = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	y = *(*float64)(unsafe.Add(a, uint32(l5)))
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if k != 1 {
		goto j
	}
	z = float64(0)
	if j != 1 {
		c = z
		goto a
	}
	if base.F64_eq(x, y) != 0 {
		goto c
	}
	c = z
	goto a
f:
	n = base.I32_wrap_i64(h)
	o = base.I32_wrap_i64(i)
	if o&-129 != 67 {
		goto k
	}
	if n&-129 == 67 {
		goto l
	}
k:
	if o != n {
		goto b
	}
	if base.I32_trunc_sat_f64_u(v) != base.I32_trunc_sat_f64_u(w) {
		goto b
	}
	c = float64(1)
	goto a
l:
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	W = Fn2594(m, b+80, b+64)
	a = m.M
	if W == 0 {
		goto b
	}
	c = float64(1)
	goto a
c:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	r = Y + l1
	ae = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(r)+72)) = ae
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(r)+80)) = uint8(l)
	B = float64(1)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		c = B
		goto a
	}
	Z = 0
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	if s == Z {
		goto e
	}
	if uint32(l1) < uint32(s) {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	t = int32(uint32(l1) >> 5)
	u = aa + t&134217472 + t&224
	K = *(*int64)(unsafe.Add(a, uint32(u)))
	L = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if K&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(L^-1) == 0 {
		goto e
	}
m:
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(l1)>>9)))) = uint8(ac)
e:
	c = B
	goto a
j:
	p = base.I32_wrap_i64(j)
	q = base.I32_wrap_i64(k)
	if q&-129 != 67 {
		goto n
	}
	if p&-129 == 67 {
		goto o
	}
n:
	A = float64(0)
	if q != p {
		c = A
		goto a
	}
	if base.I32_trunc_sat_f64_u(x) != base.I32_trunc_sat_f64_u(y) {
		c = A
		goto a
	}
	goto c
o:
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	X = Fn2594(m, b+48, b+32)
	a = m.M
	if X != 0 {
		goto c
	}
	c = float64(0)
	goto a
g:
	T = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto i
}
func Fn478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, h, p, q, r, i, s, t, u, v, w, x, y, z, A, B int64
	var c, j, k, C, D int64
	var E, b, F, l, G, H, I, e, f, g, J, K int32
	var L, n, o, N float64
	d = 0
	E = m.G0
	b = E - 304
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	l = F + l1
	L = *(*float64)(unsafe.Add(a, uint32(l)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(l)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	p = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	Fn1682(m, b+272, b+160, b+144, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(i+-1) {
		goto e
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+272))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto b
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	j = 4679465412721639424
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn984(m, b+240, b+64, b+48, b+32, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	Fn2499(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I == 0 {
		goto f
	}
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	e = b + 96
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto d
	}
	if f&2147483519 == 67 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(N) != 0) != 0 {
		g = e
		goto g
	}
d:
	g = b + 80
g:
	y = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
h:
	m.G0 = b + 304
	return
e:
	if i == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	H = Fn2487(m, b+112)
	a = m.M
	if H == 0 {
		goto c
	}
	goto b
f:
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto h
}
func Fn508(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, x int32
	var y, z, f, A, g, B, C, c, h, i, j, k, D, E, F, G int64
	var d, H, I, J, K, l, n, L, N, O, o, e, p int64
	var P, Q, R float64
	q = m.G0
	b = q - 192
	m.G0 = b
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn2612(m, b+160, b+96, 87824, 1248488)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	g = f & 4294967295
	if g != 7 {
		goto d
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(P) == 0 {
		goto b
	}
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	Fn2612(m, b+144, b+80, 87840, 1248560)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	h = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l1))) = h
	i = c & 4294967295
	if i != 7 {
		goto e
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(Q) == 0 {
		goto b
	}
e:
	if g == 0 {
		goto f
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	Fn1531(m, b+144, b+64, 87840, b+48, 1248632, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	d = i
c:
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn2612(m, b+144, b+32, 87808, 1248704)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	if base.I32_wrap_i64(d) == 0 {
		goto g
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn1531(m, b+144, b+16, 87808, b, 1248776, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l1))) = O
	o = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = o
	e = o & 4294967295
	if e != 7 {
		d = e
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(R) != 0 {
		d = e
		goto c
	}
b:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 192
	return
a:
	return
g:
	Fn2501(m, 42, 67560)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 67560)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, o, p, q, r, s, t, u, v, w, x, i, y, z, A, B int64
	var C, D, E, F, G, H, I, j, k, J, K, L, N int64
	var O, b, P, Q, l, R, S, T, U, d, V, e, n, W, X, Y int32
	var Z, aa, f, g, h int32
	var ab, ac float64
	c = 0
	O = m.G0
	b = O - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	P = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if P != 72 {
		goto d
	}
	Q = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l4)))
	R = *(*int32)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(ab))+12))
	if R == Q {
		goto e
	}
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	Fn2612(m, b+272, b+128, 68512, 1289960)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn1682(m, b+240, b+112, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		goto f
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto c
	}
	if g&2147483519 == 67 {
		goto c
	}
	ac = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ac) != 0) != 0 {
		h = f
		goto g
	}
c:
	h = b
g:
	L = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
h:
	m.G0 = b + 288
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	Fn2612(m, b+256, b+192, 68512, 1477664)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	Fn1682(m, b+240, b+176, b+160, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
e:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	d = Fn2481(m, U, 72)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = l + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 16
	n = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	Fn2575(m, d, n, b+64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(d)
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn1136(m, b+240, b+48, b+32)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto b
	}
a:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
}
func Fn574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, g, n, o, p, q, r, s, t, u, v, w, h, x, y, z int64
	var A, B, C, D, E, F, G, H, I, J, i int64
	var K, b, f, j, L, N, O, P, d, Q, e, k, R, S, T, U int32
	var V int32
	var l float64
	c = 0
	K = m.G0
	b = K - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	j = f + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	l = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = l
	if g != 72 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(l))+12))
	if L == 0 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	Fn2612(m, b+224, b+96, 68512, 1111184)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn1682(m, b+192, b+80, b+64, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
f:
	m.G0 = b + 256
	return
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	Fn2612(m, b+208, b+160, 68512, 1468088)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	Fn1682(m, b+192, b+144, b+128, b+112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
d:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	d = Fn2481(m, P, 72)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = f + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 16
	k = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn2575(m, d, k, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(d)
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	x = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn1136(m, b+192, b+16, b)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto b
	}
a:
	return
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto f
}
func Fn589(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, i, j, k, l, g, n, o, p, q, r, s, t, u, v int64
	var w, x, y, z, A, B, C, D int64
	var E, b, F, G, H, I, J, K, d, L, e, h, N, O, P, Q int32
	var R, S int32
	var T float64
	c = 0
	E = m.G0
	b = E - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f == c {
		goto b
	}
	if f != 7 {
		goto d
	}
	T = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto b
	}
d:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[23]))
	H = Fn2579(m, G+895, F)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(H)
	if base.I32_wrap_i64(f) != 72 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	d = Fn2481(m, K, 72)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = J + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 16
	h = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	Fn2575(m, d, h, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	Fn2575(m, d, 1, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	g = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(d)
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	t = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	Fn1230(m, l0, b+48, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	m.G0 = b + 224
	return
b:
	Fn2501(m, 42, 68376)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	Fn2612(m, b+192, b+160, 112312, 1478024)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	Fn1689(m, l0, b+144, b+128, b+112, b+96)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, p, A, k, q, B, C, f, r, D, E, s, F, G, H, I int64
	var J int64
	var K, b, l, c, L, N, O, t, P, u, v, n, g, Q, R, S int32
	var T, h, U, V, i, w, x, y, d, W, z, X, Y, Z int32
	var aa, o, ab, ac, j, ad, ae, af float64
	e = 0
	K = m.G0
	b = K - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	aa = *(*float64)(unsafe.Add(a, uint32(c)+2376))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = aa
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2384)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn2612(m, b+128, b+64, 69792, 1409984)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+128))
	k = int64(*(*uint32)(unsafe.Add(a, uint32(b)+136)))
	if k != 7 {
		f = k
		j = o
		goto b
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		f = k
		j = o
		goto b
	}
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	ab = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn2612(m, b+112, b+48, 99416, 1410056)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	C = int64(*(*uint32)(unsafe.Add(a, uint32(b)+120)))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+112))
	f = C
	j = ac
b:
	if base.I32_wrap_i64(f) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 160
	return
a:
	return
c:
	ad = *(*float64)(unsafe.Add(a, uint32(c)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ad
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2416)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn2612(m, b+128, b+32, 69528, 1410128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+128))
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	t = b + 96
	P = 2
	u = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[9]))))
	n = u * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	if uint32(Q) <= uint32(g) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10]))) = g + v
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	S = 7
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(g)>>4)))) = uint8(S)
	h = g
f:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(h)
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	i = V + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(P)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	w = h + 16
	x = 2147483647
	if uint32(w) < uint32(x) {
		goto g
	}
	y = x
h:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	af = *(*float64)(unsafe.Add(a, uint32(b)+96))
	d = l + base.I32_trunc_sat_f64_u(af)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ae
	W = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(W)
	z = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	if z != 0 {
		goto i
	}
	X = Fn2581(m, 109952)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(X)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn1456(m, b+128, b+16, 1071800, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
j:
	I = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto d
e:
	T = Fn2503(m, v, 7)
	a = m.M
	h = T
	goto f
g:
	y = w
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(z)
	goto j
}
func Fn647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, J, K, t, L, N, O, u, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab int64
	var ac, b, j, v, w, k, e, ad, ae, af, ag, c, ah, x, ai, y int32
	var aj, f, ak, al, am, l, an, z, ao, A, B, ap, aq, C, ar, D int32
	var E, n, g, as, at, au, av, h, aw, ax, i, F, G, H, d, ay int32
	var I, az, aA, aB, aC, aD, aE, aF, aG, aH, o, p, q int32
	var r, aI, aJ, aK float64
	s = 0
	ac = m.G0
	b = ac - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[9]))))
	k = v * 12
	e = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11])))
	if uint32(ad) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10]))) = e + w
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	af = 37
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(e)>>4)))) = uint8(af)
	c = e
e:
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ah+c))) = l1
	x = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	y = ai + c + x
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(x)
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aj+c)+4)) = 1
	f = j + c
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn319(m, b+144, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn2612(m, b+112, b+80, 87936, 1279016)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+112))
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	l = base.I32_wrap_i64(t)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = r
	if uint32(l) < 3 {
		goto b
	}
	an = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	if z == an {
		goto b
	}
	if uint32(c) < uint32(z) {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	A = int32(uint32(c) >> 5)
	B = ao + A&134217472 + A&224
	L = *(*int64)(unsafe.Add(a, uint32(B)))
	N = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if L&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(N^-1) == 0 {
		goto b
	}
f:
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(c)>>9)))) = uint8(aq)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = r
	aI = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	C = b + 128
	ar = 2
	D = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[9]))))
	n = D * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	if uint32(as) <= uint32(g) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10]))) = g + E
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	au = 7
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(g)>>4)))) = uint8(au)
	h = g
h:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(h)
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	i = ax + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(ar)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aw)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	F = h + 16
	G = 2147483647
	if uint32(F) < uint32(G) {
		goto i
	}
	H = G
j:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+128))
	d = j + base.I32_trunc_sat_f64_u(aJ)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aI
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = r
	ay = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ay)
	I = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	if I != 0 {
		goto k
	}
	az = Fn2581(m, 101208)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(az)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	P = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	Fn1456(m, b+112, b+64, 1066112, b+48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
l:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn646(m, b+112, aC, b+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[23]))
	aF = Fn2579(m, aE+441, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(aF)
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH == 0 {
		goto m
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	o = b + 16
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto c
	}
	if p&2147483519 == 67 {
		goto c
	}
	aK = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aK) != 0) != 0 {
		q = o
		goto n
	}
c:
	q = b
n:
	Y = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
o:
	m.G0 = b + 160
	return
d:
	ag = Fn2503(m, w, 37)
	a = m.M
	c = ag
	goto e
a:
	return
g:
	av = Fn2503(m, E, 7)
	a = m.M
	h = av
	goto h
i:
	H = F
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(I)
	goto l
m:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto o
}
func Fn687(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, J, K, L, N, l, r, O, P, Q, R, n, s, S, T, U int64
	var V, W, X, Y, t int64
	var Z, b, aa, u, ab, v, w, o, e, ac, ad, ae, af, f, ag, ah int32
	var g, x, y, z, h, d, ai, aj, ak, A, al, am, an, B, ao, C int32
	var D, p, i, ap, aq, ar, as, j, at, au, k, E, F, G, c, av int32
	var aw, ax, H, ay, az, aA, aB, aC int32
	var aD, I, aE float64
	q = 0
	Z = m.G0
	b = Z - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	J = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	Fn2612(m, b+176, b+96, 87936, 1313576)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	aD = *(*float64)(unsafe.Add(a, uint32(b)+176))
	u = b + 176
	ab = 3
	v = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[9]))))
	o = v * 12
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	if uint32(ac) <= uint32(e) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10]))) = e + w
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	ae = 7
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(e)>>4)))) = uint8(ae)
	f = e
c:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(f)
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	g = ah + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ag)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	x = f + 16
	y = 2147483647
	if uint32(x) < uint32(y) {
		goto d
	}
	z = y
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(b)+176))
	d = h + base.I32_trunc_sat_f64_u(I)
	ai = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ai)
	aj = 1793
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(aj)
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = l
	ak = 3
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ak)
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	if A != 0 {
		goto f
	}
	al = Fn2581(m, 105744)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(al)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	Fn1456(m, b+128, b+80, 1068632, b+64)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
g:
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	B = b + 160
	ao = 5
	C = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[9]))))
	p = C * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11])))
	if uint32(ap) <= uint32(i) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10]))) = i + D
	aq = *(*int32)(unsafe.Add(a, _consts[12]))
	ar = 7
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(i)>>4)))) = uint8(ar)
	j = i
i:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(j)
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	k = au + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(ao)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(at)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	E = j + 16
	F = 2147483647
	if uint32(E) < uint32(F) {
		goto j
	}
	G = F
k:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
	aE = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = h + base.I32_trunc_sat_f64_u(aE)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(N)
	av = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(av)
	aw = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aw)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = n
	ax = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ax)
	H = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	if H != 0 {
		goto l
	}
	ay = Fn2581(m, 105832)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(ay)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn1456(m, b+128, b+48, 1068704, b+32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
m:
	if J != 0 {
		goto n
	}
	Fn2501(m, 42, 67560)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	af = Fn2503(m, w, 7)
	a = m.M
	f = af
	goto c
d:
	z = x
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(A)
	goto g
h:
	as = Fn2503(m, D, 7)
	a = m.M
	j = as
	goto i
j:
	G = E
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(H)
	goto m
n:
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn1531(m, b+128, b+16, 87960, b, 1313648, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 192
	return
}
func Fn691(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, c, d, o, y, e, i, p, f, z, g int32
	var A, B, j, q, C, D, E, F, G, H, I, J int64
	var h, k, r, l, s, t, n, u float64
	v = m.G0
	b = v - 112
	m.G0 = b
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	Fn2612(m, b+96, b+64, 87824, 1136600)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+104))
	h = *(*float64)(unsafe.Add(a, uint32(b)+96))
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	c = x + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = k
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if q != 1 {
		goto e
	}
	e = base.B2i32(d == 1) & base.F64_eq(r, k)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	l = base.F64_convert_i32_s(e)
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	s = float64(0)
	if base.F64_gt(l, s)|base.F64_lt(l, s) != 0 {
		goto f
	}
	i = base.I32_wrap_i64(j)
	if i != 7 {
		goto c
	}
	p = base.I32_trunc_sat_f64_u(h)
	if p != 0 {
		goto c
	}
	if p != 0 {
		goto g
	}
	t = float64(0)
h:
	u = t
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
f:
	m.G0 = b + 112
	return
d:
	return
e:
	o = base.I32_wrap_i64(q)
	if o&-129 != 67 {
		goto j
	}
	if d&127 == 67 {
		C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
		D = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
		y = Fn2594(m, b+48, b+32)
		a = m.M
		e = y
		goto a
	}
j:
	if o != d {
		e = 0
		goto a
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(r) == base.I32_trunc_sat_f64_u(k))
	goto a
c:
	n = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	if j != 1 {
		goto k
	}
	g = base.B2i32(f == 1) & base.F64_eq(h, n)
b:
	u = base.F64_convert_i32_s(g)
	goto i
g:
	t = float64(1)
	goto h
k:
	if i&-129 != 67 {
		goto l
	}
	if f&127 == 67 {
		G = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
		H = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
		I = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b))) = I
		J = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
		z = Fn2594(m, b+16, b)
		a = m.M
		g = z
		goto b
	}
l:
	if i != f {
		g = 0
		goto b
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(h) == base.I32_trunc_sat_f64_u(n))
	goto b
}
func Fn693(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, n, E, F, o, G, H, I, J, p, K, L, N int64
	var O, b, P, f, Q, q, r, i, R, s, t, S, u, v, T, U int32
	var V, W int32
	var w, X, c, x, j, y, h, Y, d, z, k, A, B, g, C, l float64
	var D, Z, aa float64
	e = 0
	O = m.G0
	b = O - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	f = P + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	w = *(*float64)(unsafe.Add(a, uint32(f)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = w
	if n == 1 {
		c = w
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn1001(m, b+80, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+80))
	c = X
d:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	if r&2 == 0 {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(f)+2584))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2592)))
	if i != 1 {
		goto g
	}
	if base.F64_eq(h, float64(0)) != 0 {
		goto b
	}
g:
	o = base.I64_extend_i32_u(i)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = h
	if i == 1 {
		d = h
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	Fn1001(m, b+80, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+80))
	d = Y
h:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
j:
	I = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn1001(m, b+64, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+64))
	g = base.F64_neg(B)
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(v & t)
m:
	m.G0 = b + 144
	return
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		q = 0
		goto n
	}
	x = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), x)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto o
	}
	y = j
p:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
n:
	r = q
	goto f
o:
	y = base.F64_add(j, x)
	goto p
b:
	Z = *(*float64)(unsafe.Add(a, uint32(f)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = Z
	p = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	K = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn2612(m, b+80, b, 67848, 1136312)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U != 7 {
		goto q
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.I32_trunc_sat_f64_u(aa) == 0 {
		goto r
	}
q:
	Fn686(m, b+96, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	L = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto m
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		s = 0
		goto s
	}
	z = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), z)), d)
	if base.F64_lt(k, float64(0)) != 0 {
		goto t
	}
	A = k
u:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
s:
	t = s
	goto j
t:
	A = base.F64_add(k, z)
	goto u
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		u = 0
		goto v
	}
	C = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), C)), g)
	if base.F64_lt(l, float64(0)) != 0 {
		goto w
	}
	D = l
x:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
v:
	v = u
	goto l
w:
	D = base.F64_add(l, C)
	goto x
r:
	Fn680(m, b+96, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn727(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, g, u, h int32
	var v, w, x, y, z, A, c, i, B, C, D, E, F, G, d, H int64
	var I, J, K, L, N int64
	var e, j, f, k, l float64
	n = m.G0
	b = n - 192
	m.G0 = b
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	Fn2612(m, b+144, b+112, 68448, 1165184)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	Fn2612(m, b+176, b+96, 94288, 1165256)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	i = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(l1))) = i
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = e
	if 1 < uint64(c+-1) {
		goto f
	}
	j = float64(0)
	if base.F64_gt(e, j)|base.F64_lt(e, j) == 1 {
		goto e
	}
	d = c
	f = e
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	if 1 < uint64(d+-1) {
		goto g
	}
	k = *(*float64)(unsafe.Add(a, uint32(l0)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto c
	}
d:
	m.G0 = b + 192
	return
a:
	return
e:
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn1699(m, b+128, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	s = Fn2593(m, b+48, 30872, 5)
	a = m.M
	d = 2
	f = base.F64_convert_i32_s(s)
	goto b
f:
	if c == 0 {
		d = 0
		f = e
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	q = Fn2487(m, b+80)
	a = m.M
	if q == 0 {
		d = c
		f = e
		goto b
	}
	goto e
c:
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	g = Fn2593(m, b+16, 94304, 8)
	a = m.M
	if g != 0 {
		h = g
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	u = Fn2593(m, b, 94152, 5)
	a = m.M
	h = u
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(h)
	goto d
g:
	if d == 0 {
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	t = Fn2487(m, b+32)
	a = m.M
	if t == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, q, d, e, f int32
	var c, r, s, t, u, v, w, x, y, z, A, B, C, D, E, F int64
	var G, H, I, J, K, L, N, O, P, Q, R, S, T int64
	var U float64
	g = m.G0
	b = g - 240
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	Fn2612(m, b+224, b+144, 68448, 1108016)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	i = Fn2593(m, b+128, 84744, 8)
	a = m.M
	if i == 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	Fn737(m, b+208, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto b
	}
	if e&2147483519 == 67 {
		goto b
	}
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(U) != 0) != 0 {
		f = d
		goto f
	}
b:
	f = b
f:
	Q = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
g:
	m.G0 = b + 240
	return
a:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	Fn2612(m, b+192, b+96, 68448, 1108088)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	l = Fn2593(m, b+80, 84792, 7)
	a = m.M
	if l != 0 {
		goto h
	}
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn2612(m, b+176, b+64, 68448, 1108160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	o = Fn2593(m, b+48, 84808, 5)
	a = m.M
	if o == 0 {
		goto i
	}
h:
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	Fn2612(m, b+160, b+32, 84760, 1108232)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
j:
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	goto j
e:
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto g
}
func Fn749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, w, c, d, e int32
	var x, y, z, A, B, C, f, D, E, F, G, g, H, I, J, K int64
	var L, N, h, i, O, P, Q, R, S, T, U, V, W, X int64
	var j, k, l, n, Y float64
	o = m.G0
	b = o - 192
	m.G0 = b
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	p = Fn2593(m, b+112, 30872, 5)
	a = m.M
	if p != 0 {
		goto f
	}
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	q = Fn2593(m, b+96, 89416, 6)
	a = m.M
	if q == 0 {
		goto g
	}
f:
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	Fn725(m, b+176, b, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(f+-1) {
		goto h
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+176))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto d
	}
a:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
i:
	O = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto j
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto e
	}
	if d&2147483519 == 67 {
		goto e
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Y) != 0) != 0 {
		e = c
		goto k
	}
e:
	e = b
k:
	U = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
b:
	m.G0 = b + 192
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto l
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto b
c:
	return
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	Fn729(m, b+160, b, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(g+-1) {
		goto m
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+160))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) != 1 {
		goto a
	}
n:
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	goto i
h:
	if f == 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	s = Fn2487(m, b+64)
	a = m.M
	if s == 0 {
		goto a
	}
	goto d
m:
	if g == 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	u = Fn2487(m, b+32)
	a = m.M
	if u == 0 {
		goto a
	}
	goto n
l:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto b
j:
	W = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto b
}
func Fn769(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int64
	var y, z, A, B int64
	var C, b, D, E, F, e, G, f, H, I, J int32
	var g, K, L, N, O, c, h, P float64
	d = 0
	C = m.G0
	b = C - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	Fn2612(m, b+112, b+96, 87784, 1192328)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = float64(1)
	k = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if k != 1 {
		goto c
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.F64_eq(K, float64(5)) != 0 {
		c = g
		goto b
	}
c:
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	Fn2612(m, b+112, b+80, 87784, 1192400)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if o != 1 {
		goto d
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.F64_eq(L, float64(3)) != 0 {
		c = g
		goto b
	}
d:
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn2612(m, b+112, b+64, 87784, 1192472)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	N = *(*float64)(unsafe.Add(a, uint32(b)+112))
	e = base.B2i32(r == 1) & base.F64_eq(N, float64(26))
	if e == 0 {
		goto e
	}
	c = base.F64_convert_i32_u(e)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	h = float64(0)
	if base.F64_gt(c, h)|base.F64_lt(c, h) != 0 {
		goto f
	}
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn2612(m, b+112, b, 87784, 1192688)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+112))
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.B2i32(B == 1) & base.F64_eq(P, float64(4)))
f:
	m.G0 = b + 144
	return
a:
	return
e:
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	Fn2612(m, l0, b+48, 87784, 1192544)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	O = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = base.B2i32(u == 1) & base.F64_eq(O, float64(27))
	if f != 1 {
		c = base.F64_convert_i32_u(f)
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn2612(m, b+128, b+32, 68448, 1192616)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	I = Fn2593(m, b+16, 88264, 4)
	a = m.M
	c = base.F64_convert_i32_s(I)
	goto b
}
func Fn780(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r int32
	var s, t, f, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, g int64
	var h, e, I, i, c, J, K, L, j, d float64
	k = m.G0
	b = k - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn2612(m, b+96, b+80, 4488, 1293992)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+96))
	f = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l1))) = h
	if base.I32_wrap_i64(f) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		d = float64(0)
		goto b
	}
d:
	e = float64(0)
c:
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn2612(m, b+96, b+64, 87784, 1294064)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	I = *(*float64)(unsafe.Add(a, uint32(b)+96))
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn2612(m, b+96, b+48, 87784, 1294136)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if base.F64_eq(I, float64(4)) != 0 {
		goto e
	}
	i = e
f:
	if w == 1 {
		goto g
	}
	c = e
h:
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if z != 1 {
		goto i
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_eq(J, float64(3)) != 0 {
		d = c
		goto b
	}
i:
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	Fn2612(m, b+96, b+32, 87784, 1294208)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if C != 1 {
		goto j
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_eq(K, float64(5)) != 0 {
		d = c
		goto b
	}
j:
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	Fn2612(m, b+96, b+16, 87784, 1294280)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if F != 1 {
		goto k
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_eq(L, float64(27)) != 0 {
		d = c
		goto b
	}
k:
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn2612(m, b+96, b, 4488, 1294352)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+96))
	g = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l1))) = j
	if base.I32_wrap_i64(g) != 7 {
		e = c
		goto c
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		e = c
		goto c
	}
	d = c
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 112
	return
a:
	return
e:
	i = float64(1)
	goto f
g:
	c = i
	goto h
}
func Fn781(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, x, y, j, z, k, l, i, d, A, B, C int32
	var D, e, E, F, f, n, o, p, q, g, G, H, r, I, J, K int32
	var L, N, O, P int32
	var h, Q, R, S, T, s, U, V, W, c, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag int64
	var ah, ai float64
	_ = N
	t = m.G0
	b = t - 304
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	u = Fn2581(m, 103672)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(u)
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	Fn779(m, b+288, b+160)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if x != 7 {
		goto b
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		goto c
	}
b:
	S = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	Fn2612(m, b+272, b+144, 87840, 1296080)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = b + 256
	z = 2
	k = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[9]))))
	i = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	A = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	if uint32(A) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))) = d + l
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	C = 7
	*(*uint8)(unsafe.Add(a, uint32(B+int32(uint32(d)>>4)))) = uint8(C)
	e = d
e:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(e)
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	f = F + e
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(z)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(E)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 65536
	n = e + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto f
	}
	p = o
g:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = q + base.I32_trunc_sat_f64_u(ai)
	G = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 0
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(H)
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[32])))
	if r != 0 {
		goto h
	}
	I = Fn2581(m, 103720)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(I)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	U = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	Fn1456(m, b+240, b+128, 1067048, b+112)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
i:
	L = *(*int32)(unsafe.Add(a, _consts[23]))
	N = Fn2579(m, L+140, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	X = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	Fn782(m, b+176, b+96, l1, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	m.G0 = b + 304
	return
a:
	return
d:
	D = Fn2503(m, l, 7)
	a = m.M
	e = D
	goto e
f:
	p = n
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(r)
	goto i
}
func Fn811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, r, b, d, e, s, f, g, t, l, n, o, u, v, w, x int32
	var y, z, A, h, i, j int32
	var c, B, C, D, E, p, q, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad float64
	k = 0
	c = 0
	r = m.G0
	b = r - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if B == 7 {
		goto e
	}
	e = k
f:
	if e == 0 {
		f = k
		goto g
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = s
g:
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[33])))
	if int32(uint32(g)>>16) != f {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	l = d + t
	n = g & 65535
	o = n << 3
	C = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	ab = *(*float64)(unsafe.Add(a, uint32(l+o+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ab
h:
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	Fn779(m, b+208, b+112)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if w != 7 {
		goto c
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(ac) != 0 {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
i:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto j
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto d
	}
	if i&2147483519 == 67 {
		goto d
	}
	ad = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ad) != 0) != 0 {
		j = h
		goto k
	}
d:
	j = b
k:
	W = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
l:
	m.G0 = b + 224
	return
e:
	e = base.I32_trunc_sat_f64_u(aa)
	goto f
b:
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	Fn1525(m, b+144, b+128, 98544, 1293416)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto h
	}
a:
	return
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	Fn783(m, b+176, b, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	Fn2612(m, b+160, b+80, 98392, 1293488)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	Fn1682(m, b+192, b+64, b+48, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto i
j:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto l
}
func Fn848(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, c, k, l, n, o, p, q, r, s int32
	var t, u, v, w float64
	var d, x, y, z, A, B, e, C, D, E, F, G, f, H, I, J int64
	var K, L, g, N, O, P, Q, R, h int64
	i = m.G0
	b = i - 336
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = t
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	x = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	Fn1041(m, b+320, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn1229(m, b+288, b+160, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = u
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+704)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	Fn1041(m, b+272, b+128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	Fn1229(m, b+288, b+112, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+712))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = v
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+720)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	H = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	Fn1041(m, b+240, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn1229(m, b+288, b+64, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+728))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = w
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+736)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	Fn1041(m, b+208, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn1229(m, b+288, b+16, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 336
		return
	}
a:
	return
}
func Fn894(m *base.Module, l0 float64) float64 {
	s := m.M
	var r, g, k, l int32
	var a, e int64
	var f, n, o, b, p, h, i, q, j, c, d float64
	r = m.G0
	g = r - 16
	m.G0 = g
	a = base.I64_reinterpret_f64(l0)
	if 4601133429810003968 <= a {
		goto d
	}
	if a != -4616189618054758400 {
		goto e
	}
	d = base.F64_div(l0, float64(0))
a:
	m.G0 = g + 16
	return d
b:
	i = base.F64_div(b, base.F64_add(b, float64(2)))
	q = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	j = base.F64_mul(i, i)
	c = base.F64_mul(j, j)
	d = base.F64_add(base.F64_mul(h, float64(0.6931471803691238)), base.F64_add(b, base.F64_sub(base.F64_add(base.F64_add(p, base.F64_mul(h, float64(1.9082149292705877e-10))), base.F64_mul(i, base.F64_add(q, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(j, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735))))))), q)))
	goto a
c:
	f = base.F64_add(l0, float64(1))
	e = base.I64_reinterpret_f64(f)
	l = base.I32_wrap_i64(int64(uint64(e)>>32)) + 614242
	if 4847738649376194560 <= uint64(e) {
		o = float64(0)
		goto f
	}
	if 4613551468752928767 < uint64(e) {
		goto g
	}
	n = base.F64_sub(l0, base.F64_add(f, float64(-1)))
h:
	o = base.F64_div(n, f)
f:
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(l&1048575+1072079006)<<32|e&4294967295), float64(-1))
	p = o
	h = base.F64_convert_i32_s(int32(uint32(l)>>20) + -1023)
	goto b
e:
	if uint64(a) < 13830554455654793216 {
		goto i
	}
	d = base.F64_div(base.F64_sub(l0, l0), float64(0))
	goto a
d:
	if 9218868437227405311 < uint64(a) {
		d = l0
		goto a
	}
	goto c
i:
	k = base.I32_wrap_i64(int64(uint64(a) >> 32))
	if 2034237439 < uint32(k<<1) {
		goto j
	}
	if k&2146435072 != 0 {
		d = l0
		goto a
	}
	*(*float32)(unsafe.Add(s, uint32(g)+12)) = base.F32_demote_f64(l0)
	d = l0
	goto a
j:
	if 13822319959671308288 <= uint64(a) {
		goto c
	}
	b = l0
	p = float64(0)
	h = float64(0)
	goto b
g:
	n = base.F64_add(base.F64_sub(l0, f), float64(1))
	goto h
}
func Fn899(m *base.Module, l0 float64) float64 {
	j := m.M
	var s, g, c, e, k int32
	var h int64
	var l, n, d, a, i, b, o, p, t, u, q, r, f float64
	s = m.G0
	g = s - 16
	m.G0 = g
	h = base.I64_reinterpret_f64(l0)
	c = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if uint32(c) < 1141899264 {
		goto c
	}
	if -1 < h {
		goto d
	}
	l = float64(-1.5707963267948966)
e:
	if base.F64_ne(l0, l0) != 0 {
		goto f
	}
	n = l
g:
	f = n
a:
	m.G0 = g + 16
	return f
c:
	if 1071382527 < uint32(c) {
		goto h
	}
	if uint32(c) < 1044381696 {
		goto i
	}
	a = l0
	e = 0
b:
	i = base.F64_mul(a, a)
	b = base.F64_mul(i, i)
	o = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	p = base.F64_mul(i, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(c) <= 1071382527 {
		goto j
	}
	k = e << 3
	t = *(*float64)(unsafe.Add(j, uint32(k)+uint32(_consts[34])))
	u = *(*float64)(unsafe.Add(j, uint32(k)+uint32(_consts[35])))
	q = base.F64_sub(t, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(o, p)), u), a))
	if -1 < h {
		goto k
	}
	r = base.F64_neg(q)
l:
	f = r
	goto a
d:
	l = float64(1.5707963267948966)
	goto e
f:
	n = l0
	goto g
h:
	d = base.F64_abs(l0)
	if uint32(c) < 1072889856 {
		goto m
	}
	if 1073971200 <= uint32(c) {
		goto n
	}
	a = base.F64_div(base.F64_add(d, float64(-1.5)), base.F64_add(base.F64_mul(d, float64(1.5)), float64(1)))
	e = 2
	goto b
i:
	if 1048575 < uint32(c) {
		f = l0
		goto a
	}
	*(*float32)(unsafe.Add(j, uint32(g)+12)) = base.F32_demote_f64(l0)
	f = l0
	goto a
o:
	a = base.F64_div(base.F64_add(base.F64_add(d, d), float64(-1)), base.F64_add(d, float64(2)))
	e = 0
	goto b
n:
	a = base.F64_div(float64(-1), d)
	e = 3
	goto b
m:
	if uint32(c) < 1072037888 {
		goto o
	}
	a = base.F64_div(base.F64_add(d, float64(-1)), base.F64_add(d, float64(1)))
	e = 1
	goto b
j:
	f = base.F64_sub(a, base.F64_mul(a, base.F64_add(o, p)))
	goto a
k:
	r = q
	goto l
}
func Fn929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, l, n, o, p, q, r, s, t, e, u, v, w, x, y int64
	var z, A, B, C, D, f, g int64
	var E, b, F, G, H, I, J, K, L, h, N, i, O int32
	var j, k, P, Q, R float64
	_ = K
	c = 0
	E = m.G0
	b = E - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	d = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if d != 5 {
		goto e
	}
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn1090(m, l0, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 208
	return
e:
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn921(m, b+192, b+144, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(e+-1) {
		goto f
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+192))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto c
	}
d:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	Fn1121(m, b+176, b+64, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	*(*int64)(unsafe.Add(a, _consts[38])) = 6
	P = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, _consts[39])) = P
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = L + base.I32_trunc_sat_f64_u(Q)
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[40])) = N
	if d == 195 {
		goto g
	}
	i = 5
h:
	*(*int32)(unsafe.Add(a, _consts[41])) = i
	*(*float64)(unsafe.Add(a, _consts[42])) = base.F64_convert_i32_u(h + 4)
	R = *(*float64)(unsafe.Add(a, _consts[43]))
	m.Host.Op(m, base.I32_trunc_sat_f64_u(R), int32(2))
	a = m.M
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	Fn916(m, l0, b+32)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto b
	}
a:
	return
c:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn922(m, l0, b+96, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
f:
	if e == 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	H = Fn2487(m, b+112)
	a = m.M
	if H == 0 {
		goto d
	}
	goto c
g:
	i = 4
	goto h
}
func Fn941(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, I, b, j, n, o, k, e, J, K, L, N, c, O, p, P int32
	var q, Q, r, R, s, S, t, u, T, U, v, V, W, X, w, x int32
	var l, f, Y, Z, aa, ab, g, ac, ad, h, y, z, A, i, ae, af int32
	var B, ag, ah, ai, aj, ak, al, am, an int32
	var d, C, ao, ap, D, aq, ar, as, at, au, E, F, G, av, aw, ax int64
	var ay, az, aA, aB, aC, aD int64
	var aE, aF float64
	H = 0
	d = 0
	I = m.G0
	b = I - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[9]))))
	k = n * 12
	e = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	J = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11])))
	if uint32(J) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10]))) = e + o
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	L = 37
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(e)>>4)))) = uint8(L)
	c = e
d:
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(O+c))) = H
	p = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	q = P + c + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(p)
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Q+c)+4)) = 1
	r = j + c
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = aE
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto b
	}
	R = 0
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	if s == R {
		goto b
	}
	if uint32(c) < uint32(s) {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	t = int32(uint32(c) >> 5)
	u = S + t&134217472 + t&224
	ao = *(*int64)(unsafe.Add(a, uint32(u)))
	ap = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if ao&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ap^-1) == 0 {
		goto b
	}
e:
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(c)>>9)))) = uint8(U)
b:
	v = *(*int32)(unsafe.Add(a, _consts[44]))
	V = Fn2579(m, v+42, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 2
	w = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[9]))))
	l = w * 12
	f = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11])))
	if uint32(Y) <= uint32(f) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10]))) = f + x
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	aa = 7
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(f)>>4)))) = uint8(aa)
	g = f
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	h = ad + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	y = g + 16
	z = 2147483647
	if uint32(y) < uint32(z) {
		goto h
	}
	A = z
i:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	aF = *(*float64)(unsafe.Add(a, uint32(l0)))
	i = j + base.I32_trunc_sat_f64_u(aF)
	ae = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = base.F64_convert_i32_u(V)
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(af)
	B = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	if B != 0 {
		goto j
	}
	ag = Fn2581(m, 64904)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(ag)
	aq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	Fn1456(m, b+160, b+128, 1050336, b+112)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
k:
	at = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	Fn1041(m, b+208, b+96)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn2579(m, v+43, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(ak)
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	av = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	Fn1171(m, b+160, b+80, b+64, b+48)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn1522(m, b+160, b+32, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.G0 = b + 224
	return
c:
	N = Fn2503(m, o, 37)
	a = m.M
	c = N
	goto d
a:
	return
f:
	ab = Fn2503(m, x, 7)
	a = m.M
	g = ab
	goto g
h:
	A = y
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(B)
	goto k
}
func Fn954(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, Q, R, r, S, T, U, V, W, s, d, t, u, v, w, X int64
	var Y, Z, aa, ab, ac, ad, ae, x, y, z, af, ag, ah int64
	var ai, b, aj, ak, al, A, B, n, h, am, an, ao, ap, e, aq, C int32
	var i, D, ar, f, o, as, c, E, at, F, p, au, av, aw, ax, ay int32
	var az, aA, aB, G, aC, H, I, q, j, aD, aE, aF, aG, k, aH, aI int32
	var l, J, K, L, aJ, aK, aL int32
	var N, aM, aN, O, P float64
	g = 0
	ai = m.G0
	b = ai - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	Q = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	Fn2612(m, b+288, b+176, 65216, 1051920)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[9]))))
	n = A * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	if uint32(am) <= uint32(h) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10]))) = h + B
	an = *(*int32)(unsafe.Add(a, _consts[12]))
	ao = 72
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(h)>>4)))) = uint8(ao)
	e = h
f:
	aq = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	i = C + e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	D = e + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	base.MemoryFill(m, C+D, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(al+e))) = 0
	N = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = N
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn1085(m, b+224, b+160, b+144)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	f = b + 208
	o = b + 128
	as = m.G0
	c = as - 48
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E == 6 {
		goto g
	}
	if E != 33 {
		goto h
	}
	at = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, uint32(o)))
	p = F + base.I32_trunc_sat_f64_u(aM)
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if au == at {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if av != 0 {
		goto j
	}
i:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
b:
	u = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	Fn1221(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	w = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(w+-1) {
		goto k
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+208))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) != 1 {
		goto c
	}
l:
	G = b + 272
	aC = 4
	H = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[9]))))
	q = H * 12
	j = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11])))
	if uint32(aD) <= uint32(j) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10]))) = j + I
	aE = *(*int32)(unsafe.Add(a, _consts[12]))
	aF = 7
	*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(j)>>4)))) = uint8(aF)
	k = j
n:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_convert_i32_u(k)
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aI + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(aC)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aH)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	J = k + 16
	K = 2147483647
	if uint32(J) < uint32(K) {
		goto o
	}
	L = K
p:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	Z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn2612(m, b+256, b+96, 328, 1051992)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	Fn1148(m, b+224, b+80, b+64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = N
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	ah = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	Fn2446(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		m.G0 = b + 304
		return
	}
a:
	return
e:
	ap = Fn2503(m, B, 72)
	a = m.M
	e = ap
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*float64)(unsafe.Add(a, uint32(o)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+base.I32_trunc_sat_f64_u(aN))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[51]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(az)>>4) & 1)
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
j:
	aw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = *(*int64)(unsafe.Add(a, uint32(F+aw)))
	if d == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn2482(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
c:
	Fn2501(m, 42, 65232)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if w == 0 {
		goto c
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	aA = Fn2487(m, b+112)
	a = m.M
	if aA != 0 {
		goto l
	}
	goto c
m:
	aG = Fn2503(m, I, 7)
	a = m.M
	k = aG
	goto n
o:
	L = J
	goto p
}
func Fn958(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, I, b, l, n, o, f, p, q, r, J, K, s, g, h, c int32
	var t, L, N, u, O, v, P, w, x, y, d, Q, R, S, T, z int32
	var U, V, W, X, A, B, i, C, D, Y, j, Z, aa, ab int32
	var E, e, ac, ad, ae, af, F, G, ag, ah, ai, aj, ak, H int64
	_, _, _, _ = K, L, S, U
	k = 0
	I = m.G0
	b = I - 128
	m.G0 = b
	l = -1
	n = k
	o = k
e:
	if l == 1 {
		y = n
		d = o
		goto a
	}
	f = 0
	p = *(*int32)(unsafe.Add(a, _consts[52]))
	q = p + 1
	*(*int32)(unsafe.Add(a, _consts[52])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	r = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	J = *(*int32)(unsafe.Add(a, _consts[54]))
	if p < J {
		v = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	K = 0
	s = *(*int32)(unsafe.Add(a, _consts[52]))
	g = *(*int32)(unsafe.Add(a, _consts[54]))
	if s <= g {
		t = g
		goto f
	}
	h = g
g:
	if h != 0 {
		goto h
	}
	c = 8
i:
	if c < s {
		h = c
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = c
	t = c
f:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[55]))
	u = Fn906(m, N, t*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[55])) = u
	if u != 0 {
		goto j
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ab != 2 {
		goto m
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
n:
	m.G0 = b + 128
	return
c:
	X = int32(m.ExcTag)
	ai = int64(m.ExcVals[0])
	m.ExcPending = 0
	if X == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
a:
	if y != 0 {
		goto q
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1693(m, b+88, b+32, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[52]))
	z = R
r:
	U = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = d
	*(*int32)(unsafe.Add(a, _consts[52])) = z + -1
	V = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if V != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	ag = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	Fn2499(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	goto k
b:
	P = *(*int32)(unsafe.Add(a, _consts[55]))
	w = P + v*164 + -164
	x = b + 52
	if x == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	y = 0
	d = r
	goto a
j:
	O = *(*int32)(unsafe.Add(a, _consts[52]))
	v = O
	goto b
h:
	c = h << 1
	goto i
s:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[52]))
	F = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	z = T
	goto r
o:
	A = int32(ai)
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	C = b + 52
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if D == 0 {
		goto d
	}
	if C == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if Y == C {
		goto t
	}
	j = 0
u:
	if j != 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(b)+124))
		l = j
		n = B
		o = Z
		goto e
	}
	Fn20(m, i, B)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	j = D
	goto u
m:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto n
}
func Fn982(m *base.Module, l0 int32, l1 int32) {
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
	Fn2501(m, 42, 2536)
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
	Fn1127(m, b+128, b+32, b+16)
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
	Fn1408(m, l0, b+96, b+80)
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
	C = Fn2607(m, b+64, b+48)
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
	Fn982(m, l0, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, f, g, j, k, h, d, w, x, y, z, c, A, l int32
	var e, n, B, C, D, E, i, o, F, G, H, I int32
	var J, K, p, q, L, N float64
	var O, P, Q, R, r, S, T, s, t, U, V, W, X, Y, Z int64
	u = m.G0
	b = u - 160
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f&-129 == 67 {
		goto c
	}
	if f < 6 {
		goto c
	}
	J = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(J) == 0) != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if g&-129 == 67 {
		goto d
	}
	if g < 6 {
		goto d
	}
	K = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(K) == 0) != 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[9]))))
	h = j * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	w = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	if uint32(w) <= uint32(d) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = d + k
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	y = 72
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(d)>>4)))) = uint8(y)
	c = d
h:
	A = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	e = l + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	n = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	base.MemoryFill(m, l+n, int32(0), int32(32))
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Fn2586(m, b+144, c, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn2586(m, b+144, c, b+80)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 33
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(r+-1) {
		goto i
	}
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto e
	}
b:
	m.G0 = b + 160
	return
d:
	Fn2501(m, 42, 7192)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2501(m, 42, 7136)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 7096)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	z = Fn2503(m, k, 72)
	a = m.M
	c = z
	goto h
a:
	return
e:
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(L) == 57632 {
		goto b
	}
	s = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn1139(m, b+144, b+48, b+32, 132808088)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if i&-129 == 67 {
		goto b
	}
	if i < 6 {
		goto b
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+144))
	o = 0
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(N) != o) == o {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn1148(m, b+112, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	if r == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	D = Fn2487(m, b+64)
	a = m.M
	if D == 0 {
		goto b
	}
	goto e
	goto e
}
func Fn1004(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, c, d, y, z, A, B, e, f, g int64
	var C, D, E, F, G, H, h, i, I, J, K, L, N, O, P int64
	j = m.G0
	b = j - 224
	m.G0 = b
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r&4294967167 != 67 {
		goto b
	}
	s = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if s != 1 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if t&4294967167 != 67 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
e:
	c = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	d = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	Fn2587(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 224
	return
c:
	Fn2501(m, 42, 56632)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	g = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	Fn1127(m, b+160, b+128, b+112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	i = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	Fn1127(m, b+176, b+96, b+80)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if o == 5 {
		goto c
	}
	K = int64(*(*uint32)(unsafe.Add(a, uint32(b)+184)))
	if K == 5 {
		goto c
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Fn2604(m, l0, b+64, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
d:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn982(m, b+208, b+32)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto e
	}
a:
	return
}
func Fn1015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var v, d, w, x, g, y, h, i, z, A, j, k, l, b, B, c int32
	var n, o, C, D, e, f int32
	var E, p, q, r float64
	var s, t, F, G, H, I, J, K, L, N, u int64
	_, _ = z, A
	v = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(E))+23)))
	if w == v {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = 2
d:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	return
c:
	p = *(*float64)(unsafe.Add(a, _consts[58]))
	if base.F64_ne(p, float64(0)) != 0 {
		r = p
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	g = Fn2481(m, x, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 195
	h = 2147483647
	if uint32(g) < uint32(h) {
		goto g
	}
	i = h
h:
	q = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, _consts[58])) = q
	r = q
e:
	z = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = 1
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, _consts[60])) = s
	A = 8
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, _consts[61])) = t
	*(*int64)(unsafe.Add(a, _consts[62])) = s
	*(*int64)(unsafe.Add(a, _consts[63])) = t
	j = base.I32_trunc_sat_f64_u(r)
	k = 2147483647
	if uint32(j) < uint32(k) {
		goto i
	}
	l = k
j:
	b = d + l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	if 0 < l5 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -1
a:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = -1
l:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -1
m:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = -1
n:
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = -1
o:
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = -1
p:
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = -1
q:
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -1
	n = -1
	e = n
	f = n
b:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	goto d
f:
	return
g:
	i = g
	goto h
i:
	l = j
	goto j
r:
	N = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = N
	o = -1
	if uint32(l5) < 9 {
		e = o
		f = o
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+68))
	D = *(*int32)(unsafe.Add(a, uint32(c)+64))
	e = D
	f = C
	goto b
s:
	L = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = L
	if l5 != 7 {
		goto r
	}
	goto q
t:
	K = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = K
	if 6 < uint32(l5) {
		goto s
	}
	goto p
u:
	J = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = J
	if l5 != 5 {
		goto t
	}
	goto o
v:
	I = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = I
	if 4 < uint32(l5) {
		goto u
	}
	goto n
w:
	H = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = H
	if l5 != 3 {
		goto v
	}
	goto m
x:
	G = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = G
	if 2 < uint32(l5) {
		goto w
	}
	goto l
k:
	B = *(*int32)(unsafe.Add(a, _consts[64]))
	c = d + B
	F = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = F
	if l5 != 1 {
		goto x
	}
	goto a
	goto a
}
func Fn1063(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, b, z, Y, Z, aa, ab, n, e, f, A, B, ac, C, D, o int32
	var i, ad, ae, af, ag, g, E, F, p, q, j, k, l, ah, G, ai int32
	var H, aj, ak, r, s, I, t, u, J, al, K, L, v, N, am, O int32
	var P, an, ao, ap int32
	var aq, ar, as, c, Q, w, R, S, at, au, h, x, T, U, d, V float64
	var W, y float64
	var av, aw, ax, ay, az, aA, aB, aC, aD int64
	X = m.G0
	b = X - 48
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch z {
	case 0:
		goto i
	case 1, 2, 3, 4, 5, 6:
		goto d
	case 7:
		goto j
	default:
	}
	if z == 67 {
		goto e
	}
d:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if av&4294967167 != 67 {
		goto k
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
l:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aB
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab != 195 {
		goto e
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(ar)
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+n)))
	A = f << 1
	B = A + 6
	if uint32(B) < 8193 {
		goto m
	}
	ac = Fn2503(m, B, 67)
	a = m.M
	g = ac
f:
	*(*int32)(unsafe.Add(a, uint32(e+g))) = f
	if f == 0 {
		goto g
	}
	E = f & 3
	if uint32(f) < 4 {
		s = 0
		goto n
	}
	F = 0
	p = g
	q = n
o:
	j = e + p
	k = 4
	l = e + q
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l+k))))
	*(*uint16)(unsafe.Add(a, uint32(j+k))) = uint16(ah)
	G = 6
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	*(*uint16)(unsafe.Add(a, uint32(j+G))) = uint16(ai)
	H = 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l+G))))
	*(*uint16)(unsafe.Add(a, uint32(j+H))) = uint16(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	*(*uint16)(unsafe.Add(a, uint32(j+10))) = uint16(ak)
	r = F + k
	if f&-4 != r {
		F = r
		p = p + H
		q = q + k
		goto o
	}
	if E == 0 {
		goto g
	}
	s = r
n:
	I = 4
	t = s + n + e + I
	u = g + s<<1 + e + I
	J = E
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(al)
	K = J + -1
	if K != 0 {
		t = t + 1
		u = u + 2
		J = K
		goto p
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(g)
e:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = base.I32_trunc_sat_f64_u(as)
	N = *(*int32)(unsafe.Add(a, uint32(L+v)))
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am != 1 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	if base.F64_lt(c, base.F64_convert_i32_s(N)) == 0 {
		goto b
	}
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
r:
	S = base.F64_convert_i32_s(P)
	W = base.F64_add(base.F64_add(S, S), base.F64_convert_i32_u(v))
s:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(W))+4)))
	y = base.F64_convert_i32_u(ap)
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 48
	return
j:
	aq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aq) != 0 {
		goto d
	}
	Fn2501(m, 42, 30512)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2501(m, 42, 30512)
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
k:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	Fn982(m, b+32, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto l
m:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A+13)>>3))+uint32(_consts[67]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[9]))))
	o = C * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	ad = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	if !(uint32(ad) <= uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10]))) = i + D
		ae = *(*int32)(unsafe.Add(a, _consts[12]))
		af = 67
		*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(i)>>4)))) = uint8(af)
		g = i
		goto f
	}
	ag = Fn2503(m, D, 67)
	a = m.M
	g = ag
	goto f
b:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an != 1 {
		goto t
	}
	at = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = at
u:
	x = float64(0)
	if base.F64_gt(h, x)|base.F64_lt(h, x) != 1 {
		d = x
		goto c
	}
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto v
	}
	d = h
c:
	V = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(d, float64(0)) != 0 {
		y = V
		goto h
	}
	if base.F64_ge(d, base.F64_convert_i32_s(N)) != 0 {
		y = V
		goto h
	}
	W = base.F64_add(base.F64_add(d, d), base.F64_convert_i32_u(v))
	goto s
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		O = 0
		goto w
	}
	Q = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Q)), c)
	if base.F64_lt(w, float64(0)) != 0 {
		goto x
	}
	R = w
y:
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
w:
	P = O
	goto r
x:
	R = base.F64_add(w, Q)
	goto y
t:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn989(m, b+32, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+32))
	h = au
	goto u
v:
	T = float64(0)
	U = base.F64_trunc(h)
	if base.F64_eq(U, T) != 0 {
		d = T
		goto c
	}
	d = U
	goto c
}
func Fn1079(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, T, b, v, k, o, p, w, q, f, U, V, W, x, X, y int32
	var l, Y, c, z, Z, r, A, B, s, C, D, aa, ab, ac, d, E int32
	var F int32
	var ad, G, g, h, H, I, i, J, ae, K, L, n, N, t float64
	var e, O, P, af, ag, ah, ai, aj, u, ak, Q, j, al, am, an, R int64
	_ = Z
	S = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = v + base.I32_trunc_sat_f64_u(ad)
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1 <= o {
		goto i
	}
	t = math.Float64frombits(uint64(0xfff0000000000000))
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 64
	return
i:
	p = S
	G = math.Float64frombits(uint64(0xfff0000000000000))
	w = 0
j:
	q = v + p<<3
	f = p
	g = G
k:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(U) <= uint32(f) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(V) <= uint32(f) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int64)(unsafe.Add(a, uint32(q+W)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	af = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	if base.I32_wrap_i64(P) != 1 {
		goto m
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
n:
	h = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = h
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	ak = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	y = 32
	l = b + y
	Y = m.G0
	c = Y - y
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if Q == u {
		goto o
	}
	H = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(l))) = H
	if Q != 1 {
		goto q
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)))
	j = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	al = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	z = Fn2607(m, c+16, c)
	a = m.M
	if z != 2 {
		d = z
		goto a
	}
	Z = base.B2i32(base.I32_wrap_i64(j) == 2)
	if base.I32_wrap_i64(j) == 2 {
		goto r
	}
	i = I
s:
	if base.I32_wrap_i64(j) == 2 {
		goto t
	}
	R = j
u:
	r = base.I32_wrap_i64(R)
	A = r & -129
	if A != 67 {
		goto e
	}
	if r != 1 {
		goto e
	}
	if base.F64_eq(i, float64(0)) != 0 {
		goto v
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	if d != 0 {
		goto w
	}
	J = float64(1)
x:
	*(*float64)(unsafe.Add(a, uint32(l))) = J
q:
	m.G0 = c + 32
	ae = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_ne(ae, float64(0)) != 0 {
		goto y
	}
	if base.F64_gt(h, g) != 0 {
		n = h
		goto f
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto g
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	K = float64(1)
	L = base.F64_div(K, h)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = L
	if base.F64_gt(L, base.F64_div(K, g)) != 0 {
		n = h
		goto f
	}
g:
	n = g
f:
	E = f + 1
	if o != E {
		q = q + 8
		f = E
		g = n
		goto k
	}
	if w&1 != 0 {
		goto z
	}
	N = n
A:
	t = N
	goto d
B:
	t = math.Float64frombits(uint64(0x7ff8000000000000))
	goto d
y:
	F = 1
	if base.B2i32(o+-1 == f) == 0 {
		p = f + F
		G = g
		w = F
		goto j
	}
	goto B
b:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	goto c
l:
	if e&4398046511104 != 0 {
		x = b + 32
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
m:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	Fn989(m, b+32, b+16)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto n
	}
	return
o:
	H = float64(1)
	goto p
r:
	i = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(I))
	goto s
h:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+D)))
	d = base.B2i32(ac == aa)
	goto a
e:
	s = 0
	if r != 1 {
		d = s
		goto a
	}
	if A != 67 {
		d = s
		goto a
	}
	if base.F64_ne(i, float64(0)) != 0 {
		d = s
		goto a
	}
	C = base.I32_trunc_sat_f64_u(i)
	if C != 0 {
		D = C
		goto h
	}
	d = 1
	goto a
t:
	R = 1
	goto u
v:
	B = base.I32_trunc_sat_f64_u(i)
	if B != 0 {
		D = B
		goto h
	}
	d = 1
	goto a
w:
	J = float64(0)
	goto x
z:
	N = math.Float64frombits(uint64(0x7ff8000000000000))
	goto A
}
func Fn1080(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, T, b, v, k, o, p, w, q, f, U, V, W, x, X, y int32
	var l, Y, c, z, Z, r, A, B, s, C, D, aa, ab, ac, d, E int32
	var F int32
	var ad, G, g, h, H, I, i, J, ae, K, L, n, N, t float64
	var e, O, P, af, ag, ah, ai, aj, u, ak, Q, j, al, am, an, R int64
	_ = Z
	S = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = v + base.I32_trunc_sat_f64_u(ad)
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1 <= o {
		goto i
	}
	t = math.Float64frombits(uint64(0x7ff0000000000000))
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 64
	return
i:
	p = S
	G = math.Float64frombits(uint64(0x7ff0000000000000))
	w = 0
j:
	q = v + p<<3
	f = p
	g = G
k:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(U) <= uint32(f) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(V) <= uint32(f) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int64)(unsafe.Add(a, uint32(q+W)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	af = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	if base.I32_wrap_i64(P) != 1 {
		goto m
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
n:
	h = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = h
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	ak = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	y = 32
	l = b + y
	Y = m.G0
	c = Y - y
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if Q == u {
		goto o
	}
	H = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(l))) = H
	if Q != 1 {
		goto q
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)))
	j = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	al = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	z = Fn2607(m, c+16, c)
	a = m.M
	if z != 2 {
		d = z
		goto a
	}
	Z = base.B2i32(base.I32_wrap_i64(j) == 2)
	if base.I32_wrap_i64(j) == 2 {
		goto r
	}
	i = I
s:
	if base.I32_wrap_i64(j) == 2 {
		goto t
	}
	R = j
u:
	r = base.I32_wrap_i64(R)
	A = r & -129
	if A != 67 {
		goto e
	}
	if r != 1 {
		goto e
	}
	if base.F64_eq(i, float64(0)) != 0 {
		goto v
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	if d != 0 {
		goto w
	}
	J = float64(1)
x:
	*(*float64)(unsafe.Add(a, uint32(l))) = J
q:
	m.G0 = c + 32
	ae = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_ne(ae, float64(0)) != 0 {
		goto y
	}
	if base.F64_lt(h, g) != 0 {
		n = h
		goto f
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto g
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	K = float64(1)
	L = base.F64_div(K, h)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = L
	if base.F64_lt(L, base.F64_div(K, g)) != 0 {
		n = h
		goto f
	}
g:
	n = g
f:
	E = f + 1
	if o != E {
		q = q + 8
		f = E
		g = n
		goto k
	}
	if w&1 != 0 {
		goto z
	}
	N = n
A:
	t = N
	goto d
B:
	t = math.Float64frombits(uint64(0x7ff8000000000000))
	goto d
y:
	F = 1
	if base.B2i32(o+-1 == f) == 0 {
		p = f + F
		G = g
		w = F
		goto j
	}
	goto B
b:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	goto c
l:
	if e&4398046511104 != 0 {
		x = b + 32
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
m:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	Fn989(m, b+32, b+16)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto n
	}
	return
o:
	H = float64(1)
	goto p
r:
	i = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(I))
	goto s
h:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+D)))
	d = base.B2i32(ac == aa)
	goto a
e:
	s = 0
	if r != 1 {
		d = s
		goto a
	}
	if A != 67 {
		d = s
		goto a
	}
	if base.F64_ne(i, float64(0)) != 0 {
		d = s
		goto a
	}
	C = base.I32_trunc_sat_f64_u(i)
	if C != 0 {
		D = C
		goto h
	}
	d = 1
	goto a
t:
	R = 1
	goto u
v:
	B = base.I32_trunc_sat_f64_u(i)
	if B != 0 {
		D = B
		goto h
	}
	d = 1
	goto a
w:
	J = float64(0)
	goto x
z:
	N = math.Float64frombits(uint64(0x7ff8000000000000))
	goto A
}
func Fn1082(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, s, t, Z, aa, ab, u, ac, l, g, ad, c, v, ae, n int32
	var w, x, o, y, z, af, ag, ah, d, ai, e, A, aj, p, B, C int32
	var q, D, E, ak, al, am, f int32
	var F, G, r, an, H, ao, I, J, K, L, h, N, ap, O, P, i float64
	var Q float64
	var R, S, aq, ar, as, at, T, au, av, aw, ax, ay, az, aA, U, j int64
	var aB, aC, aD, V, aE, aF, W, k, aG, aH, aI, X int64
	_, _ = ae, aj
	Y = m.G0
	b = Y - 112
	m.G0 = b
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	G = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S != 1 {
		goto m
	}
	if R != 1 {
		goto c
	}
	if base.F64_ne(F, G) != 0 {
		goto c
	}
e:
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if T != 1 {
		goto n
	}
	if base.F64_eq(r, float64(0)) != 0 {
		H = r
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
d:
	m.G0 = b + 112
	return
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac != 1 {
		goto h
	}
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	l = b + 96
	g = b + 16
	ad = m.G0
	c = ad - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	U = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
	if U == 1 {
		goto o
	}
	K = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(l))) = K
	if U != 1 {
		goto q
	}
	L = *(*float64)(unsafe.Add(a, uint32(g)))
	j = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	aB = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aD
	v = Fn2607(m, c+16, c)
	a = m.M
	if v != 2 {
		d = v
		goto a
	}
	ae = base.B2i32(base.I32_wrap_i64(j) == 2)
	if base.I32_wrap_i64(j) == 2 {
		goto r
	}
	h = L
s:
	if base.I32_wrap_i64(j) == 2 {
		goto t
	}
	V = j
u:
	n = base.I32_wrap_i64(V)
	w = n & -129
	if w != 67 {
		goto i
	}
	if n != 1 {
		goto i
	}
	if base.F64_eq(h, float64(0)) != 0 {
		goto v
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	if d != 0 {
		goto w
	}
	N = float64(1)
x:
	*(*float64)(unsafe.Add(a, uint32(l))) = N
q:
	m.G0 = c + 32
	ap = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_eq(ap, float64(0)) != 0 {
		goto h
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	ai = m.G0
	e = ai - 32
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	W = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if W == 1 {
		goto y
	}
	O = float64(0)
z:
	*(*float64)(unsafe.Add(a, uint32(l0))) = O
	if W != 1 {
		goto A
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)))
	k = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = k
	aG = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aI
	A = Fn2607(m, e+16, e)
	a = m.M
	if A != 2 {
		f = A
		goto b
	}
	aj = base.B2i32(base.I32_wrap_i64(k) == 2)
	if base.I32_wrap_i64(k) == 2 {
		goto B
	}
	i = P
C:
	if base.I32_wrap_i64(k) == 2 {
		goto D
	}
	X = k
E:
	p = base.I32_wrap_i64(X)
	B = p & -129
	if B != 67 {
		goto j
	}
	if p != 1 {
		goto j
	}
	if base.F64_eq(i, float64(0)) != 0 {
		goto F
	}
	f = 0
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if f != 0 {
		goto G
	}
	Q = float64(1)
H:
	*(*float64)(unsafe.Add(a, uint32(l0))) = Q
A:
	m.G0 = e + 32
	goto d
m:
	s = base.I32_wrap_i64(R)
	t = base.I32_wrap_i64(S)
	if t&-129 != 67 {
		goto I
	}
	if s&-129 == 67 {
		goto J
	}
I:
	if t != s {
		goto c
	}
	if base.I32_trunc_sat_f64_u(F) == base.I32_trunc_sat_f64_u(G) {
		goto e
	}
	goto c
J:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	Z = Fn2594(m, b+80, b+64)
	a = m.M
	if Z == 0 {
		goto c
	}
	goto e
f:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aw == 1 {
		u = l2
		goto K
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn1001(m, b+96, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto L
	}
	u = b + 96
K:
	ao = *(*float64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	I = float64(1)
	if base.F64_eq(base.F64_div(float64(1), H), base.F64_div(I, ao)) != 0 {
		goto M
	}
	J = float64(0)
N:
	*(*float64)(unsafe.Add(a, uint32(l0))) = J
	goto d
n:
	if base.I32_wrap_i64(T) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		goto g
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	Fn1001(m, b+96, b+48)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		an = *(*float64)(unsafe.Add(a, uint32(b)+96))
		H = an
		goto f
	}
L:
	return
M:
	J = I
	goto N
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
o:
	K = float64(1)
	goto p
r:
	h = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(L))
	goto s
k:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+z)))
	d = base.B2i32(ah == af)
	goto a
i:
	o = 0
	if n != 1 {
		d = o
		goto a
	}
	if w != 67 {
		d = o
		goto a
	}
	if base.F64_ne(h, float64(0)) != 0 {
		d = o
		goto a
	}
	y = base.I32_trunc_sat_f64_u(h)
	if y != 0 {
		z = y
		goto k
	}
	d = 1
	goto a
t:
	V = 1
	goto u
v:
	x = base.I32_trunc_sat_f64_u(h)
	if x != 0 {
		z = x
		goto k
	}
	d = 1
	goto a
w:
	N = float64(0)
	goto x
y:
	O = float64(1)
	goto z
B:
	i = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(P))
	goto C
l:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*int32)(unsafe.Add(a, uint32(al+E)))
	f = base.B2i32(am == ak)
	goto b
j:
	q = 0
	if p != 1 {
		f = q
		goto b
	}
	if B != 67 {
		f = q
		goto b
	}
	if base.F64_ne(i, float64(0)) != 0 {
		f = q
		goto b
	}
	D = base.I32_trunc_sat_f64_u(i)
	if D != 0 {
		E = D
		goto l
	}
	f = 1
	goto b
D:
	X = 1
	goto E
F:
	C = base.I32_trunc_sat_f64_u(i)
	if C != 0 {
		E = C
		goto l
	}
	f = 1
	goto b
G:
	Q = float64(0)
	goto H
}
func Fn1087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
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
func Fn1105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+n)))
	x = e << 1
	y = x + 6
	if uint32(y) < 8193 {
		goto l
	}
	V = Fn2503(m, y, 67)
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
	Fn1418(m, b+80, b+48)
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
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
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
	ak = Fn1096(m, b+16, b, g)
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
	Fn2501(m, 42, 38296)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2501(m, 42, 38296)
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
	Fn982(m, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto k
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+13)>>3))+uint32(_consts[67]))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[9]))))
	o = z * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	if !(uint32(W) <= uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10]))) = i + A
		X = *(*int32)(unsafe.Add(a, _consts[12]))
		Y = 67
		*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(i)>>4)))) = uint8(Y)
		f = i
		goto e
	}
	Z = Fn2503(m, A, 67)
	a = m.M
	f = Z
	goto e
q:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	Fn989(m, b+80, b+32)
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
func Fn1106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+n)))
	x = e << 1
	y = x + 6
	if uint32(y) < 8193 {
		goto l
	}
	T = Fn2503(m, y, 67)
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
	af = *(*int32)(unsafe.Add(a, _consts[0]))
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
	ai = Fn1096(m, b+16, b, g)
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
	Fn2501(m, 42, 31856)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2501(m, 42, 31856)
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
	Fn982(m, b+80, b+64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto k
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+13)>>3))+uint32(_consts[67]))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[9]))))
	o = z * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	if !(uint32(U) <= uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10]))) = i + A
		V = *(*int32)(unsafe.Add(a, _consts[12]))
		W = 67
		*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>4)))) = uint8(W)
		f = i
		goto e
	}
	X = Fn2503(m, A, 67)
	a = m.M
	f = X
	goto e
q:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	Fn982(m, b+80, b+48)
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
	Fn989(m, b+80, b+32)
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
func Fn1115(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, f, i, o int32
	var B, C, p, D, E int64
	var k, d, q, r, s, t, l, g, u, v, c, j, e, w, x, y float64
	var z, n, h, b float64
	A = m.G0
	f = A - 48
	m.G0 = f
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = C
	i = f + 32
	p = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(i))) = p
	k = *(*float64)(unsafe.Add(a, uint32(f+16)))
	d = base.F64_add(base.F64_floor(base.F64_div(k, float64(3.1556952e+10))), float64(1970))
	q = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(d, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(d, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(d, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(d, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(q, k) == 0 {
		goto g
	}
	g = base.F64_add(d, float64(-1))
b:
	u = float64(400)
	if base.F64_eq(base.F64_sub(g, base.F64_mul(base.F64_floor(base.F64_div(g, u)), u)), float64(0)) != 0 {
		goto h
	}
	v = float64(100)
	if base.F64_eq(base.F64_sub(g, base.F64_mul(base.F64_floor(base.F64_div(g, v)), v)), float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(base.F64_add(g, base.F64_mul(base.F64_floor(base.F64_mul(g, float64(0.25))), float64(-4))), float64(0)) != 0 {
		goto c
	}
h:
	*(*int64)(unsafe.Add(a, uint32(i))) = 4607182418800017408
c:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 1
	c = *(*float64)(unsafe.Add(a, uint32(f)+32))
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = E
	o = f + 32
	j = *(*float64)(unsafe.Add(a, uint32(f)))
	e = base.F64_add(base.F64_floor(base.F64_div(j, float64(3.1556952e+10))), float64(1970))
	w = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(e, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(e, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(e, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(e, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(w, j) == 0 {
		goto i
	}
	h = base.F64_add(e, float64(-1))
d:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_sub(base.F64_floor(base.F64_div(j, float64(8.64e+07))), base.F64_add(base.F64_floor(base.F64_div(base.F64_add(h, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(h, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(h, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(h, float64(-1901)), float64(100))))))
	b = *(*float64)(unsafe.Add(a, uint32(f)+32))
	if base.F64_lt(b, float64(31)) != 0 {
		goto j
	}
	if base.F64_lt(b, base.F64_add(c, float64(59))) != 0 {
		goto k
	}
	if base.F64_lt(b, base.F64_add(c, float64(90))) != 0 {
		goto l
	}
	if base.F64_lt(b, base.F64_add(c, float64(120))) != 0 {
		goto m
	}
	if base.F64_lt(b, base.F64_add(c, float64(151))) != 0 {
		goto n
	}
	if base.F64_lt(b, base.F64_add(c, float64(181))) != 0 {
		goto o
	}
	if base.F64_lt(b, base.F64_add(c, float64(212))) != 0 {
		goto p
	}
	if base.F64_lt(b, base.F64_add(c, float64(243))) != 0 {
		goto q
	}
	if base.F64_lt(b, base.F64_add(c, float64(273))) != 0 {
		goto r
	}
	if base.F64_lt(b, base.F64_add(c, float64(304))) != 0 {
		goto s
	}
	if base.F64_lt(b, base.F64_add(c, float64(334))) == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-303)), c)
a:
	m.G0 = f + 48
	return
g:
	r = float64(366)
	s = float64(400)
	if base.F64_eq(base.F64_sub(d, base.F64_mul(base.F64_floor(base.F64_div(d, s)), s)), float64(0)) != 0 {
		l = r
		goto e
	}
	t = float64(100)
	if base.F64_eq(base.F64_sub(d, base.F64_mul(base.F64_floor(base.F64_div(d, t)), t)), float64(0)) != 0 {
		goto u
	}
	if base.F64_eq(base.F64_add(d, base.F64_mul(base.F64_floor(base.F64_mul(d, float64(0.25))), float64(-4))), float64(0)) != 0 {
		l = r
		goto e
	}
u:
	l = float64(365)
e:
	if base.F64_le(base.F64_add(base.F64_mul(l, float64(8.64e+07)), q), k) == 0 {
		g = d
		goto b
	}
	g = base.F64_add(d, float64(1))
	goto b
i:
	x = float64(366)
	y = float64(400)
	if base.F64_eq(base.F64_sub(e, base.F64_mul(base.F64_floor(base.F64_div(e, y)), y)), float64(0)) != 0 {
		n = x
		goto f
	}
	z = float64(100)
	if base.F64_eq(base.F64_sub(e, base.F64_mul(base.F64_floor(base.F64_div(e, z)), z)), float64(0)) != 0 {
		goto v
	}
	if base.F64_eq(base.F64_add(e, base.F64_mul(base.F64_floor(base.F64_mul(e, float64(0.25))), float64(-4))), float64(0)) != 0 {
		n = x
		goto f
	}
v:
	n = float64(365)
f:
	if base.F64_le(base.F64_add(base.F64_mul(n, float64(8.64e+07)), w), j) == 0 {
		h = e
		goto d
	}
	h = base.F64_add(e, float64(1))
	goto d
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-333)), c)
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-272)), c)
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-242)), c)
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-211)), c)
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-180)), c)
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-150)), c)
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-119)), c)
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-89)), c)
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(base.F64_add(b, float64(-58)), c)
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(b, float64(-30))
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(b, float64(1))
	goto a
}
func Fn1118(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, d, o, i int32
	var B, C, D, E, p int64
	var j, b, q, r, s, t, k, h, e, l, c, u, v, w, x, n float64
	var g, y, z, f float64
	A = m.G0
	d = A - 48
	m.G0 = d
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = C
	o = d + 32
	j = *(*float64)(unsafe.Add(a, uint32(d+16)))
	b = base.F64_add(base.F64_floor(base.F64_div(j, float64(3.1556952e+10))), float64(1970))
	q = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(b, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(b, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(b, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(b, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(q, j) == 0 {
		goto g
	}
	h = base.F64_add(b, float64(-1))
b:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_sub(base.F64_floor(base.F64_div(j, float64(8.64e+07))), base.F64_add(base.F64_floor(base.F64_div(base.F64_add(h, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(h, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(h, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(h, float64(-1901)), float64(100))))))
	e = *(*float64)(unsafe.Add(a, uint32(d)+32))
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	i = d + 32
	p = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(i))) = p
	l = *(*float64)(unsafe.Add(a, uint32(d)))
	c = base.F64_add(base.F64_floor(base.F64_div(l, float64(3.1556952e+10))), float64(1970))
	u = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(c, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(c, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(c, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(c, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(u, l) == 0 {
		goto h
	}
	g = base.F64_add(c, float64(-1))
c:
	y = float64(400)
	if base.F64_eq(base.F64_sub(g, base.F64_mul(base.F64_floor(base.F64_div(g, y)), y)), float64(0)) != 0 {
		goto i
	}
	z = float64(100)
	if base.F64_eq(base.F64_sub(g, base.F64_mul(base.F64_floor(base.F64_div(g, z)), z)), float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(base.F64_add(g, base.F64_mul(base.F64_floor(base.F64_mul(g, float64(0.25))), float64(-4))), float64(0)) != 0 {
		goto d
	}
i:
	*(*int64)(unsafe.Add(a, uint32(i))) = 4607182418800017408
d:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 1
	if base.F64_lt(e, float64(31)) == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = d + 48
	return
g:
	r = float64(366)
	s = float64(400)
	if base.F64_eq(base.F64_sub(b, base.F64_mul(base.F64_floor(base.F64_div(b, s)), s)), float64(0)) != 0 {
		k = r
		goto e
	}
	t = float64(100)
	if base.F64_eq(base.F64_sub(b, base.F64_mul(base.F64_floor(base.F64_div(b, t)), t)), float64(0)) != 0 {
		goto k
	}
	if base.F64_eq(base.F64_add(b, base.F64_mul(base.F64_floor(base.F64_mul(b, float64(0.25))), float64(-4))), float64(0)) != 0 {
		k = r
		goto e
	}
k:
	k = float64(365)
e:
	if base.F64_le(base.F64_add(base.F64_mul(k, float64(8.64e+07)), q), j) == 0 {
		h = b
		goto b
	}
	h = base.F64_add(b, float64(1))
	goto b
h:
	v = float64(366)
	w = float64(400)
	if base.F64_eq(base.F64_sub(c, base.F64_mul(base.F64_floor(base.F64_div(c, w)), w)), float64(0)) != 0 {
		n = v
		goto f
	}
	x = float64(100)
	if base.F64_eq(base.F64_sub(c, base.F64_mul(base.F64_floor(base.F64_div(c, x)), x)), float64(0)) != 0 {
		goto l
	}
	if base.F64_eq(base.F64_add(c, base.F64_mul(base.F64_floor(base.F64_mul(c, float64(0.25))), float64(-4))), float64(0)) != 0 {
		n = v
		goto f
	}
l:
	n = float64(365)
f:
	if base.F64_le(base.F64_add(base.F64_mul(n, float64(8.64e+07)), u), l) == 0 {
		g = c
		goto c
	}
	g = base.F64_add(c, float64(1))
	goto c
j:
	f = *(*float64)(unsafe.Add(a, uint32(d)+32))
	if base.F64_lt(e, base.F64_add(f, float64(59))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(90))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4611686018427387904
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(120))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4613937818241073152
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(151))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4616189618054758400
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(181))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4617315517961601024
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(212))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4618441417868443648
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(243))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4619567317775286272
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(273))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4620693217682128896
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(304))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4621256167635550208
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(334))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4621819117588971520
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4622382067542392832
	goto a
}
func Fn1119(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, b, D, ag, ah, E, ai, v, l, F, d, G, H, I, e, w int32
	var J, n, x, K, f, g, y, o, h, L, aj, N, O, z, p, ak int32
	var al, am, an, q, P, Q, R, S, T, U, r, V, ao, s, t, j int32
	var W, X, k, A, Y, Z, B, aa, ab, ac, C int32
	var ad, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, u, i, c, az, ae float64
	af = m.G0
	b = af - 64
	m.G0 = b
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D == 195 {
		goto l
	}
	if D != 67 {
		goto m
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn1114(m, b+48, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
n:
	at = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = au
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = U + base.I32_trunc_sat_f64_u(ay)
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if V != -1 {
		C = V
		goto f
	}
	u = float64(0)
	ao = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(U+(ao-s)+-4)))
	if t < 0 {
		c = u
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= j {
		goto o
	}
	k = 1
b:
	A = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < A {
		goto p
	}
	if t < s {
		c = u
		goto a
	}
	i = base.F64_floor(base.F64_div(base.F64_convert_i32_s(t-s), base.F64_convert_i32_u(k)))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto g
	}
	B = base.I32_trunc_sat_f64_s(i)
q:
	if B < 0 {
		c = u
		goto a
	}
	aa = B
r:
	c = base.F64_convert_i32_u(aa)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto h
	}
	C = base.I32_trunc_sat_f64_s(c)
f:
	if C != 0 {
		goto s
	}
	ae = float64(0)
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = ae
	m.G0 = b + 64
	return
l:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	E = b + 48
	ai = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, uint32(b+32)))
	l = base.I32_trunc_sat_f64_u(ax)
	F = v + l
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	if d < 1 {
		f = d
		g = ai
		goto c
	}
	G = 2147483647
	if uint32(l) < uint32(G) {
		goto u
	}
	H = G
v:
	I = H + v
	e = 0
w:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(I+4+e))))
	if uint32(w+-9) < 5 {
		goto d
	}
	if w == 32 {
		goto d
	}
	if w == 160 {
		goto d
	}
	if e < d {
		goto x
	}
	f = d
	g = e
c:
	if g != 0 {
		y = f
		o = g
		goto i
	}
	if f == d {
		T = l
		goto y
	}
	y = f
	o = g
i:
	h = y - o
	L = h + 6
	if uint32(L) < 8193 {
		goto z
	}
	aj = Fn2503(m, L, 195)
	a = m.M
	q = aj
j:
	P = v + q
	if h == 0 {
		goto A
	}
	Q = 4
	base.MemoryCopy(m, P+Q, F+o+Q, h)
A:
	R = 0
	if R < h {
		goto B
	}
	S = R
C:
	*(*int32)(unsafe.Add(a, uint32(P))) = S
	T = q
y:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_convert_i32_u(T)
	goto n
m:
	Fn2501(m, 42, 80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
u:
	H = l
	goto v
x:
	n = d
D:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(I+3+n))))
	if uint32(x+-9) < 5 {
		goto k
	}
	if x == 160 {
		goto k
	}
	if x != 32 {
		f = n
		g = e
		goto c
	}
k:
	K = n + -1
	if e < K {
		n = K
		goto D
	}
	f = e
	g = e
	goto c
E:
	y = d
	o = d
	goto i
d:
	J = e + 1
	if d != J {
		e = J
		goto w
	}
	goto E
z:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+13)>>3))+uint32(_consts[67]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[9]))))
	z = N * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[11])))
	if !(uint32(ak) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10]))) = p + O
		al = *(*int32)(unsafe.Add(a, _consts[12]))
		am = 195
		*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(p)>>4)))) = uint8(am)
		q = p
		goto j
	}
	an = Fn2503(m, O, 195)
	a = m.M
	q = an
	goto j
B:
	S = h
	goto C
o:
	if !(85 <= uint32(j)) {
		k = 2
		goto b
	}
	if !(87 <= uint32(j)) {
		k = 4
		goto b
	}
	if j == 90 {
		goto F
	}
	W = 8
G:
	if j == 89 {
		goto H
	}
	X = W
I:
	k = X
	goto b
F:
	W = 4
	goto G
H:
	X = 2
	goto I
g:
	if base.F64_lt(i, float64(0)) != 0 {
		goto J
	}
	Y = 2147483647
K:
	if base.F64_ne(i, i) != 0 {
		goto L
	}
	Z = Y
M:
	B = Z
	goto q
p:
	if A*k+s <= t {
		aa = A
		goto r
	}
	c = u
	goto a
J:
	Y = -2147483648
	goto K
L:
	Z = 0
	goto M
h:
	if base.F64_lt(c, float64(0)) != 0 {
		goto N
	}
	ab = 2147483647
O:
	if base.F64_ne(c, c) != 0 {
		goto P
	}
	ac = ab
Q:
	C = ac
	goto f
N:
	ab = -2147483648
	goto O
P:
	ac = 0
	goto Q
s:
	av = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	az = Fn2601(m, b, 1)
	a = m.M
	ae = az
	goto t
}
func Fn1170(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, k, l, n, o, p, q, r, s, t, u, v, w, x, y, c int64
	var z, A, B, C int64
	var D, b, e, h, i, E, F, G, H, I, J, K, f, L int32
	var N, O, P, d, j float64
	g = 0
	D = m.G0
	b = D - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e&-129 == 67 {
		goto b
	}
	if e < 6 {
		goto b
	}
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.I32_trunc_sat_f64_u(N)
	i = 0
	if base.B2i32(e == 7)&base.B2i32(h == i) == i {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 160
	return
e:
	if e != 72 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(E+h)+12))
	if F != 0 {
		goto g
	}
	Fn1412(m, b+128, 72)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn1121(m, b+144, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	O = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = t
	d = O
i:
	if base.I32_wrap_i64(c) != 0 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(d) == 0 {
		goto k
	}
j:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	if 1 < uint64(c+-1) {
		goto l
	}
	j = float64(0)
	f = base.F64_gt(d, j) | base.F64_lt(d, j)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(f)
	goto c
f:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	w = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn1121(m, b+128, b+112, b+96)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	P = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = y
	d = P
	goto i
g:
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn1121(m, b+144, b+80, b+64)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto h
	}
a:
	return
k:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn1165(m, l0, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
l:
	if base.B2i32(c == 0) != 0 {
		f = 0
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	K = Fn2487(m, b+16)
	a = m.M
	f = K
	goto d
}
func Fn1195(m *base.Module, l0 int32) int32 {
	a := m.M
	var bo, bp, f, c, x, y, W, X, Y, Z, aa, ab, bq, ac, br, ad int32
	var bs, ae, af, ag, z, bt, ah, A, B, bu, bv, bw, C, ai, bx, by int32
	var aj, D, bz, ak, d, bA, al, q, E, g, bB, bC, bD, bE, bF, bG int32
	var bH, k, am, F, bI, bJ, an, ao, bK, bL, bM, ap, aq, ar, bN, bO int32
	var as, at, au, bP, bQ, bR, av, G, bS, aw, e, bT, ax, r, H, h int32
	var bU, bV, bW, bX, bY, bZ, b0, l, ay, I, b1, b2, az, aA, b3, b4 int32
	var b5, aB, aC, aD, aE, b6, b7, J, aF, b8, b, aG, b9, aH, ca, K int32
	var aI, cb, L, N, aJ, i, O, aK, cc, aL, n, aM, aN, aO, aP, aQ int32
	var aR, aS, cd, aT, aU, P, aV, aW, aX, aY, aZ, Q, ce, s, t, a0 int32
	var u, j, a1, R, S, a2, a3, a4, cf, a5, a6, a7, a8, a9, ba, bb int32
	var bc, v, bd, T, be, w int32
	var bf, U, cg, bg, o, bh, bi, bj, p, bk, ch, bl, V, ci, cj, ck float64
	var cl, bm, bn int64
	_, _, _, _, _, _, _, _, _, _, _ = bo, bx, bK, bL, bN, bQ, b3, b4, b6, cb, ce
	bo = 0
	bp = m.G0
	f = bp - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*float64)(unsafe.Add(a, _consts[70]))
	x = c + base.I32_trunc_sat_f64_u(bf)
	y = *(*int32)(unsafe.Add(a, uint32(x+l0*24)+12))
	if y == -1 {
		goto l
	}
	W = y
m:
	X = -1
	Y = x + W*24
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if Z == X {
		w = X
		goto a
	}
	aa = -1
	ab = x + Z*24
	bq = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if bq != aa {
		w = aa
		goto a
	}
	ac = -1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 1 < uint32((br+ac)&255) {
		w = ac
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if ad != -1 {
		W = ad
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, _consts[71]))
	U = bf
	ae = y
n:
	af = 24
	ag = c + ae*af
	z = base.I32_trunc_sat_f64_u(U)
	bt = *(*int32)(unsafe.Add(a, uint32(ag+z)+12))
	ah = c + bt*af
	A = ah + z
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bu == 1 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bv < 1 {
		V = U
		J = z
		goto d
	}
	bw = 0
	cg = *(*float64)(unsafe.Add(a, _consts[72]))
	C = c + B<<3
	ai = bw
	bg = cg
p:
	cl = *(*int64)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(bg))))
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[71]))
	aj = (by + 1) << 3
	D = *(*int32)(unsafe.Add(a, _consts[73]))
	if aj <= D {
		goto q
	}
	if D != 0 {
		goto r
	}
	o = float64(4096)
s:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto e
	}
	ak = base.I32_trunc_sat_f64_s(o)
t:
	d = ak
u:
	if d < aj {
		d = d << 1
		goto u
	}
	if uint32(d) < 8193 {
		goto v
	}
	bA = Fn2503(m, d, 0)
	a = m.M
	k = bA
b:
	am = 2147483647
	if uint32(k) < uint32(am) {
		goto w
	}
	F = am
x:
	bh = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(bh, float64(0)) != 0 {
		goto f
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[71]))
	an = bJ << 3
	if an == bI {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ao+F, ao+base.I32_trunc_sat_f64_u(bh), an)
f:
	*(*int64)(unsafe.Add(a, _consts[74])) = 195
	bK = 0
	*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(F)
	*(*int32)(unsafe.Add(a, _consts[73])) = d
q:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(f))) = bm
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[71]))
	bi = *(*float64)(unsafe.Add(a, _consts[72]))
	ap = bM<<3 + base.I32_trunc_sat_f64_u(bi)
	aq = 2147483647
	if uint32(ap) < uint32(aq) {
		goto y
	}
	ar = aq
z:
	*(*int64)(unsafe.Add(a, uint32(c+ar))) = cl
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[71]))
	as = 1
	*(*int32)(unsafe.Add(a, _consts[71])) = bO + as
	at = ai + as
	bj = *(*float64)(unsafe.Add(a, _consts[70]))
	au = base.I32_trunc_sat_f64_u(bj)
	bP = *(*int32)(unsafe.Add(a, uint32(ah+au)+8))
	if at < bP {
		C = C + 8
		ai = at
		bg = bi
		goto p
	}
	V = bj
	J = au
d:
	aF = *(*int32)(unsafe.Add(a, uint32(ag+J)+16))
	if aF != -1 {
		U = V
		ae = aF
		goto n
	}
	b = bs
A:
	aG = 2
	b9 = 0
	aH = Fn1018(m, aG, b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, _consts[71]))
	K = ca - b
	aI = K + b
	if K < aG {
		goto B
	}
	cb = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	ci = *(*float64)(unsafe.Add(a, _consts[72]))
	N = base.I32_trunc_sat_f64_u(ci)
	aJ = L + N
	i = b + 1
C:
	O = i << 3
	aK = aJ + O
	cc = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if i <= b {
		P = O
		goto g
	}
	n = O
	aM = i + -1
D:
	aN = aJ + n
	aO = *(*int32)(unsafe.Add(a, uint32(aN+-8)))
	if aO <= aL {
		P = n
		goto g
	}
	aP = N + n
	aQ = 2147483647
	if uint32(aP) < uint32(aQ) {
		goto E
	}
	aR = aQ
F:
	aS = L + aR
	cd = *(*int32)(unsafe.Add(a, uint32(aN+-4)))
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(aS))) = aO
	aT = n + -8
	aU = aM + -1
	if b <= aU {
		n = aT
		aM = aU
		goto D
	}
	P = aT
g:
	aV = P + N
	aW = 2147483647
	if uint32(aV) < uint32(aW) {
		goto G
	}
	aX = aW
H:
	aY = L + aX
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(aY))) = aL
	aZ = i + 1
	if aZ < i {
		goto I
	}
	Q = aZ
J:
	if Q < aI {
		i = Q
		goto C
	}
B:
	if K < 1 {
		T = b
		goto K
	}
	ce = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = *(*float64)(unsafe.Add(a, _consts[72]))
	t = base.I32_trunc_sat_f64_u(cj)
	a0 = s + t
	u = s + (t + b<<3)
	j = b
	a1 = b
L:
	R = j << 3
	S = *(*int32)(unsafe.Add(a, uint32(u+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if j <= b {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a0+R+-4)))
	if a3+1 < a2 {
		goto h
	}
	if S <= a3 {
		v = j
		goto i
	}
	a4 = R + -8
	cf = *(*int32)(unsafe.Add(a, uint32(a0+a4)))
	a5 = a4 + t
	a6 = 2147483647
	if uint32(a5) < uint32(a6) {
		goto M
	}
	a7 = a6
N:
	a8 = s + a7
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(a8))) = cf
	v = j
i:
	bd = a1 + 1
	if bd < aI {
		u = u + 8
		j = v
		a1 = bd
		goto L
	}
	T = v
K:
	*(*int32)(unsafe.Add(a, _consts[71])) = T
	ck = *(*float64)(unsafe.Add(a, _consts[70]))
	be = c + aH*24 + base.I32_trunc_sat_f64_u(ck)
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = T - b
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = b
	w = aH
a:
	m.G0 = f + 16
	return w
l:
	b8 = *(*int32)(unsafe.Add(a, _consts[71]))
	b = b8
	goto A
o:
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[71]))
	av = (bR + 1) << 3
	G = *(*int32)(unsafe.Add(a, _consts[73]))
	if av <= G {
		goto O
	}
	if G != 0 {
		goto P
	}
	p = float64(4096)
Q:
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto j
	}
	aw = base.I32_trunc_sat_f64_s(p)
R:
	e = aw
S:
	if e < av {
		e = e << 1
		goto S
	}
	if uint32(e) < 8193 {
		goto T
	}
	bT = Fn2503(m, e, 0)
	a = m.M
	l = bT
c:
	ay = 2147483647
	if uint32(l) < uint32(ay) {
		goto U
	}
	I = ay
V:
	bk = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(bk, float64(0)) != 0 {
		goto k
	}
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[71]))
	az = b2 << 3
	if az == b1 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aA+I, aA+base.I32_trunc_sat_f64_u(bk), az)
k:
	*(*int64)(unsafe.Add(a, _consts[74])) = 195
	b3 = 0
	*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(I)
	*(*int32)(unsafe.Add(a, _consts[73])) = e
O:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(f))) = bn
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[71]))
	ch = *(*float64)(unsafe.Add(a, _consts[72]))
	aB = b5<<3 + base.I32_trunc_sat_f64_u(ch)
	aC = 2147483647
	if uint32(aB) < uint32(aC) {
		goto W
	}
	aD = aC
X:
	aE = c + aD
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(aE))) = B
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = b7 + 1
	bl = *(*float64)(unsafe.Add(a, _consts[70]))
	V = bl
	J = base.I32_trunc_sat_f64_u(bl)
	goto d
e:
	bz = Fn2490(m, o)
	a = m.M
	ak = bz
	goto t
r:
	o = base.F64_convert_i32_s(D)
	goto s
v:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[67]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[9]))))
	E = al * 12
	g = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10])))
	bB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[11])))
	if uint32(bB) <= uint32(g) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10]))) = g + q
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[12]))
	bE = 254
	*(*uint8)(unsafe.Add(a, uint32(bD+int32(uint32(g)>>4)))) = uint8(bE)
	if q == bC {
		k = g
		goto b
	}
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bG+g, bF, q)
	k = g
	goto b
Y:
	bH = Fn2503(m, q, 0)
	a = m.M
	k = bH
	goto b
w:
	F = k
	goto x
y:
	ar = ap
	goto z
j:
	bS = Fn2490(m, p)
	a = m.M
	aw = bS
	goto R
P:
	p = base.F64_convert_i32_s(G)
	goto Q
T:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[67]))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[9]))))
	H = ax * 12
	h = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[10])))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[11])))
	if uint32(bU) <= uint32(h) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[10]))) = h + r
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[12]))
	bX = 254
	*(*uint8)(unsafe.Add(a, uint32(bW+int32(uint32(h)>>4)))) = uint8(bX)
	if r == bV {
		l = h
		goto c
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bZ+h, bY, r)
	l = h
	goto c
Z:
	b0 = Fn2503(m, r, 0)
	a = m.M
	l = b0
	goto c
U:
	I = l
	goto V
W:
	aD = aB
	goto X
E:
	aR = aP
	goto F
G:
	aX = aV
	goto H
I:
	Q = 2147483647
	goto J
h:
	a9 = R + t
	ba = 2147483647
	if uint32(a9) < uint32(ba) {
		goto aa
	}
	bb = ba
ab:
	bc = s + bb
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(bc))) = a2
	v = j + 1
	goto i
M:
	a7 = a5
	goto N
aa:
	bb = a9
	goto ab
}
func Fn1208(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, F, b, c, f, G, n, H, I, o, J, g, p, q, r, s int32
	var t, K, u, L, N, O, P, Q, R, S, T, U, V, v, w, x int32
	var d, h, i, j, y, W, z, X, Y, A, Z, k, B, l, e int32
	var aa, ab, ac, ad, ae, af, ag float64
	var C, D int64
	_, _, _, _, _ = E, G, I, N, W
	E = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[75]))
	f = *(*int32)(unsafe.Add(a, _consts[76]))
	if f <= c {
		e = l0
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(aa, float64(0)) != 0 {
		goto f
	}
	G = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, _consts[78]))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(ab)+c<<1)+4)))
	g = n
	p = H
g:
	q = p & 65535
	switch q + -42 {
	case 0:
		goto h
	case 1:
		goto i
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		e = l0
		goto a
	case 21:
		goto j
	default:
	}
	if q != 123 {
		e = l0
		goto a
	}
	Fn1209(m, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_eq(ad, float64(0)) != 0 {
		goto k
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[76]))
	P = *(*int32)(unsafe.Add(a, _consts[75]))
	Q = *(*int32)(unsafe.Add(a, _consts[79]))
	R = *(*int32)(unsafe.Add(a, _consts[80]))
	d = P
	h = O
	i = R
	j = Q
c:
	y = 1
	if h <= d {
		k = y
		goto d
	}
	W = 0
	ae = *(*float64)(unsafe.Add(a, _consts[78]))
	z = g + base.I32_trunc_sat_f64_u(ae)
	af = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(af, float64(0)) != 0 {
		goto l
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(z+d<<1)+4)))
	A = X
m:
	if A != 63 {
		k = y
		goto d
	}
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = d + 1
	k = Z
d:
	B = Fn1018(m, 10, k)
	a = m.M
	ag = *(*float64)(unsafe.Add(a, _consts[70]))
	l = g + B*24 + base.I32_trunc_sat_f64_u(ag)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	e = B
a:
	m.G0 = b + 48
	return e
f:
	I = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, _consts[78]))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(ac)+c)+4)))
	g = o
	p = J
	goto g
e:
	d = w
	h = f
	i = x
	j = -1
	goto c
h:
	V = 0
	v = c + 1
	*(*int32)(unsafe.Add(a, _consts[75])) = v
	w = v
	x = V
	goto e
j:
	t = 1
	K = 0
	u = c + t
	*(*int32)(unsafe.Add(a, _consts[75])) = u
	d = u
	h = f
	i = K
	j = t
	goto c
i:
	r = 1
	s = c + r
	*(*int32)(unsafe.Add(a, _consts[75])) = s
	w = s
	x = r
	goto e
b:
	return 0
k:
	S = 0
	T = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if T&144 == S {
		e = l0
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = 4673740255675809792
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn1174(m, l0, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z+d)+4)))
	A = Y
	goto m
}
func Fn1228(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, i, p, q, r, e, s, f, E, F, G, j, t, k int32
	var H, I, J, u, g, v, l, K, L, N, O, P, w, Q, R int32
	var S, c, n, T, h float64
	var U, o, x, y, V, W, X, d, Y, Z, aa, ab, z, A, ac, ad int64
	var B int64
	C = m.G0
	b = C - 112
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D != 72 {
		goto e
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.I32_trunc_sat_f64_u(S)
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = base.F64_gt(c, float64(-2.147483649e+09)) & base.F64_lt(c, float64(2.147483648e+09))
	if p != 1 {
		goto h
	}
	e = base.I32_trunc_sat_f64_s(c)
i:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	f = s + i
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(E) <= uint32(e) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(F) <= uint32(e) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int64)(unsafe.Add(a, uint32(s+G+e<<3)))
	if U == 0 {
		goto b
	}
	if p == 0 {
		goto j
	}
	j = base.I32_trunc_sat_f64_s(c)
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	k = t + i
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(H) <= uint32(j) {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(I) <= uint32(j) {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int64)(unsafe.Add(a, uint32(t+J+j<<3))) = 0
a:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 112
	return
e:
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(o) != 7 {
		h = n
		d = o
		goto f
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		h = n
		d = o
		goto f
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn1127(m, b+80, b+64, b+48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+80))
	X = *(*int64)(unsafe.Add(a, uint32(b)+88))
	h = T
	d = X
f:
	w = base.I32_wrap_i64(d)
	if w != 5 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = h
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn1229(m, b+80, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto a
h:
	if base.F64_lt(c, float64(0)) != 0 {
		goto l
	}
	q = 2147483647
m:
	if base.F64_ne(c, c) != 0 {
		goto n
	}
	r = q
o:
	e = r
	goto i
l:
	q = -2147483648
	goto m
n:
	r = 0
	goto o
b:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if O == 0 {
		goto a
	}
	goto e
j:
	if base.F64_lt(c, float64(0)) != 0 {
		goto p
	}
	u = 2147483647
q:
	if base.F64_ne(c, c) != 0 {
		goto r
	}
	g = u
s:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	l = v + i
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(K) <= uint32(g) {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(L) <= uint32(g) {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(v+N+g<<3))) = 0
g:
	goto a
p:
	u = -2147483648
	goto q
r:
	g = 0
	goto s
c:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = h
	if w&-129 == 67 {
		Y = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
		Z = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
		goto d
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn982(m, b+80, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn1247(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, o, v, g, w, x, p, h, c float64
	var y, b, z, j, A, i, q, B, k, C, D, E, r, F, G, l int32
	var H int32
	var s, t, u, I, J, f, K, L, N, O, P, Q, R, n, d, S int64
	e = float64(0)
	y = m.G0
	b = y - 128
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z != 6 {
		c = e
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j = base.I32_wrap_i64(s)
	if j&-129 == 67 {
		c = e
		goto a
	}
	if j < 6 {
		c = e
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(o) == 0) != 0 {
		c = e
		goto a
	}
	t = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn1139(m, b+112, b+48, b+32, 132808088)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if i&-129 == 67 {
		goto c
	}
	if i < 6 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+112))
	q = base.I32_trunc_sat_f64_u(v)
	if base.B2i32(i == 7)&base.B2i32(q == 0) != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	f = s
	g = o
d:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	k = base.I32_wrap_i64(f)
	if k == 7 {
		goto e
	}
	if k != 33 {
		goto g
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	Fn1131(m, b+96, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+104))
	w = *(*float64)(unsafe.Add(a, uint32(b)+96))
	n = O
	p = w
h:
	if base.I32_wrap_i64(n) == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
i:
	d = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l2))) = S
	if d == 0 {
		c = e
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = base.I32_trunc_sat_f64_u(h)
	if l == base.I32_trunc_sat_f64_u(g) {
		c = e
		goto a
	}
	if base.B2i32(d == 7)&base.B2i32(l == 0) != 0 {
		c = e
		goto a
	}
	if d == 1 {
		f = d
		g = h
		goto d
	}
	if base.I32_wrap_i64(d) != i {
		f = d
		g = h
		goto d
	}
	if l != q {
		f = d
		g = h
		goto d
	}
	c = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 128
	return
c:
	Fn2501(m, 42, 5632)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
f:
	Fn1412(m, b+112, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto i
e:
	x = *(*float64)(unsafe.Add(a, uint32(b)+112))
	r = B + base.I32_trunc_sat_f64_u(x)
	R = int64(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	F = *(*int32)(unsafe.Add(a, uint32(r)+8))
	n = R
	p = base.F64_convert_i32_s(F)
	goto h
g:
	P = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	Fn1129(m, b+112, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if E != 7 {
		goto f
	}
	goto e
	goto e
}
func Fn1305(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, C, D, e, l, E, n, F, G, H, o, I, p, q, J int64
	var K, f, r, s, L, N, O, P int64
	var Q, b, d, t, u, i, g, R, S, T, U, c, V, v, W, w int32
	var X, h, Y, x, Z, y, z, aa, ab, ac, A, ad, ae, B, af, ag int32
	var ah, ai, aj, ak, al int32
	var am, an, ao float64
	j = 0
	Q = m.G0
	b = Q - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[9]))))
	i = t * 12
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	if uint32(R) <= uint32(g) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))) = g + u
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	T = 37
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(g)>>4)))) = uint8(T)
	c = g
d:
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(V+c))) = l1
	v = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	w = W + c + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(v)
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(X+c)+4)) = 1
	h = d + c
	am = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = am
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto b
	}
	Y = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	if x == Y {
		goto b
	}
	if uint32(c) < uint32(x) {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	y = int32(uint32(c) >> 5)
	z = Z + y&134217472 + y&224
	C = *(*int64)(unsafe.Add(a, uint32(z)))
	D = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if C&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(D^-1) == 0 {
		goto b
	}
e:
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(c)>>9)))) = uint8(ab)
b:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	A = d + ac
	an = *(*float64)(unsafe.Add(a, uint32(A)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = an
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	l = int64(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	E = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	Fn1693(m, b+304, b+160, b+144)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	B = d + ae
	ao = *(*float64)(unsafe.Add(a, uint32(B)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ao
	n = int64(*(*uint8)(unsafe.Add(a, uint32(B)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	Fn1306(m, b+272, b+128, b+112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))) = 4506554564870144
	ag = *(*int32)(unsafe.Add(a, _consts[84]))
	ah = Fn2579(m, ag+6, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(ah)
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	Fn2578(m, 1049248, 0, b+96)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))) = 1
	p = 4674314200745508864
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	J = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	Fn1121(m, b+224, b+80, b+64)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	r = 4697257297565450240
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn2446(m, l0, b+48, b+32, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.G0 = b + 320
	return
c:
	U = Fn2503(m, u, 37)
	a = m.M
	c = U
	goto d
a:
	return
}
func Fn1307(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, C, D, e, l, E, n, F, G, H, o, I, p, q, J int64
	var K, f, r, s, L, N, O, P int64
	var Q, b, d, t, u, i, g, R, S, T, U, c, V, v, W, w int32
	var X, h, Y, x, Z, y, z, aa, ab, ac, A, ad, ae, B, af, ag int32
	var ah, ai, aj, ak, al int32
	var am, an, ao float64
	j = 0
	Q = m.G0
	b = Q - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[9]))))
	i = t * 12
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	if uint32(R) <= uint32(g) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))) = g + u
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	T = 37
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(g)>>4)))) = uint8(T)
	c = g
d:
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(V+c))) = l1
	v = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	w = W + c + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(v)
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(X+c)+4)) = 1
	h = d + c
	am = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = am
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto b
	}
	Y = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	if x == Y {
		goto b
	}
	if uint32(c) < uint32(x) {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	y = int32(uint32(c) >> 5)
	z = Z + y&134217472 + y&224
	C = *(*int64)(unsafe.Add(a, uint32(z)))
	D = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if C&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(D^-1) == 0 {
		goto b
	}
e:
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(c)>>9)))) = uint8(ab)
b:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	A = d + ac
	an = *(*float64)(unsafe.Add(a, uint32(A)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = an
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	l = int64(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	E = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	Fn1693(m, b+304, b+160, b+144)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	B = d + ae
	ao = *(*float64)(unsafe.Add(a, uint32(B)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ao
	n = int64(*(*uint8)(unsafe.Add(a, uint32(B)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	Fn1306(m, b+272, b+128, b+112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85]))) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))) = 4506692003823616
	ag = *(*int32)(unsafe.Add(a, _consts[84]))
	ah = Fn2579(m, ag+8, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(ah)
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	Fn2578(m, 1049280, 0, b+96)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))) = 1
	p = 4674314200745508864
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	J = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	Fn1121(m, b+224, b+80, b+64)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	r = 4697257435004403712
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn2446(m, l0, b+48, b+32, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.G0 = b + 320
	return
c:
	U = Fn2503(m, u, 37)
	a = m.M
	c = U
	goto d
a:
	return
}
func Fn1314(m *base.Module) int32 {
	b := m.M
	var o, a, p, q, r, s, t, u, v int32
	var d, e, f, g, h, i, j, w, x, k, l, c, y, z, A, B int64
	var n, C, D, E, F, G int64
	o = m.G0
	a = o - 320
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d
	p = *(*int32)(unsafe.Add(b, _consts[87]))
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[87])) = 1
	e = 4678142700233424896
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	Fn1129(m, a+304, a+160)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	h = 4676301018256900096
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = h
	i = 4678169088512491520
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = i
	j = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	w = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = x
	Fn1516(m, a+240, a+144, a+128, a+112, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = 4678167989000863744
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = k
	l = 6
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	y = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = z
	A = *(*int64)(unsafe.Add(b, _consts[88]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = A
	B = *(*int64)(unsafe.Add(b, _consts[89]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = B
	Fn1519(m, a+240, a+96, a+80, a+64, a+48, 3)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4644477853214179328
	t = Fn1315(m)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = base.F64_convert_i32_u(t)
	n = 7
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = n
	C = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = G
	Fn1516(m, a+240, a+32, a+16, a, 0)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = a + 320
	return 57552
a:
	return 0
}
func Fn1317(m *base.Module) int32 {
	b := m.M
	var p, a, q, r, s, t, u, v, w int32
	var c, d, e, f, g, h, i, x, y, j, k, l, n, z, A, o int64
	var B, C, D, E, F int64
	p = m.G0
	a = p - 304
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	q = *(*int32)(unsafe.Add(b, _consts[90]))
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[90])) = 1
	d = 4678144899256680448
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	Fn1129(m, a+288, a+144)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	g = 4676100907140644864
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g
	h = 4678210869954347008
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	x = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	Fn1516(m, a+224, a+128, a+112, a+96, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 4676102006652272640
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	l = 4678211969465974784
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = l
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = n
	z = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = A
	Fn1516(m, a+224, a+80, a+64, a+48, 10)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = 4644477853214179328
	u = Fn1318(m)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = base.F64_convert_i32_u(u)
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	B = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	Fn1516(m, a+224, a+32, a+16, a, 0)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = a + 304
	return 57568
a:
	return 0
}
func Fn1326(m *base.Module) int32 {
	b := m.M
	var v, a, e, w, x, c, y, d, f, g, h, z, A, B, C, D int32
	var E, F, i int32
	var j, k, l, n, o, G, p, q, r, s, H, I, t, u, J, K int64
	var L, N int64
	_ = C
	v = m.G0
	a = v - 272
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[91]))
	if e != 0 {
		i = e
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	x = int32(*(*uint8)(unsafe.Add(b, _consts[92])))
	c = Fn2481(m, x, 7)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = w + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474977169408
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[91])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = base.F64_convert_i32_u(c)
	j = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = j
	k = 4678293333326430208
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = o
	G = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = k
	Fn1312(m, a+208, a+128, a+112, a+96, 10)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 4657584031817269248
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = q
	r = 4678294432838057984
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	H = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = I
	Fn1312(m, a+208, a+80, a+64, a+48, 10)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = 4625196817309499392
	B = *(*int32)(unsafe.Add(b, _consts[93]))
	if B != 0 {
		goto e
	}
	C = Fn1325(m)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = t
	u = 4678150396814819328
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = u
	J = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = N
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	Fn1312(m, a+208, a+32, a+16, a, 10)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, _consts[91]))
	i = F
b:
	m.G0 = a + 272
	return i
a:
	return 0
c:
	h = f
	goto d
}
func Fn1340(m *base.Module) int32 {
	b := m.M
	var p, a, q, r, s, t, u, v, w int32
	var c, d, e, f, g, h, i, x, y, j, k, l, n, z, A, o int64
	var B, C, D, E, F int64
	p = m.G0
	a = p - 304
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	q = *(*int32)(unsafe.Add(b, _consts[94]))
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[94])) = 1
	d = 4678159192907841536
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	Fn1129(m, a+288, a+144)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	g = 4676382382117355520
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g
	h = 4678898064721707008
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	x = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	Fn1516(m, a+224, a+128, a+112, a+96, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 4676384581140611072
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	l = 4678899164233334784
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = l
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = n
	z = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = A
	Fn1516(m, a+224, a+80, a+64, a+48, 10)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = 4644477853214179328
	u = Fn1341(m)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = base.F64_convert_i32_u(u)
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	B = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	Fn1516(m, a+224, a+32, a+16, a, 0)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = a + 304
	return 57672
a:
	return 0
}
func Fn1356(m *base.Module) int32 {
	b := m.M
	var w, a, e, x, y, z, c, A, d, f, g, h, B, C, D, E int32
	var F, G, H, i int32
	var j, k, l, n, o, I, p, q, r, s, J, K, t, L, N, O int64
	var u, v, P, Q, R, S int64
	w = m.G0
	a = w - 304
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[95]))
	if e != 0 {
		i = e
		goto b
	}
	x = *(*int32)(unsafe.Add(b, _consts[0]))
	y = 7
	z = int32(*(*uint8)(unsafe.Add(b, _consts[50])))
	c = Fn2481(m, z, y)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = x + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474976972800
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[95])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = base.F64_convert_i32_u(c)
	j = 4661348759630774272
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = j
	k = 4678331816233402368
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
	Fn1312(m, a+240, a+160, a+144, a+128, 10)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 4661656622886551552
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = q
	r = 4678332915745030144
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
	Fn1312(m, a+240, a+112, a+96, a+80, 10)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn1321(m)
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
	Fn1148(m, a+240, a+64, a+48)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = 4676283426070855680
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = v
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = v
	P = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Q
	R = *(*int64)(unsafe.Add(b, _consts[96]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = R
	S = *(*int64)(unsafe.Add(b, _consts[97]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = S
	Fn1312(m, a+240, a+32, a+16, a, 2)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, _consts[95]))
	i = H
b:
	m.G0 = a + 304
	return i
a:
	return 0
c:
	h = f
	goto d
}
func Fn1395(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(W))+8))
	if p == N {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	O = Fn1376(m, b+80)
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
	q = Fn1377(m, b+64, b+48, b+32)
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
	Fn2501(m, 42, 3880)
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
	Fn1121(m, b+128, b+16, b)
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
func Fn1408(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, h, q, i, r, s, t, u, v, w, x, y int32
	var z, A, B, C, c, g, j, k, d float64
	var e, D, E, F, G, f, l, H, n, o, I, J int64
	p = m.G0
	b = p - 128
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 1 {
		goto e
	}
	if h != 35 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int64)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(z))))
	if 18444492273895866367 < uint64(e) {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
c:
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = E
e:
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r != 0 {
		goto h
	}
	d = float64(10)
a:
	f = 1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	l = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	u = Fn2605(m, b+48, b+32)
	a = m.M
	if u == -1 {
		goto d
	}
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = 4630263366890291200
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	v = Fn2605(m, b+16, b)
	a = m.M
	if v == 1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	Fn2600(m, l0, A, base.I32_trunc_sat_f64_s(d))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.G0 = b + 128
	return
d:
	Fn2501(m, 45, 2696)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 2632)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if e&4398046511104 != 0 {
		i = b + 112
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
h:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s != 1 {
		goto i
	}
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = B
j:
	g = float64(0)
	if base.F64_gt(c, g)|base.F64_lt(c, g) != 1 {
		d = g
		goto a
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto k
	}
	d = c
	goto a
i:
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	Fn989(m, b+112, b+64)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		C = *(*float64)(unsafe.Add(a, uint32(b)+112))
		c = C
		goto j
	}
b:
	return
k:
	j = float64(0)
	k = base.F64_trunc(c)
	if base.F64_eq(k, j) != 0 {
		d = j
		goto a
	}
	d = k
	goto a
}
func Fn1488(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, C, k, c, l, D, E, n, o, p, F, G, H, q, r int64
	var I, J, K, L int64
	var N, b, O, s, P, t, g, Q, R, S, u, v, T, w, x, h int32
	var d, U, V, W, X, e, Y, Z, f, y, z, A, aa, ab, ac int32
	var ad, ae, B float64
	i = 0
	N = m.G0
	b = N - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 != O {
		goto c
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(ad)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(s)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn1489(m, b+128, b+96)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	g = t + s
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(Q) < 3 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 2 < uint32(R) {
		goto e
	}
d:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
b:
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	v = b + 192
	T = 2
	w = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[9]))))
	h = w * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	if uint32(U) <= uint32(d) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = d + x
	V = *(*int32)(unsafe.Add(a, _consts[12]))
	W = 7
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(d)>>4)))) = uint8(W)
	e = d
g:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(e)
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Z + e
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Y)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 65536
	y = e + 16
	z = 2147483647
	if uint32(y) < uint32(z) {
		goto h
	}
	A = z
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	ae = *(*float64)(unsafe.Add(a, uint32(b)+192))
	B = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ae))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = B
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	o = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	F = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	Fn1142(m, b+192, b+80, b+64, b+48, 344506837)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = 4661542273677262848
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn1142(m, b+192, b+32, b+16, b, 931225541)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 224
	return
c:
	Fn2501(m, 42, 40680)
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
e:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int64)(unsafe.Add(a, uint32(t+S)+16))
	if c == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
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
	X = Fn2503(m, x, 7)
	a = m.M
	e = X
	goto g
h:
	A = y
	goto i
}
func Fn1504(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, H, f, e, b, j, s, I, J, K, t, L, u, g, v, k int32
	var w, l, c, d, N, O, x, P, Q, y, R, n, S, T, U, o int32
	var p, h, i, V, W, X, Y, Z, z, A, aa, B, C, ab, ac, ad int32
	var D, ae, af, q, ag, ah, ai, r, aj, ak, E, al, am, an int32
	var ao float64
	var ap, aq, ar, as, F int64
	_ = J
	G = 0
	H = m.G0
	f = H - 16
	m.G0 = f
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(ao)
	j = e + b
	s = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if s == G {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if I&16 == 0 {
		goto d
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = K + 1
d:
	t = 0
	L = *(*int32)(unsafe.Add(a, _consts[99]))
	u = *(*int32)(unsafe.Add(a, uint32(e+L+s*24)+8))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aq
	v = Fn1509(m, f)
	a = m.M
	if g == t {
		goto b
	}
	if g == 1 {
		p = t
		goto e
	}
	k = u
	w = 0
	l = v
f:
	c = e + l
	d = e + k
	N = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	O = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = O
	x = 16
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d+x))))
	*(*uint8)(unsafe.Add(a, uint32(c+x))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	*(*uint8)(unsafe.Add(a, uint32(c+18))) = uint8(Q)
	y = 20
	R = *(*int32)(unsafe.Add(a, uint32(d+y)))
	*(*int32)(unsafe.Add(a, uint32(c+y))) = R
	n = 24
	S = *(*int32)(unsafe.Add(a, uint32(d+n)))
	*(*int32)(unsafe.Add(a, uint32(c+n))) = S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d+28))))
	*(*uint8)(unsafe.Add(a, uint32(c+36))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d+29))))
	*(*uint8)(unsafe.Add(a, uint32(c+38))) = uint8(U)
	o = w + 2
	if g&65534 != o {
		k = k + n
		w = o
		l = l + 40
		goto f
	}
	if g&1 == 0 {
		goto b
	}
	p = o
e:
	h = e + v + p*20
	i = e + u + 8 + p*12
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(Y)
b:
	if b == 0 {
		goto a
	}
	Z = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	if z == Z {
		goto a
	}
	A = int32(uint32(b) >> 4)
	if uint32(b) < uint32(z) {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	B = int32(uint32(b) >> 5)
	C = aa + B&134217472 + B&224
	ar = *(*int64)(unsafe.Add(a, uint32(C)))
	as = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if ar&(int64(1)<<(uint(base.I64_extend_i32_u(A))%64))&(as^-1) == 0 {
		goto h
	}
g:
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(b)>>9)))) = uint8(ac)
h:
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ad+A))))
	if D == 7 {
		goto a
	}
	if D == 246 {
		goto a
	}
	ae = 7
	af = *(*int32)(unsafe.Add(a, _consts[100]))
	q = int32(uint32(b) >> 13)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+q))))
	switch ag + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
a:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = f + 16
	return
c:
	an = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(b)>>4)))) = uint8(ae)
	goto a
j:
	if b&8191 != 0 {
		goto a
	}
	goto c
i:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[101]))
	r = ai + q*12
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if aj&8 == ah {
		E = q
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)+8))
	E = ak
k:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	am = base.I32_rem_u_s(b-E<<13, al)
	if am == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn1527(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, v, w, x, k, y, b, l, z, A, B, C, D, n, d, o int32
	var E, F, G, H, p, g, e, I, J, K, q, r, L, N, O, P int32
	var Q, s, h, R, S, aa, T, i, t, ab, U, u, V, W, f, X int32
	var Y, j, Z int32
	var ac float64
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	v = c + l1
	w = *(*int32)(unsafe.Add(a, uint32(v)+64))
	if w != 0 {
		Z = w
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == 5 {
		j = 0
		goto b
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = base.I32_trunc_sat_f64_u(ac)
	y = 2147483647
	if uint32(k) < uint32(y) {
		goto d
	}
	b = y
e:
	l = *(*int32)(unsafe.Add(a, uint32(c+k)))
	if x != 67 {
		goto f
	}
	z = 1
	A = l << (uint(z) % 32)
	if z <= A {
		goto g
	}
	f = 374761393
a:
	X = (int32(uint32(f)>>15) ^ f) * -2048144777
	Y = (int32(uint32(X)>>13) ^ X) * -1028477379
	j = int32(uint32(Y)>>16) ^ Y
b:
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = j
	Z = j
c:
	return Z
d:
	b = k
	goto e
f:
	s = b + l
	if l < 4 {
		i = b
		t = 374761393
		goto h
	}
	h = b
	R = 374761393
i:
	S = h + 4
	aa = *(*int32)(unsafe.Add(a, uint32(c+4+h)))
	T = base.I32_rotl(aa*-1028477379+R, int32(17)) * 668265263
	if h+8 <= s {
		h = S
		R = T
		goto i
	}
	i = S
	t = T
h:
	if s == i {
		u = t
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+i)+4))
	U = -1
	u = base.I32_rotl(ab&int32(int64(U<<(uint((s-i)<<3)%32))^int64(U))*-1028477379+t, int32(17)) * 668265263
j:
	V = (int32(uint32(u)>>15) ^ u) * -2048144777
	W = (int32(uint32(V)>>13) ^ V) * -1028477379
	j = int32(uint32(W)>>16) ^ W
	goto b
g:
	B = b + A
	C = 0
	D = C
	n = C
	d = b + 2
	o = 374761393
k:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+d+2))))
	F = int32(int64(E&255<<(uint(n)%32)) | int64(D))
	G = n + 8
	if G != 32 {
		p = F
		g = G
		e = o
		goto l
	}
	H = 0
	p = H
	g = H
	e = base.I32_rotl(F*-1028477379+o, int32(17)) * 668265263
l:
	I = int32(uint32(E) >> 8)
	if I == 0 {
		q = p
		r = g
		goto m
	}
	J = int32(int64(I<<(uint(g)%32)) | int64(p))
	K = g + 8
	if K == 32 {
		goto n
	}
	q = J
	r = K
m:
	if B <= d {
		goto o
	}
	O = q
	P = r
	Q = e
p:
	D = O
	n = P
	d = d + 2
	o = Q
	goto k
o:
	if r == 0 {
		f = e
		goto a
	}
	f = base.I32_rotl(q*-1028477379+e, int32(17)) * 668265263
	goto a
n:
	L = base.I32_rotl(J*-1028477379+e, int32(17)) * 668265263
	N = 0
	if d < B {
		O = N
		P = N
		Q = L
		goto p
	}
	f = L
	goto a
}
func Fn1534(m *base.Module, l0 int32) int32 {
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
	o = Fn2607(m, b+16, b)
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
	L = *(*int32)(unsafe.Add(a, _consts[0]))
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
	J = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2501(m, 44, 7824)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2501(m, 44, 7824)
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
	O = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2501(m, 44, 7824)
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
func Fn1538(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, c, e, D, d, f, g, E int64
	var F, h, G, H, I, i, j, J, K, L, N, O, P, Q int64
	var k, R, l float64
	n = m.G0
	b = n - 224
	m.G0 = b
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if u&4294967167 != 67 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn2590(m, b+208, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
d:
	m.G0 = b + 224
	return
b:
	Fn2501(m, 42, 56632)
	a = m.M
	t = m.ExcPending
	if t != 0 {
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
	Fn2591(m, b+208, b+128)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	R = *(*float64)(unsafe.Add(a, uint32(b)+208))
	l = R
	d = D
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	g = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	Fn1127(m, b+208, b+112, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	i = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	Fn1127(m, b+160, b+80, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if r == 5 {
		goto b
	}
	L = int64(*(*uint32)(unsafe.Add(a, uint32(b)+168)))
	if L == 5 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	Fn2604(m, l0, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto d
	}
a:
	return
}
func Fn1585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, v, P, Q, l, n, h, aH, c, i, aI, aJ, aK, w, aL, o int32
	var x, d, aM, aN, aO, aP, aQ, y, aR, aS, aT, aU, R, p, z, e int32
	var aV, aW, aX, aY, aZ, f, j, a0, a1, a2, A, a3, q, B, g, a4 int32
	var a5, a6, a7, a8, C, a9, ba, bb, bc, k, S, r, D, E, s, bd int32
	var T, U, V, W, be, F, bf, X, Y, Z, aa, bg, bh, G, H, bi int32
	var ab, ac, ad, ae, bj, bk, af, ag, ah, ai, aj, ak, al, bl, am, an int32
	var ao int32
	var bm, bn, ap, I, bo, bp, aq, ar, J, as, K, at, au, t, av, aw int64
	var ax, bq, br, bs, ay, L, bt, bu, az, aA, N, aB, O, aC, aD, u int64
	var aE, aF, aG, bv int64
	_, _, _, _, _, _ = aJ, aR, aU, a1, a9, bc
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	v = b + l0
	P = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	l = 32
h:
	n = l << 1
	if l < l1<<1 {
		l = n
		goto h
	}
	h = l + -1
	if P != 0 {
		af = P
		goto d
	}
	if uint32(n) < 8193 {
		goto i
	}
	aH = m.G0
	c = aH - 32
	m.G0 = c
	i = n
e:
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	if aI != 0 {
		goto j
	}
	Fn2505(m)
	a = m.M
	goto e
d:
	ag = b + af
	ah = l2 & h
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ag+ah<<1))))
	if ai != 0 {
		goto k
	}
	return 0
a:
	S = 2147483647
	if uint32(k) < uint32(S) {
		goto l
	}
	r = S
m:
	if l1 < 1 {
		goto f
	}
	D = b + r
	E = b + Q + 8
	if l1 == 1 {
		H = 0
		goto n
	}
	s = 0
o:
	bd = *(*int32)(unsafe.Add(a, uint32(E+s*12)))
	T = bd
p:
	U = T & h
	V = 1
	W = D + U<<(uint(V)%32)
	be = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if be != 0 {
		T = U + V
		goto p
	}
	F = s | 1
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(F)
	bf = *(*int32)(unsafe.Add(a, uint32(E+F*12)))
	X = bf
q:
	Y = X & h
	Z = 1
	aa = D + Y<<(uint(Z)%32)
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if bg != 0 {
		X = Y + Z
		goto q
	}
	bh = F + 1
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bh)
	G = s + 2
	if G != l1&2147483646 {
		s = G
		goto o
	}
	if l1&1 == 0 {
		goto f
	}
	H = G
n:
	bi = *(*int32)(unsafe.Add(a, uint32(E+H*12)))
	ab = bi
r:
	ac = ab & h
	ad = 1
	ae = D + ac<<(uint(ad)%32)
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if bj != 0 {
		ab = ac + ad
		goto r
	}
	bk = H + 1
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(bk)
f:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = r
	af = r
	goto d
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>3))+uint32(_consts[67]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[9]))))
	z = R * 12
	e = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	aV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[11])))
	if uint32(aV) <= uint32(e) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10]))) = e + p
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[12]))
	aY = 254
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(e)>>4)))) = uint8(aY)
	if p == aW {
		k = e
		goto a
	}
	base.MemoryFill(m, b+e, int32(0), p)
	k = e
	goto a
t:
	k = y
	goto a
u:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aS
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	bq = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bq) >> 20)
	aT = *(*int32)(unsafe.Add(a, _consts[104]))
	aU = Fn2475(m, aT, 16784746, c)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10]))) = d + o
	aN = *(*int32)(unsafe.Add(a, _consts[12]))
	aO = -2
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(d)>>4)))) = uint8(aO)
	if o == 0 {
		y = d
		goto b
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aQ+d, aP, o)
	y = d
	goto b
j:
	aJ = 0
	bm = *(*int64)(unsafe.Add(a, _consts[105]))
	bn = *(*int64)(unsafe.Add(a, _consts[106]))
	ap = bm + bn
	I = int64(*(*uint32)(unsafe.Add(a, _consts[107])))
	bo = *(*int64)(unsafe.Add(a, _consts[108]))
	if bo < 51 {
		K = I
		goto w
	}
	bp = *(*int64)(unsafe.Add(a, _consts[109]))
	aq = bp << 1
	ar = 134217728
	if aq < ar {
		goto x
	}
	J = ar
y:
	if I < J {
		goto z
	}
	as = I
A:
	K = as
w:
	at = 134217728
	au = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	if uint64(au) < uint64(at) {
		goto B
	}
	t = 0
C:
	av = 1048576
	if uint64(av) < uint64(t) {
		goto D
	}
	aw = av
E:
	if uint64(t) < uint64(K) {
		goto F
	}
	ax = K
G:
	if ap < ax {
		goto H
	}
	*(*int64)(unsafe.Add(a, _consts[105])) = 0
	Fn2524(m, ap)
	a = m.M
H:
	if uint32(i) < 8193 {
		goto I
	}
	aK = Fn2525(m, i, 0)
	a = m.M
	y = aK
	goto b
x:
	J = aq
	goto y
z:
	as = J
	goto A
B:
	t = int64(uint64(at-au) >> 2)
	goto C
D:
	aw = t
	goto E
F:
	ax = aw
	goto G
I:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[67]))))
	aL = Fn2523(m, w)
	a = m.M
	if aL == 0 {
		goto u
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[9]))))
	x = w * 12
	d = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	aM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	if uint32(aM) <= uint32(d) {
		i = o
		goto e
	}
	goto v
s:
	aZ = m.G0
	f = aZ - 32
	m.G0 = f
	j = p
g:
	a0 = *(*int32)(unsafe.Add(a, _consts[5]))
	if a0 != 0 {
		goto J
	}
	Fn2505(m)
	a = m.M
	goto g
K:
	k = C
	goto a
L:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = ba
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	bv = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bv) >> 20)
	bb = *(*int32)(unsafe.Add(a, _consts[104]))
	bc = Fn2475(m, bb, 16784746, f)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = f + 32
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10]))) = g + q
	a5 = *(*int32)(unsafe.Add(a, _consts[12]))
	a6 = -2
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(g)>>4)))) = uint8(a6)
	if q == 0 {
		C = g
		goto c
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, a8+g, a7, q)
	C = g
	goto c
J:
	a1 = 0
	br = *(*int64)(unsafe.Add(a, _consts[105]))
	bs = *(*int64)(unsafe.Add(a, _consts[106]))
	ay = br + bs
	L = int64(*(*uint32)(unsafe.Add(a, _consts[107])))
	bt = *(*int64)(unsafe.Add(a, _consts[108]))
	if bt < 51 {
		O = L
		goto N
	}
	bu = *(*int64)(unsafe.Add(a, _consts[109]))
	az = bu << 1
	aA = 134217728
	if az < aA {
		goto O
	}
	N = aA
P:
	if L < N {
		goto Q
	}
	aB = L
R:
	O = aB
N:
	aC = 134217728
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	if uint64(aD) < uint64(aC) {
		goto S
	}
	u = 0
T:
	aE = 1048576
	if uint64(aE) < uint64(u) {
		goto U
	}
	aF = aE
V:
	if uint64(u) < uint64(O) {
		goto W
	}
	aG = O
X:
	if ay < aG {
		goto Y
	}
	*(*int64)(unsafe.Add(a, _consts[105])) = 0
	Fn2524(m, ay)
	a = m.M
Y:
	if uint32(j) < 8193 {
		goto Z
	}
	a2 = Fn2525(m, j, 0)
	a = m.M
	C = a2
	goto c
O:
	N = az
	goto P
Q:
	aB = N
	goto R
S:
	u = int64(uint64(aC-aD) >> 2)
	goto T
U:
	aF = u
	goto V
W:
	aG = aF
	goto X
Z:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[67]))))
	a3 = Fn2523(m, A)
	a = m.M
	if a3 == 0 {
		goto L
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[9]))))
	B = A * 12
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[11])))
	if uint32(a4) <= uint32(g) {
		j = q
		goto g
	}
	goto M
l:
	r = k
	goto m
k:
	aj = ah
	ak = ai
aa:
	al = ak & 65535
	bl = *(*int32)(unsafe.Add(a, uint32(b+Q+-4+al*12)))
	if bl == l2 {
		goto ab
	}
	am = 1
	an = (aj + am) & h
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(ag+an<<(uint(am)%32)))))
	if ao != 0 {
		aj = an
		ak = ao
		goto aa
	}
	return 0
ab:
	return al
}
func Fn1593(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, g, x, y, c, i, z, A, d, j, B, C, k, D int32
	var E, F, G, e, l, H, I, f, n, J, K, o, L int32
	var p, N, O int64
	var q, r, P, Q, s, t, R, h, u float64
	_, _, _, _, _, _ = x, z, D, F, H, L
	v = m.G0
	b = v - 16
	m.G0 = b
	if 127 < l1 {
		goto h
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(p+-1) {
		goto i
	}
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = float64(0)
	g = base.F64_gt(q, r) | base.F64_lt(q, r) ^ 1
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.B2i32(l1 == 36) | base.B2i32(l1 == 95) | base.B2i32(uint32(l1|32+-97) < 26) | base.B2i32(uint32(l1+-48) < 10)&g)
b:
	m.G0 = b + 16
	return
h:
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(P, float64(0)) != 0 {
		goto j
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[110]))
	c = *(*int32)(unsafe.Add(a, _consts[71]))
	i = Fn1594(m, 32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	if i < 1 {
		goto c
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*float64)(unsafe.Add(a, _consts[72]))
	d = A + (base.I32_trunc_sat_f64_u(Q) + c<<3)
	j = c
k:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if l1 < B {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if C < l1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
c:
	D = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = y
	*(*int32)(unsafe.Add(a, _consts[71])) = c
	goto b
i:
	if base.B2i32(p == 0) != 0 {
		g = 1
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	w = Fn2487(m, b)
	a = m.M
	g = base.B2i32(w == 0)
	goto a
j:
	E = base.B2i32(l1&2147483646 == 8204)
	if E == 0 {
		goto l
	}
	if l1&2147483646 == 8204 {
		goto m
	}
	s = float64(0)
n:
	u = s
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	goto b
d:
	k = j + 1
	if k < i+c {
		d = d + 8
		j = k
		goto k
	}
	goto c
l:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[110]))
	e = *(*int32)(unsafe.Add(a, _consts[71]))
	t = float64(0)
	l = Fn1594(m, 31)
	a = m.M
	if l < 1 {
		h = t
		goto e
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, _consts[72]))
	f = I + (base.I32_trunc_sat_f64_u(R) + e<<3)
	n = e
p:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if l1 < J {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if K < l1 {
		goto f
	}
	h = float64(1)
e:
	L = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = G
	*(*int32)(unsafe.Add(a, _consts[71])) = e
	u = h
	goto o
m:
	s = float64(1)
	goto n
g:
	h = t
	goto e
f:
	o = n + 1
	if o < l+e {
		f = f + 8
		n = o
		goto p
	}
	goto g
	goto g
}
func Fn1621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, A, f, d, B, p, g, h, i, C, D, E, e int32
	var j, q, r, F, k, l, s, t, G, H, I, J int32
	var u, v, K, L, N, c, w, n, o, O, P, Q, R, S, T int64
	var U float64
	x = m.G0
	b = x - 160
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y != 11 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z != 0 {
		goto d
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l3))) = u
d:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A != 6 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = f + base.I32_trunc_sat_f64_u(U)
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	g = B
	h = p
	i = p
f:
	if h != i {
		goto g
	}
	e = g
	j = h
h:
	q = f + j
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r <= e {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)+4))
	k = e
	l = f + (F + e<<3)
j:
	c = *(*int64)(unsafe.Add(a, uint32(l)))
	if c != -1 {
		goto k
	}
	s = k + 1
	if r != s {
		k = s
		l = l + 8
		goto j
	}
i:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 160
	return
e:
	Fn2501(m, 42, 36280)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2501(m, 42, 36224)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(i)
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	C = Fn1569(m, b+96, b+80, g)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(d)))
		e = C
		j = E
		goto h
	}
a:
	return
k:
	if 18444492273895866367 < uint64(c) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
b:
	n = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn2439(m, b+112, b+64, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	g = k + 1
	h = H
	i = j
	goto f
l:
	if c&4398046511104 != 0 {
		t = b + 112
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
}
func Fn1639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, c, e, d, j, f, b int32
	var g, h int64
	i = m.G0
	c = i - 32
	m.G0 = c
	switch l1 + -1 {
	case 0:
		b = l1
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = 28
b:
	b = -1
a:
	m.G0 = c + 32
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 4
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = Fn1046(m, l0, j&4095)
	a = m.M
	if f != 0 {
		goto f
	}
	b = 0
	goto a
d:
	e = Fn1045(m, l0, c+8)
	a = m.M
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = e
	goto b
c:
	b = 0
	goto a
g:
	g = *(*int64)(unsafe.Add(a, uint32(c)+16))
	h = g & 64
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if g&16386 == 0 {
		goto h
	}
	if h == 0 {
		goto i
	}
	b = d | 335544320
	goto a
h:
	if h == 0 {
		goto j
	}
	b = d | 268435456
	goto a
i:
	b = d | 67108864
	goto a
j:
	b = d | 134217728
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[111])) = f
	goto b
}
func Fn1663(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var n, a2, a3, X, Y, o, a4, a5, p, Z, b, q, r, aa, ab, c int32
	var s, a6, a7, ac, ad, t, a8, a9, u, ae, d, v, w, af, ag, i int32
	var ah, x, ba, j, y, z, ai, aj, A, bb, bc, ak, al, B, bd, be int32
	var C, am, e, D, E, an, ao, k, ap, F, aq, ar, G, bf, bg, as int32
	var at, H, bh, bi, I, au, f, J, K, av, aw, L, ax, N, bj, bk int32
	var ay, az, O, bl, bm, P, aA, g, Q, R, aB, aC, aD, bn, bo int32
	var bp, S, aE, aF, aG, aH, bq, T, aI, aJ, aK, aL, br, bs, U, aM int64
	var aN, aO, aP, aQ, aR, bt, V, aS, aT, aU, aV, l, bu, W, aW, aX int64
	var aY, aZ, h, bv, a0, bw, a1 int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if n == a2 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n + 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	c = a3
j:
	switch c + -43 {
	case 0, 2:
		goto k
	default:
	}
	j = c
	y = 0
	z = c + -58
c:
	if uint32(z) < 4294967286 {
		goto a
	}
	if 9 < uint32(j+-48) {
		h = 0
		goto b
	}
	ai = j
	aj = 0
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if A == bb {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A + 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	k = bc
n:
	ap = -48
	F = ai + aj*10 + ap
	aq = k + ap
	if 9 < uint32(aq) {
		goto o
	}
	if F < 214748364 {
		ai = k
		aj = F
		goto l
	}
o:
	aQ = base.I64_extend_i32_s(F)
	if 9 < uint32(aq) {
		h = aQ
		goto b
	}
	ar = k
	aR = aQ
p:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if G == bf {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G + 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	L = bg
r:
	l = base.I64_extend_i32_u(ar) + aR*10 + -48
	ax = L + -48
	if 9 < uint32(ax) {
		goto s
	}
	if l < 92233720368547758 {
		ar = L
		aR = l
		goto p
	}
s:
	if 9 < uint32(ax) {
		h = l
		goto b
	}
t:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if N == bj {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N + 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aD = bk
v:
	if uint32(aD+-48) < 10 {
		goto t
	}
	h = l
b:
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if bv < 0 {
		goto w
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bn + -1
w:
	if y != 0 {
		goto x
	}
	a0 = h
y:
	a1 = a0
z:
	return a1
i:
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = bp + base.I64_extend_i32_s(X-Y)
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aE == 0 {
		goto A
	}
	if aE <= S {
		p = X
		Z = Y
		goto B
	}
A:
	o = Fn1656(m, l0)
	a = m.M
	if -1 < o {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = a4
	Z = a5
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = S + base.I64_extend_i32_s(Z-p)
	ab = -1
D:
	c = ab
	goto j
C:
	aF = S + 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aG == 0 {
		r = q
		goto d
	}
	aH = aG - aF
	if base.I64_extend_i32_s(q-b) <= aH {
		r = q
		goto d
	}
	r = b + base.I32_wrap_i64(aH)
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = r
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aF + base.I64_extend_i32_s(aa-b)
	if uint32(aa) < uint32(b) {
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(b+-1))) = uint8(o)
E:
	ab = o
	goto D
a:
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if bw < 0 {
		a1 = int64(-9223372036854775807 - 1)
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bo + -1
	return int64(-9223372036854775807 - 1)
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if s == a6 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s + 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	i = a7
G:
	ah = base.B2i32(c == 45)
	x = i + -58
	if l1 == 0 {
		j = i
		y = ah
		z = x
		goto c
	}
	if 4294967285 < uint32(x) {
		j = i
		y = ah
		z = x
		goto c
	}
	br = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if br < 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba + -1
	goto a
F:
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = bq + base.I64_extend_i32_s(ac-ad)
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aI == 0 {
		goto H
	}
	if aI <= T {
		u = ac
		ae = ad
		goto I
	}
H:
	t = Fn1656(m, l0)
	a = m.M
	if -1 < t {
		goto J
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = a8
	ae = a9
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = T + base.I64_extend_i32_s(ae-u)
	ag = -1
K:
	i = ag
	goto G
J:
	aJ = T + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aK == 0 {
		w = v
		goto e
	}
	aL = aK - aJ
	if base.I64_extend_i32_s(v-d) <= aL {
		w = v
		goto e
	}
	w = d + base.I32_wrap_i64(aL)
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = w
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aJ + base.I64_extend_i32_s(af-d)
	if uint32(af) < uint32(d) {
		goto L
	}
	*(*uint8)(unsafe.Add(a, uint32(d+-1))) = uint8(t)
L:
	ag = t
	goto K
m:
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = bs + base.I64_extend_i32_s(ak-al)
	aM = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aM == 0 {
		goto M
	}
	if aM <= U {
		C = ak
		am = al
		goto N
	}
M:
	B = Fn1656(m, l0)
	a = m.M
	if -1 < B {
		goto O
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = bd
	am = be
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = U + base.I64_extend_i32_s(am-C)
	ao = -1
P:
	k = ao
	goto n
O:
	aN = U + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aO == 0 {
		E = D
		goto f
	}
	aP = aO - aN
	if base.I64_extend_i32_s(D-e) <= aP {
		E = D
		goto f
	}
	E = e + base.I32_wrap_i64(aP)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = E
	an = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aN + base.I64_extend_i32_s(an-e)
	if uint32(an) < uint32(e) {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(e+-1))) = uint8(B)
Q:
	ao = B
	goto P
q:
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = bt + base.I64_extend_i32_s(as-at)
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aS == 0 {
		goto R
	}
	if aS <= V {
		I = as
		au = at
		goto S
	}
R:
	H = Fn1656(m, l0)
	a = m.M
	if -1 < H {
		goto T
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = bh
	au = bi
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = V + base.I64_extend_i32_s(au-I)
	aw = -1
U:
	L = aw
	goto r
T:
	aT = V + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aU == 0 {
		K = J
		goto g
	}
	aV = aU - aT
	if base.I64_extend_i32_s(J-f) <= aV {
		K = J
		goto g
	}
	K = f + base.I32_wrap_i64(aV)
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = K
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aT + base.I64_extend_i32_s(av-f)
	if uint32(av) < uint32(f) {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(f+-1))) = uint8(H)
V:
	aw = H
	goto U
u:
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	W = bu + base.I64_extend_i32_s(ay-az)
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aW == 0 {
		goto W
	}
	if aW <= W {
		P = ay
		aA = az
		goto X
	}
W:
	O = Fn1656(m, l0)
	a = m.M
	if -1 < O {
		goto Y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = bl
	aA = bm
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = W + base.I64_extend_i32_s(aA-P)
	aC = -1
Z:
	aD = aC
	goto v
Y:
	aX = W + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aY == 0 {
		R = Q
		goto h
	}
	aZ = aY - aX
	if base.I64_extend_i32_s(Q-g) <= aZ {
		R = Q
		goto h
	}
	R = g + base.I32_wrap_i64(aZ)
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = R
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aX + base.I64_extend_i32_s(aB-g)
	if uint32(aB) < uint32(g) {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(g+-1))) = uint8(O)
aa:
	aC = O
	goto Z
x:
	a0 = 0 - h
	goto y
}
func Fn1685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, g, j, k, l, n, o, p, q, r, s, t, u, v, w, x int64
	var y, z, A, B, C, D, E, F, G, H, I, J int64
	var K, b, L, h, N, i, e, O, P, Q, R, f, S int32
	var T, c float64
	d = 0
	K = m.G0
	b = K - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	g = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L != 1 {
		goto f
	}
	h = base.I32_wrap_i64(g)
	if h == 72 {
		goto g
	}
	if h != 0 {
		goto h
	}
	Fn2501(m, 42, 119576)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2501(m, 42, 119576)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 192
	return
f:
	if g == 0 {
		goto i
	}
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	Fn1126(m, b+160, b+144, b+128, b+112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = b + 160
	goto b
h:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn1126(m, b+176, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = b + 176
	goto b
g:
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto c
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto c
	}
	e = base.I32_trunc_sat_f64_u(c)
j:
	if 2147483646 < uint32(e) {
		goto d
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	Fn2578(m, base.I32_trunc_sat_f64_u(T), e, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
e:
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	f = b + 176
	goto b
a:
	return
c:
	if base.F64_gt(c, float64(0)) != 0 {
		goto k
	}
	i = 0
l:
	e = i
	goto j
k:
	i = -1
	goto l
d:
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	Fn1126(m, b+160, b+96, b+80, b+64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1699(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, r, H, g, l, f, s, I, t, u, n, h, J, K, L int32
	var N, e, v, o, w, x, p, i, d, y, z, A, q, B, C, D int32
	var O, P, Q, R, E, F, S, T, U, j, V, W int32
	var k, X, Y, Z, aa, ab, ac, ad, ae, af, ag, c, ah, ai, aj, ak int64
	var al, am float64
	_ = W
	G = m.G0
	b = G - 256
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 195 {
		goto f
	}
	if r != 67 {
		goto g
	}
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Fn1112(m, l0, b+128)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 256
	return
h:
	U = m.G0
	j = U - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(j))) = 16784570
	V = *(*int32)(unsafe.Add(a, _consts[104]))
	W = Fn2475(m, V, 16784588, j)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	Fn2612(m, b+176, b+112, 119800, 1483352)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if P == 6 {
		goto i
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn1692(m, b+160, b+96, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto b
f:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(b+144)))
	l = base.I32_trunc_sat_f64_u(al)
	f = *(*int32)(unsafe.Add(a, uint32(g+l)))
	s = f + 6
	if uint32(s) < 8193 {
		goto j
	}
	I = Fn2503(m, s, 195)
	a = m.M
	e = I
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(g+e))) = f
	if f < 1 {
		goto k
	}
	v = 2147483647
	if uint32(l) < uint32(v) {
		goto l
	}
	o = v
m:
	w = 2147483647
	if uint32(e) < uint32(w) {
		goto n
	}
	x = w
o:
	p = o
	i = x
p:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(g+4+p))))
	if 90 < uint32(d) {
		goto q
	}
	if 64 < uint32(d) {
		goto r
	}
	y = d
s:
	q = y
e:
	*(*uint8)(unsafe.Add(a, uint32(g+i)+4)) = uint8(q)
	B = i + 1
	if B < i {
		goto t
	}
	C = B
u:
	D = p + 1
	if D < o+f {
		p = D
		i = C
		goto p
	}
k:
	goto b
a:
	return
j:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[67]))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[9]))))
	n = t * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	J = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	if !(uint32(J) <= uint32(h)) {
		*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10]))) = h + u
		K = *(*int32)(unsafe.Add(a, _consts[12]))
		L = 195
		*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(h)>>4)))) = uint8(L)
		e = h
		goto d
	}
	N = Fn2503(m, u, 195)
	a = m.M
	e = N
	goto d
l:
	o = l
	goto m
n:
	x = e
	goto o
q:
	if uint32(d) < 192 {
		q = d
		goto e
	}
	if d != 215 {
		goto v
	}
	z = d
w:
	if uint32(d) < 223 {
		goto x
	}
	A = d
y:
	q = A
	goto e
r:
	y = d + 32
	goto s
v:
	z = d + 32
	goto w
x:
	A = z
	goto y
t:
	C = 2147483647
	goto u
i:
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*float64)(unsafe.Add(a, uint32(b)+176))
	E = base.I32_trunc_sat_f64_u(am)
	F = *(*int32)(unsafe.Add(a, uint32(R+E)))
	if 1843 <= uint32(F) {
		goto h
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	S = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[112])))
	m.T0[S].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+160, base.I64_extend_i32_u(E), b+64, b+48, b+32, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1703(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, v, O, P, q, i, w, d, x, y, z, e, r, A, j int32
	var s, B, f, g, t, k, h, C, Q, D, E, u, l, R, S, T int32
	var U, n, F, G, H, I, J, V, W, X, Y, K, L, Z, aa, ab int32
	var o, ac, ad int32
	var p, ae, af, ag, ah, ai, aj, ak, al, am, an, c, ao, ap, aq, ar int64
	var as, at float64
	_ = ad
	N = m.G0
	b = N - 256
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 195 {
		goto i
	}
	if v != 67 {
		goto j
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	Fn1114(m, l0, b+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	m.G0 = b + 256
	return
k:
	ab = m.G0
	o = ab - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(o))) = 16784570
	ac = *(*int32)(unsafe.Add(a, _consts[104]))
	ad = Fn2475(m, ac, 16784588, o)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	Fn2612(m, b+176, b+112, 119848, 1483640)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if W == 6 {
		goto l
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	Fn1692(m, b+160, b+96, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto d
i:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	P = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*float64)(unsafe.Add(a, uint32(b+144)))
	i = base.I32_trunc_sat_f64_u(as)
	w = q + i
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	if d < 1 {
		f = d
		g = P
		goto b
	}
	x = 2147483647
	if uint32(i) < uint32(x) {
		goto m
	}
	y = x
n:
	z = y + q
	e = 0
o:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(z+4+e))))
	if uint32(r+-9) < 5 {
		goto c
	}
	if r == 32 {
		goto c
	}
	if r == 160 {
		goto c
	}
	if e < d {
		goto p
	}
	f = d
	g = e
b:
	if g != 0 {
		t = f
		k = g
		goto f
	}
	if f == d {
		J = i
		goto q
	}
	t = f
	k = g
f:
	h = t - k
	C = h + 6
	if uint32(C) < 8193 {
		goto r
	}
	Q = Fn2503(m, C, 195)
	a = m.M
	n = Q
g:
	F = q + n
	if h == 0 {
		goto s
	}
	G = 4
	base.MemoryCopy(m, F+G, w+k+G, h)
s:
	H = 0
	if H < h {
		goto t
	}
	I = H
u:
	*(*int32)(unsafe.Add(a, uint32(F))) = I
	J = n
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(J)
	goto d
a:
	return
m:
	y = i
	goto n
p:
	j = d
v:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(z+3+j))))
	if uint32(s+-9) < 5 {
		goto h
	}
	if s == 160 {
		goto h
	}
	if s != 32 {
		f = j
		g = e
		goto b
	}
h:
	B = j + -1
	if e < B {
		j = B
		goto v
	}
	f = e
	g = e
	goto b
w:
	t = d
	k = d
	goto f
c:
	A = e + 1
	if d != A {
		e = A
		goto o
	}
	goto w
r:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+13)>>3))+uint32(_consts[67]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[9]))))
	u = D * 12
	l = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
	if !(uint32(R) <= uint32(l)) {
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10]))) = l + E
		S = *(*int32)(unsafe.Add(a, _consts[12]))
		T = 195
		*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(l)>>4)))) = uint8(T)
		n = l
		goto g
	}
	U = Fn2503(m, E, 195)
	a = m.M
	n = U
	goto g
t:
	I = h
	goto u
l:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*float64)(unsafe.Add(a, uint32(b)+176))
	K = base.I32_trunc_sat_f64_u(at)
	L = *(*int32)(unsafe.Add(a, uint32(Y+K)))
	if 1843 <= uint32(L) {
		goto k
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Z = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[112])))
	m.T0[Z].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+160, base.I64_extend_i32_u(K), b+64, b+48, b+32, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1704(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, f, j, k, l, n, o, p, g, h, q, r, s, d, t int32
	var u int32
	var e, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int64
	var K, c, L, N, O, P, Q, R int64
	var S float64
	_ = u
	i = m.G0
	b = i - 288
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 195 {
		goto d
	}
	if f != 67 {
		goto e
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn1108(m, l0, b+160, b+144)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 288
	return
f:
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(d))) = 16784570
	t = *(*int32)(unsafe.Add(a, _consts[104]))
	u = Fn2475(m, t, 16784588, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	Fn2612(m, b+224, b+128, 119856, 1483712)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if n == 6 {
		goto g
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn1681(m, b+208, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto b
d:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	Fn1459(m, l0, b+192, b+176)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
g:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, uint32(b)+224))
	g = base.I32_trunc_sat_f64_u(S)
	h = *(*int32)(unsafe.Add(a, uint32(p+g)))
	if 1843 <= uint32(h) {
		goto f
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	q = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[112])))
	m.T0[q].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+208, base.I64_extend_i32_u(g)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1707(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, f, g, q, r, s, d, t int32
	var u int32
	var e, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int64
	var K, c, L, N, O, P, Q, R int64
	var S float64
	_ = u
	h = m.G0
	b = h - 288
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch i + -11 {
	case 0:
		goto d
	default:
	case 19:
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	Fn2612(m, b+224, b+128, 33696, 1483928)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if n == 6 {
		goto f
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn1681(m, b+208, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
c:
	m.G0 = b + 288
	return
g:
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(d))) = 16784570
	t = *(*int32)(unsafe.Add(a, _consts[104]))
	u = Fn2475(m, t, 16784588, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	Fn1380(m, l0, b+192, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
d:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn1370(m, l0, b+160, b+144)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	return
f:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = base.I32_trunc_sat_f64_u(S)
	g = *(*int32)(unsafe.Add(a, uint32(p+f)))
	if 1843 <= uint32(g) {
		goto g
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	q = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[112])))
	m.T0[q].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+208, base.I64_extend_i32_u(f)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1708(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, f, j, k, l, n, o, p, g, h, q, r, s, d, t int32
	var u int32
	var e, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int64
	var K, c, L, N, O, P, Q, R int64
	var S float64
	_ = u
	i = m.G0
	b = i - 288
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 195 {
		goto d
	}
	if f != 67 {
		goto e
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn1063(m, l0, b+160, b+144)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 288
	return
f:
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(d))) = 16784570
	t = *(*int32)(unsafe.Add(a, _consts[104]))
	u = Fn2475(m, t, 16784588, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	Fn2612(m, b+224, b+128, 119904, 1484000)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if n == 6 {
		goto g
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn1681(m, b+208, b+112, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto b
d:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	Fn1559(m, l0, b+192, b+176)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
g:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, uint32(b)+224))
	g = base.I32_trunc_sat_f64_u(S)
	h = *(*int32)(unsafe.Add(a, uint32(p+g)))
	if 1843 <= uint32(h) {
		goto f
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	q = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[112])))
	m.T0[q].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+208, base.I64_extend_i32_u(g)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1712(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, f, j, k, l, n, o, p, g, h, q, r, s, d, t int32
	var u int32
	var e, v, w, x, y, z, A, B, C, D, E, c, F, G, H, I int64
	var J float64
	_ = u
	i = m.G0
	b = i - 256
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 195 {
		goto d
	}
	if f != 67 {
		goto e
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	Fn1113(m, l0, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 256
	return
f:
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(d))) = 16784570
	t = *(*int32)(unsafe.Add(a, _consts[104]))
	u = Fn2475(m, t, 16784588, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn2612(m, b+176, b+112, 119936, 1484288)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if n == 6 {
		goto g
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn1692(m, b+160, b+96, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto b
d:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	Fn1463(m, l0, b+144)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
g:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*float64)(unsafe.Add(a, uint32(b)+176))
	g = base.I32_trunc_sat_f64_u(J)
	h = *(*int32)(unsafe.Add(a, uint32(p+g)))
	if 1843 <= uint32(h) {
		goto f
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	q = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[112])))
	m.T0[q].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+160, base.I64_extend_i32_u(g), b+64, b+48, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var w, b, x, y, z, A, B, C int32
	var c, d, e float64
	var j, k, l, n, D, g, o, p, q, r, E, h, s, t, u, v int64
	var F, i, f, G, H, I, J int64
	w = m.G0
	b = w - 96
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x != 33 {
		goto h
	}
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	k = j + -1
	if 3 < uint64(k) {
		goto b
	}
	switch base.I32_wrap_i64(k) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto i
	}
	l = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(l) {
		goto j
	}
	n = l
k:
	g = n
e:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	p = o + -1
	if 3 < uint64(p) {
		goto c
	}
	switch base.I32_wrap_i64(p) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto l
	}
	q = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(q) {
		goto m
	}
	r = q
n:
	h = r
f:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	e = *(*float64)(unsafe.Add(a, uint32(l5)))
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	t = s + -1
	if 3 < uint64(t) {
		goto d
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto o
	}
	u = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(u) {
		goto p
	}
	v = u
q:
	i = v
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn1718(m, l0, b+32, b+16, b, 3, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.G0 = b + 96
	return
h:
	Fn2501(m, 42, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
i:
	if base.F64_ge(c, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	D = Fn2603(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = D
	goto e
j:
	n = 9221120237041090560
	goto k
a:
	return
c:
	h = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
l:
	if base.F64_ge(d, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
s:
	E = Fn2603(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = E
	goto f
m:
	r = 9221120237041090560
	goto n
d:
	i = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto g
o:
	if base.F64_ge(e, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
t:
	F = Fn2603(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = F
	goto g
p:
	v = 9221120237041090560
	goto q
}
func Fn2446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ad, b, i, s, t, j, c, k, u, v, w, l, x, y, z, A int32
	var n, ae, d, B, e, C, f, g, D, E, F, o, G, H, p, q int32
	var I, J, K, af, L, h, r, N, O, ag, P, Q, R, ah, ai int32
	var aj float64
	var ak, S, T, U, V, W, X, Y, Z, aa, ab, al, am, an, ao, ap int64
	var aq, ac, ar, as, at, au, av, aw int64
	ad = m.G0
	b = ad - 96
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(l4)))
	s = i + base.I32_trunc_sat_f64_u(aj)
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = i + t
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	if c < 1 {
		goto a
	}
	k = j
	u = c
e:
	ak = *(*int64)(unsafe.Add(a, uint32(k)))
	if ak == 0 {
		goto f
	}
	v = u + -1
	if v == 0 {
		goto a
	}
	k = k + 8
	u = v
	goto e
b:
	m.G0 = b + 96
	return
a:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	Fn1718(m, l0, b+80, b+64, b+48, c, j)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	goto b
f:
	w = 1
	if w < c {
		goto g
	}
	l = w
h:
	x = 3
	y = l & x
	z = 0
	A = c << (uint(x) % 32)
	n = Fn904(m, A+16, 4)
	a = m.M
	if n == z {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(A)<<5 | 4
	d = n + 16
j:
	if c < 4 {
		G = z
		goto k
	}
	B = 0
	e = B
	C = B
l:
	f = d + e
	g = j + e
	S = *(*int64)(unsafe.Add(a, uint32(g)))
	if S == 0 {
		goto m
	}
	T = S
n:
	*(*int64)(unsafe.Add(a, uint32(f))) = T
	D = 8
	U = *(*int64)(unsafe.Add(a, uint32(g+D)))
	if U == 0 {
		goto o
	}
	V = U
p:
	*(*int64)(unsafe.Add(a, uint32(f+D))) = V
	E = 16
	W = *(*int64)(unsafe.Add(a, uint32(g+E)))
	if W == 0 {
		goto q
	}
	X = W
r:
	*(*int64)(unsafe.Add(a, uint32(f+E))) = X
	F = 24
	Y = *(*int64)(unsafe.Add(a, uint32(g+F)))
	if Y == 0 {
		goto s
	}
	Z = Y
t:
	*(*int64)(unsafe.Add(a, uint32(f+F))) = Z
	o = C + 4
	if l&2147483644 != o {
		e = e + 32
		C = o
		goto l
	}
	if y == 0 {
		goto u
	}
	G = o
k:
	H = G << 3
	p = d + H
	q = i + (t + H)
	I = y
v:
	aa = *(*int64)(unsafe.Add(a, uint32(q)))
	if aa == 0 {
		goto w
	}
	ab = aa
x:
	*(*int64)(unsafe.Add(a, uint32(p))) = ab
	J = 8
	K = I + -1
	if K != 0 {
		p = p + J
		q = q + J
		I = K
		goto v
	}
u:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn1718(m, l0, b+32, b+16, b, c, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	ac = *(*int64)(unsafe.Add(a, uint32(d+-8)))
	L = int32(1) << (uint(base.I32_wrap_i64(ac)) % 32)
	h = d - L
	r = int32(int64(base.I32_wrap_i64(int64(uint64(ac)>>5))) + int64(L))
	if 32768 < uint32(r+4) {
		goto y
	}
	N = 32 - base.I32_clz(r+3)
	O = N & 65535 << 2
	ag = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(N)&65535)%64))+-4))) = ag
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[113]))) = h
z:
	goto b
g:
	l = c
	goto h
i:
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = 48
	d = ae
	goto j
m:
	T = -2251799813685248
	goto n
o:
	V = -2251799813685248
	goto p
q:
	X = -2251799813685248
	goto r
s:
	Z = -2251799813685248
	goto t
w:
	ab = -2251799813685248
	goto x
c:
	return
d:
	goto z
y:
	P = 16
	Q = 32 - base.I32_clz(int32(uint32(r+65543)>>(uint(P)%32))+-1)
	R = Q & 65535 << 2
	ah = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(Q)&65535)%64))<<(uint(P)%32)+-4))) = ah
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[114]))) = h
	goto d
}
func Fn2462(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
					Fn2670(m, d, b, 0, z+49)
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
func Fn2510(m *base.Module, l0 int32) int32 {
	a := m.M
	var ee, n, bq, br, ef, eg, H, eh, bs, bt, I, aD, ei, bu, bv, bw int32
	var bx, by, ej, ek, bz, bA, aE, el, o, bB, em, aF, p, bC, b, J int32
	var K, bD, aG, bE, aH, aI, aJ, bF, L, bG, N, c, aK, bH, aL, bI int32
	var bJ, bK, bL, bM, bN, aM, bO, O, q, bP, bQ, bR, bS, bT, bU, aN int32
	var bV, bW, P, l, k, bX, bY, bZ, en, aO, r, eo, ep, b0, eq, er int32
	var b1, b2, b3, b4, b5, es, et, Q, eu, b6, b7, R, aP, ev, b8, b9 int32
	var ca, cb, cc, ew, ex, cd, ce, aQ, ey, s, cf, ez, aR, t, cg, d int32
	var S, T, ch, aS, ci, aT, aU, aV, cj, U, ck, V, e, aW, cl, aX int32
	var cm, cn, co, cp, cq, cr, aY, cs, W, u, ct, cu, cv, cw, cx, cy int32
	var aZ, cz, cA, X, Y, Z, eA, cB, eB, eC, eD, eE, aa, cC, cD, eF int32
	var eG, ab, eH, cE, cF, ac, a0, eI, cG, cH, cI, cJ, cK, eJ, eK, cL int32
	var cM, a1, eL, v, cN, eM, a2, w, cO, f, ad, ae, cP, a3, cQ, a4 int32
	var a5, a6, cR, af, cS, ag, g, a7, cT, a8, cU, cV, cW, cX, cY, cZ int32
	var a9, c0, ah, x, c1, c2, c3, c4, c5, c6, ba, c7, c8, ai, y, c9 int32
	var da, db, eN, eO, aj, eP, dc, dd, ak, bb, eQ, de, df, dg, dh, di int32
	var eR, eS, dj, dk, bc, eT, z, dl, eU, bd, A, dm, h, al, am, dn int32
	var be, do, bf, bg, bh, dp, an, dq, ao, i, bi, dr, bj, ds, dt, du int32
	var dv, dw, dx, bk, dy, ap, B, dz, dA, dB, dC, dD, dE, bl, dF, dG int32
	var aq, C, eV, dH, D, bm, eW, E, dI, ar, eX, dJ, eY, eZ, dK, bn int32
	var e0 int32
	var as, e1, e2, e3, e4, e5, dL, e6, e7, e8, at, e9, fa, fb, fc, fd int64
	var dM, fe, ff, F, fg, dN, G, dO, bo, dP, dQ, fh, dR, dS, dT, dU int64
	var dV, dW, dX, dY, dZ, j, fi, au, d0, fj, av, d1, fk, aw, d2, fl int64
	var ax, d3, fm, ay, d4, fn, az, d5, fo, aA, d6, fp, d7, fq, d8, d9 int64
	var ea, aB, fr, fs, ft, fu, fv, eb, fw, fx, aC, fy, fz, fA, fB, fC int64
	var ec, fD, fE, bp, fF, ed, fG int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ef, ei, es, ev, eA, eB, eC, eF, eI, eN, eQ, eX, e0
	ee = m.G0
	n = ee - 16
	m.G0 = n
	if l0 != 1 {
		goto S
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[115]))
	if br == bq {
		P = bq
		goto a
	}
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[116]))
	H = int32(uint32(eg) >> 6)
	eh = *(*int32)(unsafe.Add(a, _consts[102]))
	bs = int32(uint32(eh) >> 19)
	if uint32(bs) < uint32(H) {
		goto k
	}
	bt = bs - H + 1
	I = H<<3 + 17001408
	aD = 0 - H<<6
T:
	as = *(*int64)(unsafe.Add(a, uint32(I)))
	if as == 0 {
		goto U
	}
	ei = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = br + -1
	*(*int64)(unsafe.Add(a, uint32(I))) = (as + -1) & as
	bu = base.I32_wrap_i64(base.I64_ctz(as)) - aD
	*(*int32)(unsafe.Add(a, _consts[116])) = bu + 1
	l = bu
e:
	if uint32(l0) < 2 {
		Z = l
		goto l
	}
	if l != 0 {
		Z = l
		goto l
	}
	k = 2
V:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[117]))))
	if bX == 0 {
		goto W
	}
	bY = bX
X:
	bZ = bY + -1
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[117]))) = uint8(bZ)
	en = *(*int32)(unsafe.Add(a, uint32(k<<5+17066992+bZ&255<<2)))
	aO = 0
Y:
	r = en + aO
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*uint8)(unsafe.Add(a, uint32(r+ep))) = uint8(eo)
	b0 = int32(uint32(r)>>3) & 536870904
	e8 = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[118]))) = int64(1)<<(uint(base.I64_extend_i32_u(r))%64) | e8
	eq = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = eq + 1
	er = *(*int32)(unsafe.Add(a, _consts[116]))
	if uint32(er) <= uint32(r) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = r
Z:
	b1 = aO + 1
	if k != b1 {
		aO = b1
		goto Y
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[117]))))
	if b2 != 0 {
		bY = b2
		goto X
	}
W:
	b3 = k + 1
	if b3 != 17 {
		k = b3
		goto V
	}
	if l0 != 1 {
		goto aa
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[115]))
	if b5 == b4 {
		X = b4
		goto b
	}
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[116]))
	Q = int32(uint32(et) >> 6)
	eu = *(*int32)(unsafe.Add(a, _consts[102]))
	b6 = int32(uint32(eu) >> 19)
	if uint32(b6) < uint32(Q) {
		goto m
	}
	b7 = b6 - Q + 1
	R = Q<<3 + 17001408
	aP = 0 - Q<<6
ab:
	at = *(*int64)(unsafe.Add(a, uint32(R)))
	if at == 0 {
		goto ac
	}
	ev = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = b5 + -1
	*(*int64)(unsafe.Add(a, uint32(R))) = (at + -1) & at
	b8 = base.I32_wrap_i64(base.I64_ctz(at)) - aP
	*(*int32)(unsafe.Add(a, _consts[116])) = b8 + 1
	Y = b8
f:
	Z = Y
l:
	F = base.I64_extend_i32_u(l0) << 13
	if Z != 0 {
		ar = Z
		goto g
	}
	eA = 0
	cB = 1
	fg = *(*int64)(unsafe.Add(a, _consts[119]))
	dN = fg + F
	G = *(*int64)(unsafe.Add(a, _consts[109]))
	dO = 134217728
	if uint64(dO) < uint64(G) {
		goto ad
	}
	bo = dO
ae:
	dP = 268435456
	if uint64(bo) < uint64(dP) {
		goto af
	}
	dQ = dP
ag:
	if dQ < dN {
		aa = cB
		goto h
	}
	eB = 0
	fh = *(*int64)(unsafe.Add(a, _consts[120]))
	dR = *(*int64)(unsafe.Add(a, _consts[121]))
	dS = *(*int64)(unsafe.Add(a, _consts[122]))
	dT = *(*int64)(unsafe.Add(a, _consts[123]))
	dU = *(*int64)(unsafe.Add(a, _consts[124]))
	dV = *(*int64)(unsafe.Add(a, _consts[125]))
	dW = *(*int64)(unsafe.Add(a, _consts[126]))
	dX = *(*int64)(unsafe.Add(a, _consts[127]))
	dY = *(*int64)(unsafe.Add(a, _consts[128]))
	if uint64(dY) < uint64(G) {
		goto ah
	}
	dZ = G
ai:
	eC = 0
	j = *(*int64)(unsafe.Add(a, _consts[129]))
	fi = *(*int64)(unsafe.Add(a, _consts[130]))
	if j-fi < 8 {
		goto aj
	}
	au = G
ak:
	if uint64(dX) < uint64(au) {
		goto al
	}
	d0 = au
am:
	fj = *(*int64)(unsafe.Add(a, _consts[131]))
	if j-fj < 8 {
		goto an
	}
	av = au
ao:
	if uint64(dW) < uint64(av) {
		goto ap
	}
	d1 = av
aq:
	fk = *(*int64)(unsafe.Add(a, _consts[132]))
	if j-fk < 8 {
		goto ar
	}
	aw = av
as:
	if uint64(dV) < uint64(aw) {
		goto at
	}
	d2 = aw
au:
	fl = *(*int64)(unsafe.Add(a, _consts[133]))
	if j-fl < 8 {
		goto av
	}
	ax = aw
aw:
	if uint64(dU) < uint64(ax) {
		goto ax
	}
	d3 = ax
ay:
	fm = *(*int64)(unsafe.Add(a, _consts[134]))
	if j-fm < 8 {
		goto az
	}
	ay = ax
aA:
	if uint64(dT) < uint64(ay) {
		goto aB
	}
	d4 = ay
aC:
	fn = *(*int64)(unsafe.Add(a, _consts[135]))
	if j-fn < 8 {
		goto aD
	}
	az = ay
aE:
	if uint64(dS) < uint64(az) {
		goto aF
	}
	d5 = az
aG:
	fo = *(*int64)(unsafe.Add(a, _consts[136]))
	if j-fo < 8 {
		goto aH
	}
	aA = az
aI:
	if uint64(dR) < uint64(aA) {
		goto aJ
	}
	d6 = aA
aK:
	fp = *(*int64)(unsafe.Add(a, _consts[137]))
	if j-fp < 8 {
		goto aL
	}
	d7 = aA
aM:
	fq = *(*int64)(unsafe.Add(a, _consts[108]))
	d8 = d7 << (uint(base.I64_extend_i32_u(base.B2i32(25 < fq))) % 64)
	d9 = 268435456
	if uint64(d8) < uint64(d9) {
		goto aN
	}
	ea = d9
aO:
	if ea < fh {
		aa = cB
		goto h
	}
	eD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[102]))
	if uint32(eE) < 1073741825 {
		aa = eD
		goto h
	}
	aa = base.B2i32(67108864 < dN)
h:
	if aa == 0 {
		goto aP
	}
	Fn2511(m, 0)
	a = m.M
	if l0 != 1 {
		goto aQ
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[115]))
	if cD == cC {
		ai = cC
		goto c
	}
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[116]))
	ab = int32(uint32(eG) >> 6)
	eH = *(*int32)(unsafe.Add(a, _consts[102]))
	cE = int32(uint32(eH) >> 19)
	if uint32(cE) < uint32(ab) {
		goto n
	}
	cF = cE - ab + 1
	ac = ab<<3 + 17001408
	a0 = 0 - ab<<6
aR:
	aB = *(*int64)(unsafe.Add(a, uint32(ac)))
	if aB == 0 {
		goto aS
	}
	eI = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = cD + -1
	*(*int64)(unsafe.Add(a, uint32(ac))) = (aB + -1) & aB
	cG = base.I32_wrap_i64(base.I64_ctz(aB)) - a0
	*(*int32)(unsafe.Add(a, _consts[116])) = cG + 1
	y = cG
i:
	if y != 0 {
		ar = y
		goto g
	}
aP:
	c9 = *(*int32)(unsafe.Add(a, _consts[102]))
	if uint64(F+base.I64_extend_i32_u(c9)) < 134217729 {
		D = c9
		goto aT
	}
	Fn2511(m, 0)
	a = m.M
	if l0 != 1 {
		goto aU
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[115]))
	if db == da {
		aq = da
		goto d
	}
	eN = 0
	eO = *(*int32)(unsafe.Add(a, _consts[116]))
	aj = int32(uint32(eO) >> 6)
	eP = *(*int32)(unsafe.Add(a, _consts[102]))
	dc = int32(uint32(eP) >> 19)
	if uint32(dc) < uint32(aj) {
		goto o
	}
	dd = dc - aj + 1
	ak = aj<<3 + 17001408
	bb = 0 - aj<<6
aV:
	aC = *(*int64)(unsafe.Add(a, uint32(ak)))
	if aC == 0 {
		goto aW
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = db + -1
	*(*int64)(unsafe.Add(a, uint32(ak))) = (aC + -1) & aC
	de = base.I32_wrap_i64(base.I64_ctz(aC)) - bb
	*(*int32)(unsafe.Add(a, _consts[116])) = de + 1
	C = de
j:
	if C != 0 {
		ar = C
		goto g
	}
	eV = 0
	dH = *(*int32)(unsafe.Add(a, _consts[102]))
	if 134217728 < uint64(F+base.I64_extend_i32_u(dH)) {
		dJ = eV
		goto aX
	}
	D = dH
aT:
	bm = *(*int32)(unsafe.Add(a, _consts[138]))
	if uint32(bm) <= uint32(D) {
		E = D
		goto p
	}
	eW = *(*int32)(unsafe.Add(a, _consts[139]))
	if uint32(D+l0<<13) <= uint32(eW) {
		E = D
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = bm
	E = bm
p:
	bp = F + base.I64_extend_i32_u(E)
	fF = *(*int64)(unsafe.Add(a, _consts[140]))
	if uint64(bp) <= uint64(fF) {
		goto aY
	}
	ed = bp&70368743129088 + 1048576
	if 134217729 <= uint64(bp) {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, _consts[140])) = ed
aY:
	dI = 13
	*(*int32)(unsafe.Add(a, _consts[102])) = E + l0<<(uint(dI)%32)
	ar = int32(uint32(E) >> (uint(dI) % 32))
g:
	eX = 0
	fG = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, _consts[119])) = fG + F
	dJ = ar
aX:
	m.G0 = n + 16
	return dJ
a:
	l = P
	goto e
S:
	if 16 < uint32(l0) {
		goto q
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[117]))))
	if bx == 0 {
		goto q
	}
	by = bx + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[117]))) = uint8(by)
	ej = *(*int32)(unsafe.Add(a, uint32(l0<<5+by&255<<2)+uint32(_consts[141])))
	P = ej
	goto a
k:
	bw = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = bw
	l = bw
	goto e
U:
	bv = bt + -1
	if bv != 0 {
		bt = bv
		I = I + 8
		aD = aD + -64
		goto T
	}
	goto k
q:
	ek = 0
	bz = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(bz) < uint32(l0) {
		P = ek
		goto a
	}
	bA = 0
	aE = *(*int32)(unsafe.Add(a, _consts[142]))
	el = *(*int32)(unsafe.Add(a, _consts[5]))
	o = int32(uint32(el) >> 13)
	if uint32(o) < uint32(aE) {
		goto a0
	}
	bB = o
a1:
	em = *(*int32)(unsafe.Add(a, _consts[102]))
	aF = int32(uint32(em) >> 13)
	if uint32(aE) < uint32(aF) {
		goto a2
	}
	p = o
a3:
	if uint32(aF) <= uint32(p) {
		L = bA
		goto r
	}
	bC = 0
	b = p
	J = bC
	K = bC
a4:
	bD = b & 63
	if bD|J != 0 {
		goto s
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3))+uint32(_consts[118])))
	if e1 != 0 {
		goto s
	}
	aH = b | 63
	aI = 0
	aJ = K
t:
	bF = aH + 1
	if uint32(bF) < uint32(aF) {
		b = bF
		J = aI
		K = aJ
		goto a4
	}
	L = 0
r:
	if L != 0 {
		bO = bA
		O = L
		goto a5
	}
	if uint32(p) <= uint32(o) {
		goto u
	}
	bG = 0
	N = bG
	c = o
	aK = bG
a6:
	bH = c & 63
	if bH|N != 0 {
		goto a7
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(c)>>3))+uint32(_consts[118])))
	if e3 == 0 {
		goto a8
	}
a7:
	e4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(c)>>3)&536870904)+uint32(_consts[118])))
	if int64(uint64(e4)>>(uint(base.I64_extend_i32_u(bH))%64))&1 == 0 {
		bJ = c
		goto v
	}
	if N != 0 {
		goto a9
	}
	aL = c
ba:
	bI = N + 1
	if bI != l0 {
		bK = bI
		bL = c
		bM = aL
		goto w
	}
	aM = aL
bb:
	bO = base.B2i32(aM == 0)
	O = aM
a5:
	if bO != 0 {
		P = 0
		goto a
	}
	if l0 == 0 {
		goto bc
	}
	q = O
	bP = l0 & -2
bd:
	bQ = 3
	bR = 536870904
	bS = int32(uint32(q)>>(uint(bQ)%32)) & bR
	e5 = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[118])))
	dL = -2
	*(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[118]))) = e5 & base.I64_rotl(dL, base.I64_extend_i32_u(q))
	bT = q + 1
	bU = int32(uint32(bT)>>(uint(bQ)%32)) & bR
	e6 = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[118]))) = e6 & base.I64_rotl(dL, base.I64_extend_i32_u(bT))
	aN = q + 2
	bV = bP + -2
	if bV != 0 {
		q = aN
		bP = bV
		goto bd
	}
	if l0&1 == 0 {
		goto be
	}
	bW = int32(uint32(aN)>>3) & 536870904
	e7 = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[118]))) = e7 & base.I64_rotl(int64(-2), base.I64_extend_i32_u(aN))
be:
	*(*int32)(unsafe.Add(a, _consts[115])) = bz - l0
bc:
	*(*int32)(unsafe.Add(a, _consts[142])) = O + l0
	l = O
	goto e
a0:
	bB = aE
	goto a1
a2:
	p = bB
	goto a3
s:
	e2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3)&536870904)+uint32(_consts[118])))
	if base.B2i32(int64(uint64(e2)>>(uint(base.I64_extend_i32_u(bD))%64))&1 == 0) != 0 {
		aH = b
		aI = 0
		aJ = K
		goto t
	}
	if J != 0 {
		goto bf
	}
	aG = b
bg:
	bE = J + 1
	if bE == l0 {
		L = aG
		goto r
	}
	aH = b
	aI = bE
	aJ = aG
	goto t
bf:
	aG = K
	goto bg
u:
	aM = 0
	goto bb
w:
	bN = bL + 1
	if uint32(bN) < uint32(p) {
		N = bK
		c = bN
		aK = bM
		goto a6
	}
	goto u
v:
	bK = 0
	bL = bJ
	bM = aK
	goto w
a8:
	bJ = c | 63
	goto v
a9:
	aL = aK
	goto ba
b:
	Y = X
	goto f
aa:
	if 16 < uint32(l0) {
		goto x
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[117]))))
	if cb == 0 {
		goto x
	}
	cc = cb + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[117]))) = uint8(cc)
	ew = *(*int32)(unsafe.Add(a, uint32(l0<<5+cc&255<<2)+uint32(_consts[141])))
	X = ew
	goto b
m:
	ca = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = ca
	Y = ca
	goto f
ac:
	b9 = b7 + -1
	if b9 != 0 {
		b7 = b9
		R = R + 8
		aP = aP + -64
		goto ab
	}
	goto m
x:
	ex = 0
	cd = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(cd) < uint32(l0) {
		X = ex
		goto b
	}
	ce = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[142]))
	ey = *(*int32)(unsafe.Add(a, _consts[5]))
	s = int32(uint32(ey) >> 13)
	if uint32(s) < uint32(aQ) {
		goto bh
	}
	cf = s
bi:
	ez = *(*int32)(unsafe.Add(a, _consts[102]))
	aR = int32(uint32(ez) >> 13)
	if uint32(aQ) < uint32(aR) {
		goto bj
	}
	t = s
bk:
	if uint32(aR) <= uint32(t) {
		U = ce
		goto y
	}
	cg = 0
	d = t
	S = cg
	T = cg
bl:
	ch = d & 63
	if ch|S != 0 {
		goto z
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(d)>>3))+uint32(_consts[118])))
	if e9 != 0 {
		goto z
	}
	aT = d | 63
	aU = 0
	aV = T
A:
	cj = aT + 1
	if uint32(cj) < uint32(aR) {
		d = cj
		S = aU
		T = aV
		goto bl
	}
	U = 0
y:
	if U != 0 {
		cs = ce
		W = U
		goto bm
	}
	if uint32(t) <= uint32(s) {
		goto B
	}
	ck = 0
	V = ck
	e = s
	aW = ck
bn:
	cl = e & 63
	if cl|V != 0 {
		goto bo
	}
	fb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(e)>>3))+uint32(_consts[118])))
	if fb == 0 {
		goto bp
	}
bo:
	fc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(e)>>3)&536870904)+uint32(_consts[118])))
	if int64(uint64(fc)>>(uint(base.I64_extend_i32_u(cl))%64))&1 == 0 {
		cn = e
		goto C
	}
	if V != 0 {
		goto bq
	}
	aX = e
br:
	cm = V + 1
	if cm != l0 {
		co = cm
		cp = e
		cq = aX
		goto D
	}
	aY = aX
bs:
	cs = base.B2i32(aY == 0)
	W = aY
bm:
	if cs != 0 {
		X = 0
		goto b
	}
	if l0 == 0 {
		goto bt
	}
	u = W
	ct = l0 & -2
bu:
	cu = 3
	cv = 536870904
	cw = int32(uint32(u)>>(uint(cu)%32)) & cv
	fd = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[118])))
	dM = -2
	*(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[118]))) = fd & base.I64_rotl(dM, base.I64_extend_i32_u(u))
	cx = u + 1
	cy = int32(uint32(cx)>>(uint(cu)%32)) & cv
	fe = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[118]))) = fe & base.I64_rotl(dM, base.I64_extend_i32_u(cx))
	aZ = u + 2
	cz = ct + -2
	if cz != 0 {
		u = aZ
		ct = cz
		goto bu
	}
	if l0&1 == 0 {
		goto bv
	}
	cA = int32(uint32(aZ)>>3) & 536870904
	ff = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[118]))) = ff & base.I64_rotl(int64(-2), base.I64_extend_i32_u(aZ))
bv:
	*(*int32)(unsafe.Add(a, _consts[115])) = cd - l0
bt:
	*(*int32)(unsafe.Add(a, _consts[142])) = W + l0
	Y = W
	goto f
bh:
	cf = aQ
	goto bi
bj:
	t = cf
	goto bk
z:
	fa = *(*int64)(unsafe.Add(a, uint32(int32(uint32(d)>>3)&536870904)+uint32(_consts[118])))
	if base.B2i32(int64(uint64(fa)>>(uint(base.I64_extend_i32_u(ch))%64))&1 == 0) != 0 {
		aT = d
		aU = 0
		aV = T
		goto A
	}
	if S != 0 {
		goto bw
	}
	aS = d
bx:
	ci = S + 1
	if ci == l0 {
		U = aS
		goto y
	}
	aT = d
	aU = ci
	aV = aS
	goto A
bw:
	aS = T
	goto bx
B:
	aY = 0
	goto bs
D:
	cr = cp + 1
	if uint32(cr) < uint32(t) {
		V = co
		e = cr
		aW = cq
		goto bn
	}
	goto B
C:
	co = 0
	cp = cn
	cq = aW
	goto D
bp:
	cn = e | 63
	goto C
bq:
	aX = aW
	goto br
aZ:
	*(*int64)(unsafe.Add(a, uint32(n))) = ed
	eY = *(*int32)(unsafe.Add(a, _consts[104]))
	eZ = m.G0
	dK = 16
	bn = eZ - dK
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = n
	e0 = Fn2460(m, eY, 16784708, n)
	a = m.M
	m.G0 = bn + dK
	Fn2473(m)
	a = m.M
	Fn1654(m)
	a = m.M
	Fn1631(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	bo = G
	goto ae
af:
	dQ = bo
	goto ag
ah:
	dZ = dY
	goto ai
aj:
	au = dZ
	goto ak
al:
	d0 = dX
	goto am
an:
	av = d0
	goto ao
ap:
	d1 = dW
	goto aq
ar:
	aw = d1
	goto as
at:
	d2 = dV
	goto au
av:
	ax = d2
	goto aw
ax:
	d3 = dU
	goto ay
az:
	ay = d3
	goto aA
aB:
	d4 = dT
	goto aC
aD:
	az = d4
	goto aE
aF:
	d5 = dS
	goto aG
aH:
	aA = d5
	goto aI
aJ:
	d6 = dR
	goto aK
aL:
	d7 = d6
	goto aM
aN:
	ea = d8
	goto aO
c:
	y = ai
	goto i
aQ:
	if 16 < uint32(l0) {
		goto E
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[117]))))
	if cJ == 0 {
		goto E
	}
	cK = cJ + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[117]))) = uint8(cK)
	eJ = *(*int32)(unsafe.Add(a, uint32(l0<<5+cK&255<<2)+uint32(_consts[141])))
	ai = eJ
	goto c
n:
	cI = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = cI
	y = cI
	goto i
aS:
	cH = cF + -1
	if cH != 0 {
		cF = cH
		ac = ac + 8
		a0 = a0 + -64
		goto aR
	}
	goto n
E:
	eK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(cL) < uint32(l0) {
		ai = eK
		goto c
	}
	cM = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[142]))
	eL = *(*int32)(unsafe.Add(a, _consts[5]))
	v = int32(uint32(eL) >> 13)
	if uint32(v) < uint32(a1) {
		goto by
	}
	cN = v
bz:
	eM = *(*int32)(unsafe.Add(a, _consts[102]))
	a2 = int32(uint32(eM) >> 13)
	if uint32(a1) < uint32(a2) {
		goto bA
	}
	w = v
bB:
	if uint32(a2) <= uint32(w) {
		af = cM
		goto F
	}
	cO = 0
	f = w
	ad = cO
	ae = cO
bC:
	cP = f & 63
	if cP|ad != 0 {
		goto G
	}
	fr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(f)>>3))+uint32(_consts[118])))
	if fr != 0 {
		goto G
	}
	a4 = f | 63
	a5 = 0
	a6 = ae
H:
	cR = a4 + 1
	if uint32(cR) < uint32(a2) {
		f = cR
		ad = a5
		ae = a6
		goto bC
	}
	af = 0
F:
	if af != 0 {
		c0 = cM
		ah = af
		goto bD
	}
	if uint32(w) <= uint32(v) {
		goto I
	}
	cS = 0
	ag = cS
	g = v
	a7 = cS
bE:
	cT = g & 63
	if cT|ag != 0 {
		goto bF
	}
	ft = *(*int64)(unsafe.Add(a, uint32(int32(uint32(g)>>3))+uint32(_consts[118])))
	if ft == 0 {
		goto bG
	}
bF:
	fu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&536870904)+uint32(_consts[118])))
	if int64(uint64(fu)>>(uint(base.I64_extend_i32_u(cT))%64))&1 == 0 {
		cV = g
		goto J
	}
	if ag != 0 {
		goto bH
	}
	a8 = g
bI:
	cU = ag + 1
	if cU != l0 {
		cW = cU
		cX = g
		cY = a8
		goto K
	}
	a9 = a8
bJ:
	c0 = base.B2i32(a9 == 0)
	ah = a9
bD:
	if c0 != 0 {
		ai = 0
		goto c
	}
	if l0 == 0 {
		goto bK
	}
	x = ah
	c1 = l0 & -2
bL:
	c2 = 3
	c3 = 536870904
	c4 = int32(uint32(x)>>(uint(c2)%32)) & c3
	fv = *(*int64)(unsafe.Add(a, uint32(c4)+uint32(_consts[118])))
	eb = -2
	*(*int64)(unsafe.Add(a, uint32(c4)+uint32(_consts[118]))) = fv & base.I64_rotl(eb, base.I64_extend_i32_u(x))
	c5 = x + 1
	c6 = int32(uint32(c5)>>(uint(c2)%32)) & c3
	fw = *(*int64)(unsafe.Add(a, uint32(c6)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(c6)+uint32(_consts[118]))) = fw & base.I64_rotl(eb, base.I64_extend_i32_u(c5))
	ba = x + 2
	c7 = c1 + -2
	if c7 != 0 {
		x = ba
		c1 = c7
		goto bL
	}
	if l0&1 == 0 {
		goto bM
	}
	c8 = int32(uint32(ba)>>3) & 536870904
	fx = *(*int64)(unsafe.Add(a, uint32(c8)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(c8)+uint32(_consts[118]))) = fx & base.I64_rotl(int64(-2), base.I64_extend_i32_u(ba))
bM:
	*(*int32)(unsafe.Add(a, _consts[115])) = cL - l0
bK:
	*(*int32)(unsafe.Add(a, _consts[142])) = ah + l0
	y = ah
	goto i
by:
	cN = a1
	goto bz
bA:
	w = cN
	goto bB
G:
	fs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(f)>>3)&536870904)+uint32(_consts[118])))
	if base.B2i32(int64(uint64(fs)>>(uint(base.I64_extend_i32_u(cP))%64))&1 == 0) != 0 {
		a4 = f
		a5 = 0
		a6 = ae
		goto H
	}
	if ad != 0 {
		goto bN
	}
	a3 = f
bO:
	cQ = ad + 1
	if cQ == l0 {
		af = a3
		goto F
	}
	a4 = f
	a5 = cQ
	a6 = a3
	goto H
bN:
	a3 = ae
	goto bO
I:
	a9 = 0
	goto bJ
K:
	cZ = cX + 1
	if uint32(cZ) < uint32(w) {
		ag = cW
		g = cZ
		a7 = cY
		goto bE
	}
	goto I
J:
	cW = 0
	cX = cV
	cY = a7
	goto K
bG:
	cV = g | 63
	goto J
bH:
	a8 = a7
	goto bI
d:
	C = aq
	goto j
aU:
	if 16 < uint32(l0) {
		goto L
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[117]))))
	if dh == 0 {
		goto L
	}
	di = dh + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[117]))) = uint8(di)
	eR = *(*int32)(unsafe.Add(a, uint32(l0<<5+di&255<<2)+uint32(_consts[141])))
	aq = eR
	goto d
o:
	dg = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = dg
	C = dg
	goto j
aW:
	df = dd + -1
	if df != 0 {
		dd = df
		ak = ak + 8
		bb = bb + -64
		goto aV
	}
	goto o
L:
	eS = 0
	dj = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(dj) < uint32(l0) {
		aq = eS
		goto d
	}
	dk = 0
	bc = *(*int32)(unsafe.Add(a, _consts[142]))
	eT = *(*int32)(unsafe.Add(a, _consts[5]))
	z = int32(uint32(eT) >> 13)
	if uint32(z) < uint32(bc) {
		goto bP
	}
	dl = z
bQ:
	eU = *(*int32)(unsafe.Add(a, _consts[102]))
	bd = int32(uint32(eU) >> 13)
	if uint32(bc) < uint32(bd) {
		goto bR
	}
	A = z
bS:
	if uint32(bd) <= uint32(A) {
		an = dk
		goto M
	}
	dm = 0
	h = A
	al = dm
	am = dm
bT:
	dn = h & 63
	if dn|al != 0 {
		goto N
	}
	fy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(h)>>3))+uint32(_consts[118])))
	if fy != 0 {
		goto N
	}
	bf = h | 63
	bg = 0
	bh = am
O:
	dp = bf + 1
	if uint32(dp) < uint32(bd) {
		h = dp
		al = bg
		am = bh
		goto bT
	}
	an = 0
M:
	if an != 0 {
		dy = dk
		ap = an
		goto bU
	}
	if uint32(A) <= uint32(z) {
		goto P
	}
	dq = 0
	ao = dq
	i = z
	bi = dq
bV:
	dr = i & 63
	if dr|ao != 0 {
		goto bW
	}
	fA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(i)>>3))+uint32(_consts[118])))
	if fA == 0 {
		goto bX
	}
bW:
	fB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&536870904)+uint32(_consts[118])))
	if int64(uint64(fB)>>(uint(base.I64_extend_i32_u(dr))%64))&1 == 0 {
		dt = i
		goto Q
	}
	if ao != 0 {
		goto bY
	}
	bj = i
bZ:
	ds = ao + 1
	if ds != l0 {
		du = ds
		dv = i
		dw = bj
		goto R
	}
	bk = bj
b0:
	dy = base.B2i32(bk == 0)
	ap = bk
bU:
	if dy != 0 {
		aq = 0
		goto d
	}
	if l0 == 0 {
		goto b1
	}
	B = ap
	dz = l0 & -2
b2:
	dA = 3
	dB = 536870904
	dC = int32(uint32(B)>>(uint(dA)%32)) & dB
	fC = *(*int64)(unsafe.Add(a, uint32(dC)+uint32(_consts[118])))
	ec = -2
	*(*int64)(unsafe.Add(a, uint32(dC)+uint32(_consts[118]))) = fC & base.I64_rotl(ec, base.I64_extend_i32_u(B))
	dD = B + 1
	dE = int32(uint32(dD)>>(uint(dA)%32)) & dB
	fD = *(*int64)(unsafe.Add(a, uint32(dE)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(dE)+uint32(_consts[118]))) = fD & base.I64_rotl(ec, base.I64_extend_i32_u(dD))
	bl = B + 2
	dF = dz + -2
	if dF != 0 {
		B = bl
		dz = dF
		goto b2
	}
	if l0&1 == 0 {
		goto b3
	}
	dG = int32(uint32(bl)>>3) & 536870904
	fE = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[118]))) = fE & base.I64_rotl(int64(-2), base.I64_extend_i32_u(bl))
b3:
	*(*int32)(unsafe.Add(a, _consts[115])) = dj - l0
b1:
	*(*int32)(unsafe.Add(a, _consts[142])) = ap + l0
	C = ap
	goto j
bP:
	dl = bc
	goto bQ
bR:
	A = dl
	goto bS
N:
	fz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&536870904)+uint32(_consts[118])))
	if base.B2i32(int64(uint64(fz)>>(uint(base.I64_extend_i32_u(dn))%64))&1 == 0) != 0 {
		bf = h
		bg = 0
		bh = am
		goto O
	}
	if al != 0 {
		goto b4
	}
	be = h
b5:
	do = al + 1
	if do == l0 {
		an = be
		goto M
	}
	bf = h
	bg = do
	bh = be
	goto O
b4:
	be = am
	goto b5
P:
	bk = 0
	goto b0
R:
	dx = dv + 1
	if uint32(dx) < uint32(A) {
		ao = du
		i = dx
		bi = dw
		goto bV
	}
	goto P
Q:
	du = 0
	dv = dt
	dw = bi
	goto R
bX:
	dt = i | 63
	goto Q
bY:
	bj = bi
	goto bZ
}
func Fn2551(m *base.Module, l0 int32) {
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
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(ai+l0)))
	if c == Q {
		goto a
	}
	if c < 1 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	p = aj + int32(uint32(c)>>5)&67108832
	a5 = *(*int64)(unsafe.Add(a, uint32(p)))
	R = int32(uint32(c) >> 4)
	v = int64(1) << (uint(base.I64_extend_i32_u(R)) % 64)
	if a5&v == 0 {
		goto f
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[143]))
	if al == ak {
		goto k
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if a6&v == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = 1
k:
	ad = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if ad&v != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ad | v
f:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	if an == am {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, _consts[100]))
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
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(ay+c)+4))
	if h == c+16 {
		goto a
	}
	if h < 1 {
		goto a
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	if aA == az {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[100]))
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
	D = *(*int32)(unsafe.Add(a, _consts[0]))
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
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	q = aL + int32(uint32(d)>>5)&67108832
	a7 = *(*int64)(unsafe.Add(a, uint32(q)))
	w = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(d)>>4))) % 64)
	if a7&w == 0 {
		e = g
		f = d
		goto b
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[143]))
	if aN == aM {
		goto r
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if a8&w == 0 {
		e = g
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = 1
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
	aO = *(*int32)(unsafe.Add(a, _consts[145]))
	if aO != 0 {
		goto u
	}
	Fn2516(m, x, i)
	a = m.M
d:
	aT = *(*int32)(unsafe.Add(a, _consts[143]))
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
	aW = *(*int32)(unsafe.Add(a, _consts[145]))
	if aW != 0 {
		goto B
	}
	Fn2516(m, y, j)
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
	ab = *(*int32)(unsafe.Add(a, _consts[146]))
	u = *(*int32)(unsafe.Add(a, _consts[147]))
	a2 = *(*int32)(unsafe.Add(a, _consts[148]))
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
	*(*int32)(unsafe.Add(a, _consts[148])) = N
	a3 = 0
	O = Fn906(m, ab, N<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[146])) = O
	if O == a3 {
		goto F
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[147]))
	ac = O
	P = a4
C:
	*(*int32)(unsafe.Add(a, _consts[147])) = P + 1
	*(*int32)(unsafe.Add(a, uint32(ac+P<<2))) = l0
	m.G0 = b + 16
	return
i:
	aw = *(*int32)(unsafe.Add(a, _consts[12]))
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
	ar = *(*int32)(unsafe.Add(a, _consts[101]))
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
	aJ = *(*int32)(unsafe.Add(a, _consts[12]))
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
	aE = *(*int32)(unsafe.Add(a, _consts[101]))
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
	X = *(*int32)(unsafe.Add(a, _consts[5]))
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
	F = *(*int32)(unsafe.Add(a, _consts[149]))
	G = *(*int32)(unsafe.Add(a, _consts[150]))
	if G != 16 {
		goto L
	}
	k = F << 4
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151]))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152]))) = i
	bb = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[153]))) = x
	*(*int32)(unsafe.Add(a, _consts[149])) = (F + 1) & 15
	Fn2516(m, bb, aR)
	a = m.M
	goto d
g:
	goto d
L:
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = G + 1
	H = (F + G) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[151]))) = aS
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[152]))) = i
	*(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[153]))) = x
	goto g
v:
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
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
	J = *(*int32)(unsafe.Add(a, _consts[149]))
	K = *(*int32)(unsafe.Add(a, _consts[150]))
	if K != 16 {
		goto P
	}
	l = J << 4
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151]))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152]))) = j
	bc = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	*(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[153]))) = y
	*(*int32)(unsafe.Add(a, _consts[149])) = (J + 1) & 15
	Fn2516(m, bc, aZ)
	a = m.M
	goto e
h:
	goto e
P:
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = K + 1
	L = (J + K) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[151]))) = a0
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[152]))) = j
	*(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[153]))) = y
	goto h
F:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	N = u << 1
	goto E
}
func Fn2577(m *base.Module, l0 int32, l1 int32) int32 {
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
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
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
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	if aM != 0 {
		goto u
	}
	Fn2505(m)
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
	bO = *(*int32)(unsafe.Add(a, _consts[104]))
	bP = Fn2475(m, bO, 16784871, J)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	V = U
	goto s
c:
	ba = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(C+l0)+4))
	k = V << 3
	if k == ba {
		goto v
	}
	base.MemoryCopy(m, C+b, C+D, k)
v:
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(b) <= uint32(bb+-1) {
		f = h
		goto w
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[100]))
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
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bk+b+k, bj, af)
f:
	if D == l0+16 {
		goto B
	}
	c = D
C:
	bl = 0
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	if l == bl {
		goto a
	}
	if b < 1 {
		g = l
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, _consts[100]))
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
	by = *(*int32)(unsafe.Add(a, _consts[100]))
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
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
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
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	if al == bJ {
		goto g
	}
	if uint32(l0) < uint32(al) {
		goto L
	}
	bK = *(*int32)(unsafe.Add(a, _consts[7]))
	am = int32(uint32(l0) >> 5)
	an = bK + am&134217472 + am&224
	b0 = *(*int64)(unsafe.Add(a, uint32(an)))
	b1 = *(*int64)(unsafe.Add(a, uint32(an)+16))
	if b0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&(b1^-1) == 0 {
		goto g
	}
L:
	bL = *(*int32)(unsafe.Add(a, _consts[6]))
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(l0)>>9)))) = uint8(bM)
g:
	return b
t:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[67]))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[9]))))
	z = Z * 12
	q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[11])))
	if uint32(aW) <= uint32(q) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10]))) = q + aa
	aX = *(*int32)(unsafe.Add(a, _consts[12]))
	aY = 250
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(q)>>4)))) = uint8(aY)
	b = q
	goto c
N:
	b = Y
	goto c
O:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aT
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	bU = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(bU) >> 20)
	aU = *(*int32)(unsafe.Add(a, _consts[104]))
	aV = Fn2475(m, aU, 16784746, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10]))) = p + X
	aR = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(p)>>4)))) = uint8(W)
	Y = p
	goto h
u:
	aN = 0
	bQ = *(*int64)(unsafe.Add(a, _consts[105]))
	bR = *(*int64)(unsafe.Add(a, _consts[106]))
	ar = bQ + bR
	O = int64(*(*uint32)(unsafe.Add(a, _consts[107])))
	bS = *(*int64)(unsafe.Add(a, _consts[108]))
	if bS < 51 {
		Q = O
		goto Q
	}
	bT = *(*int64)(unsafe.Add(a, _consts[109]))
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
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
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
	*(*int64)(unsafe.Add(a, _consts[105])) = 0
	Fn2524(m, ar)
	a = m.M
ab:
	if uint32(i) < 8193 {
		goto ac
	}
	aO = Fn2525(m, i, W)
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[67]))))
	aP = Fn2523(m, x)
	a = m.M
	if aP == 0 {
		goto O
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[9]))))
	y = x * 12
	p = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[11])))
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
	a0 = *(*int32)(unsafe.Add(a, _consts[5]))
	if a0 != 0 {
		goto ad
	}
	Fn2505(m)
	a = m.M
	goto i
ae:
	b = ad
	goto c
af:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = a7
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	bZ = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bZ) >> 20)
	a8 = *(*int32)(unsafe.Add(a, _consts[104]))
	a9 = Fn2475(m, a8, 16784746, e)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = e + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10]))) = r + ac
	a5 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(r)>>4)))) = uint8(ab)
	ad = r
	goto j
ad:
	a1 = 0
	bV = *(*int64)(unsafe.Add(a, _consts[105]))
	bW = *(*int64)(unsafe.Add(a, _consts[106]))
	aA = bV + bW
	R = int64(*(*uint32)(unsafe.Add(a, _consts[107])))
	bX = *(*int64)(unsafe.Add(a, _consts[108]))
	if bX < 51 {
		T = R
		goto ah
	}
	bY = *(*int64)(unsafe.Add(a, _consts[109]))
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
	aF = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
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
	*(*int64)(unsafe.Add(a, _consts[105])) = 0
	Fn2524(m, aA)
	a = m.M
as:
	if uint32(j) < 8193 {
		goto at
	}
	a2 = Fn2525(m, j, ab)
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[67]))))
	a3 = Fn2523(m, A)
	a = m.M
	if a3 == 0 {
		goto af
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[9]))))
	B = A * 12
	r = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[11])))
	if uint32(a4) <= uint32(r) {
		j = ac
		goto i
	}
	goto ag
y:
	bh = *(*int32)(unsafe.Add(a, _consts[101]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+E*12)+8))
	s = bi << 13
	goto e
x:
	bf = *(*int32)(unsafe.Add(a, _consts[101]))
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
	bv = *(*int32)(unsafe.Add(a, _consts[12]))
	bw = 250
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(b)>>4)))) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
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
	bp = *(*int32)(unsafe.Add(a, _consts[101]))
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
	bG = *(*int32)(unsafe.Add(a, _consts[12]))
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
	bB = *(*int32)(unsafe.Add(a, _consts[101]))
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
func Fn2591(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ax, t, c, K, u, ay, v, az, b, L, j, N, aA, f, h, aB int32
	var aC, aD, w, aE, k, x, d, aF, aG, aH, O, P, Q, aI, aJ, l int32
	var aK, aL, aM, aN, R, S, y, n, aO, aP, aQ, g, i, aR, aS, aT int32
	var z, aU, o, A, e, aV, aW, aX, T, U, V, aY, aZ, p, a0, a1 int32
	var a2, a3, q, a4, B, W, a5, a6, a7, a8, X, Y, a9, Z, aa, ba int32
	var bb, bc, ab, ac, bd, C, be, bf, bg, D, bh, bi, ad, bj, bk, bl int32
	var bm, bn int32
	var bo float64
	var bp, bq, ae, E, br, bs, af, ag, F, ah, G, ai, aj, r, ak, al int64
	var am, bt, bu, bv, an, H, bw, bx, ao, ap, I, aq, J, ar, as, s int64
	var at, au, av, by, bz, bA, aw int64
	_, _, _, _, _, _ = aC, aK, aN, aS, a0, a3
	ax = m.G0
	t = ax - 16
	m.G0 = t
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(bo)
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	u = K + c
	ay = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = *(*int32)(unsafe.Add(a, uint32(K+ay)+8))
	az = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if az != 0 {
		goto a
	}
	if v != 0 {
		goto h
	}
	b = 195
i:
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	j = L << (uint(v) % 32)
	N = int32(int64(j) + int64(int32(4)))
	if uint32(N) < 8193 {
		goto j
	}
	aA = m.G0
	f = aA - 32
	m.G0 = f
	h = N
e:
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	if aB != 0 {
		goto k
	}
	Fn2505(m)
	a = m.M
	goto e
a:
	if v != 0 {
		goto l
	}
	aw = 195
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+c)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(bn)
	m.G0 = t + 16
	return
h:
	b = 67
	goto i
d:
	a4 = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	W = B + q
	*(*int32)(unsafe.Add(a, uint32(W))) = L
	if j == a4 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B+c)+4))
	base.MemoryCopy(m, W+4, B+a5+12, j)
n:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a7+c)+8)) = q
	if c == a6 {
		goto a
	}
	a8 = 0
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	if X == a8 {
		goto a
	}
	Y = int32(uint32(c) >> 4)
	if uint32(c) < uint32(X) {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[7]))
	Z = int32(uint32(c) >> 5)
	aa = a9 + Z&134217472 + Z&224
	bz = *(*int64)(unsafe.Add(a, uint32(aa)))
	bA = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if bz&(int64(1)<<(uint(base.I64_extend_i32_u(Y))%64))&(bA^-1) == 0 {
		goto p
	}
o:
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(c)>>9)))) = uint8(bb)
p:
	bc = *(*int32)(unsafe.Add(a, _consts[12]))
	ab = bc + Y
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac == 58 {
		goto a
	}
	if ac == 246 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[100]))
	C = int32(uint32(c) >> 13)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+C))))
	switch be + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto a
	}
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(j)+int64(int32(11))))>>3))+uint32(_consts[67]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[9]))))
	y = R * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[11])))
	if uint32(aO) <= uint32(n) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10]))) = n + S
	aP = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(n)>>4)))) = uint8(b)
	q = n
	goto d
t:
	q = l
	goto d
u:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aL
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	bt = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bt) >> 20)
	aM = *(*int32)(unsafe.Add(a, _consts[104]))
	aN = Fn2475(m, aM, 16784746, f)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = f + 32
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10]))) = d + k
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	if b == 250 {
		goto w
	}
	O = aG
x:
	if uint32(b) < 196 {
		goto y
	}
	P = O
z:
	if b != 0 {
		goto A
	}
	Q = -2
B:
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(d)>>4)))) = uint8(Q)
	if b != 0 {
		l = d
		goto b
	}
	if k == 0 {
		l = d
		goto b
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aJ+d, aI, k)
	l = d
	goto b
k:
	aC = 0
	bp = *(*int64)(unsafe.Add(a, _consts[105]))
	bq = *(*int64)(unsafe.Add(a, _consts[106]))
	ae = bp + bq
	E = int64(*(*uint32)(unsafe.Add(a, _consts[107])))
	br = *(*int64)(unsafe.Add(a, _consts[108]))
	if br < 51 {
		G = E
		goto C
	}
	bs = *(*int64)(unsafe.Add(a, _consts[109]))
	af = bs << 1
	ag = 134217728
	if af < ag {
		goto D
	}
	F = ag
E:
	if E < F {
		goto F
	}
	ah = E
G:
	G = ah
C:
	ai = 134217728
	aj = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	if uint64(aj) < uint64(ai) {
		goto H
	}
	r = 0
I:
	ak = 1048576
	if uint64(ak) < uint64(r) {
		goto J
	}
	al = ak
K:
	if uint64(r) < uint64(G) {
		goto L
	}
	am = G
M:
	if ae < am {
		goto N
	}
	*(*int64)(unsafe.Add(a, _consts[105])) = 0
	Fn2524(m, ae)
	a = m.M
N:
	if uint32(h) < 8193 {
		goto O
	}
	aD = Fn2525(m, h, b)
	a = m.M
	l = aD
	goto b
D:
	F = af
	goto E
F:
	ah = F
	goto G
H:
	r = int64(uint64(ai-aj) >> 2)
	goto I
J:
	al = r
	goto K
L:
	am = al
	goto M
O:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[67]))))
	aE = Fn2523(m, w)
	a = m.M
	if aE == 0 {
		goto u
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[9]))))
	x = w * 12
	d = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	if uint32(aF) <= uint32(d) {
		h = k
		goto e
	}
	goto v
w:
	O = b
	goto x
y:
	P = b
	goto z
A:
	Q = P
	goto B
s:
	aQ = m.G0
	g = aQ - 32
	m.G0 = g
	i = S
f:
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	if aR != 0 {
		goto P
	}
	Fn2505(m)
	a = m.M
	goto f
Q:
	q = p
	goto d
R:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = a1
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	by = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(by) >> 20)
	a2 = *(*int32)(unsafe.Add(a, _consts[104]))
	a3 = Fn2475(m, a2, 16784746, g)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10]))) = e + o
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[12]))
	if b == 250 {
		goto T
	}
	T = aW
U:
	if uint32(b) < 196 {
		goto V
	}
	U = T
W:
	if b != 0 {
		goto X
	}
	V = -2
Y:
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(e)>>4)))) = uint8(V)
	if b != 0 {
		p = e
		goto c
	}
	if o == 0 {
		p = e
		goto c
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aZ+e, aY, o)
	p = e
	goto c
P:
	aS = 0
	bu = *(*int64)(unsafe.Add(a, _consts[105]))
	bv = *(*int64)(unsafe.Add(a, _consts[106]))
	an = bu + bv
	H = int64(*(*uint32)(unsafe.Add(a, _consts[107])))
	bw = *(*int64)(unsafe.Add(a, _consts[108]))
	if bw < 51 {
		J = H
		goto Z
	}
	bx = *(*int64)(unsafe.Add(a, _consts[109]))
	ao = bx << 1
	ap = 134217728
	if ao < ap {
		goto aa
	}
	I = ap
ab:
	if H < I {
		goto ac
	}
	aq = H
ad:
	J = aq
Z:
	ar = 134217728
	as = int64(*(*uint32)(unsafe.Add(a, _consts[102])))
	if uint64(as) < uint64(ar) {
		goto ae
	}
	s = 0
af:
	at = 1048576
	if uint64(at) < uint64(s) {
		goto ag
	}
	au = at
ah:
	if uint64(s) < uint64(J) {
		goto ai
	}
	av = J
aj:
	if an < av {
		goto ak
	}
	*(*int64)(unsafe.Add(a, _consts[105])) = 0
	Fn2524(m, an)
	a = m.M
ak:
	if uint32(i) < 8193 {
		goto al
	}
	aT = Fn2525(m, i, b)
	a = m.M
	p = aT
	goto c
aa:
	I = ao
	goto ab
ac:
	aq = I
	goto ad
ae:
	s = int64(uint64(ar-as) >> 2)
	goto af
ag:
	au = s
	goto ah
ai:
	av = au
	goto aj
al:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[67]))))
	aU = Fn2523(m, z)
	a = m.M
	if aU == 0 {
		goto R
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[9]))))
	A = z * 12
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[11])))
	if uint32(aV) <= uint32(e) {
		i = o
		goto f
	}
	goto S
T:
	T = b
	goto U
V:
	U = b
	goto W
X:
	V = U
	goto Y
g:
	bl = 58
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(bl)
	goto a
r:
	if c&8191 != 0 {
		goto a
	}
	goto g
q:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[101]))
	D = bg + C*12
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	if bh&8 == bf {
		ad = C
		goto am
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ad = bi
am:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	bk = base.I32_rem_u_s(c-ad<<13, bj)
	if bk == 0 {
		goto g
	}
	goto a
l:
	aw = 67
	goto m
}
func Fn2605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z int64
	var d, e, f, k, A, i, l, B, j, R, h, C, D, n, o, E int32
	var S, T, F, G, H, p, q, r, s, t, I, U, V, u, W, X int32
	var v, J, K, L, N, w, x, O, P, Q, b int32
	var Y, Z, aa, ab, ac, ad, ae, c, af, ag, ah, g float64
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_wrap_i64(y)
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	e = base.I32_wrap_i64(z)
	if e|128 != 195 {
		goto e
	}
	if d|128 == 195 {
		goto f
	}
	return 3
e:
	w = 3
	if uint32(e) < uint32(w) {
		goto g
	}
	if e != 7 {
		b = w
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(aa) != 0 {
		b = w
		goto a
	}
g:
	x = 3
	if uint32(d) < uint32(x) {
		goto h
	}
	if d != 7 {
		b = x
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ab) != 0 {
		b = x
		goto a
	}
h:
	if z != 1 {
		goto i
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = ac
b:
	if y != 1 {
		goto j
	}
	af = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = af
d:
	P = 2
	if base.F64_ne(c, c) != 0 {
		b = P
		goto a
	}
	if base.F64_ne(g, g) != 0 {
		b = P
		goto a
	}
	if base.F64_lt(c, g) != 0 {
		goto k
	}
	Q = base.F64_gt(c, g)
l:
	b = Q
a:
	return b
f:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = base.I32_trunc_sat_f64_u(Y)
	A = f + k
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = base.I32_trunc_sat_f64_u(Z)
	B = f + l
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	R = base.B2i32(uint32(i) < uint32(j))
	if uint32(i) < uint32(j) {
		goto m
	}
	h = j
n:
	if e != 195 {
		goto o
	}
	if d == 195 {
		goto p
	}
o:
	if h == 0 {
		goto c
	}
	C = 4
	q = k
	r = l
	s = l + C
	t = k + C
	I = h
q:
	if e != 67 {
		goto r
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f+q+4))))
	u = U
s:
	if d != 67 {
		goto t
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(f+r+4))))
	v = W
u:
	if u != v {
		goto v
	}
	J = 2
	K = 1
	L = I + -1
	if L == 0 {
		goto c
	}
	q = q + J
	r = r + J
	s = s + K
	t = t + K
	I = L
	goto q
m:
	h = i
	goto n
c:
	return base.B2i32(uint32(j) < uint32(i)) - R
p:
	D = 4
	if h == 0 {
		goto w
	}
	n = A + D
	o = B + D
	E = h
x:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	F = S - T
	if F != 0 {
		p = F
		goto y
	}
	G = 1
	H = E + -1
	if H != 0 {
		n = n + G
		o = o + G
		E = H
		goto x
	}
w:
	p = 0
y:
	if p == 0 {
		goto c
	}
	return p>>31 | 1
v:
	if uint32(u) < uint32(v) {
		goto z
	}
	N = 1
A:
	return N
r:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f+t))))
	u = V
	goto s
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f+s))))
	v = X
	goto u
z:
	N = -1
	goto A
i:
	switch e + -2 {
	case 0:
		goto B
	default:
	case 5:
		goto C
	}
D:
	c = math.Float64frombits(uint64(0x7ff8000000000000))
	goto b
C:
	ae = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(ae) != 0 {
		goto D
	}
	c = float64(0)
	goto b
B:
	ad = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ad))
	goto b
j:
	O = 2
	switch d + -2 {
	case 0:
		goto E
	default:
		b = O
		goto a
	case 5:
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		b = O
		goto a
	}
	g = float64(0)
	goto d
E:
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ag))
	goto d
k:
	Q = -1
	goto l
}
func Fn2615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, C, e, l, D, n, f, o, p, q, g, d, E, h, F, G int32
	var H, r, s, I, t, u, J, K, L, v, N, O, i, P, Q, R int32
	var j, S, T, w, U, V, W int32
	var X, x, y, z, A, B, k, Y, Z, aa int64
	var c float64
	b = Fn2481(m, 2, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	X = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+116)))
	*(*int64)(unsafe.Add(a, uint32(b+e))) = X
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	y = x + -1
	if 3 < uint64(y) {
		goto b
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto g
	}
	z = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(z) {
		goto h
	}
	A = z
i:
	g = e
	k = A
d:
	d = g + b
	E = 11
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l2
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*uint8)(unsafe.Add(a, uint32(F+b)+33)) = uint8(h)
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(G+b)+40)) = Y
	if b == h {
		goto a
	}
	H = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	if r == H {
		goto a
	}
	s = int32(uint32(b) >> 4)
	if uint32(b) < uint32(r) {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	t = int32(uint32(b) >> 5)
	u = I + t&134217472 + t&224
	Z = *(*int64)(unsafe.Add(a, uint32(u)))
	aa = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if Z&(int64(1)<<(uint(base.I64_extend_i32_u(s))%64))&(aa^-1) == 0 {
		goto k
	}
j:
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(b)>>9)))) = uint8(K)
k:
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	v = L + s
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch N + -246 {
	case 0, 2:
		goto a
	default:
	}
	O = *(*int32)(unsafe.Add(a, _consts[100]))
	i = int32(uint32(b) >> 13)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+i))))
	switch P + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
a:
	return b
c:
	return 0
b:
	g = e
	k = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
g:
	if base.F64_ge(c, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
n:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	p = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
	q = e
o:
	g = q
	k = base.I64_extend_i32_u(p) | -2212217395085312
	goto d
h:
	A = 9221120237041090560
	goto i
e:
	l = Fn2481(m, 0, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	f = l + n
	B = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f))) = base.F64_lt(c, float64(0))
	if uint64(B) < 4294967296 {
		goto p
	}
	o = 2
q:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	p = l
	q = n
	goto o
p:
	o = 1
	goto q
f:
	W = 248
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(W)
	goto a
m:
	if b&8191 != 0 {
		goto a
	}
	goto f
l:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[101]))
	j = R + i*12
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if S&8 == Q {
		w = i
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	w = T
r:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	V = base.I32_rem_u_s(b-w<<13, U)
	if V == 0 {
		goto f
	}
	goto a
	goto a
}
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, c, b, j, y, k, l, z, n, o, A, B, C, p, D int32
	var E, d, F, G, H, e, I, J, q, K, L, N, O, P, Q, r int32
	var s, R, t, u, S, T, U, v, w, V, f, W, X, Y, g, Z int32
	var aa, x, ab, ac, ad int32
	var ae, af, ag, ah int64
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = h + l0
	if l2 != 0 {
		goto e
	}
	c = 12
f:
	b = *(*int32)(unsafe.Add(a, uint32(i+c)))
	if b != 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	j = 8
i:
	*(*int32)(unsafe.Add(a, uint32(i+j))) = l1
b:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(P+l0+c))) = l1
	if l0 == O {
		goto a
	}
	Q = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	if r == Q {
		goto a
	}
	s = int32(uint32(l0) >> 4)
	if uint32(l0) < uint32(r) {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	t = int32(uint32(l0) >> 5)
	u = R + t&134217472 + t&224
	ag = *(*int64)(unsafe.Add(a, uint32(u)))
	ah = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if ag&(int64(1)<<(uint(base.I64_extend_i32_u(s))%64))&(ah^-1) == 0 {
		goto k
	}
j:
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(l0)>>9)))) = uint8(T)
k:
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	v = U + s
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if w == 32 {
		goto a
	}
	if w == 246 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[100]))
	f = int32(uint32(l0) >> 13)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+f))))
	switch W + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(h+b)+24)) = l1
	y = 0
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	if k == y {
		goto b
	}
	l = int32(uint32(b) >> 4)
	if uint32(b) < uint32(k) {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	n = int32(uint32(b) >> 5)
	o = z + n&134217472 + n&224
	ae = *(*int64)(unsafe.Add(a, uint32(o)))
	af = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if ae&(int64(1)<<(uint(base.I64_extend_i32_u(l))%64))&(af^-1) == 0 {
		goto o
	}
n:
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(b)>>9)))) = uint8(B)
o:
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	p = C + l
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch D + -246 {
	case 0, 2:
		goto b
	default:
	}
	E = *(*int32)(unsafe.Add(a, _consts[100]))
	d = int32(uint32(b) >> 13)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+d))))
	switch F + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto b
	}
e:
	c = 20
	goto f
h:
	j = 16
	goto i
c:
	N = 248
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(N)
	goto b
q:
	if b&8191 != 0 {
		goto b
	}
	goto c
p:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[101]))
	e = H + d*12
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if I&8 == G {
		q = d
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = J
r:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	L = base.I32_rem_u_s(b-q<<13, K)
	if L == 0 {
		goto c
	}
	goto b
d:
	ad = 32
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ad)
	goto a
m:
	if l0&8191 != 0 {
		goto a
	}
	goto d
l:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[101]))
	g = Y + f*12
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if Z&8 == X {
		x = f
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = aa
s:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	ac = base.I32_rem_u_s(l0-x<<13, ab)
	if ac == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn2631(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, j, F, k, G, H, I, f, J, K, l, L, N, O, P, n int32
	var Q, R, S, T, U, g, d, o, V, W, h, p, q, X, Y, Z int32
	var e, aa, ab, ac, c, r, ad, ae, af, ag, ah, s, t, ai, aj, ak int32
	var u, v, al, am, an, w, x, ao, ap, aq, ar, as, y, at int32
	var b float64
	var z, A, B, C, D, i int64
	_, _, _, _, _ = F, I, K, X, aq
	E = 0
	j = *(*int32)(unsafe.Add(a, _consts[155]))
	if j == E {
		goto d
	}
	F = 0
	k = j + -1
	*(*int32)(unsafe.Add(a, _consts[155])) = k
	G = *(*int32)(unsafe.Add(a, _consts[160]))
	H = *(*int32)(unsafe.Add(a, uint32(G+k<<2)))
	d = H
e:
	b = *(*float64)(unsafe.Add(a, uint32(l0)))
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	A = z + -1
	if 3 < uint64(A) {
		goto a
	}
	switch base.I32_wrap_i64(A) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto f
	}
	B = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(B) {
		goto g
	}
	C = B
h:
	i = C
b:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(Y+d<<3))) = i
	Z = *(*int32)(unsafe.Add(a, _consts[159]))
	e = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, uint32(Z+d<<2))) = e
	if e < 1 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, _consts[162]))
	if uint32(e) < uint32(aa) {
		goto j
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[163]))
	c = e<<1 + 1024
	r = 3
	ad = Fn906(m, ac, c<<(uint(r)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[163])) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[164]))
	af = Fn906(m, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[164])) = af
	ag = *(*int32)(unsafe.Add(a, _consts[165]))
	ah = Fn906(m, ag, c<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[165])) = ah
	s = *(*int32)(unsafe.Add(a, _consts[162]))
	t = (c - s) << (uint(r) % 32)
	if t == ab {
		goto k
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[163]))
	base.MemoryFill(m, aj+s<<3, ai, t)
k:
	ak = 0
	u = *(*int32)(unsafe.Add(a, _consts[162]))
	v = c - u
	if v == ak {
		goto l
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[164]))
	base.MemoryFill(m, am+u, al, v)
l:
	an = 0
	w = *(*int32)(unsafe.Add(a, _consts[162]))
	x = (c - w) << 2
	if x == an {
		goto m
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[165]))
	base.MemoryFill(m, ap+w<<2, ao, x)
m:
	*(*int32)(unsafe.Add(a, _consts[162])) = c
j:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[165]))
	as = *(*int32)(unsafe.Add(a, _consts[161]))
	y = ar + as<<2
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
i:
	return d
d:
	I = 0
	f = *(*int32)(unsafe.Add(a, _consts[156]))
	J = *(*int32)(unsafe.Add(a, _consts[157]))
	if f != J {
		g = f
		goto n
	}
	K = 0
	l = f<<1 + 256
	*(*int32)(unsafe.Add(a, _consts[157])) = l
	L = *(*int32)(unsafe.Add(a, _consts[158]))
	N = Fn906(m, L, l<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[158])) = N
	O = *(*int32)(unsafe.Add(a, _consts[159]))
	P = *(*int32)(unsafe.Add(a, _consts[157]))
	n = 2
	Q = Fn906(m, O, P<<(uint(n)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[159])) = Q
	R = *(*int32)(unsafe.Add(a, _consts[160]))
	S = *(*int32)(unsafe.Add(a, _consts[157]))
	T = Fn906(m, R, S<<(uint(n)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[160])) = T
	U = *(*int32)(unsafe.Add(a, _consts[156]))
	g = U
n:
	*(*int32)(unsafe.Add(a, _consts[156])) = g + 1
	d = g
	goto e
a:
	i = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto b
f:
	if base.F64_ge(b, float64(0)) == 0 {
		goto o
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
o:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	q = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
p:
	i = base.I64_extend_i32_u(q) | -2212217395085312
	goto b
g:
	C = 9221120237041090560
	goto h
c:
	o = Fn2481(m, 0, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	h = o + W
	D = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h))) = base.F64_lt(b, float64(0))
	if uint64(D) < 4294967296 {
		goto r
	}
	p = 2
s:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	q = o
	goto p
q:
	return 0
r:
	p = 1
	goto s
}
func Fn2633(m *base.Module, l0 int32) {
	a := m.M
	var B, j, C, k, D, E, c, F, G, l, d, H, I, J, K, L int32
	var e, f, n, N, O, g, o, p, P, Q, q, h, R, S, r, s int32
	var T, t, u, v, U, V int32
	var b float64
	var w, x, y, z, A, i int64
	_, _, _, _, _, _ = C, F, I, P, S, U
	B = 0
	j = *(*int32)(unsafe.Add(a, _consts[166]))
	if j == B {
		goto d
	}
	C = 0
	k = j + -1
	*(*int32)(unsafe.Add(a, _consts[166])) = k
	D = *(*int32)(unsafe.Add(a, _consts[169]))
	E = *(*int32)(unsafe.Add(a, uint32(D+k<<2)))
	f = E
e:
	b = *(*float64)(unsafe.Add(a, uint32(l0)))
	w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto a
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto f
	}
	y = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(y) {
		goto g
	}
	z = y
h:
	i = z
b:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int64)(unsafe.Add(a, uint32(Q+f<<3))) = i
	q = *(*int32)(unsafe.Add(a, _consts[170]))
	h = *(*int32)(unsafe.Add(a, _consts[171]))
	R = *(*int32)(unsafe.Add(a, _consts[172]))
	if h != R {
		t = q
		u = h
		goto i
	}
	S = 0
	r = h<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[172])) = r
	s = Fn906(m, q, r<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[170])) = s
	T = *(*int32)(unsafe.Add(a, _consts[171]))
	t = s
	u = T
i:
	v = t + u<<4
	*(*int64)(unsafe.Add(a, uint32(v))) = 15
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[171])) = V + 1
	*(*float64)(unsafe.Add(a, uint32(v)+8)) = base.F64_convert_i32_u(f)
	return
d:
	c = *(*int32)(unsafe.Add(a, _consts[167]))
	if c&(c+-1) != 0 {
		e = c
		goto j
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[168]))
	l = 1
	if c != 0 {
		goto k
	}
	d = l
l:
	H = Fn906(m, G, d<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[168])) = H
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[169]))
	K = Fn906(m, J, d<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[169])) = K
	L = *(*int32)(unsafe.Add(a, _consts[167]))
	e = L
j:
	*(*int32)(unsafe.Add(a, _consts[167])) = e + 1
	f = e
	goto e
k:
	d = c << (uint(l) % 32)
	goto l
a:
	i = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto b
f:
	if base.F64_ge(b, float64(0)) == 0 {
		goto m
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
m:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	p = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
n:
	i = base.I64_extend_i32_u(p) | -2212217395085312
	goto b
g:
	z = 9221120237041090560
	goto h
c:
	n = Fn2481(m, 0, 4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + O
	A = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g))) = base.F64_lt(b, float64(0))
	if uint64(A) < 4294967296 {
		goto p
	}
	o = 2
q:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	p = n
	goto n
o:
	return
p:
	o = 1
	goto q
}
func Fn2645(m *base.Module, l0 float64) float64 {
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
	x = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[173])))
	w = 20
	t = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(j)>>52)) << (uint(w) % 32) >> (uint(w) % 32))
	u = base.F64_add(x, base.F64_mul(t, float64(0.6931471805598903)))
	y = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[174])))
	z = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[175])))
	A = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[176])))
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
