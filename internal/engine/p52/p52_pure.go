package p52

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p51"
	"math"
	"unsafe"
)

func Fn26(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, d, t, u, v, e, w, x int32
	var c, y, z, f, g, A, B, C, D, h, i, E, F, j, k, l int64
	var G, H, I, n, o, p, J, K, L int64
	var N, O, P float64
	q = m.G0
	b = q - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(r-(b+304)) < 131073 {
		goto c
	}
	Fn947(m, b+304)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d&-129 != 67 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = z
e:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 37
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	e = v + l1
	O = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = O
	j = 4680978890477273088
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	l = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	Fn1741(m, b+240, b+80, b+64, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = P
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	Fn1741(m, l0, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 2352
		return
	}
a:
	return
d:
	if d < 6 {
		goto b
	}
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(N) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	g = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	Fn1255(m, b+272, b+144, b+128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn1296(m, b+288, b+112, b+96)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto e
b:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	goto f
}
func Fn28(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, c, d, n, o, p, q, r, s, t, u, v int32
	var w int32
	var x, y, z, e, A float64
	var B, C, f, g, D, E, F, G, H, I, J, K, L, N, O, P int64
	var Q, R, S, T, U, V, W, X, Y, h int64
	i = m.G0
	b = i - 2304
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+176)) < 131073 {
		goto b
	}
	Fn947(m, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	x = *(*float64)(unsafe.Add(a, uint32(c)+2120))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2128)))
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	Fn2675(m, b+160, b+144, 69632, 1407176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = base.I64_extend_i32_u(d) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = x
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = f
	y = *(*float64)(unsafe.Add(a, uint32(c)+360))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = y
	if g != 1 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = E
d:
	z = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(p)
	e = base.F64_add(z, float64(1))
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = e
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = H
	A = *(*float64)(unsafe.Add(a, uint32(c)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = A
	I = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	Fn2675(m, b+2256, b+112, 69896, 1396880)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn1732(m, b+2240, b+96, b+80, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d&255 == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Fn1577(m, b+2240, b+48, 69896, b+32, 1396952, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t == 0 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn1577(m, b+2288, b+16, 69632, b, 1407248, 1)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2304
		return
	}
a:
	return
c:
	F = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn1114(m, b+2272, b+128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
f:
	Fn2564(m, 42, 67664)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2564(m, 42, 67664)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn78(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, G, H, I, J, k, l, K, n, o, L, p, q int32
	var N, r, s, t int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae int64
	var af, ag, ah, c, u, g, v, ai, d, w, h, x, e, y, i, z float64
	var f, A, j, B, C float64
	D = m.G0
	b = D - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(E-(b+224)) < 131073 {
		goto b
	}
	Fn947(m, b+224)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Fn2675(m, b+208, b+96, 87600, 1138832)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	af = *(*float64)(unsafe.Add(a, uint32(b)+208))
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	Fn2675(m, b+192, b+80, 90448, 1138904)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+200))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+192))
	Fn2675(m, b+176, b+64, 90472, 1138976)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if S == 1 {
		c = af
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Fn1126(m, b+160, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = ah
c:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
e:
	if V == 1 {
		d = ag
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	Fn1126(m, b+144, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+144))
	d = ai
f:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
h:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	Fn1126(m, b+128, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
j:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ac == 1 {
		r = l2
		goto k
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	Fn1126(m, b+112, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = b + 112
k:
	f = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if (q|(o^-1))&l&t != 0 {
		goto n
	}
	C = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2272
	return
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		k = 0
		goto p
	}
	u = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), u)), c)
	if base.F64_lt(g, float64(0)) != 0 {
		goto q
	}
	v = g
r:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
p:
	l = k
	goto e
q:
	v = base.F64_add(g, u)
	goto r
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto s
	}
	w = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), w)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto t
	}
	x = h
u:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
s:
	o = n
	goto h
t:
	x = base.F64_add(h, w)
	goto u
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		p = 0
		goto v
	}
	y = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), y)), e)
	if base.F64_lt(i, float64(0)) != 0 {
		goto w
	}
	z = i
x:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
v:
	q = p
	goto j
w:
	z = base.F64_add(i, y)
	goto x
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		s = 0
		goto y
	}
	A = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), A)), f)
	if base.F64_lt(j, float64(0)) != 0 {
		goto z
	}
	B = j
A:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
y:
	t = s
	goto m
z:
	B = base.F64_add(j, A)
	goto A
n:
	C = float64(0)
	goto o
}
func Fn92(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, E, c, F, G, H, I, f, J, g, h, K, L int32
	var N, O, i, P, j, k, Q, R, S, T, U, l, V, n, o, W int32
	var X, Y, Z, aa, ab, ac, ad, p, ae, q, r, af, ag int32
	var s, d, ah, t, ai, aj, ak, al, am, an, ao, ap, u, v, aq, ar int64
	var as, at, au, av, aw, ax, w, ay, az, x int64
	var aA, y, z, aB, aC, aD, e, A float64
	B = m.G0
	b = B - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(C-(b+160)) < 131073 {
		goto d
	}
	Fn947(m, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	c = E + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	if d != 7 {
		goto i
	}
	aA = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	if base.I32_trunc_sat_f64_u(aA) == 0 {
		goto b
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	y = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
	if F != 1 {
		goto e
	}
	aB = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	if base.F64_ne(aB, float64(0)) != 0 {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	ah = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	Fn2675(m, b+96, b+80, 4488, 1137536)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	aC = *(*float64)(unsafe.Add(a, uint32(b)+96))
	v = t
	e = aC
j:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = e
	if base.I32_wrap_i64(v) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) == 0 {
		goto k
	}
c:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	Fn2675(m, b+144, b+48, 87704, 1138616)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	Fn45(m, b+96, l1, b+32, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn2675(m, b+96, b, 4488, 1138688)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	A = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = A
	if base.I32_wrap_i64(w) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		goto c
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = y
	ac = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = 0
	ad = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	if p == ad {
		goto b
	}
	if uint32(l1) < uint32(p) {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	q = int32(uint32(l1) >> 5)
	r = ae + q&134217472 + q&224
	ay = *(*int64)(unsafe.Add(a, uint32(r)))
	az = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if ay&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(az^-1) == 0 {
		goto b
	}
l:
	af = *(*int32)(unsafe.Add(a, _consts[12]))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(l1)>>9)))) = uint8(ag)
b:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2208
	return
a:
	return
e:
	H = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2144)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(c)+2136)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = z
	I = 0
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	if f == I {
		goto f
	}
	if uint32(l1) < uint32(f) {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	g = int32(uint32(l1) >> 5)
	h = J + g&134217472 + g&224
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	aj = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if ai&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aj^-1) == 0 {
		goto f
	}
m:
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(l1)>>9)))) = uint8(L)
f:
	N = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2160)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(c)+2152)) = 0
	O = 0
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	if i == O {
		goto g
	}
	if uint32(l1) < uint32(i) {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	j = int32(uint32(l1) >> 5)
	k = P + j&134217472 + j&224
	ak = *(*int64)(unsafe.Add(a, uint32(k)))
	al = *(*int64)(unsafe.Add(a, uint32(k)+16))
	if ak&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(al^-1) == 0 {
		goto g
	}
n:
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(l1)>>9)))) = uint8(R)
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	Fn246(m, b+112, l1, b+64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2496)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(c)+2488)) = 0
	U = 0
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	if l == U {
		goto h
	}
	if uint32(l1) < uint32(l) {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	n = int32(uint32(l1) >> 5)
	o = V + n&134217472 + n&224
	ao = *(*int64)(unsafe.Add(a, uint32(o)))
	ap = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if ao&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ap^-1) == 0 {
		goto h
	}
o:
	W = *(*int32)(unsafe.Add(a, _consts[12]))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(W+int32(uint32(l1)>>9)))) = uint8(X)
h:
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2480)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(c)+2472)) = 0
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	aD = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	v = u
	e = aD
	goto j
}
func Fn96(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, c, x, y, z, A, j, B, k, l, C, D int32
	var E, F, G, H int32
	var d, i, I, J, K, L, N, O, P, e, n, Q, f, o, R, g int64
	var p, S, h, q, T int64
	var U, r, s, V, W, X, Y float64
	t = m.G0
	b = t - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(u-(b+304)) < 131073 {
		goto c
	}
	Fn947(m, b+304)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	c = w + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	if i == 7 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4607182418800017408
	U = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	s = U
e:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	Fn2675(m, b+256, b+160, 90672, 1143440)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	Fn1740(m, b+240, b+144, b+128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = 0
	A = 0
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	if j == A {
		goto b
	}
	if uint32(l1) < uint32(j) {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	k = int32(uint32(l1) >> 5)
	l = B + k&134217472 + k&224
	O = *(*int64)(unsafe.Add(a, uint32(l)))
	P = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if O&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(P^-1) == 0 {
		goto b
	}
f:
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(l1)>>9)))) = uint8(D)
b:
	V = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = V
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	Fn1740(m, b+240, b+112, b+96)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = W
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	R = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	Fn1740(m, b+240, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = X
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	Fn1740(m, b+240, b+48, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = Y
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	Fn1740(m, l0, b+16, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		m.G0 = b + 2352
		return
	}
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 2
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if base.I32_trunc_sat_f64_u(r) == 0 {
		goto b
	}
	s = r
	goto e
}
func Fn133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, B, C, i, j, k, D, l, n, o, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, R, e, p, S, T, q, U int64
	var V, r, W int64
	var c, s, f, t, d, u, g, v, X, w, x, h float64
	y = m.G0
	b = y - 2192
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(z-(b+128)) < 131073 {
		goto c
	}
	Fn947(m, b+128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	Fn2675(m, b+112, b+80, 87920, 1406384)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if J == 1 {
		i = b + 112
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	Fn1126(m, b+2176, b+64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = b + 2176
e:
	c = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
g:
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if N == 1 {
		l = l3
		goto h
	}
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Fn1126(m, b+96, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = b + 96
h:
	d = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
j:
	if o&k == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
l:
	m.G0 = b + 2192
	return
a:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		j = 0
		goto m
	}
	s = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), s)), c)
	if base.F64_lt(f, float64(0)) != 0 {
		goto n
	}
	t = f
o:
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
m:
	k = j
	goto g
n:
	t = base.F64_add(f, s)
	goto o
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto p
	}
	u = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), u)), d)
	if base.F64_lt(g, float64(0)) != 0 {
		goto q
	}
	v = g
r:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
p:
	o = n
	goto j
q:
	v = base.F64_add(g, u)
	goto r
k:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	Fn2675(m, b+2176, b+32, 87800, 1406456)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	p = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l2))) = p
	if base.I32_wrap_i64(e) != 7 {
		goto s
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto b
	}
s:
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	Fn110(m, b+2176, l1, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(q+-1) {
		goto t
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto b
	}
	h = float64(1)
d:
	r = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = h
	W = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	goto l
b:
	h = float64(0)
	goto d
t:
	if q == 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	G = Fn2550(m, b)
	a = m.M
	if G == 0 {
		goto b
	}
	h = float64(1)
	goto d
}
func Fn178(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, r, d, s, t, e, u, v int32
	var c, w, x, f, y, z, g, A, B, h, i, C, D, j, E, F int64
	var k, G, H, l, I, J, n int64
	var K, L float64
	o = m.G0
	a = o - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(p-(a+272)) < 131073 {
		goto d
	}
	Fn947(m, a+272)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = x
	Fn166(m, a+256, l1, a+128)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+264))
	if d < 6 {
		goto b
	}
	K = *(*float64)(unsafe.Add(b, uint32(a)+256))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(K) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	y = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = z
	g = 4674136079861809152
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	Fn1255(m, a+240, a+112, a+96)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	i = 4681476969244655616
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = D
	Fn1296(m, a+224, a+80, a+64)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+232))
	if e < 6 {
		goto c
	}
	L = *(*float64)(unsafe.Add(b, uint32(a)+224))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(L) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j
	E = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = F
	k = 4674136079861809152
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn1255(m, a+208, a+48, a+32)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = l
	I = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = J
	n = 4681478068756283392
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = n
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	Fn1296(m, l0, a+16, a)
	b = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = a + 2320
		return
	}
a:
	return
b:
	A = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = B
	goto e
c:
	G = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	goto f
}
func Fn187(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, r, d, s, t, e, u, v int32
	var c, w, x, f, y, z, g, A, B, h, i, C, D, j, E, F int64
	var k, G, H, l, I, J, n int64
	var K, L float64
	o = m.G0
	a = o - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(p-(a+272)) < 131073 {
		goto d
	}
	Fn947(m, a+272)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = x
	Fn166(m, a+256, l1, a+128)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+264))
	if d < 6 {
		goto b
	}
	K = *(*float64)(unsafe.Add(b, uint32(a)+256))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(K) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	y = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = z
	g = 4674136079861809152
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	Fn1255(m, a+240, a+112, a+96)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	i = 4681486864849305600
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = D
	Fn1296(m, a+224, a+80, a+64)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+232))
	if e < 6 {
		goto c
	}
	L = *(*float64)(unsafe.Add(b, uint32(a)+224))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(L) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j
	E = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = F
	k = 4674136079861809152
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn1255(m, a+208, a+48, a+32)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = l
	I = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = J
	n = 4681464324860936192
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = n
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	Fn1296(m, l0, a+16, a)
	b = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = a + 2320
		return
	}
a:
	return
b:
	A = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = B
	goto e
c:
	G = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	goto f
}
func Fn215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, c, y, z, A, j, B, k, l, C, D, g int32
	var E, F, G, H int32
	var d, h, e, I, J, K, L, N, O, P, n, f, o, p, q, Q int64
	var R, S, T, r int64
	var s, i, t, U, V float64
	u = m.G0
	b = u - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(v-(b+208)) < 131073 {
		goto d
	}
	Fn947(m, b+208)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	c = x + l1
	s = *(*float64)(unsafe.Add(a, uint32(c)+8))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if h != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto b
	}
f:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	Fn1740(m, b+2256, b+112, b+96)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	A = 0
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	if j == A {
		goto b
	}
	if uint32(l1) < uint32(j) {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	k = int32(uint32(l1) >> 5)
	l = B + k&134217472 + k&224
	J = *(*int64)(unsafe.Add(a, uint32(l)))
	K = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if J&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(K^-1) == 0 {
		goto b
	}
g:
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(l1)>>9)))) = uint8(D)
b:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	i = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = base.I64_extend_i32_u(g) & 255
	if 1 < uint32((g+-1)&255) {
		goto h
	}
	t = float64(0)
	if base.F64_gt(i, t)|base.F64_lt(i, t) != 1 {
		goto c
	}
e:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto i
	}
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
j:
	m.G0 = b + 2272
	return
a:
	return
c:
	O = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn2675(m, b+2256, b+64, 72592, 1313648)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = U
	n = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	V = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = V
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	o = 4626322717216342016
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn1736(m, b+2256, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
h:
	if g&255 == 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	E = Fn2550(m, b+80)
	a = m.M
	if E != 0 {
		goto e
	}
	goto c
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto j
}
func Fn245(m *base.Module, l0 int32, l1 int32) {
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
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(P-(b+320)) < 131073 {
		goto c
	}
	Fn947(m, b+320)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + l1
	N = *(*float64)(unsafe.Add(a, uint32(g)+2424))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2432)))
	if A != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto d
	}
	o = 72
	p = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[26]))))
	k = p * 12
	h = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	if uint32(R) <= uint32(h) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27]))) = h + q
	S = *(*int32)(unsafe.Add(a, _consts[29]))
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
	X = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn841(m, b+304, b+128, b+112, b+96, b+80)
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
	Fn1109(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	Fn2562(m, b)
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
	*(*uint8)(unsafe.Add(a, uint32(g)+2432)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(g)+2424)) = 0
	ac = 0
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	if w == ac {
		goto f
	}
	if uint32(l1) < uint32(w) {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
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
	T = Fn2566(m, q, o)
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
	s = Fn2544(m, U, 4)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[0]))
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
func Fn283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, i, l, I, J, K, n, o, p, j, e, L, N int32
	var O, d, f, q, P, r, Q, k, s, t, R, S, u, T, U, V int32
	var W int32
	var g, v, X, Y, Z, aa, ab, ac, ad, ae, af, ag, w, x, y, z int64
	var A, h, B, C, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, D int64
	var E, c float64
	F = m.G0
	b = F - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+256)) < 131073 {
		goto c
	}
	Fn947(m, b+256)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	l = i + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	E = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = E
	if v != 72 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(E))+12))
	if I == 0 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Fn2675(m, b+224, b+96, 68616, 1467440)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Fn1729(m, b+192, b+80, b+64, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == 0 {
		goto i
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
j:
	m.G0 = b + 2304
	return
a:
	return
g:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	Fn2675(m, b+208, b+160, 68616, 1482344)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	Fn1729(m, b+192, b+144, b+128, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
h:
	n = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	o = 72
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[26]))))
	j = n * 12
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	if uint32(L) <= uint32(e) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27]))) = e + p
	N = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(e)>>4)))) = uint8(o)
	d = e
l:
	f = i + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	q = b + 32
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
		goto m
	}
	y = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(y) {
		goto n
	}
	z = y
o:
	h = z
e:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	u = S + d
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	if h == 0 {
		goto p
	}
	B = h
q:
	*(*int64)(unsafe.Add(a, uint32(u+R)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(d)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	Fn1264(m, b+192, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
k:
	O = Fn2566(m, p, o)
	a = m.M
	d = O
	goto l
b:
	h = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
m:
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
	t = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
s:
	h = base.I64_extend_i32_u(t) | -2212217395085312
	goto e
n:
	z = 9221120237041090560
	goto o
f:
	P = 0
	r = Fn2544(m, P, 4)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	k = r + Q
	A = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(A) < 4294967296 {
		goto t
	}
	s = 2
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	t = r
	goto s
t:
	s = 1
	goto u
p:
	B = -2243003720663040
	goto q
i:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto j
}
func Fn311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(C-(b+240)) < 131073 {
		goto b
	}
	Fn947(m, b+240)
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
	Fn1126(m, b+208, b+112)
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
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	e = F + l1
	ae = *(*float64)(unsafe.Add(a, uint32(e)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ae
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+608)))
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
	Fn1729(m, b+192, b+96, b+80, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(e)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = x
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+624)))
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
	Fn1126(m, b+144, b+48)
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
	Fn1126(m, b+128, b+32)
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
func Fn331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, d, y, z, A, B, C, l, n, h, e, D int32
	var E, F, G, c, o, H, f, I, J, p, K, i, j, k int32
	var q, g, r, L, N, s, t, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak float64
	u = m.G0
	b = u - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(v-(b+288)) < 131073 {
		goto b
	}
	Fn947(m, b+288)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	d = x + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3152)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	ai = *(*float64)(unsafe.Add(a, uint32(d)+3144))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ai
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(l1)
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3072)))
	aj = *(*float64)(unsafe.Add(a, uint32(d)+3064))
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	Fn1729(m, b+208, b+160, b+144, b+128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Fn1730(m, b+272, b+112, b+96)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn322(m, b+256, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	Fn2675(m, b+240, b+80, 87816, 1277144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 2
	l = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[26]))))
	h = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	D = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	if uint32(D) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))) = e + n
	E = *(*int32)(unsafe.Add(a, _consts[29]))
	F = 72
	*(*uint8)(unsafe.Add(a, uint32(E+int32(uint32(e)>>4)))) = uint8(F)
	c = e
e:
	o = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	f = H + c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	I = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if I != 2 {
		goto f
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
g:
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	p = 0
	Fn2641(m, c, p, b+48)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	Fn2641(m, c, 1, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(c)
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == p {
		goto h
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto c
	}
	if j&2147483519 == 67 {
		goto c
	}
	ak = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ak) != 0) != 0 {
		k = i
		goto i
	}
c:
	k = b
i:
	ae = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
j:
	m.G0 = b + 2336
	return
a:
	return
d:
	G = Fn2566(m, n, 72)
	a = m.M
	c = G
	goto e
f:
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn320(m, b+256, l1, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto g
h:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto j
}
func Fn333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, d, y, z, A, B, C, l, n, h, e, D int32
	var E, F, G, c, o, H, f, I, J, p, K, i, j, k int32
	var q, g, r, L, N, s, t, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak float64
	u = m.G0
	b = u - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(v-(b+288)) < 131073 {
		goto b
	}
	Fn947(m, b+288)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	d = x + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3296)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	ai = *(*float64)(unsafe.Add(a, uint32(d)+3288))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ai
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(l1)
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3072)))
	aj = *(*float64)(unsafe.Add(a, uint32(d)+3064))
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	Fn1729(m, b+208, b+160, b+144, b+128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Fn1730(m, b+272, b+112, b+96)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn322(m, b+256, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	Fn2675(m, b+240, b+80, 87816, 1280384)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 2
	l = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[26]))))
	h = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	D = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	if uint32(D) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))) = e + n
	E = *(*int32)(unsafe.Add(a, _consts[29]))
	F = 72
	*(*uint8)(unsafe.Add(a, uint32(E+int32(uint32(e)>>4)))) = uint8(F)
	c = e
e:
	o = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	f = H + c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	I = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if I != 2 {
		goto f
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
g:
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	p = 0
	Fn2641(m, c, p, b+48)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	Fn2641(m, c, 1, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(c)
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == p {
		goto h
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto c
	}
	if j&2147483519 == 67 {
		goto c
	}
	ak = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ak) != 0) != 0 {
		k = i
		goto i
	}
c:
	k = b
i:
	ae = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
j:
	m.G0 = b + 2336
	return
a:
	return
d:
	G = Fn2566(m, n, 72)
	a = m.M
	c = G
	goto e
f:
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn320(m, b+256, l1, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto g
h:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto j
}
func Fn381(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var c, x, y, z, A, d, e, B, C, D, E, F, G, f, g, H int64
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, h int64
	var Y float64
	i = m.G0
	b = i - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+240)) < 131073 {
		goto b
	}
	Fn947(m, b+240)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	Fn2675(m, b+208, b+128, 87720, 1418480)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto c
	}
	d = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	Fn1577(m, b+192, b+112, 87720, b+96, 1418552, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if p != 7 {
		goto e
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(Y) == 0 {
		goto f
	}
e:
	F = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn2675(m, b+144, b+80, 87688, 1418624)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	H = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	Fn2675(m, b+176, b+64, 87720, 1418696)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if s == 0 {
		goto g
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn1577(m, b+144, b+48, 87688, b+32, 1418768, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn1577(m, b+144, b+16, 87720, b, 1418840, 1)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		U = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
		V = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
		W = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
		X = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
		goto d
	}
a:
	return
g:
	Fn2564(m, 42, 67664)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2564(m, 42, 67664)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2288
	return
}
func Fn435(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, c, p, d, q, r, s, e, t, f int32
	var g, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int64
	var J, K, L, N, O, P, Q, R, S int64
	var T, U, h, V, W float64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn947(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	Fn2675(m, l0, b+112, 72656, 1098368)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn2675(m, b+176, b+96, 72656, 1098440)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if A == 1 {
		c = b + 192
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn1126(m, b+144, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = b + 144
c:
	T = *(*float64)(unsafe.Add(a, uint32(c)))
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if D == 1 {
		d = b + 176
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	Fn1126(m, b+128, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = b + 128
d:
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	h = base.F64_sub(T, U)
	if base.F64_eq(h, float64(0)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
f:
	m.G0 = b + 2256
	return
a:
	return
e:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	Fn2675(m, b+192, b+48, 72672, 1098512)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn2675(m, b+160, b+32, 72672, 1098584)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if N == 1 {
		e = b + 176
		goto g
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Fn1126(m, b+144, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = b + 144
g:
	V = *(*float64)(unsafe.Add(a, uint32(e)))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if Q == 1 {
		f = b + 160
		goto h
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	Fn1126(m, b+128, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = b + 128
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	W = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(V, W)
	goto f
}
func Fn461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, H, I, J, K, o, L, N, O, p, q, r, i, e, P int32
	var Q, R, d, f, s, S, t, T, j, u, v, U, V, w, W, X int32
	var Y, Z, k, l, n int32
	var g, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, x, y, z, A, B int64
	var h, C, D, ak, al, am, an, ao, ap, aq, ar, as, at, au, E, F int64
	var av, aw, ax, ay int64
	var az, c, aA float64
	G = m.G0
	b = G - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(H-(b+288)) < 131073 {
		goto c
	}
	Fn947(m, b+288)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	J = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if J != 72 {
		goto h
	}
	K = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*float64)(unsafe.Add(a, uint32(l4)))
	L = *(*int32)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(az))+12))
	if L == K {
		goto i
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	Fn2675(m, b+272, b+128, 68616, 1289528)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	Fn1729(m, b+240, b+112, b+96, b+80)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z == 0 {
		goto j
	}
	E = 2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	k = b + 16
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto e
	}
	if l&2147483519 == 67 {
		goto e
	}
	aA = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aA) != 0) != 0 {
		n = k
		goto k
	}
e:
	n = b
k:
	ax = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
l:
	m.G0 = b + 2336
	return
a:
	return
h:
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	Fn2675(m, b+256, b+192, 68616, 1478888)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	Fn1729(m, b+240, b+176, b+160, b+144)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
i:
	p = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	q = 72
	r = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[26]))))
	i = p * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	P = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	if uint32(P) <= uint32(e) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = e + r
	Q = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(e)>>4)))) = uint8(q)
	d = e
n:
	f = o + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	s = b + 64
	c = *(*float64)(unsafe.Add(a, uint32(s)))
	x = *(*int64)(unsafe.Add(a, uint32(s)+8))
	y = x + -1
	if 3 < uint64(y) {
		goto b
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	z = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(z) {
		goto p
	}
	A = z
q:
	h = A
f:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	w = V + d
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	if h == 0 {
		goto r
	}
	C = h
s:
	*(*int64)(unsafe.Add(a, uint32(w+U)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(d)
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	Fn1264(m, b+240, b+48, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
m:
	R = Fn2566(m, r, q)
	a = m.M
	d = R
	goto n
b:
	h = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto f
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	v = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
u:
	h = base.I64_extend_i32_u(v) | -2212217395085312
	goto f
p:
	A = 9221120237041090560
	goto q
g:
	S = 0
	t = Fn2544(m, S, 4)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	j = t + T
	B = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(c, float64(0))
	if uint64(B) < 4294967296 {
		goto v
	}
	u = 2
w:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	v = t
	goto u
v:
	u = 1
	goto w
r:
	C = -2243003720663040
	goto s
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto l
}
func Fn463(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, t, u int32
	var e, v, w, f, x, y, z, g, A, B, C, c, D, E, F, G int64
	var H, I, J, K, L, N, O, P, Q, R, h int64
	var S, T, d, U float64
	_ = p
	i = m.G0
	b = i - 2208
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+144)) < 131073 {
		goto c
	}
	Fn947(m, b+144)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	Fn2675(m, b+128, b+96, 87816, 1178936)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = f
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	if base.I32_wrap_i64(f) != 7 {
		goto g
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(S) == 0 {
		goto d
	}
g:
	y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn2675(m, b+2192, b+80, 93936, 1179008)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	A = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	if base.I32_wrap_i64(g) != 7 {
		goto h
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto d
	}
h:
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn2675(m, b+2192, b+64, 96408, 1179080)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	D = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	d = *(*float64)(unsafe.Add(a, uint32(b)+128))
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	p = base.B2i32(c != 1)
	if c != 1 {
		goto i
	}
	if base.F64_eq(d, float64(0)) != 0 {
		goto e
	}
i:
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c
	if c != 1 {
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if G != 1 {
		goto f
	}
	U = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(d, U) != 0 {
		goto b
	}
e:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s == 0 {
		goto k
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn1577(m, b+2192, b+16, 96408, b, 1179152, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2208
	return
a:
	return
k:
	Fn2564(m, 42, 67664)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = d
	goto j
f:
	H = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	q = Fn2669(m, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != -1 {
		goto e
	}
	goto b
	goto b
}
func Fn476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var C, b, D, E, g, h, F, i, j, G, H, k, I, l, J, n int32
	var o, K, L, N, d, e, f int32
	var p, q, r, O, P, Q, R, s, t, S, T, U, V, u, W, X int64
	var Y, Z, aa, ab, ac, ad, ae, af int64
	var v, w, x, y, z, A, ag, B, c, ah float64
	C = m.G0
	b = C - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+112)) < 131073 {
		goto d
	}
	Fn947(m, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto g
	}
d:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	v = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	w = *(*float64)(unsafe.Add(a, uint32(l6)))
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if r != 1 {
		goto h
	}
	if q != 1 {
		goto b
	}
	if base.F64_ne(v, w) != 0 {
		goto b
	}
	c = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = c
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N == 0 {
		goto i
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto e
	}
	if e&2147483519 == 67 {
		goto e
	}
	ah = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ah) != 0) != 0 {
		f = d
		goto j
	}
e:
	f = b
j:
	ac = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
k:
	m.G0 = b + 2160
	return
g:
	return
b:
	x = *(*float64)(unsafe.Add(a, uint32(l4)))
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	y = *(*float64)(unsafe.Add(a, uint32(l5)))
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if t != 1 {
		goto l
	}
	z = float64(0)
	if s != 1 {
		c = z
		goto a
	}
	if base.F64_eq(x, y) != 0 {
		goto c
	}
	c = z
	goto a
h:
	g = base.I32_wrap_i64(q)
	h = base.I32_wrap_i64(r)
	if h&-129 != 67 {
		goto m
	}
	if g&-129 == 67 {
		goto n
	}
m:
	if h != g {
		goto b
	}
	if base.I32_trunc_sat_f64_u(v) != base.I32_trunc_sat_f64_u(w) {
		goto b
	}
	c = float64(1)
	goto a
n:
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	F = Fn2657(m, b+80, b+64)
	a = m.M
	if F == 0 {
		goto b
	}
	c = float64(1)
	goto a
c:
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	k = H + l1
	ag = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(k)+72)) = ag
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+80)) = uint8(u)
	B = float64(1)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		c = B
		goto a
	}
	I = 0
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	if l == I {
		goto f
	}
	if uint32(l1) < uint32(l) {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	n = int32(uint32(l1) >> 5)
	o = J + n&134217472 + n&224
	W = *(*int64)(unsafe.Add(a, uint32(o)))
	X = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if W&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(X^-1) == 0 {
		goto f
	}
o:
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(l1)>>9)))) = uint8(L)
f:
	c = B
	goto a
l:
	i = base.I32_wrap_i64(s)
	j = base.I32_wrap_i64(t)
	if j&-129 != 67 {
		goto p
	}
	if i&-129 == 67 {
		goto q
	}
p:
	A = float64(0)
	if j != i {
		c = A
		goto a
	}
	if base.I32_trunc_sat_f64_u(x) != base.I32_trunc_sat_f64_u(y) {
		c = A
		goto a
	}
	goto c
q:
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	G = Fn2657(m, b+48, b+32)
	a = m.M
	if G != 0 {
		goto c
	}
	c = float64(0)
	goto a
i:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto k
}
func Fn477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var G, b, H, I, h, i, J, K, j, k, l, L, N, d, O, P int32
	var n, Q, o, p, R, S, T, e, f, g int32
	var q, r, s, U, V, W, X, t, u, v, Y, Z, aa, ab, w, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al int64
	var x, y, am, z, A, B, C, D, an, ao, E, F, c, ap float64
	G = m.G0
	b = G - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(H-(b+112)) < 131073 {
		goto d
	}
	Fn947(m, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto j
	}
d:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	x = *(*float64)(unsafe.Add(a, uint32(l4)))
	r = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	y = *(*float64)(unsafe.Add(a, uint32(l6)))
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if s != 1 {
		goto k
	}
	if r != 1 {
		goto b
	}
	if base.F64_ne(x, y) != 0 {
		goto b
	}
e:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	j = K + l1
	am = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(j)+88)) = am
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+96)) = uint8(t)
	z = float64(0)
	if 3 <= uint32(base.I32_wrap_i64(t)) {
		F = z
		goto f
	}
	c = z
a:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = c
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto l
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto g
	}
	if f&2147483519 == 67 {
		goto g
	}
	ap = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ap) != 0) != 0 {
		g = e
		goto m
	}
g:
	g = b
m:
	ai = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
n:
	m.G0 = b + 2160
	return
j:
	return
f:
	P = 0
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	if n == P {
		goto h
	}
	if uint32(l1) < uint32(n) {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	o = int32(uint32(l1) >> 5)
	p = Q + o&134217472 + o&224
	ac = *(*int64)(unsafe.Add(a, uint32(p)))
	ad = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if ac&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ad^-1) == 0 {
		goto h
	}
o:
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(l1)>>9)))) = uint8(S)
h:
	c = F
	goto a
b:
	A = *(*float64)(unsafe.Add(a, uint32(l4)))
	u = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	B = *(*float64)(unsafe.Add(a, uint32(l5)))
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if v != 1 {
		goto p
	}
	C = float64(0)
	if u != 1 {
		c = C
		goto a
	}
	if base.F64_eq(A, B) != 0 {
		goto c
	}
	c = C
	goto a
k:
	h = base.I32_wrap_i64(r)
	i = base.I32_wrap_i64(s)
	if i&-129 != 67 {
		goto q
	}
	if h&-129 == 67 {
		goto r
	}
q:
	if i != h {
		goto b
	}
	if base.I32_trunc_sat_f64_u(x) == base.I32_trunc_sat_f64_u(y) {
		goto e
	}
	goto b
r:
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	J = Fn2657(m, b+80, b+64)
	a = m.M
	if J == 0 {
		goto b
	}
	goto e
c:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	d = N + l1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	if O != 7 {
		goto i
	}
	an = *(*float64)(unsafe.Add(a, uint32(d)+88))
	if base.I32_trunc_sat_f64_u(an) != 0 {
		goto i
	}
	c = float64(1)
	goto a
p:
	k = base.I32_wrap_i64(u)
	l = base.I32_wrap_i64(v)
	if l&-129 != 67 {
		goto s
	}
	if k&-129 == 67 {
		goto t
	}
s:
	D = float64(0)
	if l != k {
		c = D
		goto a
	}
	if base.I32_trunc_sat_f64_u(A) != base.I32_trunc_sat_f64_u(B) {
		c = D
		goto a
	}
	goto c
t:
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	L = Fn2657(m, b+48, b+32)
	a = m.M
	if L != 0 {
		goto c
	}
	c = float64(0)
	goto a
i:
	ao = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = ao
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(w)
	E = float64(1)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		c = E
		goto a
	}
	F = E
	goto f
l:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto n
}
func Fn483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, i, l, I, J, K, n, o, p, j, e, L, N int32
	var O, d, f, q, P, r, Q, k, s, t, R, S, u, T, U, V int32
	var W int32
	var g, v, X, Y, Z, aa, ab, ac, ad, ae, af, ag, w, x, y, z int64
	var A, h, B, C, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, D int64
	var E, c float64
	F = m.G0
	b = F - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+256)) < 131073 {
		goto c
	}
	Fn947(m, b+256)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	l = i + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	E = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = E
	if v != 72 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(E))+12))
	if I == 0 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Fn2675(m, b+224, b+96, 68616, 1110176)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Fn1729(m, b+192, b+80, b+64, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == 0 {
		goto i
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
j:
	m.G0 = b + 2304
	return
a:
	return
g:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	Fn2675(m, b+208, b+160, 68616, 1469240)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	Fn1729(m, b+192, b+144, b+128, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
h:
	n = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	o = 72
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[26]))))
	j = n * 12
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	if uint32(L) <= uint32(e) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27]))) = e + p
	N = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(e)>>4)))) = uint8(o)
	d = e
l:
	f = i + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	q = b + 32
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
		goto m
	}
	y = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(y) {
		goto n
	}
	z = y
o:
	h = z
e:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	u = S + d
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	if h == 0 {
		goto p
	}
	B = h
q:
	*(*int64)(unsafe.Add(a, uint32(u+R)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(d)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	Fn1264(m, b+192, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
k:
	O = Fn2566(m, p, o)
	a = m.M
	d = O
	goto l
b:
	h = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
m:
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
	t = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
s:
	h = base.I64_extend_i32_u(t) | -2212217395085312
	goto e
n:
	z = 9221120237041090560
	goto o
f:
	P = 0
	r = Fn2544(m, P, 4)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	k = r + Q
	A = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(A) < 4294967296 {
		goto t
	}
	s = 2
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	t = r
	goto s
t:
	s = 1
	goto u
p:
	B = -2243003720663040
	goto q
i:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto j
}
func Fn512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, g, c, u, h, v, w, x, y, z, A, B int32
	var f, i, j, C, D, k, E, F, l, n, d, G, H, I, J, o int64
	var p, e, K, L, N, O, q int64
	var P, Q, R, S, T float64
	r = m.G0
	b = r - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(s-(b+272)) < 131073 {
		goto b
	}
	Fn947(m, b+272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = g + l1
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	h = g + u
	i = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	P = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = P
	if i == f {
		goto c
	}
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	Fn1577(m, b+224, b+144, 107184, b+128, 1332152, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	F = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	Fn2675(m, b+192, b+112, 72608, 1332224)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = Q
	l = *(*int64)(unsafe.Add(a, uint32(b)+200))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	R = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = R
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	G = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	H = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	Fn1729(m, b+192, b+96, b+80, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn2675(m, b+192, b+48, 72608, 1332296)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = S
	o = *(*int64)(unsafe.Add(a, uint32(b)+200))
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	T = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = T
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	Fn1729(m, b+192, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto d
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
e:
	m.G0 = b + 2320
	return
a:
	return
c:
	Fn2564(m, 42, 67664)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto e
}
func Fn520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ak-(b+176)) < 131073 {
		goto b
	}
	Fn947(m, b+176)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	j = g + l1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+128)))
	bg = *(*float64)(unsafe.Add(a, uint32(j)+120))
	bh = *(*float64)(unsafe.Add(a, uint32(l4)))
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	G = b + 160
	an = 2
	H = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[26]))))
	r = H * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	if uint32(ao) <= uint32(k) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27]))) = k + I
	ap = *(*int32)(unsafe.Add(a, _consts[29]))
	aq = 7
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(k)>>4)))) = uint8(aq)
	l = k
e:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_convert_i32_u(l)
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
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
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	if N != 0 {
		goto h
	}
	aw = 0
	ax = m.G0
	c = ax - 32
	m.G0 = c
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[34])))
	s = Fn2635(m, h, h)
	a = m.M
	O = h << 3
	if O == aw {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*int32)(unsafe.Add(a, uint32(t+s)+4))
	base.MemoryCopy(m, t+az, t+70080, O)
i:
	if h < 1 {
		goto j
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	u = 70080
	v = aA
	w = aB
k:
	ac = *(*int64)(unsafe.Add(a, uint32(w+u)))
	if ac&-8796093022208 != -1618481116086272 {
		P = w
		goto l
	}
	aC = Fn2644(m, base.I32_wrap_i64(ac))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(aC)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ
	Fn2641(m, s, v, c)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn1501(m, b+112, b+80, 1053872, b+64)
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
	S = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[26]))))
	x = S * 12
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[27])))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[28])))
	if uint32(aH) <= uint32(o) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[27]))) = o + T
	aI = *(*int32)(unsafe.Add(a, _consts[29]))
	aJ = 7
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(o)>>4)))) = uint8(aJ)
	p = o
o:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_convert_i32_u(p)
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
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
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	if X != 0 {
		goto r
	}
	aO = 0
	aP = m.G0
	e = aP - 32
	m.G0 = e
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[35])))
	y = Fn2635(m, i, i)
	a = m.M
	Y = i << 3
	if Y == aO {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*int32)(unsafe.Add(a, uint32(z+y)+4))
	base.MemoryCopy(m, z+aR, z+70112, Y)
s:
	if i < 1 {
		goto t
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	A = 70112
	B = aS
	C = aT
u:
	af = *(*int64)(unsafe.Add(a, uint32(C+A)))
	if af&-8796093022208 != -1618481116086272 {
		Z = C
		goto v
	}
	aU = Fn2644(m, base.I32_wrap_i64(af))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(aU)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ag
	a4 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = a4
	Fn2641(m, y, B, e)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn1501(m, b+112, b+48, 1053944, b+32)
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
	ar = Fn2566(m, I, 7)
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
	aK = Fn2566(m, T, 7)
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
func Fn534(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, u, v, w int32
	var c, d, e, f, x, y, z, A, B, C, D, E, F, G, H, I int64
	var g, h, J, K, L, N, O, P, i, j int64
	var Q, R float64
	k = m.G0
	b = k - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(l-(b+288)) < 131073 {
		goto b
	}
	Fn947(m, b+288)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	d = 4678156993884585984
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	Fn1111(m, l0, b+192, b+176, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p != 7 {
		goto f
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(Q) == 0 {
		goto g
	}
f:
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn2675(m, b+208, b+144, 68400, 1130768)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if r != 7 {
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(R) != 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn2675(m, b+272, b+64, 30944, 1130840)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn1734(m, b+208, b+48, b+32, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn2675(m, b+208, b, 87688, 1130984)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		i = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(l1))) = j
		goto e
	}
a:
	return
g:
	m.G0 = b + 2336
	return
c:
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	Fn2675(m, b+208, b+128, 68400, 1130912)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	J = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn1734(m, b+208, b+112, b+96, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn547(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, x, y, z int32
	var A, B, f, C, g, D, E, c, h, i, j, k, F, G, H, I int64
	var d, J, K, L, N, l, n, O, P, Q, o, e, p int64
	var R, S, T float64
	q = m.G0
	b = q - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(r-(b+192)) < 131073 {
		goto b
	}
	Fn947(m, b+192)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	Fn2675(m, b+160, b+96, 87704, 1248056)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	g = f & 4294967295
	if g != 7 {
		goto e
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(R) == 0 {
		goto c
	}
e:
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn2675(m, b+144, b+80, 87720, 1248128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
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
		goto f
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(S) == 0 {
		goto c
	}
f:
	if g == 0 {
		goto g
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	Fn1577(m, b+144, b+64, 87720, b+48, 1248200, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	d = i
d:
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn2675(m, b+144, b+32, 87688, 1248272)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	if base.I32_wrap_i64(d) == 0 {
		goto h
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn1577(m, b+144, b+16, 87688, b, 1248344, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l1))) = Q
	o = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = o
	e = o & 4294967295
	if e != 7 {
		d = e
		goto d
	}
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(T) != 0 {
		d = e
		goto d
	}
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2240
	return
a:
	return
h:
	Fn2564(m, 42, 67664)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2564(m, 42, 67664)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, i, l, I, J, K, n, o, p, j, e, L, N int32
	var O, d, f, q, P, r, Q, k, s, t, R, S, u, T, U, V int32
	var W int32
	var g, v, X, Y, Z, aa, ab, ac, ad, ae, af, ag, w, x, y, z int64
	var A, h, B, C, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, D int64
	var E, c float64
	F = m.G0
	b = F - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+256)) < 131073 {
		goto c
	}
	Fn947(m, b+256)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	l = i + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	E = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = E
	if v != 72 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(E))+12))
	if I == 0 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Fn2675(m, b+224, b+96, 68616, 1110752)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Fn1729(m, b+192, b+80, b+64, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == 0 {
		goto i
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
j:
	m.G0 = b + 2304
	return
a:
	return
g:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	Fn2675(m, b+208, b+160, 68616, 1469312)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	Fn1729(m, b+192, b+144, b+128, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
h:
	n = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	o = 72
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[26]))))
	j = n * 12
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	if uint32(L) <= uint32(e) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27]))) = e + p
	N = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(e)>>4)))) = uint8(o)
	d = e
l:
	f = i + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	q = b + 32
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
		goto m
	}
	y = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(y) {
		goto n
	}
	z = y
o:
	h = z
e:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	u = S + d
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	if h == 0 {
		goto p
	}
	B = h
q:
	*(*int64)(unsafe.Add(a, uint32(u+R)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(d)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	Fn1264(m, b+192, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
k:
	O = Fn2566(m, p, o)
	a = m.M
	d = O
	goto l
b:
	h = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
m:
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
	t = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
s:
	h = base.I64_extend_i32_u(t) | -2212217395085312
	goto e
n:
	z = 9221120237041090560
	goto o
f:
	P = 0
	r = Fn2544(m, P, 4)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	k = r + Q
	A = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(A) < 4294967296 {
		goto t
	}
	s = 2
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	t = r
	goto s
t:
	s = 1
	goto u
p:
	B = -2243003720663040
	goto q
i:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto j
}
func Fn637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, i, e, F, G, c, q, j, H, I, J, r, K int32
	var L, N, s, f, t, O, g, P, k, l, n int32
	var u, v, Q, R, w, d, x, y, S, T, U, V, W, X, Y, z int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, o, an, h, A, p, B, ao float64
	C = m.G0
	b = C - 2224
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+160)) < 131073 {
		goto c
	}
	Fn947(m, b+160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
c:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	i = base.I32_wrap_i64(v)
	if i != 33 {
		goto g
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	e = b + 112
	F = 0
	G = m.G0
	c = G - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(b+96)))
	j = q + base.I32_trunc_sat_f64_u(al)
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if H == F {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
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
	V = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	K = Fn2656(m, b+80, 7664, 6)
	a = m.M
	o = base.F64_convert_i32_s(K)
l:
	if base.F64_eq(o, float64(0)) != 0 {
		h = o
		goto m
	}
	an = *(*float64)(unsafe.Add(a, uint32(l4)))
	h = base.F64_convert_i32_u(base.B2i32(v&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(an) != 0))
m:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = h
	A = float64(0)
	if base.F64_gt(h, A)|base.F64_lt(h, A) != 1 {
		goto n
	}
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Fn2675(m, b+128, b+64, 68344, 1077488)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	s = N + l1
	p = *(*float64)(unsafe.Add(a, uint32(s)+56))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(s)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = p
	B = *(*float64)(unsafe.Add(a, uint32(b)+128))
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if z != 1 {
		goto o
	}
	g = base.B2i32(f == 1) & base.F64_eq(B, p)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(g)
n:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto p
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	k = b + 16
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto f
	}
	if l&2147483519 == 67 {
		goto f
	}
	ao = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ao) != 0) != 0 {
		n = k
		goto q
	}
f:
	n = b
q:
	ah = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
r:
	m.G0 = b + 2224
	return
d:
	return
g:
	o = base.F64_convert_i32_u(base.B2i32(2 < uint32(i&-5)) & base.B2i32(i&-129 != 67))
	goto l
i:
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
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
		Fn2545(m, c+32, d)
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
	Fn1237(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	am = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(am))
	goto e
o:
	t = base.I32_wrap_i64(z)
	if t&-129 != 67 {
		goto s
	}
	if f&127 == 67 {
		Z = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
		aa = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
		ab = *(*int64)(unsafe.Add(a, uint32(b)+2208))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
		ac = *(*int64)(unsafe.Add(a, uint32(b)+2216))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
		O = Fn2657(m, b+48, b+32)
		a = m.M
		g = O
		goto b
	}
s:
	if t != f {
		g = 0
		goto b
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(B) == base.I32_trunc_sat_f64_u(p))
	goto b
p:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto r
}
func Fn661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, G, i, l, H, I, J, K, L, n, o, p, j, e int32
	var N, O, P, d, f, q, Q, r, R, k, s, t, S, T, u, U int32
	var V, W, X int32
	var g, v, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, w, x, y int64
	var z, A, h, B, C, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, av, D int64
	var aw, ax, c float64
	E = m.G0
	b = E - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(F-(b+288)) < 131073 {
		goto c
	}
	Fn947(m, b+288)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	l = i + l1
	aw = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aw
	v = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Fn2675(m, b+256, b+176, 94616, 1266488)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if I != 72 {
		goto g
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+256))
	J = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(ax))+12))
	if J == 0 {
		goto h
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn2675(m, b+240, b+96, 68616, 1266560)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	Fn1729(m, b+208, b+80, b+64, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto i
	}
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
j:
	m.G0 = b + 2336
	return
a:
	return
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	Fn2675(m, b+224, b+160, 68616, 1477304)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	Fn1729(m, b+208, b+144, b+128, b+112)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
h:
	n = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	o = 72
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[26]))))
	j = n * 12
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	if uint32(N) <= uint32(e) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27]))) = e + p
	O = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(e)>>4)))) = uint8(o)
	d = e
l:
	f = i + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	q = b + 32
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
		goto m
	}
	y = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(y) {
		goto n
	}
	z = y
o:
	h = z
e:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	u = T + d
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	if h == 0 {
		goto p
	}
	B = h
q:
	*(*int64)(unsafe.Add(a, uint32(u+S)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(d)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	aj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	Fn1264(m, b+208, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
k:
	P = Fn2566(m, p, o)
	a = m.M
	d = P
	goto l
b:
	h = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
m:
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
	t = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
s:
	h = base.I64_extend_i32_u(t) | -2212217395085312
	goto e
n:
	z = 9221120237041090560
	goto o
f:
	Q = 0
	r = Fn2544(m, Q, 4)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	k = r + R
	A = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(A) < 4294967296 {
		goto t
	}
	s = 2
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	t = r
	goto s
t:
	s = 1
	goto u
p:
	B = -2243003720663040
	goto q
i:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto j
}
func Fn675(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, U, V, p, W, q, X, r, Y, s, t, u, k, g, Z int32
	var aa, ab, e, h, v, ac, w, ad, l, x, y, ae, af, z, A, ag int32
	var B, ah, n, C, D, ai, E, aj, ak, al, am int32
	var f, o, an, ao, F, G, H, I, J, i, K, ap, aq, L, N, O int64
	var P, Q, j, R, S, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH int64
	var aI, c, d float64
	T = m.G0
	b = T - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(U-(b+224)) < 131073 {
		goto d
	}
	Fn947(m, b+224)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o == f {
		goto e
	}
	if o != 7 {
		goto j
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		goto e
	}
j:
	p = 0
	W = *(*int32)(unsafe.Add(a, _consts[36]))
	q = Fn2544(m, p, 6)
	a = m.M
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	r = q + X
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r))) = W + 895
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(q)
	if base.I32_wrap_i64(o) != 72 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	t = 72
	u = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[26]))))
	k = s * 12
	g = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	if uint32(Z) <= uint32(g) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27]))) = g + u
	aa = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(g)>>4)))) = uint8(t)
	e = g
m:
	h = Y + e
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	an = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	v = b + 80
	c = *(*float64)(unsafe.Add(a, uint32(v)))
	F = *(*int64)(unsafe.Add(a, uint32(v)+8))
	G = F + -1
	if 3 < uint64(G) {
		goto b
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto n
	}
	H = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(H) {
		goto o
	}
	I = H
p:
	i = I
f:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	z = af + e
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	if i == 0 {
		goto q
	}
	K = i
r:
	*(*int64)(unsafe.Add(a, uint32(z+ae)+16)) = K
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	A = b + 64
	d = *(*float64)(unsafe.Add(a, uint32(A)))
	L = *(*int64)(unsafe.Add(a, uint32(A)+8))
	N = L + -1
	if 3 < uint64(N) {
		goto c
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto s
	}
	O = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(O) {
		goto t
	}
	P = O
u:
	j = P
g:
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	E = ai + e
	*(*int32)(unsafe.Add(a, uint32(E))) = 2
	if j == 0 {
		goto v
	}
	R = j
w:
	*(*int64)(unsafe.Add(a, uint32(E+8)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(e)
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	at = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	ax = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	Fn1178(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
x:
	m.G0 = b + 2272
	return
a:
	return
e:
	Fn2564(m, 42, 68480)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	Fn2675(m, b+192, b+160, 112480, 1479248)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	Fn1736(m, l0, b+144, b+128, b+112, b+96)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto x
l:
	ab = Fn2566(m, u, t)
	a = m.M
	e = ab
	goto m
b:
	i = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto f
n:
	if base.F64_ge(c, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
y:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	y = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
z:
	i = base.I64_extend_i32_u(y) | -2212217395085312
	goto f
o:
	I = 9221120237041090560
	goto p
h:
	ac = 0
	w = Fn2544(m, ac, 4)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	l = w + ad
	J = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(l))) = base.F64_lt(c, float64(0))
	if uint64(J) < 4294967296 {
		goto A
	}
	x = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	y = w
	goto z
A:
	x = 1
	goto B
q:
	K = -2243003720663040
	goto r
c:
	j = L<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
s:
	if base.F64_ge(d, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
C:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	D = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
D:
	j = base.I64_extend_i32_u(D) | -2212217395085312
	goto g
t:
	P = 9221120237041090560
	goto u
i:
	ag = 0
	B = Fn2544(m, ag, 4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	n = B + ah
	Q = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(n))) = base.F64_lt(d, float64(0))
	if uint64(Q) < 4294967296 {
		goto E
	}
	C = 2
F:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C
	D = B
	goto D
E:
	C = 1
	goto F
v:
	R = -2243003720663040
	goto w
}
func Fn750(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ai, b, aj, ak, al, E, am, F, G, q, i, an, ao, ap, aq, j int32
	var ar, as, k, H, I, J, l, f, at, au, av, K, aw, ax, d, ay int32
	var g, r, L, s, az, aA, aB, t, u, v, aC, aD, N, O, aE, P int32
	var aF, Q, R, w, n, aG, aH, aI, aJ, o, aK, aL, p, S, T, U int32
	var c, aM, aN, aO, V, aP, aQ, e, aR, h, x, W, y, aS, aT, aU int32
	var z, A, B, aV, aW, X, Y, aX, aY, aZ int32
	var Z, a0, a1, a2, a3, C, aa, ab, a4, ac, a5, a6, a7, a8, D, ad int64
	var ae, a9, af, ba, bb, bc, bd, be, bf, bg, ag int64
	var bh, ah, bi float64
	ai = m.G0
	b = ai - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aj-(b+192)) < 131073 {
		goto b
	}
	Fn947(m, b+192)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	Fn2675(m, b+176, b+96, 87816, 1313144)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+176))
	E = b + 176
	am = 3
	F = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[26]))))
	q = F * 12
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	an = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	if uint32(an) <= uint32(i) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27]))) = i + G
	ao = *(*int32)(unsafe.Add(a, _consts[29]))
	ap = 7
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(i)>>4)))) = uint8(ap)
	j = i
d:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_convert_i32_u(j)
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	k = as + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(am)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ar)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	H = j + 16
	I = 2147483647
	if uint32(H) < uint32(I) {
		goto e
	}
	J = I
f:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*float64)(unsafe.Add(a, uint32(b)+176))
	f = l + base.I32_trunc_sat_f64_u(ah)
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(at)
	au = 1793
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(au)
	C = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = C
	av = 3
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(av)
	K = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	if K != 0 {
		goto g
	}
	aw = 0
	ax = m.G0
	d = ax - 32
	m.G0 = d
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[40])))
	r = Fn2635(m, g, g)
	a = m.M
	L = g << 3
	if L == aw {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*int32)(unsafe.Add(a, uint32(s+r)+4))
	base.MemoryCopy(m, s+az, s+105640, L)
h:
	if g < 1 {
		goto i
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	t = 105640
	u = aA
	v = aB
j:
	aa = *(*int64)(unsafe.Add(a, uint32(v+t)))
	if aa&-8796093022208 != -1618481116086272 {
		N = v
		goto k
	}
	aC = Fn2644(m, base.I32_wrap_i64(aa))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aC)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = a4
	Fn2641(m, r, u, d)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	N = aD
k:
	O = u + 1
	if g != O {
		t = t + 8
		u = O
		v = N
		goto j
	}
i:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(r)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	Fn1501(m, b+128, b+80, 1068416, b+64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
l:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	P = b + 160
	aF = 5
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[26]))))
	w = Q * 12
	n = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[27])))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[28])))
	if uint32(aG) <= uint32(n) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[27]))) = n + R
	aH = *(*int32)(unsafe.Add(a, _consts[29]))
	aI = 7
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(n)>>4)))) = uint8(aI)
	o = n
n:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_convert_i32_u(o)
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	p = aL + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(aF)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aK)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	S = o + 16
	T = 2147483647
	if uint32(S) < uint32(T) {
		goto o
	}
	U = T
p:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = U
	bi = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = l + base.I32_trunc_sat_f64_u(bi)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(a3)
	aM = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(aM)
	aN = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aN)
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bh
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = D
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = D
	aO = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aO)
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	if V != 0 {
		goto q
	}
	aP = 0
	aQ = m.G0
	e = aQ - 32
	m.G0 = e
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[41])))
	x = Fn2635(m, h, h)
	a = m.M
	W = h << 3
	if W == aP {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+aS, y+105728, W)
r:
	if h < 1 {
		goto s
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	z = 105728
	A = aT
	B = aU
t:
	ad = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if ad&-8796093022208 != -1618481116086272 {
		X = B
		goto u
	}
	aV = Fn2644(m, base.I32_wrap_i64(ad))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(aV)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ae
	a9 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = a9
	Fn2641(m, x, A, e)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	X = aW
u:
	Y = A + 1
	if h != Y {
		z = z + 8
		A = Y
		B = X
		goto t
	}
s:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(x)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ba = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	Fn1501(m, b+128, b+48, 1068488, b+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
v:
	if a0 != 0 {
		goto w
	}
	Fn2564(m, 42, 67664)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	aq = Fn2566(m, G, 7)
	a = m.M
	j = aq
	goto d
e:
	J = H
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(K)
	goto l
m:
	aJ = Fn2566(m, R, 7)
	a = m.M
	o = aJ
	goto n
o:
	U = S
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(V)
	goto v
w:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	Fn1577(m, b+128, b+16, 87840, b, 1313216, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 2240
	return
}
func Fn755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, z, c, d, o, A, e, i, p, f, B, g int32
	var C, D, j, q, E, F, G, H, I, J, K, L int64
	var h, k, r, l, s, t, n, u float64
	v = m.G0
	b = v - 2160
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(w-(b+80)) < 131073 {
		goto c
	}
	Fn947(m, b+80)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn2675(m, b+2144, b+64, 87704, 1136168)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	h = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = z + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = k
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if q != 1 {
		goto f
	}
	e = base.B2i32(d == 1) & base.F64_eq(r, k)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	l = base.F64_convert_i32_s(e)
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	s = float64(0)
	if base.F64_gt(l, s)|base.F64_lt(l, s) != 0 {
		goto g
	}
	i = base.I32_wrap_i64(j)
	if i != 7 {
		goto e
	}
	p = base.I32_trunc_sat_f64_u(h)
	if p != 0 {
		goto e
	}
	if p != 0 {
		goto h
	}
	t = float64(0)
i:
	u = t
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
g:
	m.G0 = b + 2160
	return
d:
	return
f:
	o = base.I32_wrap_i64(q)
	if o&-129 != 67 {
		goto k
	}
	if d&127 == 67 {
		E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
		F = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
		G = *(*int64)(unsafe.Add(a, uint32(b)+2144))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
		H = *(*int64)(unsafe.Add(a, uint32(b)+2152))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
		A = Fn2657(m, b+48, b+32)
		a = m.M
		e = A
		goto a
	}
k:
	if o != d {
		e = 0
		goto a
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(r) == base.I32_trunc_sat_f64_u(k))
	goto a
e:
	n = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = base.I64_extend_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = j
	if j != 1 {
		goto l
	}
	g = base.B2i32(f == 1) & base.F64_eq(h, n)
b:
	u = base.F64_convert_i32_s(g)
	goto j
h:
	t = float64(1)
	goto i
l:
	if i&-129 != 67 {
		goto m
	}
	if f&127 == 67 {
		I = *(*int64)(unsafe.Add(a, uint32(b)+2136))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
		J = *(*int64)(unsafe.Add(a, uint32(b)+2128))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
		K = *(*int64)(unsafe.Add(a, uint32(b)+2144))
		*(*int64)(unsafe.Add(a, uint32(b))) = K
		L = *(*int64)(unsafe.Add(a, uint32(b)+2152))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
		B = Fn2657(m, b+16, b)
		a = m.M
		g = B
		goto b
	}
m:
	if i != f {
		g = 0
		goto b
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(h) == base.I32_trunc_sat_f64_u(n))
	goto b
}
func Fn790(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, u, v, g, w, h int32
	var x, y, z, A, B, C, c, i, D, E, F, G, H, I, d, J int64
	var K, L, N, O, P int64
	var e, j, f, k, l float64
	n = m.G0
	b = n - 2240
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(o-(b+176)) < 131073 {
		goto e
	}
	Fn947(m, b+176)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn2675(m, b+144, b+112, 68552, 1164752)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn2675(m, b+2224, b+96, 94168, 1164824)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	i = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(l1))) = i
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = e
	if 1 < uint64(c+-1) {
		goto g
	}
	j = float64(0)
	if base.F64_gt(e, j)|base.F64_lt(e, j) == 1 {
		goto f
	}
	d = c
	f = e
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	if 1 < uint64(d+-1) {
		goto h
	}
	k = *(*float64)(unsafe.Add(a, uint32(l0)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto c
	}
d:
	m.G0 = b + 2240
	return
a:
	return
f:
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	Fn1746(m, b+128, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	u = Fn2656(m, b+48, 30960, 5)
	a = m.M
	d = 2
	f = base.F64_convert_i32_s(u)
	goto b
g:
	if c == 0 {
		d = 0
		f = e
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	s = Fn2550(m, b+80)
	a = m.M
	if s == 0 {
		d = c
		f = e
		goto b
	}
	goto f
c:
	L = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	g = Fn2656(m, b+16, 94184, 8)
	a = m.M
	if g != 0 {
		h = g
		goto i
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	w = Fn2656(m, b, 94032, 5)
	a = m.M
	h = w
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(h)
	goto d
h:
	if d == 0 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	v = Fn2550(m, b+32)
	a = m.M
	if v == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn800(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, v, w, j, x, y int32
	var k, z, A, l, n, g, B, C, D, E, F, f, h, o, c, p int64
	var G, H, I, J, K, L, N int64
	var i, O, e, d, q, P float64
	r = m.G0
	b = r - 2192
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(s-(b+128)) < 131073 {
		goto d
	}
	Fn947(m, b+128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn2675(m, l0, b+80, 84640, 1106936)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	n = 4680553929233137664
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l0)))
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	Fn1216(m, b+2176, b+64, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.F64_eq(O, float64(0)) != 0 {
		goto g
	}
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn2675(m, b+112, b+32, 84656, 1107008)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = F
	f = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = f
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	if f != 1 {
		c = f
		d = e
		goto b
	}
	if base.F64_ne(e, float64(0)) != 0 {
		c = f
		d = e
		goto b
	}
	h = 1
	if g != h {
		c = h
		d = e
		goto b
	}
	if base.F64_ne(i, float64(13)) != 0 {
		c = h
		d = e
		goto b
	}
	o = 1
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4623507967449235456
	c = o
	d = float64(13)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	j = base.B2i32(c == 1) & base.F64_eq(d, float64(10))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
	if j != 1 {
		q = d
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4623507967449235456
	q = float64(13)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 4629700416936869888
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = p
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if G != p {
		goto i
	}
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(P, float64(32)) == 0 {
		goto c
	}
e:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
j:
	m.G0 = b + 2192
	return
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l1))) = i
	c = g
	d = i
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto j
c:
	if c != 1 {
		goto f
	}
	if base.F64_ne(q, float64(13)) != 0 {
		goto f
	}
	goto e
i:
	H = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	x = Fn2669(m, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 1 {
		goto e
	}
	goto c
	goto c
}
func Fn803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, q, r, s, d, e, f int32
	var c, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L, N, O, P, Q, R, S, T, U, V int64
	var W float64
	g = m.G0
	b = g - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(h-(b+240)) < 131073 {
		goto b
	}
	Fn947(m, b+240)
	a = m.M
	i = m.ExcPending
	if i != 0 {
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
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	Fn2675(m, b+224, b+144, 68552, 1107584)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	k = Fn2656(m, b+128, 84624, 8)
	a = m.M
	if k == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	Fn800(m, b+208, b+112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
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
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	W = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(W) != 0) != 0 {
		f = d
		goto g
	}
c:
	f = b
g:
	S = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
h:
	m.G0 = b + 2288
	return
a:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	Fn2675(m, b+192, b+96, 68552, 1107656)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	o = Fn2656(m, b+80, 84672, 7)
	a = m.M
	if o != 0 {
		goto i
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn2675(m, b+176, b+64, 68552, 1107728)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	q = Fn2656(m, b+48, 84688, 5)
	a = m.M
	if q == 0 {
		goto j
	}
i:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	Fn2675(m, b+160, b+32, 84640, 1107800)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
k:
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	goto e
j:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	goto k
f:
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto h
}
func Fn834(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, e, p, f, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int64
	var K, L, N, O int64
	var g, P, Q, R, S, c, h, T float64
	i = m.G0
	b = i - 4224
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+128)) < 131073 {
		goto c
	}
	Fn947(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	Fn2675(m, b+2176, b+96, 87664, 1191896)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = float64(1)
	x = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if x != 1 {
		goto e
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.F64_eq(P, float64(5)) != 0 {
		c = g
		goto b
	}
e:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn2675(m, b+2176, b+80, 87664, 1191968)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if A != 1 {
		goto f
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.F64_eq(Q, float64(3)) != 0 {
		c = g
		goto b
	}
f:
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn2675(m, b+2176, b+64, 87664, 1192040)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	R = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	e = base.B2i32(D == 1) & base.F64_eq(R, float64(26))
	if e == 0 {
		goto g
	}
	c = base.F64_convert_i32_u(e)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	h = float64(0)
	if base.F64_gt(c, h)|base.F64_lt(c, h) != 0 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn2675(m, b+2176, b, 87664, 1192256)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	O = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.B2i32(O == 1) & base.F64_eq(T, float64(4)))
h:
	m.G0 = b + 4224
	return
a:
	return
g:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn2675(m, l0, b+48, 87664, 1192112)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	S = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = base.B2i32(G == 1) & base.F64_eq(S, float64(27))
	if f != 1 {
		c = base.F64_convert_i32_u(f)
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	Fn2675(m, b+112, b+32, 68552, 1192184)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2176) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(r-(b+2176)) < 131073 {
		goto d
	}
	Fn947(m, b+2176)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	t = Fn2656(m, b+16, 88144, 4)
	a = m.M
	c = base.F64_convert_i32_s(t)
	goto b
}
func Fn846(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, U, V, W, X, c, Y, f, n, y, o, Z, aa, ab, p int32
	var q, r, ac, ad, z, A, ae, af, ag, B, ah, C, D, s, h, ai int32
	var aj, ak, al, i, am, an, j, E, F, G, H, k, ao, ap, I, aq int32
	var ar, d, as, g, t, J, u, at, au, av, v, w, x, aw, ax, K int32
	var L, ay, az, aA, aB, aC, N, aD int32
	var l, O, P, aE, aF, aG, aH, aI, Q, R, aJ, S, aK, aL, aM, e int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY float64
	T = m.G0
	b = T - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(U-(b+304)) < 131073 {
		goto b
	}
	Fn947(m, b+304)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	W = 0
	X = m.G0
	c = X - 32
	m.G0 = c
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[42])))
	n = Fn2635(m, f, f)
	a = m.M
	y = f << 3
	if y == W {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(o+n)+4))
	base.MemoryCopy(m, o+Z, o+103568, y)
c:
	if f < 1 {
		goto d
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	p = 103568
	q = aa
	r = ab
e:
	O = *(*int64)(unsafe.Add(a, uint32(r+p)))
	if O&-8796093022208 != -1618481116086272 {
		z = r
		goto f
	}
	ac = Fn2644(m, base.I32_wrap_i64(O))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(ac)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	aE = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aE
	Fn2641(m, n, q, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	z = ad
f:
	A = q + 1
	if f != A {
		p = p + 8
		q = A
		r = z
		goto e
	}
d:
	m.G0 = c + 32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	Fn844(m, b+288, b+160)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if af != 7 {
		goto g
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(aX) == 0 {
		goto h
	}
g:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	Fn2675(m, b+272, b+144, 87720, 1295648)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = b + 256
	ah = 2
	C = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[26]))))
	s = C * 12
	h = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27])))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	if uint32(ai) <= uint32(h) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27]))) = h + D
	aj = *(*int32)(unsafe.Add(a, _consts[29]))
	ak = 7
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(h)>>4)))) = uint8(ak)
	i = h
j:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(i)
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	j = an + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(ah)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	E = i + 16
	F = 2147483647
	if uint32(E) < uint32(F) {
		goto k
	}
	G = F
l:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = G
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*float64)(unsafe.Add(a, uint32(b)+256))
	k = H + base.I32_trunc_sat_f64_u(aY)
	ao = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 0
	ap = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ap)
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[43])))
	if I != 0 {
		goto m
	}
	aq = 0
	ar = m.G0
	d = ar - 32
	m.G0 = d
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[44])))
	t = Fn2635(m, g, g)
	a = m.M
	J = g << 3
	if J == aq {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(u+t)+4))
	base.MemoryCopy(m, u+at, u+103616, J)
n:
	if g < 1 {
		goto o
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	v = 103616
	w = au
	x = av
p:
	Q = *(*int64)(unsafe.Add(a, uint32(x+v)))
	if Q&-8796093022208 != -1618481116086272 {
		K = x
		goto q
	}
	aw = Fn2644(m, base.I32_wrap_i64(Q))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aw)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = R
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aJ
	Fn2641(m, t, w, d)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	K = ax
q:
	L = w + 1
	if g != L {
		v = v + 8
		w = L
		x = K
		goto p
	}
o:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(t)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	aK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	Fn1501(m, b+240, b+128, 1066832, b+112)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
r:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[36]))
	aB = Fn2544(m, az, 6)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	N = aB + aC
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(N))) = aA + 137
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	aN = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	Fn847(m, b+176, b+96, l1, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
h:
	m.G0 = b + 2352
	return
a:
	return
i:
	al = Fn2566(m, D, 7)
	a = m.M
	i = al
	goto j
k:
	G = E
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(I)
	goto r
}
func Fn876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, k, d, e, u, f, g, v, l, n, o, w, x int32
	var y, z, A, B, C, h, i, j int32
	var c, D, E, F, G, p, q, H, I, J, K, L, N, O, P, Q int64
	var R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af float64
	r = m.G0
	b = r - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(s-(b+224)) < 131073 {
		goto b
	}
	Fn947(m, b+224)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(l3)))
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if D == 7 {
		goto f
	}
	e = k
g:
	if e == 0 {
		f = k
		goto h
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = u
h:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[45])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	l = d + v
	n = g & 65535
	o = n << 3
	E = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	ad = *(*float64)(unsafe.Add(a, uint32(l+o+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ad
i:
	p = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	Fn844(m, b+208, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if y != 7 {
		goto d
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(ae) != 0 {
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
j:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto k
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto e
	}
	if i&2147483519 == 67 {
		goto e
	}
	af = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(af) != 0) != 0 {
		j = h
		goto l
	}
e:
	j = b
l:
	Y = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
m:
	m.G0 = b + 2272
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(ac)
	goto g
c:
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn1571(m, b+144, b+128, 98424, 1292984)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto i
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn848(m, b+176, b, b+96)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	Fn2675(m, b+160, b+80, 98272, 1293056)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn1729(m, b+192, b+64, b+48, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto j
k:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto m
}
func Fn918(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var b, a, e, d, c int32
	b = 0
	if l1 == b {
		c = b
		goto a
	}
	a = b
b:
	e = int32(*(*uint8)(unsafe.Add(f, uint32(l0+a))))
	if e == 0 {
		c = a
		goto a
	}
	d = a + 1
	if l1 != d {
		a = d
		goto b
	}
	c = l1
a:
	return c
}
func Fn938(m *base.Module, l0 float64) float64 {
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
func Fn943(m *base.Module, l0 int32, l1 int32) int32 {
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
	aM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(N)&65535)%64))+-4))) = aM
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[50]))) = h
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
	aN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(Q)&65535)%64))<<(uint(P)%32)+-4))) = aN
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[48]))) = h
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
	*(*int32)(unsafe.Add(a, _consts[51])) = 48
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
	q = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[48])))
	if q == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Y<<16+q+-4)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[48]))) = aO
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
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	if s == 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r+s+-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))) = aP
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
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	if t&65535 != 0 {
		goto A
	}
	ac = 0
	u = *(*int32)(unsafe.Add(a, _consts[48]))
	if u == ac {
		goto B
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, _consts[48])) = aQ
	v = u
C:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47]))) = v + r
	b = v
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47]))) = t + r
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
	aW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(f+aj+-4))) = aW
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[50]))) = f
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
	*(*int32)(unsafe.Add(a, _consts[51])) = 48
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
	B = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[48])))
	if B == 0 {
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(av<<16+B+-4)))
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[48]))) = aS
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
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	if D == 0 {
		goto R
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C+D+-4)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46]))) = aT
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
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	if E&65535 != 0 {
		goto U
	}
	az = 0
	F = *(*int32)(unsafe.Add(a, _consts[48]))
	if F == az {
		goto V
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, _consts[48])) = aU
	G = F
W:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))) = G + C
	d = G
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))) = E + C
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
	aX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aG)&65535)%64))<<(uint(aF)%32)+-4))) = aX
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[48]))) = f
	l = H
	goto e
}
func Fn980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(n-(b+304)) < 131073 {
		goto b
	}
	Fn947(m, b+304)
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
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
	j = 4679152051907723264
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
	Fn1267(m, b+240, b+192, b+176, -2005222134)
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
	F = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	Fn1729(m, b+272, b+160, b+144, b+128)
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
	Fn1586(m, b+256, b+64, b+48, b+32)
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
	J = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	Fn1174(m, b+272, b+112, b+96, b+80)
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
func Fn981(m *base.Module, l0 int32, l1 int32) {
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
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aa-(b+224)) < 131073 {
		goto c
	}
	Fn947(m, b+224)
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[26]))))
	n = u * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	if uint32(ad) <= uint32(g) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))) = g + v
	ae = *(*int32)(unsafe.Add(a, _consts[29]))
	af = 37
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(g)>>4)))) = uint8(af)
	c = g
e:
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ah+c))) = ac
	w = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	x = ai + c + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(w)
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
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
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	if z == ak {
		goto b
	}
	if uint32(c) < uint32(z) {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, _consts[11]))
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
	C = *(*int32)(unsafe.Add(a, _consts[55]))
	D = Fn2544(m, ao, 6)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	E = D + ap
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(E))) = C + 42
	aq = 2
	F = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[26]))))
	o = F * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	if uint32(ar) <= uint32(h) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27]))) = h + G
	as = *(*int32)(unsafe.Add(a, _consts[29]))
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(h)>>4)))) = uint8(at)
	i = h
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(i)
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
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
	K = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	if K != 0 {
		goto k
	}
	az = 0
	aA = m.G0
	d = aA - 32
	m.G0 = d
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[57])))
	p = Fn2635(m, f, f)
	a = m.M
	L = f << 3
	if L == az {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*int32)(unsafe.Add(a, uint32(q+p)+4))
	base.MemoryCopy(m, q+aC, q+65000, L)
l:
	if f < 1 {
		goto m
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	r = 65000
	s = aD
	t = aE
n:
	T = *(*int64)(unsafe.Add(a, uint32(t+r)))
	if T&-8796093022208 != -1618481116086272 {
		N = t
		goto o
	}
	aF = Fn2644(m, base.I32_wrap_i64(T))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aF)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = U
	aO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aO
	Fn2641(m, p, s, d)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn1501(m, b+160, b+128, 1050336, b+112)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
p:
	aS = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	Fn1166(m, b+208, b+96)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	P = 0
	Q = Fn2544(m, P, 6)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn1300(m, b+160, b+80, b+64, b+48)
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
	Fn1569(m, b+160, b+32, b+16, b)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
d:
	ag = Fn2566(m, v, 37)
	a = m.M
	c = ag
	goto e
g:
	au = Fn2566(m, G, 7)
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
func Fn999(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, T, U, V, r, s, n, g, W, X, Y, Z, e int32
	var aa, t, h, u, ab, f, o, ac, c, v, ad, w, p, ae, af, ag int32
	var ah, ai, aj, ak, al, x, am, y, z, q, i, an, ao, ap, aq, j int32
	var ar, as, k, A, B, C, at, au, av int32
	var l, aw, ax, D, ay, az, aA, aB, aC, E, d, F, G, H, I, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, J, K, L, aL, aM, aN int64
	var N, aO, aP, O, P float64
	Q = m.G0
	b = Q - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(R-(b+304)) < 131073 {
		goto d
	}
	Fn947(m, b+304)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	aw = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	Fn2675(m, b+288, b+176, 65312, 1051920)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[26]))))
	n = r * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	W = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	if uint32(W) <= uint32(g) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))) = g + s
	X = *(*int32)(unsafe.Add(a, _consts[29]))
	Y = 72
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(g)>>4)))) = uint8(Y)
	e = g
g:
	aa = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	h = t + e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	u = e + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	base.MemoryFill(m, t+u, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(V+e))) = 0
	N = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = N
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	Fn1070(m, b+224, b+160, b+144)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	f = b + 208
	o = b + 128
	ac = m.G0
	c = ac - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if v == 6 {
		goto h
	}
	if v != 33 {
		goto i
	}
	ad = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*float64)(unsafe.Add(a, uint32(o)))
	p = w + base.I32_trunc_sat_f64_u(aO)
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if ae == ad {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if af != 0 {
		goto k
	}
j:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
b:
	G = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	Fn1170(m, f, c)
	a = m.M
e:
	m.G0 = c + 48
	I = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(I+-1) {
		goto l
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+208))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) != 1 {
		goto c
	}
m:
	x = b + 272
	am = 4
	y = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[26]))))
	q = y * 12
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	an = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	if uint32(an) <= uint32(i) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27]))) = i + z
	ao = *(*int32)(unsafe.Add(a, _consts[29]))
	ap = 7
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(i)>>4)))) = uint8(ap)
	j = i
o:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(j)
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	k = as + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(am)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ar)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	A = j + 16
	B = 2147483647
	if uint32(A) < uint32(B) {
		goto p
	}
	C = B
q:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	aF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	Fn2675(m, b+256, b+96, 328, 1051992)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	Fn1276(m, b+224, b+80, b+64)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = N
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	aL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	aN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn2509(m, l0, b+48, b+32, b+16, b)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		m.G0 = b + 2352
		return
	}
a:
	return
f:
	Z = Fn2566(m, s, 72)
	a = m.M
	e = Z
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(aP))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[63]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(aj)>>4) & 1)
	goto e
i:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto e
k:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = *(*int64)(unsafe.Add(a, uint32(w+ag)))
	if d == 0 {
		F = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = F
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = F
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn2545(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
c:
	Fn2564(m, 42, 65328)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if I == 0 {
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	ak = Fn2550(m, b+112)
	a = m.M
	if ak != 0 {
		goto m
	}
	goto c
n:
	aq = Fn2566(m, z, 7)
	a = m.M
	j = aq
	goto o
p:
	C = A
	goto q
}
func Fn1003(m *base.Module, l0 int32, l1 int32) {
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
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(J-(b+128)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = f
	Fn947(m, b+128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	g = 0
	p = *(*int32)(unsafe.Add(a, _consts[64]))
	q = p + 1
	*(*int32)(unsafe.Add(a, _consts[64])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	r = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	L = *(*int32)(unsafe.Add(a, _consts[66]))
	if p < L {
		v = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = r
	N = 0
	s = *(*int32)(unsafe.Add(a, _consts[64]))
	h = *(*int32)(unsafe.Add(a, _consts[66]))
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
	*(*int32)(unsafe.Add(a, _consts[66])) = c
	t = c
g:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[67]))
	u = Fn943(m, P, t*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[67])) = u
	if u != 0 {
		goto k
	}
	Fn1495(m)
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
	Fn1740(m, b+88, b+32, b+16)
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
	T = *(*int32)(unsafe.Add(a, _consts[64]))
	z = T
s:
	W = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = d
	*(*int32)(unsafe.Add(a, _consts[64])) = z + -1
	X = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if X != 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = d
	ai = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	Fn2562(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto l
d:
	R = *(*int32)(unsafe.Add(a, _consts[67]))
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
	Q = *(*int32)(unsafe.Add(a, _consts[64]))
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
	V = *(*int32)(unsafe.Add(a, _consts[64]))
	F = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, _consts[69]))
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
	Fn21(m, j, B)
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
func Fn1044(m *base.Module, l0 int32, l1 int32) {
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
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	q = 195
	r = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[26]))))
	h = p * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	if uint32(N) <= uint32(d) {
		P = Fn2566(m, r, q)
		a = m.M
		i = P
	} else {
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))) = d + r
		O = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Q = Fn1072(m, b+128, b+112, b+96)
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
	S = Fn1072(m, b+80, b+64, b+48)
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
	U = Fn1072(m, b+w, b+16, b)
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
func Fn1072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1088(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, b, w, S, T, U, V, n, d, e, x, y, W, z, A, o int32
	var g, X, Y, Z, aa, f, B, C, p, q, h, i, j, ab, D, ac int32
	var E, ad, ae, r, s, F, t, u, G, af, H, ag, I, k, J, l int32
	var v, ah, ai, aj, K, ak, al, L int32
	var am, an, ao float64
	var ap, aq, ar, as, at, au, av, aw, ax, c, N, O, P, ay, Q, az int64
	var aA, aB, aC, aD, aE, aF, aG, aH int64
	R = m.G0
	b = R - 128
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch w {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6:
		goto d
	case 7:
		goto i
	default:
	}
	if w == 67 {
		goto e
	}
d:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ap&4294967167 != 67 {
		goto j
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
k:
	au = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = av
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V != 195 {
		goto e
	}
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(an)
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+n)))
	x = e << 1
	y = x + 6
	if uint32(y) < 8193 {
		goto l
	}
	W = Fn2566(m, y, 67)
	a = m.M
	f = W
f:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto g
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
	h = d + p
	i = 4
	j = d + q
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j+i))))
	*(*uint16)(unsafe.Add(a, uint32(h+i))) = uint16(ab)
	D = 6
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	*(*uint16)(unsafe.Add(a, uint32(h+D))) = uint16(ac)
	E = 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j+D))))
	*(*uint16)(unsafe.Add(a, uint32(h+E))) = uint16(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	*(*uint16)(unsafe.Add(a, uint32(h+10))) = uint16(ae)
	r = C + i
	if e&-4 != r {
		C = r
		p = p + E
		q = q + i
		goto n
	}
	if B == 0 {
		goto g
	}
	s = r
m:
	F = 4
	t = s + n + d + F
	u = f + s<<1 + d + F
	G = B
o:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(af)
	H = G + -1
	if H != 0 {
		t = t + 1
		u = u + 2
		G = H
		goto o
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(f)
e:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	ag = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = I + base.I32_trunc_sat_f64_u(ao)
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if J < 1 {
		goto p
	}
	l = ag
	v = I
q:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(ah) <= uint32(l) {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(ai) <= uint32(l) {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = *(*int64)(unsafe.Add(a, uint32(v+aj)))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
c:
	O = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	ay = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	if Q&4294967167 == 67 {
		goto s
	}
	az = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn1107(m, b+96, b+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
s:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if aB&4294967167 == 67 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	Fn1107(m, b+112, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
t:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn1295(m, l0, b+16, b)
	a = m.M
	L = l + 1
	if J != L {
		l = L
		v = v + 8
		goto q
	}
p:
	m.G0 = b + 128
	return
i:
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(am) != 0 {
		goto d
	}
	Fn2564(m, 42, 37144)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2564(m, 42, 37144)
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
j:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	Fn1107(m, b+112, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto k
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+13)>>3))+uint32(_consts[70]))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[26]))))
	o = z * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	X = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	if !(uint32(X) <= uint32(g)) {
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27]))) = g + A
		Y = *(*int32)(unsafe.Add(a, _consts[29]))
		Z = 67
		*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(g)>>4)))) = uint8(Z)
		f = g
		goto f
	}
	aa = Fn2566(m, A, 67)
	a = m.M
	f = aa
	goto f
b:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	goto c
r:
	if c&4398046511104 != 0 {
		K = b + 112
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto c
}
func Fn1091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	T = Fn2566(m, y, 67)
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
	ai = Fn1079(m, b+16, b, g)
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
	Fn2564(m, 42, 31944)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2564(m, 42, 31944)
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
	Fn1107(m, b+80, b+64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto k
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+13)>>3))+uint32(_consts[70]))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[26]))))
	o = z * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	if !(uint32(U) <= uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27]))) = i + A
		V = *(*int32)(unsafe.Add(a, _consts[29]))
		W = 67
		*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>4)))) = uint8(W)
		f = i
		goto e
	}
	X = Fn2566(m, A, 67)
	a = m.M
	f = X
	goto e
q:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	Fn1107(m, b+80, b+48)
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
	Fn1114(m, b+80, b+32)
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
func Fn1099(m *base.Module, l0 int32, l1 int32) {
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
func Fn1107(m *base.Module, l0 int32, l1 int32) {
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
	Fn2564(m, 42, 2536)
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
	Fn1255(m, b+128, b+32, b+16)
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
	Fn1450(m, l0, b+96, b+80)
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
	C = Fn2670(m, b+64, b+48)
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
	Fn1107(m, l0, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1114(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, E, am, an, v, F, ao, ap, aq, ar, as, at, au, av, G, H int64
	var aw, ax, ay, az, aA, aB int64
	var aC, b, k, I, aD, J, aE, aF, K, aG, w, l, L, c, N, O int32
	var P, d, x, Q, n, y, R, e, f, z, o, g, S, aH, T, U int32
	var A, p, aI, aJ, aK, aL, q, V, W, X, Y, Z, aM, aa, ab, aN int32
	var ac, r, aO, s, t, ad, h, ae, af, i, ag, B, aP, ah, C, j int32
	var ai, aj, ak, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, u, aY, al float64
	D = 0
	aC = m.G0
	b = aC - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(E)
	if k != 1 {
		goto l
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
a:
	m.G0 = b + 144
	return
m:
	Fn2564(m, 42, 32)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if k&-2 == 4 {
		goto m
	}
	if k == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = base.I32_trunc_sat_f64_u(aU)
	v = E & 4294967295
	aD = base.B2i32(v != 2)
	if aD&base.B2i32(v != 7) != 0 {
		goto n
	}
	if I == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto a
	}
n:
	if v != 2 {
		goto o
	}
	if I == 1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
		goto a
	}
o:
	if k&-129 != 67 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	if J == 195 {
		goto q
	}
	if J != 67 {
		goto r
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	Fn1098(m, b+128, b+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
s:
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+128))
	aa = *(*int32)(unsafe.Add(a, uint32(aM+base.I32_trunc_sat_f64_u(aW))))
	if aa != -1 {
		ak = aa
		goto t
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	ab = b + 16
	aN = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(ab)))
	r = ac + base.I32_trunc_sat_f64_u(aX)
	aO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(ac+(aO-s)+-4)))
	if aN <= t {
		goto u
	}
	j = -1
c:
	ai = 0
	if ai < j {
		goto v
	}
	aj = ai
w:
	ak = aj
t:
	if ak != 0 {
		goto x
	}
	al = float64(0)
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = al
	goto a
p:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	H = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn1255(m, b+112, b+96, b+80)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aR != 1 {
		goto z
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto a
q:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	K = b + 128
	aG = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*float64)(unsafe.Add(a, uint32(b+48)))
	l = base.I32_trunc_sat_f64_u(aV)
	L = w + l
	c = *(*int32)(unsafe.Add(a, uint32(L)))
	if c < 1 {
		e = c
		f = aG
		goto d
	}
	N = 2147483647
	if uint32(l) < uint32(N) {
		goto A
	}
	O = N
B:
	P = O + w
	d = 0
C:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(P+4+d))))
	if uint32(x+-9) < 5 {
		goto e
	}
	if x == 32 {
		goto e
	}
	if x == 160 {
		goto e
	}
	if d < c {
		goto D
	}
	e = c
	f = d
d:
	if f != 0 {
		z = e
		o = f
		goto h
	}
	if e == c {
		Z = l
		goto E
	}
	z = e
	o = f
h:
	g = z - o
	S = g + 6
	if uint32(S) < 8193 {
		goto F
	}
	aH = Fn2566(m, S, 195)
	a = m.M
	q = aH
i:
	V = w + q
	if g == 0 {
		goto G
	}
	W = 4
	base.MemoryCopy(m, V+W, L+o+W, g)
G:
	X = 0
	if X < g {
		goto H
	}
	Y = X
I:
	*(*int32)(unsafe.Add(a, uint32(V))) = Y
	Z = q
E:
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_convert_i32_u(Z)
	goto s
r:
	Fn2564(m, 42, 80)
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
A:
	O = l
	goto B
D:
	n = c
J:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(P+3+n))))
	if uint32(y+-9) < 5 {
		goto j
	}
	if y == 160 {
		goto j
	}
	if y != 32 {
		e = n
		f = d
		goto d
	}
j:
	R = n + -1
	if d < R {
		n = R
		goto J
	}
	e = d
	f = d
	goto d
K:
	z = c
	o = c
	goto h
e:
	Q = d + 1
	if c != Q {
		d = Q
		goto C
	}
	goto K
F:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+13)>>3))+uint32(_consts[70]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[26]))))
	A = T * 12
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[27])))
	aI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[28])))
	if !(uint32(aI) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[27]))) = p + U
		aJ = *(*int32)(unsafe.Add(a, _consts[29]))
		aK = 195
		*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(p)>>4)))) = uint8(aK)
		q = p
		goto i
	}
	aL = Fn2566(m, U, 195)
	a = m.M
	q = aL
	goto i
H:
	Y = g
	goto I
u:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if -1 < ad {
		C = ad
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 83 <= h {
		goto L
	}
	i = 1
g:
	ag = -1
	B = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ag < B {
		goto M
	}
	if t < s {
		C = ag
		goto f
	}
	u = base.F64_floor(base.F64_div(base.F64_convert_i32_s(t-s), base.F64_convert_i32_u(i)))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto k
	}
	j = base.I32_trunc_sat_f64_s(u)
	goto c
f:
	j = C
	goto c
L:
	if !(85 <= uint32(h)) {
		i = 2
		goto g
	}
	if !(87 <= uint32(h)) {
		i = 4
		goto g
	}
	if h == 90 {
		goto N
	}
	ae = 8
O:
	if h == 89 {
		goto P
	}
	af = ae
Q:
	i = af
	goto g
N:
	ae = 4
	goto O
P:
	af = 2
	goto Q
M:
	if t < B*i+s {
		goto R
	}
	ah = B
S:
	C = ah
	goto f
k:
	aP = Fn2553(m, u)
	a = m.M
	j = aP
	goto c
R:
	ah = -1
	goto S
v:
	aj = j
	goto w
x:
	au = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aY = Fn2664(m, b, 1)
	a = m.M
	al = aY
	goto y
z:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	Fn1114(m, l0, b+64)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1132(m *base.Module, l0 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, _consts[71]))
	if l == k {
		e = k
		goto c
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[72]))
	n = *(*int32)(unsafe.Add(a, _consts[73]))
	o = *(*int32)(unsafe.Add(a, uint32(F+n<<2)))
	G = *(*int32)(unsafe.Add(a, _consts[74]))
	p = -1
	*(*int32)(unsafe.Add(a, _consts[73])) = (G + p) & (n + 1)
	q = l + p
	*(*int32)(unsafe.Add(a, _consts[71])) = q
	if q != 0 {
		e = o
		goto c
	}
	H = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = H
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
	ac = *(*int64)(unsafe.Add(a, _consts[75]))
	ad = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, _consts[75])) = ad
	Fn2549(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = ac
i:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[71]))
	if t == s {
		g = s
		goto d
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[72]))
	u = *(*int32)(unsafe.Add(a, _consts[73]))
	v = *(*int32)(unsafe.Add(a, uint32(O+u<<2)))
	P = *(*int32)(unsafe.Add(a, _consts[74]))
	w = -1
	*(*int32)(unsafe.Add(a, _consts[73])) = (P + w) & (u + 1)
	x = t + w
	*(*int32)(unsafe.Add(a, _consts[71])) = x
	if x != 0 {
		g = v
		goto d
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = Q
	g = v
d:
	if g != 0 {
		f = g
		goto g
	}
f:
	R = 0
	as = *(*float64)(unsafe.Add(a, _consts[76]))
	S = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(as))))
	if S == R {
		goto j
	}
k:
	j = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	T = base.B2i32(j != 6)
	if j != 6 {
		goto l
	}
	ae = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	Fn1179(m, b+144, b+64)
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
	am = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, _consts[79]))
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
	Fn1736(m, b+112, b+48, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	au = *(*float64)(unsafe.Add(a, _consts[76]))
	Z = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(au))))
	if Z != 0 {
		goto k
	}
j:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = ab + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = aa
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 176
	return
h:
	Fn1456(m, b+160, f)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto i
	}
a:
	return
l:
	ag = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn1175(m, b+112, b+80)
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
func Fn1147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	if base.I32_trunc_sat_f64_u(ap) != 57712 {
		goto b
	}
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	n = 4678164690465980416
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
	Fn1411(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	m.G0 = b + 336
	return
b:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[26]))))
	h = s * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	if uint32(ad) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))) = d + t
	ae = *(*int32)(unsafe.Add(a, _consts[29]))
	af = 72
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(d)>>4)))) = uint8(af)
	c = d
e:
	ah = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2649(m, w, c, b+208)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	Fn2649(m, w, c, b+192)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	x = 7
	y = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[26]))))
	i = y * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	if uint32(aj) <= uint32(f) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = f + z
	ak = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn1267(m, b+288, b+176, b+160, 132808088)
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
	Fn1276(m, b+224, b+144, b+128)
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
	Fn2509(m, l0, b+112, b+96, b+80, b+64)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		goto c
	}
a:
	return
d:
	ag = Fn2566(m, t, 72)
	a = m.M
	c = ag
	goto e
f:
	al = Fn2566(m, z, x)
	a = m.M
	g = al
	goto g
h:
	C = A
	goto i
}
func Fn1152(m *base.Module, l0 int32, l1 int32) {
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
	h = 33777592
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
	ag = Fn2670(m, b+16, b)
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
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*int32)(unsafe.Add(a, uint32(be+ah)))
	ai = base.B2i32(bf == bd)
k:
	if ai == 0 {
		goto a
	}
l:
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = bg
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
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
	*(*int32)(unsafe.Add(a, _consts[82])) = ao
	D = i << 4
	if uint32(D) < 8193 {
		goto t
	}
	bh = m.G0
	c = bh - 32
	m.G0 = c
	j = D
g:
	bi = *(*int32)(unsafe.Add(a, _consts[10]))
	if bi != 0 {
		goto u
	}
	Fn2568(m)
	a = m.M
	goto g
j:
	switch l1 + -1 {
	case 0:
		h = 33777608
		goto c
	case 1:
		goto v
	default:
	}
	h = 33777640
	goto c
v:
	h = 33777624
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
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	N = at + z
	O = as
	au = as
z:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[82]))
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
	*(*int32)(unsafe.Add(a, _consts[82])) = S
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
	*(*int32)(unsafe.Add(a, _consts[82])) = W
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
	*(*int32)(unsafe.Add(a, _consts[82])) = aJ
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
	*(*int64)(unsafe.Add(a, _consts[83])) = 195
	*(*float64)(unsafe.Add(a, _consts[84])) = y
	u = 33778476
d:
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	goto a
t:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>3))+uint32(_consts[70]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[26]))))
	H = ap * 12
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[27])))
	bv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[28])))
	if uint32(bv) <= uint32(e) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[27]))) = e + p
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[29]))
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
	bs = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bs
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	bU = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bU) >> 20)
	bt = *(*int32)(unsafe.Add(a, _consts[87]))
	bu = Fn2538(m, bt, 33561962, c)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[27]))) = d + o
	bn = *(*int32)(unsafe.Add(a, _consts[29]))
	bo = -2
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(d)>>4)))) = uint8(bo)
	if o == 0 {
		G = d
		goto e
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bq+d, bp, o)
	G = d
	goto e
u:
	bj = 0
	bQ = *(*int64)(unsafe.Add(a, _consts[88]))
	bR = *(*int64)(unsafe.Add(a, _consts[89]))
	aR = bQ + bR
	aa = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	bS = *(*int64)(unsafe.Add(a, _consts[91]))
	if bS < 51 {
		ac = aa
		goto L
	}
	bT = *(*int64)(unsafe.Add(a, _consts[92]))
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
	aW = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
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
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	Fn2587(m, aR)
	a = m.M
W:
	if uint32(j) < 8193 {
		goto X
	}
	bk = Fn2588(m, j, 0)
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
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[70]))))
	bl = Fn2586(m, E)
	a = m.M
	if bl == 0 {
		goto J
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[26]))))
	F = E * 12
	d = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[27])))
	bm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[28])))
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
	bA = *(*int32)(unsafe.Add(a, _consts[10]))
	if bA != 0 {
		goto Y
	}
	Fn2568(m)
	a = m.M
	goto i
Z:
	l = K
	goto b
aa:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bK
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	bZ = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bZ) >> 20)
	bL = *(*int32)(unsafe.Add(a, _consts[87]))
	bM = Fn2538(m, bL, 33561962, f)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = f + 32
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[27]))) = g + q
	bF = *(*int32)(unsafe.Add(a, _consts[29]))
	bG = -2
	*(*uint8)(unsafe.Add(a, uint32(bF+int32(uint32(g)>>4)))) = uint8(bG)
	if q == 0 {
		K = g
		goto f
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bI+g, bH, q)
	K = g
	goto f
Y:
	bB = 0
	bV = *(*int64)(unsafe.Add(a, _consts[88]))
	bW = *(*int64)(unsafe.Add(a, _consts[89]))
	a0 = bV + bW
	ad = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	bX = *(*int64)(unsafe.Add(a, _consts[91]))
	if bX < 51 {
		af = ad
		goto ac
	}
	bY = *(*int64)(unsafe.Add(a, _consts[92]))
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
	a5 = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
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
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	Fn2587(m, a0)
	a = m.M
an:
	if uint32(k) < 8193 {
		goto ao
	}
	bC = Fn2588(m, k, 0)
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
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[70]))))
	bD = Fn2586(m, I)
	a = m.M
	if bD == 0 {
		goto aa
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[26]))))
	J = I * 12
	g = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[27])))
	bE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[28])))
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
	bO = Fn2553(m, n)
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
	*(*int64)(unsafe.Add(a, _consts[93])) = 195
	*(*float64)(unsafe.Add(a, _consts[94])) = y
	u = 33778488
	goto d
aq:
	*(*int64)(unsafe.Add(a, _consts[95])) = 195
	*(*float64)(unsafe.Add(a, _consts[96])) = y
	u = 33778484
	goto d
ap:
	*(*int64)(unsafe.Add(a, _consts[97])) = 195
	*(*float64)(unsafe.Add(a, _consts[98])) = y
	u = 33778480
	goto d
}
func Fn1217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, k, l, f, n, h, s, t, u, o, v, w, x, y int32
	var z int32
	var g, i, A, B, d float64
	var j, e, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int64
	var R, S, T, c, p int64
	q = m.G0
	b = q - 144
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r != 1 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch k + -67 {
	case 0:
		goto d
	case 1, 2, 3, 4:
		goto i
	case 5:
		goto j
	default:
	}
	if k == 195 {
		goto d
	}
i:
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn1249(m, b+128, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	B = *(*float64)(unsafe.Add(a, uint32(b)+128))
	d = B
	c = T
b:
	if c == 0 {
		goto k
	}
	if c != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		goto e
	}
k:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
l:
	m.G0 = b + 144
	return
d:
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	Fn1071(m, b+128, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
h:
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	Fn1249(m, b+128, b+112, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
j:
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto f
	}
	f = base.I32_trunc_sat_f64_u(g)
m:
	if 2147483646 < uint32(f) {
		goto g
	}
	if base.F64_ne(g, base.F64_convert_i32_u(f)) != 0 {
		goto g
	}
	i = float64(0)
	j = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = n + base.I32_trunc_sat_f64_u(A)
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(s) <= uint32(f) {
		d = i
		c = j
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(t) <= uint32(f) {
		d = i
		c = j
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = *(*int64)(unsafe.Add(a, uint32(n+u+f<<3)))
	if e == 0 {
		d = i
		c = j
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto n
	}
	d = base.F64_reinterpret_i64(e)
	c = 1
	goto b
f:
	if base.F64_gt(g, float64(0)) != 0 {
		goto o
	}
	l = 0
p:
	f = l
	goto m
o:
	l = -1
	goto p
g:
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	Fn1249(m, b+128, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
n:
	if e&4398046511104 != 0 {
		o = b + 128
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	c = int64(uint64(e)>>43) & 255
	goto b
a:
	return
q:
	Fn2564(m, 42, 7376)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if base.I32_wrap_i64(c) != 6 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto l
}
func Fn1272(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	A = 195
	B = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[26]))))
	p = z * 12
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	if uint32(ah) <= uint32(h) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27]))) = h + B
	ai = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(h)>>4)))) = uint8(A)
	c = h
f:
	i = b + c
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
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
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[101]))))
	*(*uint8)(unsafe.Add(a, uint32(b+e)+4)) = uint8(ak)
	E = e + 1
	if E < e {
		goto k
	}
	F = E
l:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[102]))))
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
	s = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[103])))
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
	g = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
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
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(b+f)+4)) = uint8(ap)
	Y = f + 1
	if Y < f {
		goto E
	}
	Z = Y
F:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[106]))))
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
	Fn2564(m, 42, 32712)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aj = Fn2566(m, B, A)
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
func Fn1317(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = base.B2i32(l2 < 1)
	if l2 < 1 {
		ab = a5
		goto n
	}
	a8 = 0
	cc = *(*float64)(unsafe.Add(a, _consts[107]))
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
	bb = *(*int32)(unsafe.Add(a, _consts[108]))
	ac = bb + 2
	H = *(*int32)(unsafe.Add(a, _consts[109]))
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
	bd = Fn2566(m, e, 0)
	a = m.M
	n = bd
a:
	af = 2147483647
	if uint32(n) < uint32(af) {
		goto v
	}
	J = af
w:
	aW = *(*float64)(unsafe.Add(a, _consts[110]))
	if base.F64_eq(aW, float64(0)) != 0 {
		goto f
	}
	bl = 0
	ag = *(*int32)(unsafe.Add(a, _consts[108]))
	if ag == bl {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ah+J, ah+base.I32_trunc_sat_f64_u(aW), ag)
f:
	*(*int64)(unsafe.Add(a, _consts[111])) = 195
	bm = 0
	*(*float64)(unsafe.Add(a, _consts[110])) = base.F64_convert_i32_u(J)
	*(*int32)(unsafe.Add(a, _consts[109])) = e
p:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	bn = 0
	ai = *(*int32)(unsafe.Add(a, _consts[108]))
	o = ai + 2
	*(*int32)(unsafe.Add(a, _consts[108])) = o
	cd = *(*float64)(unsafe.Add(a, _consts[110]))
	*(*uint16)(unsafe.Add(a, uint32(ai+(c+base.I32_trunc_sat_f64_u(cd))))) = uint16(ab)
	bo = *(*int32)(unsafe.Add(a, _consts[108]))
	aj = bo + 32
	K = *(*int32)(unsafe.Add(a, _consts[109]))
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
	bq = Fn2566(m, f, 0)
	a = m.M
	p = bq
b:
	am = 2147483647
	if uint32(p) < uint32(am) {
		goto D
	}
	N = am
E:
	aX = *(*float64)(unsafe.Add(a, _consts[110]))
	if base.F64_eq(aX, float64(0)) != 0 {
		goto h
	}
	by = 0
	an = *(*int32)(unsafe.Add(a, _consts[108]))
	if an == by {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ao+N, ao+base.I32_trunc_sat_f64_u(aX), an)
h:
	*(*int64)(unsafe.Add(a, _consts[111])) = 195
	bz = 0
	*(*float64)(unsafe.Add(a, _consts[110])) = base.F64_convert_i32_u(N)
	*(*int32)(unsafe.Add(a, _consts[109])) = f
x:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	bA = 0
	ce = *(*float64)(unsafe.Add(a, _consts[110]))
	A = c + base.I32_trunc_sat_f64_u(ce) + o
	F = 0
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(A))) = F
	bB = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = bB + 32
	if l2 < 1 {
		goto F
	}
	B = l1
G:
	cf = *(*float64)(unsafe.Add(a, _consts[107]))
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
	cg = *(*float64)(unsafe.Add(a, _consts[110]))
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
	ch = *(*float64)(unsafe.Add(a, _consts[110]))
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
	ci = *(*float64)(unsafe.Add(a, _consts[110]))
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
	bJ = *(*int32)(unsafe.Add(a, _consts[108]))
	aG = bJ + 4
	P = *(*int32)(unsafe.Add(a, _consts[109]))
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
	bL = Fn2566(m, g, 0)
	a = m.M
	s = bL
c:
	aJ = 2147483647
	if uint32(s) < uint32(aJ) {
		goto Y
	}
	R = aJ
Z:
	aY = *(*float64)(unsafe.Add(a, _consts[110]))
	if base.F64_eq(aY, float64(0)) != 0 {
		goto k
	}
	bT = 0
	aK = *(*int32)(unsafe.Add(a, _consts[108]))
	if aK == bT {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aL+R, aL+base.I32_trunc_sat_f64_u(aY), aK)
k:
	*(*int64)(unsafe.Add(a, _consts[111])) = 195
	bU = 0
	*(*float64)(unsafe.Add(a, _consts[110])) = base.F64_convert_i32_u(R)
	*(*int32)(unsafe.Add(a, _consts[109])) = g
S:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	bV = 0
	cj = *(*float64)(unsafe.Add(a, _consts[110]))
	bW = *(*int32)(unsafe.Add(a, _consts[108]))
	aM = 256
	if aM < d {
		goto aa
	}
	aN = aM
ab:
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cj)+bW))) = aN
	bX = 0
	aO = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = aO + 4
	aP = aO + 8
	S = *(*int32)(unsafe.Add(a, _consts[109]))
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
	bZ = Fn2566(m, h, 0)
	a = m.M
	t = bZ
d:
	aS = 2147483647
	if uint32(t) < uint32(aS) {
		goto ai
	}
	U = aS
aj:
	aZ = *(*float64)(unsafe.Add(a, _consts[110]))
	if base.F64_eq(aZ, float64(0)) != 0 {
		goto m
	}
	b7 = 0
	aT = *(*int32)(unsafe.Add(a, _consts[108]))
	if aT == b7 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aU+U, aU+base.I32_trunc_sat_f64_u(aZ), aT)
m:
	*(*int64)(unsafe.Add(a, _consts[111])) = 195
	b8 = 0
	*(*float64)(unsafe.Add(a, _consts[110])) = base.F64_convert_i32_u(U)
	*(*int32)(unsafe.Add(a, _consts[109])) = h
ac:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	b9 = 0
	ck = *(*float64)(unsafe.Add(a, _consts[110]))
	ca = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ck)+ca))) = C
	cb = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = cb + 4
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
	bc = Fn2553(m, u)
	a = m.M
	ad = bc
	goto s
q:
	u = base.F64_convert_i32_s(H)
	goto r
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[70]))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[26]))))
	I = ae * 12
	i = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[27])))
	be = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[28])))
	if uint32(be) <= uint32(i) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[27]))) = i + y
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[29]))
	bh = 254
	*(*uint8)(unsafe.Add(a, uint32(bg+int32(uint32(i)>>4)))) = uint8(bh)
	if y == bf {
		n = i
		goto a
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bj+i, bi, y)
	n = i
	goto a
am:
	bk = Fn2566(m, y, 0)
	a = m.M
	n = bk
	goto a
v:
	J = n
	goto w
g:
	bp = Fn2553(m, v)
	a = m.M
	ak = bp
	goto A
y:
	v = base.F64_convert_i32_s(K)
	goto z
C:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[70]))))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[26]))))
	L = al * 12
	j = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[27])))
	br = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[28])))
	if uint32(br) <= uint32(j) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[27]))) = j + z
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[29]))
	bu = 254
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(j)>>4)))) = uint8(bu)
	if z == bs {
		p = j
		goto b
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bw+j, bv, z)
	p = j
	goto b
an:
	bx = Fn2566(m, z, 0)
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
	bK = Fn2553(m, w)
	a = m.M
	aH = bK
	goto V
T:
	w = base.F64_convert_i32_s(P)
	goto U
X:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[70]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[26]))))
	Q = aI * 12
	k = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[27])))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[28])))
	if uint32(bM) <= uint32(k) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[27]))) = k + D
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[29]))
	bP = 254
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(k)>>4)))) = uint8(bP)
	if D == bN {
		s = k
		goto c
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bR+k, bQ, D)
	s = k
	goto c
ao:
	bS = Fn2566(m, D, 0)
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
	bY = Fn2553(m, x)
	a = m.M
	aQ = bY
	goto af
ad:
	x = base.F64_convert_i32_s(S)
	goto ae
ah:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[70]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[26]))))
	T = aR * 12
	l = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[27])))
	b0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[28])))
	if uint32(b0) <= uint32(l) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[27]))) = l + E
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[29]))
	b3 = 254
	*(*uint8)(unsafe.Add(a, uint32(b2+int32(uint32(l)>>4)))) = uint8(b3)
	if E == b1 {
		t = l
		goto d
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, b5+l, b4, E)
	t = l
	goto d
ap:
	b6 = Fn2566(m, E, 0)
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
func Fn1327(m *base.Module, l0 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1 <= j {
		goto c
	}
	J = float64(0)
	E = 0
d:
	*(*int64)(unsafe.Add(a, _consts[113])) = 2
	Z = 0
	*(*float64)(unsafe.Add(a, _consts[114])) = J
	*(*int32)(unsafe.Add(a, _consts[115])) = E
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	m.G0 = i + 32
	return
c:
	w = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*float64)(unsafe.Add(a, _consts[116]))
	e = P + base.I32_trunc_sat_f64_u(aa)
	ab = *(*float64)(unsafe.Add(a, _consts[117]))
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
	Fn1303(m, u, i)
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
func Fn1347(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[26]))))
	i = t * 12
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	if uint32(U) <= uint32(g) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = g + u
	V = *(*int32)(unsafe.Add(a, _consts[29]))
	W = 37
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(g)>>4)))) = uint8(W)
	c = g
d:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Y+c))) = l1
	v = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	w = Z + c + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(v)
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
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
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	if x == ab {
		goto b
	}
	if uint32(c) < uint32(x) {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn1740(m, b+304, b+160, b+144)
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
	Fn1348(m, b+272, b+128, b+112)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118]))) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[119]))) = 4506554564870144
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[120]))
	C = 6
	D = Fn2544(m, aj, C)
	a = m.M
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	E = D + al
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + C
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(D)
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	Fn2641(m, 1049248, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119]))) = 1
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
	Fn1249(m, b+224, b+80, b+64)
	a = m.M
	am = m.ExcPending
	if am != 0 {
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
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn2509(m, l0, b+48, b+32, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.G0 = b + 320
	return
c:
	X = Fn2566(m, u, 37)
	a = m.M
	c = X
	goto d
a:
	return
}
func Fn1349(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[26]))))
	i = t * 12
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	if uint32(T) <= uint32(g) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = g + u
	U = *(*int32)(unsafe.Add(a, _consts[29]))
	V = 37
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(g)>>4)))) = uint8(V)
	c = g
d:
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(X+c))) = l1
	v = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	w = Y + c + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(v)
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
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
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	if x == aa {
		goto b
	}
	if uint32(c) < uint32(x) {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn1740(m, b+304, b+160, b+144)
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
	Fn1348(m, b+272, b+128, b+112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121]))) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[122]))) = 4506692003823616
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[120]))
	C = Fn2544(m, ai, 6)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	D = C + ak
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 8
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(C)
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn2641(m, 1049280, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122]))) = 1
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
	Fn1249(m, b+224, b+80, b+64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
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
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	Fn2509(m, l0, b+48, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.G0 = b + 320
	return
c:
	W = Fn2566(m, u, 37)
	a = m.M
	c = W
	goto d
a:
	return
}
func Fn1352(m *base.Module) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[26]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[29]))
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
	s = 4675972264280195072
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
	Fn1354(m, b+256, b+160, b+144, b+128, 10)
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
	Fn1354(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn1355(m)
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
	Fn1276(m, b+256, b+64, b+48)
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
	K = Fn1351(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4678149297303191552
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
	Fn1354(m, b+256, b+32, b+16, b, 10)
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
	D = Fn2566(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn1360(m *base.Module) int32 {
	a := m.M
	var C, b, g, D, h, i, j, e, d, E, F, G, c, f, k, l int32
	var n, H, I, J, K, L, N, O, P, o int32
	var p, q, r, s, t, Q, u, v, w, x, R, S, y, z, T, U int64
	var V, W, A, B, X, Y, Z, aa int64
	_ = L
	C = m.G0
	b = C - 336
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[125]))
	if g != 0 {
		o = g
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[26]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	if uint32(E) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = d + j
	F = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = D + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474979856384
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[125])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(c)
	p = 4657548847445180416
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	q = 4678224064093880320
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	Q = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	Fn1354(m, b+272, b+176, b+160, b+144, 10)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = 4657584031817269248
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	w = 4678225163605508096
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	Fn1354(m, b+272, b+128, b+112, b+96, 10)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	y = 4678222964582252544
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn1354(m, b+272, b+80, b+64, b+48, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4625196817309499392
	K = *(*int32)(unsafe.Add(a, _consts[129]))
	if K != 0 {
		goto g
	}
	L = Fn1359(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	B = 4678152595838074880
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn1354(m, b+272, b+32, b+16, b, 10)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[125]))
	o = P
b:
	m.G0 = b + 336
	return o
c:
	G = Fn2566(m, j, i)
	a = m.M
	c = G
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1374(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[130]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[26]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[29]))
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
	*(*int32)(unsafe.Add(a, _consts[130])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4675983259396472832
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
	Fn1354(m, b+256, b+160, b+144, b+128, 10)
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
	Fn1354(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn1355(m)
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
	Fn1276(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4625196817309499392
	J = *(*int32)(unsafe.Add(a, _consts[131]))
	if J != 0 {
		goto g
	}
	K = Fn1373(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4678162491442724864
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
	Fn1354(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[130]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn2566(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn1376(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[132]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[26]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[29]))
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
	*(*int32)(unsafe.Add(a, _consts[132])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4675977761838333952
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
	Fn1354(m, b+256, b+160, b+144, b+128, 10)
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
	Fn1354(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn1355(m)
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
	Fn1276(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4625196817309499392
	J = *(*int32)(unsafe.Add(a, _consts[133]))
	if J != 0 {
		goto g
	}
	K = Fn1375(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4678163590954352640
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
	Fn1354(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[132]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn2566(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn1387(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[134]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[26]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[29]))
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
	*(*int32)(unsafe.Add(a, _consts[134])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4675981060373217280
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
	Fn1354(m, b+256, b+160, b+144, b+128, 10)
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
	Fn1354(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn1355(m)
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
	Fn1276(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4625196817309499392
	J = *(*int32)(unsafe.Add(a, _consts[135]))
	if J != 0 {
		goto g
	}
	K = Fn1386(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4678169088512491520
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
	Fn1354(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[134]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn2566(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn1389(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[136]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[26]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[29]))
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
	*(*int32)(unsafe.Add(a, _consts[136])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4675975562815078400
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
	Fn1354(m, b+256, b+160, b+144, b+128, 10)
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
	Fn1354(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn1355(m)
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
	Fn1276(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4625196817309499392
	J = *(*int32)(unsafe.Add(a, _consts[137]))
	if J != 0 {
		goto g
	}
	K = Fn1388(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4678170188024119296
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
	Fn1354(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[136]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn2566(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn1398(m *base.Module) int32 {
	a := m.M
	var B, b, g, C, h, i, j, e, d, D, E, F, c, f, k, l int32
	var n, G, H, I, J, K, L, N, o int32
	var p, q, r, s, t, O, u, v, w, x, P, Q, y, R, S, T int64
	var z, A, U, V, W, X int64
	B = m.G0
	b = B - 304
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[138]))
	if g != 0 {
		o = g
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	h = 7
	i = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[26]))))
	e = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	if uint32(D) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = d + j
	E = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(E+int32(uint32(d)>>4)))) = uint8(h)
	c = d
d:
	f = C + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474976972800
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[138])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(c)
	p = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	q = 4678341711838052352
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	Fn1354(m, b+240, b+160, b+144, b+128, 10)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	u = 4661656622886551552
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	w = 4678342811349680128
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn1354(m, b+240, b+112, b+96, b+80, 10)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn1363(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(I)
	y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	R = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	Fn1276(m, b+240, b+64, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	z = 4676291122652250112
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	U = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Fn1354(m, b+240, b+32, b+16, b, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[138]))
	o = N
b:
	m.G0 = b + 304
	return o
c:
	F = Fn2566(m, j, h)
	a = m.M
	c = F
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, P, Q, R, S, T, j, s, t, u, v, e, k, w, U, V int64
	var x, y, W, X, Y, Z, aa, ab int64
	var ac, b, ad, ae, af, z, A, B, l, f, ag, ah, ai, C, aj, ak int32
	var D, E, F, n, g, al, am, an, G, ao, H, ap, o, I, J, aq int32
	var ar, as, at, p, K, au int32
	var L, c, d, h, i, q, N, O, av, aw float64
	r = 0
	ac = m.G0
	b = ac - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ad != 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae != 0 {
		goto h
	}
	af = 1
	z = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	A = 5
	B = int32(*(*uint16)(unsafe.Add(a, uint32(z<<(uint(af)%32))+uint32(_consts[26]))))
	l = z * 12
	f = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	if uint32(ag) <= uint32(f) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))) = f + B
	ah = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(f)>>4)))) = uint8(A)
	C = f
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 5
	L = base.F64_convert_i32_u(C)
	*(*float64)(unsafe.Add(a, uint32(l0))) = L
	h = L
	e = 0
	i = float64(0)
b:
	q = h
	k = e<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
e:
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(ar+base.I32_trunc_sat_f64_u(q)))) = k
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(w+-1) {
		goto k
	}
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto c
	}
a:
	m.G0 = b + 144
	return
g:
	Fn2564(m, 42, 2504)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if P&4294967167 != 67 {
		goto l
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
m:
	c = *(*float64)(unsafe.Add(a, uint32(b)+128))
	j = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ak = 1
	D = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	E = 5
	F = int32(*(*uint16)(unsafe.Add(a, uint32(D<<(uint(ak)%32))+uint32(_consts[26]))))
	n = D * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	al = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	if uint32(al) <= uint32(g) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))) = g + F
	am = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(g)>>4)))) = uint8(E)
	G = g
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 5
	d = base.F64_convert_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	s = j + -1
	if 3 < uint64(s) {
		h = d
		e = j
		i = c
		goto b
	}
	switch base.I32_wrap_i64(s) {
	default:
	case 1, 2:
		h = d
		e = j
		i = c
		goto b
	case 3:
		goto p
	}
	t = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(t) {
		goto q
	}
	u = t
r:
	q = d
	k = u
	goto e
i:
	ai = Fn2566(m, B, A)
	a = m.M
	C = ai
	goto j
l:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	Fn1107(m, b+128, b+80)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		goto m
	}
d:
	return
n:
	an = Fn2566(m, F, E)
	a = m.M
	G = an
	goto o
p:
	if base.F64_ge(c, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		h = d
		e = 4
		i = c
		goto b
	}
s:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
t:
	q = d
	k = base.I64_extend_i32_u(J) | -2212217395085312
	goto e
q:
	u = 9221120237041090560
	goto r
f:
	ao = 0
	H = Fn2544(m, ao, 4)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	o = H + ap
	v = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(o))) = base.F64_lt(c, float64(0))
	if uint64(v) < 4294967296 {
		goto u
	}
	I = 2
v:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = I
	J = H
	goto t
u:
	I = 1
	goto v
c:
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(av) == 57736 {
		goto a
	}
	x = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn1267(m, b+128, b+48, b+32, 132808088)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if p&-129 == 67 {
		goto a
	}
	if p < 6 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+128))
	K = 0
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aw) != K) == K {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn1276(m, b+96, b+16, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	goto a
k:
	if w == 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	as = Fn2550(m, b+64)
	a = m.M
	if as == 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	if k == D {
		goto b
	}
	l = int32(uint32(c) >> 4)
	if uint32(c) < uint32(k) {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, _consts[11]))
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
	H = *(*int32)(unsafe.Add(a, _consts[29]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(H+l))))
	if p == 31 {
		goto b
	}
	if p == 246 {
		goto b
	}
	I = 31
	J = *(*int32)(unsafe.Add(a, _consts[142]))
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
	Fn1112(m, b+112, b+96, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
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
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	if u == Z {
		goto a
	}
	v = int32(uint32(c) >> 4)
	if uint32(c) < uint32(u) {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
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
	ad = *(*int32)(unsafe.Add(a, _consts[29]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ad+v))))
	if y == 31 {
		goto a
	}
	if y == 246 {
		goto a
	}
	ae = 31
	af = *(*int32)(unsafe.Add(a, _consts[142]))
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
	Fn2564(m, 42, 3768)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2564(m, 42, 3712)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(c)>>4)))) = uint8(I)
	goto b
l:
	if c&8191 != 0 {
		goto b
	}
	goto f
k:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[143]))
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
	U = Fn1419(m, b+48)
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
	s = Fn1420(m, b+32, b+16, b)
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
	an = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(c)>>4)))) = uint8(ae)
	goto a
r:
	if c&8191 != 0 {
		goto a
	}
	goto g
q:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[143]))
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
func Fn1437(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	O = Fn1419(m, b+80)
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
	q = Fn1420(m, b+64, b+48, b+32)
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
	Fn2564(m, 42, 3880)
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
	Fn1249(m, b+128, b+16, b)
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
func Fn1477(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, k, l, n, o, p, q, e, r, s, t, f, u, v, w int64
	var x, y, z, A, B, C, c, D, E, F, G, H, I, J, K, L int64
	var N, O, P int64
	var Q, b, R, S, g, h, T, U, i, V, W, X, Y, Z, aa, ab int32
	var ac int32
	var ad float64
	d = 0
	Q = m.G0
	b = Q - 288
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
	e = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	r = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	if base.I32_wrap_i64(e) != 12 {
		goto e
	}
	S = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+256))
	h = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(ad))+8))
	if h == S {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	T = Fn1419(m, b+176)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	u = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(T)
	v = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	i = Fn1420(m, b+160, b+144, b+128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(g+h+i<<2)))
	if W == 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn1437(m, l0, b+112, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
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
	Fn1107(m, b+272, b+192)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto d
	}
a:
	return
g:
	Fn2564(m, 42, 7792)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2564(m, 42, 3984)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn1414(m, b+240, b+80, b+64, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[144]))
	if Z != 12 {
		goto g
	}
	H = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn1112(m, b+272, b+32, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto f
}
func Fn1534(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1535(m, b+128, b+96)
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
	w = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[26]))))
	h = w * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	if uint32(U) <= uint32(d) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))) = d + x
	V = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn1270(m, b+192, b+80, b+64, b+48, 344506837)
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
	Fn1270(m, b+192, b+32, b+16, b, 931225541)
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
	Fn2564(m, 42, 40680)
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
	X = Fn2566(m, x, 7)
	a = m.M
	e = X
	goto g
h:
	A = y
	goto i
}
func Fn1557(m *base.Module, l0 int32) int32 {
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
	b = *(*int32)(unsafe.Add(a, _consts[0]))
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
	aL = *(*int32)(unsafe.Add(a, _consts[10]))
	if aL != 0 {
		goto j
	}
	Fn2568(m)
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
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[70]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[26]))))
	N = af * 12
	i = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[27])))
	aY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[28])))
	if uint32(aY) <= uint32(i) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[27]))) = i + x
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[29]))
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
	aV = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aV
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	bt = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bt) >> 20)
	aW = *(*int32)(unsafe.Add(a, _consts[87]))
	aX = Fn2538(m, aW, 33561962, g)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[27]))) = h + w
	aQ = *(*int32)(unsafe.Add(a, _consts[29]))
	aR = -2
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(h)>>4)))) = uint8(aR)
	if w == 0 {
		L = h
		goto c
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aT+h, aS, w)
	L = h
	goto c
j:
	aM = 0
	bp = *(*int64)(unsafe.Add(a, _consts[88]))
	bq = *(*int64)(unsafe.Add(a, _consts[89]))
	ar = bp + bq
	V = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	br = *(*int64)(unsafe.Add(a, _consts[91]))
	if br < 51 {
		X = V
		goto E
	}
	bs = *(*int64)(unsafe.Add(a, _consts[92]))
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
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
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
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	Fn2587(m, ar)
	a = m.M
P:
	if uint32(n) < 8193 {
		goto Q
	}
	aN = Fn2588(m, n, 0)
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
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[70]))))
	aO = Fn2586(m, J)
	a = m.M
	if aO == 0 {
		goto C
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[26]))))
	K = J * 12
	h = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[27])))
	aP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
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
	a3 = *(*int32)(unsafe.Add(a, _consts[10]))
	if a3 != 0 {
		goto R
	}
	Fn2568(m)
	a = m.M
	goto g
S:
	p = Q
	goto a
T:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = bd
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	by = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(by) >> 20)
	be = *(*int32)(unsafe.Add(a, _consts[87]))
	bf = Fn2538(m, be, 33561962, j)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = j + 32
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[27]))) = k + y
	a8 = *(*int32)(unsafe.Add(a, _consts[29]))
	a9 = -2
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(k)>>4)))) = uint8(a9)
	if y == 0 {
		Q = k
		goto d
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bb+k, ba, y)
	Q = k
	goto d
R:
	a4 = 0
	bu = *(*int64)(unsafe.Add(a, _consts[88]))
	bv = *(*int64)(unsafe.Add(a, _consts[89]))
	aA = bu + bv
	Y = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	bw = *(*int64)(unsafe.Add(a, _consts[91]))
	if bw < 51 {
		aa = Y
		goto V
	}
	bx = *(*int64)(unsafe.Add(a, _consts[92]))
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
	aF = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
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
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	Fn2587(m, aA)
	a = m.M
ag:
	if uint32(o) < 8193 {
		goto ah
	}
	a5 = Fn2588(m, o, 0)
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[70]))))
	a6 = Fn2586(m, O)
	a = m.M
	if a6 == 0 {
		goto T
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[26]))))
	P = O * 12
	k = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[27])))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[28])))
	if uint32(a7) <= uint32(k) {
		o = y
		goto g
	}
	goto U
v:
	q = p
	goto w
}
func Fn1571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1572(m, l0, b+16, b, l3)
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
	C = *(*int32)(unsafe.Add(a, _consts[146]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[147]))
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
	af = *(*int32)(unsafe.Add(a, _consts[147]))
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
func Fn1598(m *base.Module, l0 float64) float64 {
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
func Fn1611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn1249(m, b+64, b+16, b)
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
func Fn1644(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = Fn2670(m, b+80, b+64)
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
	Fn1634(m, b+112, b+16, b)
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
	Fn1249(m, b+128, b+48, b+32)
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
func Fn1730(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, j, k, c, l, n, f, w, x, y, o, z int32
	var A, B, C, D int32
	var p, d, E, g, q, F, G, H, I, J, K, L, N, O, P, Q int64
	var R, S, T, U, V, W, X, h int64
	var e, Y, Z, r, aa, i float64
	s = m.G0
	b = s - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(t-(b+176)) < 131073 {
		goto d
	}
	Fn947(m, b+176)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 1 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch j + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4:
		goto j
	case 5:
		goto k
	default:
	}
	if j == 195 {
		goto e
	}
j:
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn1249(m, b+160, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	X = *(*int64)(unsafe.Add(a, uint32(b)+168))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = aa
	h = X
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2224
	return
a:
	return
e:
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	Fn1071(m, b+160, b+96, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn1249(m, b+160, b+128, b+112)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
k:
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(e, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto g
	}
	c = base.I32_trunc_sat_f64_u(e)
l:
	if 2147483646 < uint32(c) {
		goto h
	}
	if base.F64_ne(e, base.F64_convert_i32_u(c)) != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(Y)
	f = l + n
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(w) <= uint32(c) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(x) <= uint32(c) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(l+y+c<<3)))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto m
	}
	i = base.F64_reinterpret_i64(d)
	h = 1
	goto f
g:
	if base.F64_gt(e, float64(0)) != 0 {
		goto n
	}
	k = 0
o:
	c = k
	goto l
n:
	k = -1
	goto o
h:
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn1249(m, b+160, b+64, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(n)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	Fn1555(m, b+160, b+32, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
m:
	if d&4398046511104 == 0 {
		goto p
	}
	o = b + 160
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Z = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = Z
	g = E
q:
	if base.I32_wrap_i64(g) != 0 {
		i = r
		h = g
		goto f
	}
	goto c
p:
	r = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	g = int64(uint64(d)>>43) & 255
	goto q
}
func Fn1732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, g, o, h, d, p, q, r, e, s int32
	var f, i, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N, O, P, Q, R, S, T int64
	var U, c float64
	j = m.G0
	b = j - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(k-(b+192)) < 131073 {
		goto c
	}
	Fn947(m, b+192)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	i = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n != 1 {
		goto g
	}
	g = base.I32_wrap_i64(i)
	if g == 72 {
		goto h
	}
	if g != 0 {
		goto i
	}
	Fn2564(m, 42, 119840)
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
j:
	Fn2564(m, 42, 119840)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2240
	return
g:
	if i == 0 {
		goto j
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn1254(m, b+160, b+144, b+128, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = b + 160
	goto b
i:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn1254(m, b+176, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = b + 176
	goto b
h:
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto d
	}
	d = base.I32_trunc_sat_f64_u(c)
k:
	if 2147483646 < uint32(d) {
		goto e
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	Fn2641(m, base.I32_trunc_sat_f64_u(U), d, b+48)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
f:
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	e = b + 176
	goto b
d:
	if base.F64_gt(c, float64(0)) != 0 {
		goto l
	}
	h = 0
m:
	d = h
	goto k
l:
	h = -1
	goto m
e:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn1254(m, b+160, b+96, b+80, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1738(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, s, t, u, f, g int32
	var v, w, x, d, y, z int32
	var e, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int64
	var Q, c, R, S, T, U int64
	var V float64
	_ = z
	h = m.G0
	b = h - 2352
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(i-(b+240)) < 131073 {
		goto c
	}
	Fn947(m, b+240)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch k + -51 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	Fn2675(m, b+224, b+112, 4208, 1484144)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if s == 6 {
		goto j
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	Fn1739(m, b+208, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
b:
	m.G0 = b + 2352
	return
a:
	return
k:
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561786
	y = *(*int32)(unsafe.Add(a, _consts[87]))
	z = Fn2538(m, y, 33561804, d)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	Fn1546(m, l0, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
h:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	Fn1545(m, l0, b+176)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
g:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	Fn1544(m, l0, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
f:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	Fn1533(m, l0, b+144)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	Fn1540(m, l0, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
j:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = base.I32_trunc_sat_f64_u(V)
	g = *(*int32)(unsafe.Add(a, uint32(u+f)))
	if 1859 <= uint32(g) {
		goto k
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	v = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[148])))
	m.T0[v].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+208, base.I64_extend_i32_u(f), b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1751(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+240)) < 131073 {
		goto b
	}
	Fn947(m, b+240)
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
	Fn1092(m, l0, b+160, b+144)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561786
	v = *(*int32)(unsafe.Add(a, _consts[87]))
	w = Fn2538(m, v, 33561804, d)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn2675(m, b+224, b+128, 120120, 1485008)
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
	Fn1728(m, b+208, b+112, b+96, b+80)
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
	Fn1505(m, l0, b+192, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
h:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*float64)(unsafe.Add(a, uint32(b)+224))
	g = base.I32_trunc_sat_f64_u(U)
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	if 1859 <= uint32(h) {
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
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[148])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+208, base.I64_extend_i32_u(g)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1754(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, f, g, s, t, u int32
	var d, v, w int32
	var e, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, c, O, P, Q, R, S, T int64
	var U float64
	_ = w
	h = m.G0
	b = h - 2336
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(i-(b+240)) < 131073 {
		goto b
	}
	Fn947(m, b+240)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch k + -11 {
	case 0:
		goto e
	default:
	case 19:
		goto f
	}
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn2675(m, b+224, b+128, 33784, 1485224)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if p == 6 {
		goto g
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
	Fn1728(m, b+208, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
d:
	m.G0 = b + 2336
	return
a:
	return
h:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561786
	v = *(*int32)(unsafe.Add(a, _consts[87]))
	w = Fn2538(m, v, 33561804, d)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	Fn1423(m, l0, b+192, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	Fn1413(m, l0, b+160, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
g:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = base.I32_trunc_sat_f64_u(U)
	g = *(*int32)(unsafe.Add(a, uint32(r+f)))
	if 1859 <= uint32(g) {
		goto h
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
	s = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[148])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+208, base.I64_extend_i32_u(f)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1755(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+240)) < 131073 {
		goto b
	}
	Fn947(m, b+240)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561786
	v = *(*int32)(unsafe.Add(a, _consts[87]))
	w = Fn2538(m, v, 33561804, d)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn2675(m, b+224, b+128, 120168, 1485296)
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
	Fn1728(m, b+208, b+112, b+96, b+80)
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
	Fn1186(m, l0, b+192, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
h:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*float64)(unsafe.Add(a, uint32(b)+224))
	g = base.I32_trunc_sat_f64_u(U)
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	if 1859 <= uint32(h) {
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
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[148])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+208, base.I64_extend_i32_u(g)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2349(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	a = d - 432
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	f = *(*int32)(unsafe.Add(b, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	h = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	Fn151(m, l0, f, a+240, a+224, a+208, a+192, a+176, a+160, a+144, a+128, a+112, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 432
	return
}
func Fn2525(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
					Fn2733(m, d, b, 0, z+49)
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
func Fn2558(m *base.Module, l0 float64, l1 int32) float64 {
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
	bu = *(*float64)(unsafe.Add(a, _consts[149]))
	if base.F64_ge(l0, bu) == aC {
		goto h
	}
	aE = 0
	bv = *(*float64)(unsafe.Add(a, _consts[151]))
	if base.F64_lt(l0, bv) == aE {
		goto h
	}
	if l1 == 0 {
		goto j
	}
	aF = 0
	bx = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bA
j:
	bw = *(*float64)(unsafe.Add(a, _consts[156]))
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
	S = *(*int32)(unsafe.Add(a, _consts[150]))
	if -1 < S {
		h = S
		goto b
	}
	z = 1
	o = Fn2514(m, 33561742)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = z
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
	A = Fn2514(m, 33561745)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aI == 47 {
		goto l
	}
	U = 33561509
m:
	if A != 0 {
		goto n
	}
	W = 33561517
o:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	X = c + 16
	aK = Fn2529(m, X, 1024, U, c)
	a = m.M
	p = Fn1700(m, X, 33561719)
	a = m.M
	if p == 0 {
		goto e
	}
	Y = 4
	aL = Fn2530(m, c+12, 1, Y, p)
	a = m.M
	if aL != Y {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aM != 1718180436 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = 1
p:
	aQ = Fn1719(m, p)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, _consts[150]))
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
	Fn2531(m, P, Z, b+72, b+76, Z, b+80)
	a = m.M
	bB = int64(*(*int32)(unsafe.Add(a, uint32(C)+36)))
	aS = Fn2532(m, P+bB, C)
	a = m.M
	if -1 < aS {
		aa = C
		goto s
	}
r:
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = 61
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
	ae = *(*int32)(unsafe.Add(a, _consts[150]))
	if -1 < ae {
		j = ae
		goto c
	}
	E = 1
	s = Fn2514(m, 33561742)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = E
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
	F = Fn2514(m, 33561745)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aZ == 47 {
		goto w
	}
	ag = 33561509
x:
	if F != 0 {
		goto y
	}
	ai = 33561517
z:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	aj = d + 16
	a1 = Fn2529(m, aj, 1024, ag, d)
	a = m.M
	t = Fn1700(m, aj, 33561719)
	a = m.M
	if t == 0 {
		goto f
	}
	ak = 4
	a2 = Fn2530(m, d+12, 1, ak, t)
	a = m.M
	if a2 != ak {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a3 != 1718180436 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = 1
A:
	a7 = Fn1719(m, t)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, _consts[150]))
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
	Fn2531(m, Q, al, b+72, b+76, al, b+80)
	a = m.M
	bC = int64(*(*int32)(unsafe.Add(a, uint32(H)+36)))
	a9 = Fn2532(m, Q+bC, H)
	a = m.M
	if -1 < a9 {
		am = H
		goto C
	}
B:
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = 61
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
	*(*float64)(unsafe.Add(a, _consts[149])) = y
	*(*float64)(unsafe.Add(a, _consts[156])) = n
	bD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, _consts[155])) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, _consts[154])) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[153])) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[152])) = bG
	*(*float64)(unsafe.Add(a, _consts[151])) = base.F64_add(y, float64(3.6e+06))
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
	D = 33562135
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
	U = 33561493
	goto m
n:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aJ != 0 {
		goto K
	}
	V = 33561517
L:
	W = V
	goto o
K:
	V = A
	goto L
e:
	aN = Fn921(m, g, 44)
	a = m.M
	if aN != 0 {
		B = 0
		goto M
	}
	aO = Fn921(m, g, 47)
	a = m.M
	B = base.B2i32(aO == 0)
M:
	aP = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = B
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
	ag = 33561493
	goto x
y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a0 != 0 {
		goto N
	}
	ah = 33561517
O:
	ai = ah
	goto z
N:
	ah = F
	goto O
f:
	a4 = Fn921(m, i, 44)
	a = m.M
	if a4 != 0 {
		G = 0
		goto P
	}
	a5 = Fn921(m, i, 47)
	a = m.M
	G = base.B2i32(a5 == 0)
P:
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = G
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
	an = *(*int32)(unsafe.Add(a, _consts[150]))
	if -1 < an {
		l = an
		goto d
	}
	I = 1
	u = Fn2514(m, 33561742)
	a = m.M
	be = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = I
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
	J = Fn2514(m, 33561745)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bf == 47 {
		goto R
	}
	ap = 33561509
S:
	if J != 0 {
		goto T
	}
	ar = 33561517
U:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	as = e + 16
	bh = Fn2529(m, as, 1024, ap, e)
	a = m.M
	v = Fn1700(m, as, 33561719)
	a = m.M
	if v == 0 {
		goto g
	}
	at = 4
	bi = Fn2530(m, e+12, 1, at, v)
	a = m.M
	if bi != at {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bj != 1718180436 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = 1
V:
	bn = Fn1719(m, v)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, _consts[150]))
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
	Fn2531(m, R, au, b+72, b+76, au, b+80)
	a = m.M
	bL = int64(*(*int32)(unsafe.Add(a, uint32(L)+36)))
	bp = Fn2532(m, R+bL, L)
	a = m.M
	if -1 < bp {
		av = L
		goto Y
	}
X:
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = 61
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
	N = 33562135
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
	ap = 33561493
	goto S
T:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bg != 0 {
		goto ah
	}
	aq = 33561517
ai:
	ar = aq
	goto U
ah:
	aq = J
	goto ai
g:
	bk = Fn921(m, k, 44)
	a = m.M
	if bk != 0 {
		K = 0
		goto aj
	}
	bl = Fn921(m, k, 47)
	a = m.M
	K = base.B2i32(bl == 0)
aj:
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = K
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
func Fn2559(m *base.Module, l0 float64, l1 int32) float64 {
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
	b3 = Fn2558(m, l0, 0)
	a = m.M
	i = b3
a:
	m.G0 = b + 64
	return i
o:
	aU = 0
	b4 = *(*float64)(unsafe.Add(a, _consts[157]))
	if base.F64_ge(l0, b4) == aU {
		goto p
	}
	aV = 0
	b5 = *(*float64)(unsafe.Add(a, _consts[158]))
	if base.F64_lt(l0, b5) != aV {
		b6 = *(*float64)(unsafe.Add(a, _consts[159]))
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
	ae = *(*int32)(unsafe.Add(a, _consts[150]))
	if -1 < ae {
		n = ae
		goto b
	}
	D = 1
	v = Fn2514(m, 33561742)
	a = m.M
	aX = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = D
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
	E = Fn2514(m, 33561745)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aY == 47 {
		goto r
	}
	ag = 33561509
s:
	if E != 0 {
		goto t
	}
	ai = 33561517
u:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	aj = d + 16
	a0 = Fn2529(m, aj, 1024, ag, d)
	a = m.M
	w = Fn1700(m, aj, 33561719)
	a = m.M
	if w == 0 {
		goto f
	}
	ak = 4
	a1 = Fn2530(m, d+12, 1, ak, w)
	a = m.M
	if a1 != ak {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a2 != 1718180436 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = 1
v:
	a6 = Fn1719(m, w)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, _consts[150]))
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
	Fn2531(m, aa, al, b+40, b+44, al, b+48)
	a = m.M
	b7 = int64(*(*int32)(unsafe.Add(a, uint32(G)+36)))
	a8 = Fn2532(m, aa+b7, G)
	a = m.M
	if -1 < a8 {
		am = G
		goto x
	}
w:
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = 61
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
	an = *(*int32)(unsafe.Add(a, _consts[150]))
	if -1 < an {
		p = an
		goto c
	}
	H = 1
	x = Fn2514(m, 33561742)
	a = m.M
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = H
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
	I = Fn2514(m, 33561745)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bd == 47 {
		goto z
	}
	ap = 33561509
A:
	if I != 0 {
		goto B
	}
	ar = 33561517
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	as = e + 16
	bf = Fn2529(m, as, 1024, ap, e)
	a = m.M
	y = Fn1700(m, as, 33561719)
	a = m.M
	if y == 0 {
		goto g
	}
	at = 4
	bg = Fn2530(m, e+12, 1, at, y)
	a = m.M
	if bg != at {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bh != 1718180436 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = 1
D:
	bl = Fn1719(m, y)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, _consts[150]))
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
	Fn2531(m, ab, au, b+40, b+44, au, b+48)
	a = m.M
	b8 = int64(*(*int32)(unsafe.Add(a, uint32(K)+36)))
	bn = Fn2532(m, ab+b8, K)
	a = m.M
	if -1 < bn {
		av = K
		goto F
	}
E:
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = 61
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
	*(*float64)(unsafe.Add(a, _consts[158])) = aP
	*(*float64)(unsafe.Add(a, _consts[157])) = U
	*(*float64)(unsafe.Add(a, _consts[159])) = u
	i = u
	goto a
r:
	ag = 33561493
	goto s
t:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aZ != 0 {
		goto H
	}
	ah = 33561517
I:
	ai = ah
	goto u
H:
	ah = E
	goto I
f:
	a3 = Fn921(m, l, 44)
	a = m.M
	if a3 != 0 {
		F = 0
		goto J
	}
	a4 = Fn921(m, l, 47)
	a = m.M
	F = base.B2i32(a4 == 0)
J:
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = F
	if w == a5 {
		n = F
		goto b
	}
	goto v
z:
	ap = 33561493
	goto A
B:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if be != 0 {
		goto K
	}
	aq = 33561517
L:
	ar = aq
	goto C
K:
	aq = I
	goto L
g:
	bi = Fn921(m, o, 44)
	a = m.M
	if bi != 0 {
		J = 0
		goto M
	}
	bj = Fn921(m, o, 47)
	a = m.M
	J = base.B2i32(bj == 0)
M:
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = J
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
	aw = *(*int32)(unsafe.Add(a, _consts[150]))
	if -1 < aw {
		r = aw
		goto d
	}
	L = 1
	z = Fn2514(m, 33561742)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = L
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
	N = Fn2514(m, 33561745)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bt == 47 {
		goto O
	}
	ay = 33561509
P:
	if N != 0 {
		goto Q
	}
	aA = 33561517
R:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	aB = f + 16
	bv = Fn2529(m, aB, 1024, ay, f)
	a = m.M
	A = Fn1700(m, aB, 33561719)
	a = m.M
	if A == 0 {
		goto h
	}
	aC = 4
	bw = Fn2530(m, f+12, 1, aC, A)
	a = m.M
	if bw != aC {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bx != 1718180436 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = 1
S:
	bB = Fn1719(m, A)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, _consts[150]))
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
	Fn2531(m, ac, aD, b+40, b+44, aD, b+48)
	a = m.M
	b9 = int64(*(*int32)(unsafe.Add(a, uint32(P)+36)))
	bD = Fn2532(m, ac+b9, P)
	a = m.M
	if -1 < bD {
		aE = P
		goto U
	}
T:
	bE = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = 61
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
	aF = *(*int32)(unsafe.Add(a, _consts[150]))
	if -1 < aF {
		t = aF
		goto e
	}
	Q = 1
	B = Fn2514(m, 33561742)
	a = m.M
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = Q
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
	R = Fn2514(m, 33561745)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bI == 47 {
		goto W
	}
	aH = 33561509
X:
	if R != 0 {
		goto Y
	}
	aJ = 33561517
Z:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	aK = g + 16
	bK = Fn2529(m, aK, 1024, aH, g)
	a = m.M
	C = Fn1700(m, aK, 33561719)
	a = m.M
	if C == 0 {
		goto i
	}
	aL = 4
	bL = Fn2530(m, g+12, 1, aL, C)
	a = m.M
	if bL != aL {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bM != 1718180436 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = 1
aa:
	bQ = Fn1719(m, C)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, _consts[150]))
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
	Fn2531(m, ad, aM, b+40, b+44, aM, b+48)
	a = m.M
	ca = int64(*(*int32)(unsafe.Add(a, uint32(T)+36)))
	bS = Fn2532(m, ad+ca, T)
	a = m.M
	if -1 < bS {
		aN = T
		goto ac
	}
ab:
	bT = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = 61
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
	bW = Fn2556(m)
	a = m.M
	if bW == 0 {
		goto ad
	}
	bX = Fn2533(m, j+56, j+8)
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
	b0 = Fn2556(m)
	a = m.M
	if b0 == 0 {
		goto ag
	}
	b1 = Fn2533(m, k+56, k+8)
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
	ay = 33561493
	goto P
Q:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bu != 0 {
		goto al
	}
	az = 33561517
am:
	aA = az
	goto R
al:
	az = N
	goto am
h:
	by = Fn921(m, q, 44)
	a = m.M
	if by != 0 {
		O = 0
		goto an
	}
	bz = Fn921(m, q, 47)
	a = m.M
	O = base.B2i32(bz == 0)
an:
	bA = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = O
	if A == bA {
		r = O
		goto d
	}
	goto S
W:
	aH = 33561493
	goto X
Y:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bJ != 0 {
		goto ao
	}
	aI = 33561517
ap:
	aJ = aI
	goto Z
ao:
	aI = R
	goto ap
i:
	bN = Fn921(m, s, 44)
	a = m.M
	if bN != 0 {
		S = 0
		goto aq
	}
	bO = Fn921(m, s, 47)
	a = m.M
	S = base.B2i32(bO == 0)
aq:
	bP = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = S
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
func Fn2588(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn2573(m, e)
	a = m.M
	if b == 0 {
		goto d
	}
	k = 0
	al = *(*int64)(unsafe.Add(a, _consts[88]))
	l = j & -8192
	*(*int64)(unsafe.Add(a, _consts[88])) = al + base.I64_extend_i32_u(l)
	I = *(*int32)(unsafe.Add(a, _consts[142]))
	J = 2
	*(*uint8)(unsafe.Add(a, uint32(I+b))) = uint8(J)
	K = *(*int32)(unsafe.Add(a, _consts[143]))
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
	N = *(*int32)(unsafe.Add(a, _consts[142]))
	t = 3
	*(*uint8)(unsafe.Add(a, uint32(N+b+f+1))) = uint8(t)
	O = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(O+h+-12))) = b
	P = *(*int32)(unsafe.Add(a, _consts[142]))
	u = 2
	*(*uint8)(unsafe.Add(a, uint32(P+b+f+u))) = uint8(t)
	Q = *(*int32)(unsafe.Add(a, _consts[143]))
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
	S = *(*int32)(unsafe.Add(a, _consts[142]))
	x = w + b
	T = 3
	*(*uint8)(unsafe.Add(a, uint32(S+x))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(U+x*12)+8)) = b
a:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	d = W + b<<8&134217472
	am = *(*int64)(unsafe.Add(a, uint32(d)))
	G = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = am | G
	an = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = an | G
	ao = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ao & -2
	X = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, Z+n, Y, l)
b:
	aa = *(*int32)(unsafe.Add(a, _consts[143]))
	B = aa + b*12
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if C&1 != 0 {
		goto m
	}
	ab = C | 1
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(ab)
	ac = 0
	D = *(*int32)(unsafe.Add(a, _consts[160]))
	i = *(*int32)(unsafe.Add(a, _consts[161]))
	ad = *(*int32)(unsafe.Add(a, _consts[162]))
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
	*(*int32)(unsafe.Add(a, _consts[162])) = o
	ae = 0
	p = Fn943(m, D, o<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[160])) = p
	if p == ae {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, _consts[161]))
	E = p
	q = af
n:
	*(*int32)(unsafe.Add(a, _consts[161])) = q + 1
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
	ah = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[87]))
	aj = m.G0
	F = 16
	r = aj - F
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	ak = Fn2523(m, ai, 33562034, c)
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
func Fn2614(m *base.Module, l0 int32) {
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
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	p = aj + int32(uint32(c)>>5)&67108832
	a5 = *(*int64)(unsafe.Add(a, uint32(p)))
	R = int32(uint32(c) >> 4)
	v = int64(1) << (uint(base.I64_extend_i32_u(R)) % 64)
	if a5&v == 0 {
		goto f
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[163]))
	if al == ak {
		goto k
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if a6&v == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = 1
k:
	ad = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if ad&v != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ad | v
f:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[10]))
	if an == am {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, _consts[142]))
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
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	if aA == az {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[142]))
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
	aL = *(*int32)(unsafe.Add(a, _consts[11]))
	q = aL + int32(uint32(d)>>5)&67108832
	a7 = *(*int64)(unsafe.Add(a, uint32(q)))
	w = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(d)>>4))) % 64)
	if a7&w == 0 {
		e = g
		f = d
		goto b
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[163]))
	if aN == aM {
		goto r
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if a8&w == 0 {
		e = g
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = 1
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
	aO = *(*int32)(unsafe.Add(a, _consts[165]))
	if aO != 0 {
		goto u
	}
	Fn2579(m, x, i)
	a = m.M
d:
	aT = *(*int32)(unsafe.Add(a, _consts[163]))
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
	aW = *(*int32)(unsafe.Add(a, _consts[165]))
	if aW != 0 {
		goto B
	}
	Fn2579(m, y, j)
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
	ab = *(*int32)(unsafe.Add(a, _consts[166]))
	u = *(*int32)(unsafe.Add(a, _consts[167]))
	a2 = *(*int32)(unsafe.Add(a, _consts[168]))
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
	*(*int32)(unsafe.Add(a, _consts[168])) = N
	a3 = 0
	O = Fn943(m, ab, N<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[166])) = O
	if O == a3 {
		goto F
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[167]))
	ac = O
	P = a4
C:
	*(*int32)(unsafe.Add(a, _consts[167])) = P + 1
	*(*int32)(unsafe.Add(a, uint32(ac+P<<2))) = l0
	m.G0 = b + 16
	return
i:
	aw = *(*int32)(unsafe.Add(a, _consts[29]))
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
	ar = *(*int32)(unsafe.Add(a, _consts[143]))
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
	aJ = *(*int32)(unsafe.Add(a, _consts[29]))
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
	aE = *(*int32)(unsafe.Add(a, _consts[143]))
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
	X = *(*int32)(unsafe.Add(a, _consts[10]))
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
	F = *(*int32)(unsafe.Add(a, _consts[169]))
	G = *(*int32)(unsafe.Add(a, _consts[170]))
	if G != 16 {
		goto L
	}
	k = F << 4
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[171]))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[172]))) = i
	bb = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
	*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[173]))) = x
	*(*int32)(unsafe.Add(a, _consts[169])) = (F + 1) & 15
	Fn2579(m, bb, aR)
	a = m.M
	goto d
g:
	goto d
L:
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[170])) = G + 1
	H = (F + G) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[171]))) = aS
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[172]))) = i
	*(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[173]))) = x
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
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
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
	J = *(*int32)(unsafe.Add(a, _consts[169]))
	K = *(*int32)(unsafe.Add(a, _consts[170]))
	if K != 16 {
		goto P
	}
	l = J << 4
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[171]))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[172]))) = j
	bc = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[173])))
	*(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[173]))) = y
	*(*int32)(unsafe.Add(a, _consts[169])) = (J + 1) & 15
	Fn2579(m, bc, aZ)
	a = m.M
	goto e
h:
	goto e
P:
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[170])) = K + 1
	L = (J + K) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[171]))) = a0
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[172]))) = j
	*(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[173]))) = y
	goto h
F:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	N = u << 1
	goto E
}
func Fn2640(m *base.Module, l0 int32, l1 int32) int32 {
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
	aM = *(*int32)(unsafe.Add(a, _consts[10]))
	if aM != 0 {
		goto u
	}
	Fn2568(m)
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
	bO = *(*int32)(unsafe.Add(a, _consts[87]))
	bP = Fn2538(m, bO, 33562087, J)
	a = m.M
	Fn1495(m)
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
	bb = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(b) <= uint32(bb+-1) {
		f = h
		goto w
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[142]))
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
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	if l == bl {
		goto a
	}
	if b < 1 {
		g = l
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, _consts[142]))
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
	by = *(*int32)(unsafe.Add(a, _consts[142]))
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
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	if al == bJ {
		goto g
	}
	if uint32(l0) < uint32(al) {
		goto L
	}
	bK = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[70]))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[26]))))
	z = Z * 12
	q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[27])))
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[28])))
	if uint32(aW) <= uint32(q) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[27]))) = q + aa
	aX = *(*int32)(unsafe.Add(a, _consts[29]))
	aY = 250
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(q)>>4)))) = uint8(aY)
	b = q
	goto c
N:
	b = Y
	goto c
O:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aT
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	bU = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(bU) >> 20)
	aU = *(*int32)(unsafe.Add(a, _consts[87]))
	aV = Fn2538(m, aU, 33561962, d)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27]))) = p + X
	aR = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(p)>>4)))) = uint8(W)
	Y = p
	goto h
u:
	aN = 0
	bQ = *(*int64)(unsafe.Add(a, _consts[88]))
	bR = *(*int64)(unsafe.Add(a, _consts[89]))
	ar = bQ + bR
	O = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	bS = *(*int64)(unsafe.Add(a, _consts[91]))
	if bS < 51 {
		Q = O
		goto Q
	}
	bT = *(*int64)(unsafe.Add(a, _consts[92]))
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
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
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
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	Fn2587(m, ar)
	a = m.M
ab:
	if uint32(i) < 8193 {
		goto ac
	}
	aO = Fn2588(m, i, W)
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[70]))))
	aP = Fn2586(m, x)
	a = m.M
	if aP == 0 {
		goto O
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[26]))))
	y = x * 12
	p = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27])))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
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
	a0 = *(*int32)(unsafe.Add(a, _consts[10]))
	if a0 != 0 {
		goto ad
	}
	Fn2568(m)
	a = m.M
	goto i
ae:
	b = ad
	goto c
af:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = a7
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	bZ = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bZ) >> 20)
	a8 = *(*int32)(unsafe.Add(a, _consts[87]))
	a9 = Fn2538(m, a8, 33561962, e)
	a = m.M
	Fn1495(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = e + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[27]))) = r + ac
	a5 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(r)>>4)))) = uint8(ab)
	ad = r
	goto j
ad:
	a1 = 0
	bV = *(*int64)(unsafe.Add(a, _consts[88]))
	bW = *(*int64)(unsafe.Add(a, _consts[89]))
	aA = bV + bW
	R = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	bX = *(*int64)(unsafe.Add(a, _consts[91]))
	if bX < 51 {
		T = R
		goto ah
	}
	bY = *(*int64)(unsafe.Add(a, _consts[92]))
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
	aF = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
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
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	Fn2587(m, aA)
	a = m.M
as:
	if uint32(j) < 8193 {
		goto at
	}
	a2 = Fn2588(m, j, ab)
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[70]))))
	a3 = Fn2586(m, A)
	a = m.M
	if a3 == 0 {
		goto af
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[26]))))
	B = A * 12
	r = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[27])))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[28])))
	if uint32(a4) <= uint32(r) {
		j = ac
		goto i
	}
	goto ag
y:
	bh = *(*int32)(unsafe.Add(a, _consts[143]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+E*12)+8))
	s = bi << 13
	goto e
x:
	bf = *(*int32)(unsafe.Add(a, _consts[143]))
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
	bv = *(*int32)(unsafe.Add(a, _consts[29]))
	bw = 250
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(b)>>4)))) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, _consts[10]))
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
	bp = *(*int32)(unsafe.Add(a, _consts[143]))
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
	bG = *(*int32)(unsafe.Add(a, _consts[29]))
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
	bB = *(*int32)(unsafe.Add(a, _consts[143]))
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
func Fn2678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, I, d, J, K, L, N, O, P, q, b, g, Q, r, s, h int32
	var R, S, T, i, t, j, u, v, w, k, e, U, l, V, W, X int32
	var x, y, Y, z, A, Z, aa, ab, B, ac, ad, n, ae, af, ag, o int32
	var ah, ai, C, aj, ak, al int32
	var am, D, E, F, G, H, p, an, ao, ap int64
	var c float64
	_, _ = I, Q
	f = int32(*(*uint16)(unsafe.Add(a, _consts[174])))
	I = 24
	d = *(*int32)(unsafe.Add(a, _consts[175]))
	J = *(*int32)(unsafe.Add(a, _consts[176]))
	if uint32(J) <= uint32(d) {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[175])) = d + f
	K = *(*int32)(unsafe.Add(a, _consts[29]))
	L = -2
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(d)>>4)))) = uint8(L)
	if f == 0 {
		q = d
		goto c
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, O+d, N, f)
	b = d
h:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*uint8)(unsafe.Add(a, uint32(V+b)+33)) = uint8(l)
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(W+b)+40)) = an
	if b == l {
		goto a
	}
	X = 0
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	if x == X {
		goto a
	}
	y = int32(uint32(b) >> 4)
	if uint32(b) < uint32(x) {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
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
	ab = *(*int32)(unsafe.Add(a, _consts[29]))
	B = ab + y
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch ac + -246 {
	case 0, 2:
		goto a
	default:
	}
	ad = *(*int32)(unsafe.Add(a, _consts[142]))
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
	P = Fn2566(m, f, 0)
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
	s = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	h = *(*int32)(unsafe.Add(a, _consts[27]))
	R = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(R) <= uint32(h) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = h + s
	S = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(h)>>4)))) = uint8(r)
	i = h
s:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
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
	T = Fn2566(m, s, r)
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
	ag = *(*int32)(unsafe.Add(a, _consts[143]))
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
func Fn2705(m *base.Module, l0 float64) float64 {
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
			t = Fn2704(m, l0, g)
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
func Fn2708(m *base.Module, l0 float64) float64 {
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
	x = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[177])))
	w = 20
	t = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(j)>>52)) << (uint(w) % 32) >> (uint(w) % 32))
	u = base.F64_add(x, base.F64_mul(t, float64(0.6931471805598903)))
	y = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[178])))
	z = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[179])))
	A = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[180])))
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
